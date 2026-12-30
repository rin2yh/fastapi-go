//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p62"
	"unsafe"
)

func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, dP, b, a0, as, at, a1, au, a2, av, a3, aw, dQ, dR, a4, dS int32
	var a5, dT, a6, ax, a7, dU, a8, dV, a9, ay, dW, X, dX, dY, dZ, Y int32
	var ba, bb, Z, bc, bd, aa, be, az, aA, aB, bf, d0, bg, d1, bh, aC int32
	var d2, bi, d3, bj, d, c, f, bk, bl, d4, bm, d5, bn, d6, B, d7 int32
	var bo, bp, bq, d8, d9, ea, ab, br, bs, ac, bt, bu, bv, eb, o, ec int32
	var ed, ee, ef, bw, bx, by, bz, bA, eg, z, bB, eh, ei, j, bC, bD int32
	var bE, bF, ej, ek, el, em, bG, en, bH, eo, bI, ep, eq, A, er, es int32
	var bJ, bK, bL, bM, et, aD, eu, J, bN, bO, ev, ew, ex, bP, ey, ez int32
	var eA, eB, bQ, bR, bS, eC, aE, eD, K, bT, bU, eE, eF, eG, bV, eH int32
	var bW, eI, aF, eJ, L, bX, bY, eK, eL, eM, eN, eO, bZ, w, eP, eQ int32
	var aG, aH, b0, b1, b2, b3, b4, N, C, b5, b6, b7, b8, b9, ca, cb int32
	var eR, eS, cc, eT, cd, eU, e, eV, eW, ce, eX, cf, eY, eZ, aI, e0 int32
	var e1, cg, e2, ch, e3, k, ci, cj, e4, e5, l, ck, cl, cm, cn, co int32
	var e6, aJ, e7, O, cp, cq, e8, e9, fa, cr, D, fb, fc, ad, cs, ct int32
	var cu, cv, cw, cx, cy, cz, fd, aK, fe, P, cA, cB, ff, fg, fh, cC int32
	var E, fi, fj, ae, cD, cE, cF, cG, cH, cI, cJ, aL, cK, cL, r, fk int32
	var cM, fl, cN, fm, fn, F, fo, fp, aM, aN, cO, cP, cQ, cR, Q, cS int32
	var G, cT, cU, fq, fr, cV, cW, cX, cY, cZ, c0, c1, R, af, ag, ah int32
	var aO, c2, c3, c4, c5, x, fs, ft, aP, aQ, c6, c7, c8, c9, H, S int32
	var da, db, dc, dd, de, df, dg, dh, di, aR, ai, dj, dk, dl, fu, aS int32
	var fv, T, dm, dn, fw, fx, fy, do, y, fz, fA, aT, aU, dp, dq, dr int32
	var ds, U, I, dt, du, dv, dw, dx, dy, dz, s, t, u, v, dA, aj int32
	var aV, aW, aX, fB, aY, aZ, ak, al, am, dB, an, ao, dC, dD, g, h int32
	var i, dE, n, p, q, dF, dG, dH, dI, ap, dJ, dK, aq, dL, dM, ar int32
	var dN, dO, V int32
	var fC, fD int64
	_, _, _ = dZ, d7, ea
	W = 0
	dP = m.G0
	b = dP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	fC = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	if l3 == W {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19887
	d7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bo = B + 6360
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	if l2 < 1 {
		goto ax
	}
	bp = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	if l2 < 1 {
		goto az
	}
	bq = B + 30796
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, B+124823, b)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	bv = m.G1
	Fn389(m, bv+19868, 2733, bv+2451)
	a = m.M
	V = 0
e:
	m.G0 = b + 96
	return V
x:
	if o != 0 {
		goto aB
	}
	g = 2743
	h = d
	i = c
a:
	dE = m.G1
	Fn389(m, dE+19868, g, dE+2451)
	a = m.M
	n = 0
	p = h
	q = i
c:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto y
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	dH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dH {
		goto z
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dI
	if dI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		V = n
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dN {
		V = n
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dO
	if dO != 0 {
		V = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	V = n
	goto e
aC:
	eb = m.Env.PyObject_GetAttr(m, f, bm)
	a = m.M
	o = eb
	goto x
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
aD:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
aE:
	d4 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[2])))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bn == 0 {
		goto aC
	}
	d6 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, f, bm)
	a = m.M
	o = d6
	goto x
t:
	switch l2 + -1 {
	case 0:
		az = W
		aA = 0
		goto A
	case 1:
		bd = W
		goto B
	case 2:
		goto aF
	default:
		goto au
	}
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
u:
	aw = 0
	dQ = m.G1
	dR = Fn526(m, l3, l1+l2<<2, b+80, aw, b+64, l2, as, dQ+19887, aw)
	a = m.M
	if dR < aw {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 != 0 {
		ax = a4
		goto aG
	}
	dS = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < a5 {
		goto aH
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = a5 + 1
aH:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	ax = a6
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7 != 0 {
		ay = a7
		goto aI
	}
	dU = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < a8 {
		goto aJ
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = a8 + 1
aJ:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ay = a9
aI:
	if l2 != 0 {
		d = ay
		c = ax
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dW != 0 {
		d = ay
		c = ax
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 19887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125401
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+124823, b+32)
	a = m.M
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	goto u
w:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto v
at:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	goto w
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	if aA != 0 {
		aC = aA
		goto aO
	}
	d0 = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bg {
		goto aP
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = bg + 1
aP:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	aC = bh
aO:
	if az != 0 {
		d = az
		c = aC
		goto f
	}
	d2 = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bi {
		goto aQ
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bi + 1
aQ:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	d = bj
	c = aC
	goto f
B:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = be + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	az = bd
	aA = aa
	goto A
aF:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bd = Z
	goto B
av:
	bo = B + 7330
	goto aw
ax:
	bp = 1
	goto ay
az:
	bq = B + 125401
	goto aA
aB:
	ec = m.G31
	if o == ec {
		goto C
	}
	ed = m.G30
	if o == ed {
		goto C
	}
	ee = m.G5
	if o != ee {
		goto aT
	}
C:
	ef = m.G31
	bx = base.B2i32(o == ef)
aU:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if bx == 0 {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	eg = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[9])))
	if z == 0 {
		goto aX
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
aY:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[10])))
	j = m.Env.PyObject_VectorcallMethod(m, ei, b+80, int32(-2147483647), z)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	if j != 0 {
		goto aZ
	}
	g = 2744
	h = d
	i = c
	goto a
G:
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		g = ao
		h = d
		i = c
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		g = ao
		h = d
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	g = ao
	h = d
	i = c
	goto a
aT:
	bw = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto aU
	}
	an = o
	ao = 2743
	goto G
H:
	if 1073741823 < aY {
		n = ak
		p = al
		q = am
		goto c
	}
	dB = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dB
	if dB != 0 {
		n = ak
		p = al
		q = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	n = ak
	p = al
	q = am
	goto c
m:
	fB = *(*int32)(unsafe.Add(a, uint32(aj)))
	aY = fB
	aZ = aj
	ak = aV
	al = aW
	am = aX
	goto H
b:
	dA = m.G1
	Fn389(m, dA+19868, t, dA+2451)
	a = m.M
	aj = s
	aV = 0
	aW = u
	aX = v
	goto m
a0:
	dl = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[11])))
	fv = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aS, fv)
	a = m.M
	if T == 0 {
		goto a1
	}
	dm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dm {
		y = T
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dm + 1
	y = T
I:
	fz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fA = m.G43
	if fz == fA {
		goto a2
	}
	U = y
	I = 0
	dt = b + 84
	du = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	dv = Fn400(m, U, dt, du)
	a = m.M
	if I == 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if dv != 0 {
		aj = j
		aV = dv
		aW = d
		aX = c
		goto m
	}
	s = j
	t = 2747
	u = d
	v = c
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	aY = aR
	aZ = ai
	ak = ai
	al = dj
	am = dk
	goto H
L:
	if dh == 0 {
		goto a0
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if di <= 1073741823 {
		goto a4
	}
	n = j
	p = d
	q = c
	goto c
o:
	fs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ft = m.G43
	if fs == ft {
		goto a5
	}
	H = 0
	S = x
	da = b + 84
	db = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	dc = Fn400(m, S, da, db)
	a = m.M
	if H == 0 {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto p
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	if dc != 0 {
		n = dc
		p = d
		q = c
		goto c
	}
	g = 2749
	h = d
	i = c
	goto a
q:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto N
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	c4 = m.G1
	Fn389(m, c4+19868, aO, c4+2451)
	a = m.M
	c5 = 0
	if af != 0 {
		aj = af
		aV = c5
		aW = ag
		aX = ah
		goto m
	}
	n = c5
	p = ag
	q = ah
	goto c
O:
	if bR != 0 {
		goto a7
	}
	bS = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[12])))
	eD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aE, eD)
	a = m.M
	if K == 0 {
		goto a8
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		r = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	r = K
P:
	fk = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[13])))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cN == 0 {
		goto a9
	}
	fm = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, f, cM)
	a = m.M
	F = fm
ba:
	if F != 0 {
		goto bb
	}
	R = r
	af = 0
	ag = d
	ah = c
	aO = 2751
	goto q
aX:
	R = f
	af = 0
	ag = d
	ah = c
	aO = 2744
	goto q
aV:
	en = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[3])))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bI == 0 {
		goto bc
	}
	ep = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, f, bH)
	a = m.M
	A = ep
bd:
	if A != 0 {
		goto be
	}
	g = 2748
	h = d
	i = c
	goto a
aZ:
	ej = m.G31
	if j == ej {
		goto Q
	}
	ek = m.G30
	if j == ek {
		goto Q
	}
	el = m.G5
	if j != el {
		goto bf
	}
Q:
	em = m.G31
	dh = base.B2i32(j == em)
	goto L
bf:
	bG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bG {
		dh = bG
		goto L
	}
	s = j
	t = 2745
	u = d
	v = c
	goto b
bc:
	eq = m.Env.PyObject_GetAttr(m, f, bH)
	a = m.M
	A = eq
	goto bd
be:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[4])))
	bJ = Fn597(m, A, es)
	a = m.M
	if !(0 <= bJ) {
		an = A
		ao = 2748
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if bJ == 0 {
		goto bg
	}
	bM = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[11])))
	eu = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, et, aD, eu)
	a = m.M
	if J == 0 {
		goto bh
	}
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		x = J
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bN + 1
	x = J
	goto o
bg:
	ey = m.G31
	if f == ey {
		goto S
	}
	ez = m.G30
	if f == ez {
		goto S
	}
	eA = m.G5
	if f != eA {
		goto bi
	}
S:
	eB = m.G31
	bR = base.B2i32(f == eB)
	goto O
bh:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto T
	}
	ev = m.G11
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bO, ew)
	a = m.M
	if ex != 0 {
		goto bj
	}
	g = 2749
	h = d
	i = c
	goto a
T:
	bP = Fn411(m, aD)
	a = m.M
	if bP != 0 {
		x = bP
		goto o
	}
	g = 2749
	h = d
	i = c
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bi:
	bQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bQ {
		bR = bQ
		goto O
	}
	g = 2750
	h = d
	i = c
	goto a
a7:
	eH = m.G5
	if d != eH {
		e = d
		goto U
	}
	bW = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	aF = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[14])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aF, eJ)
	a = m.M
	if L == 0 {
		goto bk
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		w = L
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bX + 1
	w = L
V:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eQ = m.G43
	if eP == eQ {
		goto bl
	}
	b4 = b + 84
	N = w
	C = 0
	b5 = -2147483648
bm:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	b7 = Fn400(m, N, b4, b5)
	a = m.M
	if C == b6 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	eR = m.G5
	if b7 != 0 {
		goto bn
	}
	g = 2753
	h = eR
	i = c
	goto a
a8:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto X
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bU, eF)
	a = m.M
	if eG != 0 {
		goto bo
	}
	g = 2751
	h = d
	i = c
	goto a
X:
	bV = Fn411(m, aE)
	a = m.M
	if bV != 0 {
		r = bV
		goto P
	}
	g = 2751
	h = d
	i = c
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
U:
	eV = m.G5
	if c != eV {
		k = c
		goto Y
	}
	eW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[15])))
	eX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cf == 0 {
		goto bp
	}
	eY = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, e, ce)
	a = m.M
	aI = eY
bq:
	e0 = m.G5
	if aI != 0 {
		goto br
	}
	g = 2755
	h = e
	i = e0
	goto a
bk:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto Z
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.G5
	eN = m.Env.PyErr_GivenExceptionMatches(m, bY, eL)
	a = m.M
	if eN != 0 {
		goto bs
	}
	g = 2753
	h = eM
	i = c
	goto a
Z:
	eO = m.G5
	bZ = Fn411(m, aF)
	a = m.M
	if bZ != 0 {
		w = bZ
		goto V
	}
	g = 2753
	h = eO
	i = c
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bl:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b0 + 1
bt:
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b1 + 1
bu:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto aa
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	b4 = b + 80
	N = aG
	C = aH
	b5 = 1
	goto bm
bn:
	eS = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < cc {
		goto ab
	}
	eT = m.G5
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = cd
	if cd != 0 {
		goto ab
	}
	eU = m.G5
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
ab:
	e = b7
	goto U
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ci + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	cj = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	l = m.Env.PyObject_VectorcallMethod(m, e5, b+80, int32(-2147483645), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if l != 0 {
		goto bw
	}
	g = 2756
	h = e
	i = k
	goto a
bp:
	eZ = m.Env.PyObject_GetAttr(m, e, ce)
	a = m.M
	aI = eZ
	goto bq
br:
	e1 = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < cg {
		goto ad
	}
	e2 = m.G5
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ch
	if ch != 0 {
		goto ad
	}
	e3 = m.G5
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ad:
	k = aI
	goto Y
bw:
	cm = Fn632(m, l, f)
	a = m.M
	if !(0 <= cm) {
		s = l
		t = 2757
		u = e
		v = k
		goto b
	}
	if cm == 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
bx:
	co = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[6])))
	aJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[16])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if O == 0 {
		goto by
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		D = O
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cp + 1
	D = O
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ad = m.Env.PyObject_VectorcallMethod(m, fc, b+80, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ag:
	if ad != 0 {
		goto bz
	}
	s = l
	t = 2758
	u = e
	v = k
	goto b
ah:
	R = e
	af = l
	ag = e
	ah = k
	aO = 2759
	goto q
ai:
	aL = 2758
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		s = l
		t = aL
		u = e
		v = k
		goto b
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		s = l
		t = aL
		u = e
		v = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = l
	t = aL
	u = e
	v = k
	goto b
g:
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cy + 1
bA:
	cz = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[6])))
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[7])))
	fe = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aK, fe)
	a = m.M
	if P == 0 {
		goto bB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		E = P
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cA + 1
	E = P
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ae = m.Env.PyObject_VectorcallMethod(m, fj, b+80, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	if ae != 0 {
		goto bC
	}
	s = l
	t = 2759
	u = e
	v = k
	goto b
by:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bD
	}
	e8 = m.G11
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cq, e9)
	a = m.M
	if fa == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cr = Fn411(m, aJ)
	a = m.M
	if cr == 0 {
		goto ai
	}
	D = cr
	goto ae
bz:
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
bB:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bE
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cB, fg)
	a = m.M
	if fh == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cC = Fn411(m, aK)
	a = m.M
	if cC == 0 {
		goto ah
	}
	E = cC
	goto aj
bC:
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto am
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(cJ <= 1073741823) {
		n = l
		p = e
		q = k
		goto c
	}
	aR = cJ + 1
	ai = l
	dj = e
	dk = k
	goto K
a9:
	fn = m.Env.PyObject_GetAttr(m, f, cM)
	a = m.M
	F = fn
	goto ba
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fp = m.G43
	if fo == fp {
		goto bF
	}
	Q = r
	cS = b + 80 | 4
	G = 0
	cT = -2147483645
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	cU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	cV = Fn400(m, Q, cS, cT)
	a = m.M
	if G == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cY {
		goto an
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cZ
	if cZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c0 {
		goto ao
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c1
	if c1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if cV != 0 {
		n = cV
		p = d
		q = c
		goto c
	}
	g = 2751
	h = d
	i = c
	goto a
bF:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
bH:
	cP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ap
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	Q = aM
	cS = b + 80
	G = aN
	cT = 4
	goto bG
a5:
	aP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c6 + 1
bJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c7 + 1
bK:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aq:
	H = aQ
	S = aP
	da = b + 80
	db = 2
	goto a6
a4:
	aR = di + 1
	ai = j
	dj = d
	dk = c
	goto K
a1:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ar
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, dn, fx)
	a = m.M
	if fy != 0 {
		goto bL
	}
	s = j
	t = 2747
	u = d
	v = c
	goto b
ar:
	do = Fn411(m, aS)
	a = m.M
	if do != 0 {
		y = do
		goto I
	}
	s = j
	t = 2747
	u = d
	v = c
	goto b
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
a2:
	aT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dp + 1
bM:
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dq + 1
bN:
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	U = aT
	I = aU
	dt = b + 80
	du = 2
	goto a3
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dX, b, aZ, aq, ar, a0, as, a1, at, a2, au, dY, dZ, a3, d0 int32
	var a4, d1, a5, aa, d2, av, d3, ab, a6, aw, ax, a7, ay, a8, d4, a9 int32
	var d5, ba, Q, d6, bb, bc, d7, d8, d9, h, k, bd, d, be, bf, ea int32
	var az, eb, R, bg, bh, ec, ed, ee, bi, o, ef, eg, ac, v, bj, bk int32
	var bl, bm, eh, ei, bn, ej, aA, ek, bo, bp, w, S, T, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, x, by, bz, el, bA, em, aB, en, U, bB int32
	var bC, eo, ep, eq, er, es, bD, p, et, eu, aC, aD, bE, bF, bG, bH int32
	var V, H, bI, bJ, bK, bL, bM, bN, bO, bP, ev, ew, bQ, ex, bR, ey int32
	var f, ez, bS, eA, bT, eB, eC, l, aE, eD, eE, eF, eG, bU, bV, bW int32
	var bX, eH, bY, eI, bZ, eJ, eK, n, eL, eM, eN, eO, b0, b1, b2, b3 int32
	var b4, b5, aF, eP, eQ, e, b6, b7, b8, aG, eR, eS, g, b9, ca, eT int32
	var eU, eV, eW, cb, cc, ad, cd, ce, cf, ae, cg, ch, af, ci, cj, ck int32
	var cl, aH, cm, cn, co, cp, cq, cr, cs, ct, eX, eY, eZ, e0, cu, cv int32
	var cw, e1, cx, cy, e2, e3, e4, e5, cz, e6, cA, aI, e7, cB, cC, e8 int32
	var e9, fa, cD, fb, cE, aJ, cF, fc, fd, aK, cG, cH, cI, fe, cJ, cK int32
	var ff, fg, fh, fi, cL, fj, cM, aL, fk, cN, cO, fl, fm, fn, cP, fo int32
	var cQ, aM, cR, fp, fq, aN, cS, cT, cU, cV, fr, fs, aO, cW, cX, cY int32
	var aP, aQ, cZ, c0, c1, I, J, y, z, c2, ft, fu, c3, i, c4, c5 int32
	var fv, c6, c7, fw, fx, fy, c8, fz, c9, aR, da, fA, fB, db, ag, dc int32
	var dd, de, df, j, fC, dg, dh, fD, fE, fF, fG, di, fH, dj, aS, dk int32
	var dl, W, ah, q, fI, fJ, dm, dn, do, dp, dq, r, s, t, u, dr int32
	var ds, dt, du, dv, aT, aU, aV, aW, aX, aY, A, B, C, D, E, F int32
	var G, dw, X, Y, K, L, N, O, P, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, ai, dJ, dK, aj, dL, dM, ak, dN, dO, dP, al int32
	var fK, fL, fM, am, dQ, dR, an, dS, dT, ao, dU, dV, dW, Z int32
	var fN, fO int64
	var fP, fQ, fR, fS, fT, fU float64
	_, _, _ = d6, d9, fM
	ap = 0
	dX = m.G0
	b = dX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aZ = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fO
	if l3 == ap {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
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
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 4729
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30796
	d6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bb = Q + 6360
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 2 {
		goto aF
	}
	bc = 3
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, Q+124823, b)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dS {
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dT
	if dT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	dW = m.G1
	Fn389(m, dW+4710, 2880, dW+2451)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 4729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 30796
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, al+124823, b+32)
	a = m.M
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
aI:
	bf = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ea, az, eb)
	a = m.M
	if R == 0 {
		goto aJ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		o = R
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
	o = R
B:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G43
	if ef != eg {
		goto aK
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk + 1
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	eh = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ei = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[21])))
	if bn == 0 {
		goto aN
	}
	bp = b + 64
	w = bn
	S = ac
	T = v
	bq = 2
aO:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = br + 1
aP:
	c = m.Env.PyObject_Vectorcall(m, S, bp, bq, w)
	a = m.M
	if T == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	x = 0
	if c == x {
		dq = x
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	el = m.G5
	if h != el {
		f = h
		goto H
	}
	bA = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	en = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, aB, en)
	a = m.M
	if U == 0 {
		goto aQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		p = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bB + 1
	p = U
I:
	et = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = m.G43
	if et == eu {
		goto aR
	}
	V = p
	H = 0
	bI = b + 68
	bJ = -2147483648
aS:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bL = Fn400(m, V, bI, bJ)
	a = m.M
	if H == bK {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	ev = m.G5
	if bL != 0 {
		goto aT
	}
	cq = c
	cr = ev
	cs = 2889
aU:
	r = cq
	s = cr
	t = 0
	u = cs
a:
	dr = r
	ds = s
	dt = t
	du = u
	dv = 0
aV:
	aT = dr
	aU = ds
	aV = dt
	aW = 0
	aX = du
	aY = dv
K:
	A = aT
	B = aU
	C = aV
	D = aW
	E = aX
	F = aY
	G = 0
b:
	dw = m.G1
	Fn389(m, dw+4710, E, dw+2451)
	a = m.M
	X = A
	Y = B
	K = C
	L = D
	N = 0
	O = F
	P = G
L:
	if K == 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if O == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	dF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		Z = N
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		Z = N
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		Z = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	Z = N
	goto f
w:
	switch l2 + -2 {
	case 0:
		aw = ap
		goto O
	case 1:
		goto aW
	default:
		goto aC
	}
x:
	au = 0
	dY = m.G1
	dZ = Fn526(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, dY+4729, au)
	a = m.M
	if dZ < au {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		aa = a3
		goto aX
	}
	d0 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < a4 {
		goto aY
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = a4 + 1
aY:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	aa = a5
aX:
	if 1 < uint32(l2) {
		h = aa
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if d2 == 0 {
		dP = l2
		goto A
	}
	av = l2 + 1
	if av == 2 {
		h = aa
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+80+av<<2)))
	if d3 == 0 {
		dP = av
		goto A
	}
	h = aa
	goto d
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto x
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto y
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto z
O:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if aw != 0 {
		h = aw
		goto d
	}
	d4 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < a9 {
		goto a4
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = a9 + 1
a4:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	h = ba
	goto d
aW:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aw = ab
	goto O
aD:
	bb = Q + 7330
	goto aE
aF:
	bc = 2
	goto aG
P:
	r = k
	s = h
	t = 0
	u = 2886
	goto a
aJ:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto a6
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bh, ed)
	a = m.M
	if ee == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bi = Fn411(m, az)
	a = m.M
	if bi == 0 {
		goto P
	}
	o = bi
	goto B
F:
	r = k
	s = h
	t = dq
	u = 2886
	goto a
Q:
	r = c
	s = dp
	t = x
	u = 2889
	goto a
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c3 = 0
	i = m.Env.PyObject_VectorcallMethod(m, fu, b+64, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto a8
	}
	aT = c
	aU = f
	aV = y
	aW = c3
	aX = 2903
	aY = z
	goto K
c:
	aT = c
	aU = f
	aV = e
	aW = I
	aX = J
	aY = g
	goto K
T:
	I = c1
	J = 2896
	goto c
U:
	if ct != 0 {
		goto V
	}
	eX = m.G31
	if g == eX {
		goto W
	}
	eY = m.G30
	if g == eY {
		goto W
	}
	eZ = m.G5
	if g != eZ {
		goto a9
	}
W:
	e0 = m.G31
	cw = base.B2i32(g == e0)
ba:
	if cw != 0 {
		goto V
	}
	y = e
	z = g
	goto R
X:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	cq = cn
	cr = co
	cs = cp
	goto aU
Y:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		dq = ci
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	cl = 2886
	aH = 0
	if ck != 0 {
		A = k
		B = h
		C = ci
		D = aH
		E = cl
		F = aH
		G = aH
		goto b
	}
	cm = af
	cn = k
	co = h
	cp = cl
	goto X
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	af = ac
	goto Y
aK:
	ej = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	ek = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[21])))
	if bo == aA {
		af = o
		goto Y
	}
	bp = b + 68
	w = bo
	S = o
	T = aA
	bq = -2147483647
	goto aO
H:
	ez = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bT == 0 {
		goto bb
	}
	eB = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	l = eB
bc:
	aE = 2891
	if l == 0 {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	eD = m.G31
	if l == eD {
		goto aa
	}
	eE = m.G30
	if l == eE {
		goto aa
	}
	eF = m.G5
	if l != eF {
		goto bd
	}
aa:
	eG = m.G31
	bV = base.B2i32(l == eG)
be:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	if bV != 0 {
		goto ac
	}
	eH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bZ == 0 {
		goto bf
	}
	eJ = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	n = eJ
bg:
	if n == 0 {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	eL = m.G31
	if n == eL {
		goto ad
	}
	eM = m.G30
	if n == eM {
		goto ad
	}
	eN = m.G5
	if n != eN {
		goto bh
	}
ad:
	eO = m.G31
	b1 = base.B2i32(n == eO)
bi:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto ae
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if b1 != 0 {
		goto ac
	}
	b4 = 0
	y = b4
	z = b4
	goto R
aQ:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto bj
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.G5
	er = m.Env.PyErr_GivenExceptionMatches(m, bC, ep)
	a = m.M
	if er == 0 {
		dp = eq
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	es = m.G5
	bD = Fn411(m, aB)
	a = m.M
	if bD == 0 {
		dp = es
		goto Q
	}
	p = bD
	goto I
aR:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bE + 1
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF + 1
bl:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto af
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	V = aC
	H = aD
	bI = b + 64
	bJ = 1
	goto aS
aT:
	ew = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bQ {
		goto ag
	}
	ex = m.G5
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = bR
	if bR != 0 {
		goto ag
	}
	ey = m.G5
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ag:
	f = bL
	goto H
bb:
	eC = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	l = eC
	goto bc
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	cf = 2891
	ae = 0
	if ce == ae {
		cm = ad
		cn = c
		co = f
		cp = cf
		goto X
	}
	A = c
	B = f
	C = x
	D = ae
	E = cf
	F = ae
	G = ae
	goto b
bd:
	bU = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bU < 0 {
		ad = l
		goto ah
	}
	bV = bU
	goto be
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
bm:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483647), aF)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ai
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if e != 0 {
		goto bn
	}
	r = c
	s = f
	t = aF
	u = 2894
	goto a
bf:
	eK = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	n = eK
	goto bg
bh:
	b0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b0 < 0 {
		ad = n
		goto ah
	}
	b1 = b0
	goto bi
bn:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
bo:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, eS, b+64, int32(-2147483647), aG)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aj
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if g == 0 {
		dr = c
		ds = f
		dt = e
		du = 2895
		dv = aG
		goto aV
	}
	eT = m.G31
	if e == eT {
		goto ak
	}
	eU = m.G30
	if e == eU {
		goto ak
	}
	eV = m.G5
	if e != eV {
		goto bp
	}
ak:
	eW = m.G31
	ct = base.B2i32(e == eW)
	goto U
bp:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cb <= cc {
		ct = cc
		goto U
	}
	c1 = cb
	goto T
V:
	e1 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	if g == cx {
		goto bq
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G36
	if cy != e2 {
		goto br
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e3&-6 != 8 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = base.B2i32(e4 == 1)
al:
	if aI == 0 {
		goto r
	}
bq:
	e7 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[4])))
	if e == cB {
		goto bs
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G36
	if cC != e8 {
		goto bt
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = e9 & 1
am:
	if aJ == 0 {
		goto r
	}
bs:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aK = 0
	cG = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), aK)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if cG != 0 {
		aP = aK
		aQ = cG
		goto s
	}
	I = aK
	J = 2898
	goto c
a9:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv < cu {
		c1 = cu
		goto T
	}
	cw = cv
	goto ba
ao:
	I = c0
	J = 2897
	goto c
ap:
	I = cZ
	J = 2899
	goto c
bv:
	I = aO
	J = 2901
	goto c
s:
	X = c
	Y = f
	K = e
	L = aP
	N = aQ
	O = g
	P = 0
	goto L
r:
	fe = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[24])))
	if e == cJ {
		goto bw
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ff = m.G36
	if cK != ff {
		goto bx
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fg&-6 != 8 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = base.B2i32(fh == 1)
aq:
	if aL == 0 {
		goto t
	}
bw:
	fk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[4])))
	if g == cN {
		goto by
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fl = m.G36
	if cO != fl {
		goto bz
	}
	fm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = fm & 1
ar:
	if aM == 0 {
		goto t
	}
by:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aN = 0
	cS = m.Env.PyObject_VectorcallMethod(m, fq, b+64, int32(-2147483646), aN)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if cS != 0 {
		aP = aN
		aQ = cS
		goto s
	}
	I = aN
	J = 2900
	goto c
br:
	e5 = m.G35
	if cy == e5 {
		fP = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aI = base.F64_eq(fP, float64(1))
		goto al
	}
	cz = 0
	e6 = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cA = Fn424(m, e6)
	a = m.M
	if cA < cz {
		c0 = cz
		goto ao
	}
	aI = cA
	goto al
bt:
	fa = m.G35
	if cC == fa {
		fQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aJ = base.F64_eq(fQ, float64(0))
		goto am
	}
	cD = 0
	fb = m.Env.PyObject_RichCompare(m, e, cB, int32(2))
	a = m.M
	cE = Fn424(m, fb)
	a = m.M
	if cE < cD {
		c0 = cD
		goto ao
	}
	aJ = cE
	goto am
t:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = 0
	cW = m.Env.PyObject_VectorcallMethod(m, fs, b+64, int32(-2147483645), aO)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto at
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if cW == 0 {
		goto bv
	}
	aP = aO
	aQ = cW
	goto s
bx:
	fi = m.G35
	if cK == fi {
		fR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aL = base.F64_eq(fR, float64(1))
		goto aq
	}
	cL = 0
	fj = m.Env.PyObject_RichCompare(m, e, cJ, int32(2))
	a = m.M
	cM = Fn424(m, fj)
	a = m.M
	if cM < cL {
		cZ = cL
		goto ap
	}
	aL = cM
	goto aq
bz:
	fn = m.G35
	if cO == fn {
		fS = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aM = base.F64_eq(fS, float64(0))
		goto ar
	}
	cP = 0
	fo = m.Env.PyObject_RichCompare(m, g, cN, int32(2))
	a = m.M
	cQ = Fn424(m, fo)
	a = m.M
	if cQ < cP {
		cZ = cP
		goto ap
	}
	aM = cQ
	goto ar
a8:
	fv = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[4])))
	if i == c6 {
		goto au
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fw = m.G36
	if c7 != fw {
		goto bC
	}
	fx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = fx & 1
av:
	if aR != 0 {
		goto au
	}
	j = i
u:
	fC = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[26])))
	if j == dg {
		goto bD
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fD = m.G36
	if dh != fD {
		goto bE
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fE&-6 != 10 {
		goto aw
	}
	fF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = base.B2i32(fF == 1)
ax:
	if aS == 0 {
		goto aw
	}
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk < 1073741824 {
		W = c
		ah = dk
		goto ay
	}
	q = c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	dm = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	if dm == 0 {
		goto bF
	}
	X = c
	Y = f
	K = y
	L = j
	N = dm
	O = z
	P = q
	goto L
au:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	db = 0
	ag = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	if ag != 0 {
		goto bH
	}
	A = c
	B = f
	C = y
	D = i
	E = 2913
	F = z
	G = db
	goto b
bC:
	fy = m.G35
	if c7 == fy {
		fT = *(*float64)(unsafe.Add(a, uint32(i)+8))
		aR = base.F64_eq(fT, float64(0))
		goto av
	}
	c8 = 0
	fz = m.Env.PyObject_RichCompare(m, i, c6, int32(2))
	a = m.M
	c9 = Fn424(m, fz)
	a = m.M
	if c8 <= c9 {
		aR = c9
		goto av
	}
	A = c
	B = f
	C = y
	D = i
	E = 2904
	F = z
	G = c8
	goto b
bH:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		j = ag
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		j = ag
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = ag
	goto u
ay:
	*(*int32)(unsafe.Add(a, uint32(W))) = ah + 1
	if 1073741822 < ah {
		q = W
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ah + 2
	q = W
	goto v
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		q = d
		goto v
	}
	W = d
	ah = dl
	goto ay
bE:
	fG = m.G35
	if dh == fG {
		fU = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aS = base.F64_eq(fU, float64(-1))
		goto ax
	}
	di = 0
	fH = m.Env.PyObject_RichCompare(m, j, dg, int32(2))
	a = m.M
	dj = Fn424(m, fH)
	a = m.M
	if di <= dj {
		aS = dj
		goto ax
	}
	A = c
	B = f
	C = y
	D = j
	E = 2915
	F = z
	G = di
	goto b
bF:
	A = c
	B = f
	C = y
	D = j
	E = 2920
	F = z
	G = q
	goto b
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dX, b, aZ, aq, ar, a0, as, a1, at, a2, au, dY, dZ, a3, d0 int32
	var a4, d1, a5, aa, d2, av, d3, ab, a6, aw, ax, a7, ay, a8, d4, a9 int32
	var d5, ba, Q, d6, bb, bc, d7, d8, d9, h, k, bd, d, be, bf, ea int32
	var az, eb, R, bg, bh, ec, ed, ee, bi, o, ef, eg, ac, v, bj, bk int32
	var bl, bm, eh, ei, bn, ej, aA, ek, bo, bp, w, S, T, bq, br, c int32
	var bs, bt, bu, bv, bw, bx, x, by, bz, el, bA, em, aB, en, U, bB int32
	var bC, eo, ep, eq, er, es, bD, p, et, eu, aC, aD, bE, bF, bG, bH int32
	var V, H, bI, bJ, bK, bL, bM, bN, bO, bP, ev, ew, bQ, ex, bR, ey int32
	var f, ez, bS, eA, bT, eB, eC, l, aE, eD, eE, eF, eG, bU, bV, bW int32
	var bX, eH, bY, eI, bZ, eJ, eK, n, eL, eM, eN, eO, b0, b1, b2, b3 int32
	var b4, b5, aF, eP, eQ, e, b6, b7, b8, aG, eR, eS, g, b9, ca, eT int32
	var eU, eV, eW, cb, cc, ad, cd, ce, cf, ae, cg, ch, af, ci, cj, ck int32
	var cl, aH, cm, cn, co, cp, cq, cr, cs, ct, eX, eY, eZ, e0, cu, cv int32
	var cw, e1, cx, cy, e2, e3, e4, e5, cz, e6, cA, aI, e7, cB, cC, e8 int32
	var e9, fa, cD, fb, cE, aJ, cF, fc, fd, aK, cG, cH, cI, fe, cJ, cK int32
	var ff, fg, fh, fi, cL, fj, cM, aL, fk, cN, cO, fl, fm, fn, cP, fo int32
	var cQ, aM, cR, fp, fq, aN, cS, cT, cU, cV, fr, fs, aO, cW, cX, cY int32
	var aP, aQ, cZ, c0, c1, I, J, y, z, c2, ft, fu, c3, i, c4, c5 int32
	var fv, c6, c7, fw, fx, fy, c8, fz, c9, aR, da, fA, fB, db, ag, dc int32
	var dd, de, df, j, fC, dg, dh, fD, fE, fF, fG, di, fH, dj, aS, dk int32
	var dl, W, ah, q, fI, fJ, dm, dn, do, dp, dq, r, s, t, u, dr int32
	var ds, dt, du, dv, aT, aU, aV, aW, aX, aY, A, B, C, D, E, F int32
	var G, dw, X, Y, K, L, N, O, P, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, ai, dJ, dK, aj, dL, dM, ak, dN, dO, dP, al int32
	var fK, fL, fM, am, dQ, dR, an, dS, dT, ao, dU, dV, dW, Z int32
	var fN, fO int64
	var fP, fQ, fR, fS, fT, fU float64
	_, _, _ = d6, d9, fM
	ap = 0
	dX = m.G0
	b = dX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aZ = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fO
	if l3 == ap {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto g
	}
	if aq == 0 {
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
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51802
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30796
	d6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bb = Q + 6360
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	if l2 < 2 {
		goto aF
	}
	bc = 3
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, Q+124823, b)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dS {
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dT
	if dT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	dW = m.G1
	Fn389(m, dW+51783, 2922, dW+2451)
	a = m.M
	Z = 0
f:
	m.G0 = b + 96
	return Z
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 51802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 30796
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, al+124823, b+32)
	a = m.M
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
aI:
	bf = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[6])))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[20])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ea, az, eb)
	a = m.M
	if R == 0 {
		goto aJ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		o = R
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
	o = R
B:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G43
	if ef != eg {
		goto aK
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bk + 1
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	eh = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	ei = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[21])))
	if bn == 0 {
		goto aN
	}
	bp = b + 64
	w = bn
	S = ac
	T = v
	bq = 2
aO:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = br + 1
aP:
	c = m.Env.PyObject_Vectorcall(m, S, bp, bq, w)
	a = m.M
	if T == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	x = 0
	if c == x {
		dq = x
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	el = m.G5
	if h != el {
		f = h
		goto H
	}
	bA = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	en = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, aB, en)
	a = m.M
	if U == 0 {
		goto aQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		p = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bB + 1
	p = U
I:
	et = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eu = m.G43
	if et == eu {
		goto aR
	}
	V = p
	H = 0
	bI = b + 68
	bJ = -2147483648
aS:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bL = Fn400(m, V, bI, bJ)
	a = m.M
	if H == bK {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	ev = m.G5
	if bL != 0 {
		goto aT
	}
	cq = c
	cr = ev
	cs = 2931
aU:
	r = cq
	s = cr
	t = 0
	u = cs
a:
	dr = r
	ds = s
	dt = t
	du = u
	dv = 0
aV:
	aT = dr
	aU = ds
	aV = dt
	aW = 0
	aX = du
	aY = dv
K:
	A = aT
	B = aU
	C = aV
	D = aW
	E = aX
	F = aY
	G = 0
b:
	dw = m.G1
	Fn389(m, dw+51783, E, dw+2451)
	a = m.M
	X = A
	Y = B
	K = C
	L = D
	N = 0
	O = F
	P = G
L:
	if K == 0 {
		goto l
	}
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto l
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if O == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	dF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dF {
		goto M
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	if dG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto N
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		Z = N
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		Z = N
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		Z = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	Z = N
	goto f
w:
	switch l2 + -2 {
	case 0:
		aw = ap
		goto O
	case 1:
		goto aW
	default:
		goto aC
	}
x:
	au = 0
	dY = m.G1
	dZ = Fn526(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, dY+51802, au)
	a = m.M
	if dZ < au {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 != 0 {
		aa = a3
		goto aX
	}
	d0 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < a4 {
		goto aY
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = a4 + 1
aY:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	aa = a5
aX:
	if 1 < uint32(l2) {
		h = aa
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if d2 == 0 {
		dP = l2
		goto A
	}
	av = l2 + 1
	if av == 2 {
		h = aa
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b+80+av<<2)))
	if d3 == 0 {
		dP = av
		goto A
	}
	h = aa
	goto d
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto x
z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto y
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto z
O:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if aw != 0 {
		h = aw
		goto d
	}
	d4 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < a9 {
		goto a4
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = a9 + 1
a4:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	h = ba
	goto d
aW:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a6 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aw = ab
	goto O
aD:
	bb = Q + 7330
	goto aE
aF:
	bc = 2
	goto aG
P:
	r = k
	s = h
	t = 0
	u = 2928
	goto a
aJ:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto a6
	}
	ec = m.G11
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bh, ed)
	a = m.M
	if ee == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bi = Fn411(m, az)
	a = m.M
	if bi == 0 {
		goto P
	}
	o = bi
	goto B
F:
	r = k
	s = h
	t = dq
	u = 2928
	goto a
Q:
	r = c
	s = dp
	t = x
	u = 2931
	goto a
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c3 = 0
	i = m.Env.PyObject_VectorcallMethod(m, fu, b+64, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto S
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if i != 0 {
		goto a8
	}
	aT = c
	aU = f
	aV = y
	aW = c3
	aX = 2945
	aY = z
	goto K
c:
	aT = c
	aU = f
	aV = e
	aW = I
	aX = J
	aY = g
	goto K
T:
	I = c1
	J = 2938
	goto c
U:
	if ct != 0 {
		goto V
	}
	eX = m.G31
	if g == eX {
		goto W
	}
	eY = m.G30
	if g == eY {
		goto W
	}
	eZ = m.G5
	if g != eZ {
		goto a9
	}
W:
	e0 = m.G31
	cw = base.B2i32(g == e0)
ba:
	if cw != 0 {
		goto V
	}
	y = e
	z = g
	goto R
X:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	cq = cn
	cr = co
	cs = cp
	goto aU
Y:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		dq = ci
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	cl = 2928
	aH = 0
	if ck != 0 {
		A = k
		B = h
		C = ci
		D = aH
		E = cl
		F = aH
		G = aH
		goto b
	}
	cm = af
	cn = k
	co = h
	cp = cl
	goto X
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	af = ac
	goto Y
aK:
	ej = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	ek = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[21])))
	if bo == aA {
		af = o
		goto Y
	}
	bp = b + 68
	w = bo
	S = o
	T = aA
	bq = -2147483647
	goto aO
H:
	ez = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[2])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bT == 0 {
		goto bb
	}
	eB = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	l = eB
bc:
	aE = 2933
	if l == 0 {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	eD = m.G31
	if l == eD {
		goto aa
	}
	eE = m.G30
	if l == eE {
		goto aa
	}
	eF = m.G5
	if l != eF {
		goto bd
	}
aa:
	eG = m.G31
	bV = base.B2i32(l == eG)
be:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto ab
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	if bV != 0 {
		goto ac
	}
	eH = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bZ == 0 {
		goto bf
	}
	eJ = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	n = eJ
bg:
	if n == 0 {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	eL = m.G31
	if n == eL {
		goto ad
	}
	eM = m.G30
	if n == eM {
		goto ad
	}
	eN = m.G5
	if n != eN {
		goto bh
	}
ad:
	eO = m.G31
	b1 = base.B2i32(n == eO)
bi:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto ae
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if b1 != 0 {
		goto ac
	}
	b4 = 0
	y = b4
	z = b4
	goto R
aQ:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto bj
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.G5
	er = m.Env.PyErr_GivenExceptionMatches(m, bC, ep)
	a = m.M
	if er == 0 {
		dp = eq
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	es = m.G5
	bD = Fn411(m, aB)
	a = m.M
	if bD == 0 {
		dp = es
		goto Q
	}
	p = bD
	goto I
aR:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bE + 1
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bF {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bF + 1
bl:
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto af
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	V = aC
	H = aD
	bI = b + 64
	bJ = 1
	goto aS
aT:
	ew = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bQ {
		goto ag
	}
	ex = m.G5
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = bR
	if bR != 0 {
		goto ag
	}
	ey = m.G5
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
ag:
	f = bL
	goto H
bb:
	eC = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	l = eC
	goto bc
ah:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		r = c
		s = f
		t = x
		u = aE
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	cf = 2933
	ae = 0
	if ce == ae {
		cm = ad
		cn = c
		co = f
		cp = cf
		goto X
	}
	A = c
	B = f
	C = x
	D = ae
	E = cf
	F = ae
	G = ae
	goto b
bd:
	bU = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bU < 0 {
		ad = l
		goto ah
	}
	bV = bU
	goto be
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
bm:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483647), aF)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ai
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if e != 0 {
		goto bn
	}
	r = c
	s = f
	t = aF
	u = 2936
	goto a
bf:
	eK = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	n = eK
	goto bg
bh:
	b0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if b0 < 0 {
		ad = n
		goto ah
	}
	b1 = b0
	goto bi
bn:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
bo:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, eS, b+64, int32(-2147483647), aG)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto aj
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if g == 0 {
		dr = c
		ds = f
		dt = e
		du = 2937
		dv = aG
		goto aV
	}
	eT = m.G31
	if e == eT {
		goto ak
	}
	eU = m.G30
	if e == eU {
		goto ak
	}
	eV = m.G5
	if e != eV {
		goto bp
	}
ak:
	eW = m.G31
	ct = base.B2i32(e == eW)
	goto U
bp:
	cb = 0
	cc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cb <= cc {
		ct = cc
		goto U
	}
	c1 = cb
	goto T
V:
	e1 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	if g == cx {
		goto bq
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G36
	if cy != e2 {
		goto br
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e3&-6 != 8 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = base.B2i32(e4 == 1)
al:
	if aI == 0 {
		goto r
	}
bq:
	e7 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[4])))
	if e == cB {
		goto bs
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e8 = m.G36
	if cC != e8 {
		goto bt
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = e9 & 1
am:
	if aJ == 0 {
		goto r
	}
bs:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aK = 0
	cG = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), aK)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto an
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if cG != 0 {
		aP = aK
		aQ = cG
		goto s
	}
	I = aK
	J = 2940
	goto c
a9:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv < cu {
		c1 = cu
		goto T
	}
	cw = cv
	goto ba
ao:
	I = c0
	J = 2939
	goto c
ap:
	I = cZ
	J = 2941
	goto c
bv:
	I = aO
	J = 2943
	goto c
s:
	X = c
	Y = f
	K = e
	L = aP
	N = aQ
	O = g
	P = 0
	goto L
r:
	fe = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[24])))
	if e == cJ {
		goto bw
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ff = m.G36
	if cK != ff {
		goto bx
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fg&-6 != 8 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = base.B2i32(fh == 1)
aq:
	if aL == 0 {
		goto t
	}
bw:
	fk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[4])))
	if g == cN {
		goto by
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fl = m.G36
	if cO != fl {
		goto bz
	}
	fm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aM = fm & 1
ar:
	if aM == 0 {
		goto t
	}
by:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aN = 0
	cS = m.Env.PyObject_VectorcallMethod(m, fq, b+64, int32(-2147483646), aN)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto as
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cU
	if cU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if cS != 0 {
		aP = aN
		aQ = cS
		goto s
	}
	I = aN
	J = 2942
	goto c
br:
	e5 = m.G35
	if cy == e5 {
		fP = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aI = base.F64_eq(fP, float64(1))
		goto al
	}
	cz = 0
	e6 = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cA = Fn424(m, e6)
	a = m.M
	if cA < cz {
		c0 = cz
		goto ao
	}
	aI = cA
	goto al
bt:
	fa = m.G35
	if cC == fa {
		fQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aJ = base.F64_eq(fQ, float64(0))
		goto am
	}
	cD = 0
	fb = m.Env.PyObject_RichCompare(m, e, cB, int32(2))
	a = m.M
	cE = Fn424(m, fb)
	a = m.M
	if cE < cD {
		c0 = cD
		goto ao
	}
	aJ = cE
	goto am
t:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = 0
	cW = m.Env.PyObject_VectorcallMethod(m, fs, b+64, int32(-2147483645), aO)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto at
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if cW == 0 {
		goto bv
	}
	aP = aO
	aQ = cW
	goto s
bx:
	fi = m.G35
	if cK == fi {
		fR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		aL = base.F64_eq(fR, float64(1))
		goto aq
	}
	cL = 0
	fj = m.Env.PyObject_RichCompare(m, e, cJ, int32(2))
	a = m.M
	cM = Fn424(m, fj)
	a = m.M
	if cM < cL {
		cZ = cL
		goto ap
	}
	aL = cM
	goto aq
bz:
	fn = m.G35
	if cO == fn {
		fS = *(*float64)(unsafe.Add(a, uint32(g)+8))
		aM = base.F64_eq(fS, float64(0))
		goto ar
	}
	cP = 0
	fo = m.Env.PyObject_RichCompare(m, g, cN, int32(2))
	a = m.M
	cQ = Fn424(m, fo)
	a = m.M
	if cQ < cP {
		cZ = cP
		goto ap
	}
	aM = cQ
	goto ar
a8:
	fv = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[4])))
	if i == c6 {
		goto au
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fw = m.G36
	if c7 != fw {
		goto bC
	}
	fx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = fx & 1
av:
	if aR != 0 {
		goto au
	}
	j = i
u:
	fC = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[26])))
	if j == dg {
		goto bD
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fD = m.G36
	if dh != fD {
		goto bE
	}
	fE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fE&-6 != 10 {
		goto aw
	}
	fF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = base.B2i32(fF == 1)
ax:
	if aS == 0 {
		goto aw
	}
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if dk < 1073741824 {
		W = d
		ah = dk
		goto ay
	}
	q = d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	dm = m.Env.PyObject_VectorcallMethod(m, fJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	if dm == 0 {
		goto bF
	}
	X = c
	Y = f
	K = y
	L = j
	N = dm
	O = z
	P = q
	goto L
au:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	db = 0
	ag = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), db)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	if ag != 0 {
		goto bH
	}
	A = c
	B = f
	C = y
	D = i
	E = 2947
	F = z
	G = db
	goto b
bC:
	fy = m.G35
	if c7 == fy {
		fT = *(*float64)(unsafe.Add(a, uint32(i)+8))
		aR = base.F64_eq(fT, float64(0))
		goto av
	}
	c8 = 0
	fz = m.Env.PyObject_RichCompare(m, i, c6, int32(2))
	a = m.M
	c9 = Fn424(m, fz)
	a = m.M
	if c8 <= c9 {
		aR = c9
		goto av
	}
	A = c
	B = f
	C = y
	D = i
	E = 2946
	F = z
	G = c8
	goto b
bH:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		j = ag
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		j = ag
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = ag
	goto u
ay:
	*(*int32)(unsafe.Add(a, uint32(W))) = ah + 1
	if 1073741822 < ah {
		q = W
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ah + 2
	q = W
	goto v
aw:
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		q = c
		goto v
	}
	W = c
	ah = dl
	goto ay
bE:
	fG = m.G35
	if dh == fG {
		fU = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aS = base.F64_eq(fU, float64(-1))
		goto ax
	}
	di = 0
	fH = m.Env.PyObject_RichCompare(m, j, dg, int32(2))
	a = m.M
	dj = Fn424(m, fH)
	a = m.M
	if di <= dj {
		aS = dj
		goto ax
	}
	A = c
	B = f
	C = y
	D = j
	E = 2949
	F = z
	G = di
	goto b
bF:
	A = c
	B = f
	C = y
	D = j
	E = 2954
	F = z
	G = q
	goto b
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, d7, b, bd, aI, aJ, be, aK, bf, aL, bg, aM, d8, d9, bh, ea int32
	var ag, bi, ah, eb, aN, ec, ai, bj, aO, aP, bk, aQ, bl, ed, aj, bm int32
	var Z, ee, bn, bo, ef, eg, eh, x, s, t, bp, ei, bq, ej, br, ek int32
	var el, H, bs, bt, em, bu, en, bv, eo, ep, I, F, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, aR, bG, d, e, eq, bH, er, bI, es, et int32
	var v, bJ, aS, eu, ev, aT, bK, bL, aU, ew, aa, aV, bM, ab, bN, bO int32
	var bP, ak, ex, ey, bQ, ez, aW, eA, c, eB, bR, eC, bS, eD, eE, w int32
	var bT, eF, eG, aX, bU, bV, aY, eH, ac, aZ, bW, ad, bX, bY, bZ, al int32
	var eI, eJ, b0, eK, eL, f, eM, b1, eN, b2, eO, eP, am, J, eQ, eR int32
	var eS, b3, b4, eT, b5, b6, eU, eV, eW, b7, eX, b8, b9, eY, eZ, e0 int32
	var e1, h, ca, e2, e3, cb, a0, e4, cc, cd, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ce, cf, fd, k, cg, ch, a1, V, ci, cj, ck, cl, cm, cn int32
	var co, fe, a2, a3, cp, ae, cq, g, cr, a4, cs, ct, cu, cv, cw, ff int32
	var cx, fg, cy, fh, fi, K, an, a5, u, cz, cA, cB, fj, fk, cC, a6 int32
	var fl, cD, cE, fm, fn, fo, fp, fq, fr, fs, ft, cF, cG, fu, y, cH int32
	var cI, a7, cJ, cK, cL, cM, cN, cO, fv, cP, fw, fx, cQ, cR, fy, cS int32
	var fz, cT, fA, fB, cU, cV, fC, cW, fD, cX, fE, fF, z, L, a8, fG int32
	var cY, fH, cZ, fI, fJ, N, fK, c0, fL, c1, fM, fN, O, a9, W, c2 int32
	var c3, c4, c5, fO, fP, fQ, X, c6, c7, P, c8, c9, da, db, dc, fR int32
	var dd, fS, de, fT, fU, df, dg, dh, di, fV, dj, fW, dk, fX, fY, G int32
	var dl, ao, ap, fZ, dm, f0, dn, f1, f2, do, dp, dq, dr, aq, ds, dt int32
	var du, ba, dv, ar, bb, A, B, C, D, E, Y, i, j, l, n, o int32
	var p, r, q, as, dw, dx, at, dy, dz, dA, dB, dC, dD, dE, bc, au int32
	var av, aw, ax, ay, az, dF, dG, Q, R, S, T, U, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, aA, dP, dQ, aB, dR, dS, aC, dT, dU, dV, aD, f3 int32
	var f4, f5, aE, dW, dX, aF, dY, dZ, aG, d0, d1, d2, af int32
	var f6, f7, f8, f9, d3, d4, ga, gb, d5, d6 int64
	var gc, gd float64
	_, _, _ = ee, eh, f5
	aH = 0
	d7 = m.G0
	b = d7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bd = m.G1
	f6 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	if l3 == aH {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto k
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 68197
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 30796
	ee = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = Z + 6360
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto an
	}
	bo = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, Z+124823, b)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	d2 = m.G1
	Fn389(m, d2+68186, 5723, d2+2451)
	a = m.M
	af = 0
h:
	m.G0 = b + 96
	return af
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		goto g
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX
	if dX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 68197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 30796
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aD+124823, b+32)
	a = m.M
	goto k
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	ei = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if br == bp {
		goto ap
	}
	ek = m.T0[br].(func(*base.Module, int32, int32) int32)(m, t, bq)
	a = m.M
	H = ek
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bs = 5728
	bt = 0
	if H == bt {
		goto F
	}
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	en = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto ar
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, s, bu)
	a = m.M
	I = eo
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if I == 0 {
		goto F
	}
	F = 0
	bw = Fn575(m, H, I)
	a = m.M
	if bw < F {
		i = F
		j = F
		l = F
		n = F
		o = F
		p = F
		r = bs
		q = F
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bw == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bB + 1
au:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if bC < 1073741824 {
		bF = bC
		aR = t
		bG = s
		goto I
	}
	d = t
	e = s
J:
	eq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bI == 0 {
		goto av
	}
	es = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, e, bH)
	a = m.M
	v = es
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	bJ = 5740
	aS = 0
	if v == aS {
		ar = aS
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ev = m.G17
	if eu != ev {
		goto ax
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		bL = aT
		goto ay
	}
	bK = aT + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	bL = bK
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aa = v
	aV = bL
az:
	if 1073741823 < aV {
		goto K
	}
	bM = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bN == -1 {
		ar = ab
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	ak = m.Env.PyLong_FromSsize_t(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	if ak == 0 {
		ar = ab
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ey = m.G36
	if ex == ey {
		c = ak
		goto M
	}
	bQ = 0
	ez = Fn709(m, b+64)
	a = m.M
	if bQ <= ez {
		goto aA
	}
	aW = 0
	A = bQ
	B = aW
	C = aW
	D = bJ
	E = aW
b:
	i = 0
	j = A
	l = d
	n = e
	o = B
	p = C
	r = D
	q = E
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	dE = m.G1
	Fn389(m, dE+68186, r, dE+2451)
	a = m.M
	bc = 0
	if n == bc {
		Q = bc
		R = l
		S = o
		T = p
		U = q
		goto r
	}
	au = bc
	av = l
	aw = n
	ax = o
	ay = p
	az = q
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		Q = au
		R = av
		S = ax
		T = ay
		U = az
		goto r
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		Q = au
		R = av
		S = ax
		T = ay
		U = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = au
	R = av
	S = ax
	T = ay
	U = az
r:
	if R == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto t
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto v
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		af = Q
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		af = Q
		goto h
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		af = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = Q
	goto h
A:
	switch l2 + -2 {
	case 0:
		aO = aH
		goto N
	case 1:
		goto aC
	default:
		goto ak
	}
B:
	aM = 0
	d8 = m.G1
	d9 = Fn526(m, l3, l1+l2<<2, b+64, aM, b+80, l2, aI, d8+68197, aM)
	a = m.M
	if d9 < aM {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 0 {
		ah = bh
		goto aD
	}
	ea = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[4])))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = ag
aD:
	if 1 < uint32(l2) {
		x = ah
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if eb == 0 {
		dV = l2
		goto E
	}
	aN = l2 + 1
	if aN == 2 {
		x = ah
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b+80+aN<<2)))
	if ec == 0 {
		dV = aN
		goto E
	}
	x = ah
	goto d
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	goto C
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	goto D
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if aO != 0 {
		x = aO
		goto d
	}
	ed = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	x = aj
	goto d
aC:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aO = ai
	goto N
al:
	bn = Z + 7330
	goto am
an:
	bo = 2
	goto ao
ap:
	el = m.Env.PyObject_GetAttr(m, t, bq)
	a = m.M
	H = el
	goto aq
F:
	Y = 0
	i = Y
	j = Y
	l = Y
	n = Y
	o = bt
	p = Y
	r = bs
	q = Y
	goto a
ar:
	ep = m.Env.PyObject_GetAttr(m, s, bu)
	a = m.M
	I = ep
	goto as
I:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bF + 1
	d = aR
	e = bG
	goto J
at:
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bD + 1
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		d = s
		e = t
		goto J
	}
	bF = bE
	aR = s
	bG = t
	goto I
av:
	et = m.Env.PyObject_GetAttr(m, e, bH)
	a = m.M
	v = et
	goto aw
i:
	bb = 0
	A = bb
	B = ar
	C = bb
	D = bJ
	E = bb
	goto b
ax:
	aU = m.Env.PyObject_Str(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	if aU == 0 {
		ar = aS
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = aU
	aV = ew
	goto az
M:
	eB = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[31])))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bS == 0 {
		goto aN
	}
	eD = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	w = eD
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bT = 5741
	if w == 0 {
		ba = ab
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = m.G17
	if eF != eG {
		goto aP
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		bV = aX
		goto aQ
	}
	bU = aX + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	bV = bU
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	ac = w
	aZ = bV
aR:
	if 1073741823 < aZ {
		goto O
	}
	bW = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bX == -1 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	al = m.Env.PyLong_FromSsize_t(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eJ = m.G36
	if eI == eJ {
		f = al
		goto aS
	}
	b0 = 0
	eK = Fn709(m, b+92)
	a = m.M
	if eK < b0 {
		ba = b0
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = eL
aS:
	eM = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b2 == 0 {
		goto aT
	}
	eO = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	am = eO
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	J = 5742
	if am == 0 {
		ao = J
		ap = ad
		goto j
	}
	eQ = m.G5
	if c == eQ {
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eS = m.G36
	if eR != eS {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b3) {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 15 < uint32(b4) {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b5 = eT * (1 - b4&3)
	if b5 != 0 {
		goto aX
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		ao = J
		ap = ad
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G36
	e3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[32])))
	if ca != e2 {
		goto aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a0&1 == 0 {
		goto aZ
	}
	e4 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	k = e4
e:
	if k == 0 {
		ao = J
		ap = ad
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	V = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	if V == a1 {
		A = k
		B = f
		C = c
		D = J
		E = a1
		goto b
	}
	ci = 0
	cj = Fn401(m, k, V)
	a = m.M
	if cj < ci {
		i = V
		j = k
		l = d
		n = e
		o = f
		p = c
		r = J
		q = ci
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cj == 0 {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ae = k
a2:
	cq = 0
	g = Fn592(m, am, ae, cq)
	a = m.M
	if g != 0 {
		goto a3
	}
	cr = 0
	i = cq
	j = cr
	l = d
	n = e
	o = f
	p = c
	r = J
	q = cr
	goto a
aA:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = eA
	goto M
aN:
	eE = m.Env.PyObject_GetAttr(m, d, bR)
	a = m.M
	w = eE
	goto aO
y:
	dv = 0
	A = dv
	B = ba
	C = c
	D = bT
	E = dv
	goto b
aP:
	aY = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	if aY == 0 {
		ba = ab
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = aY
	aZ = eH
	goto aR
P:
	du = 0
	A = du
	B = du
	C = c
	D = bT
	E = ad
	goto b
aT:
	eP = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	am = eP
	goto aU
a4:
	fZ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[30])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if dn == 0 {
		goto a5
	}
	f1 = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, e, dm, G)
	a = m.M
	do = f1
a6:
	dp = 0
	if do < dp {
		i = G
		j = dp
		l = d
		n = e
		o = f
		p = c
		r = dl
		q = g
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto a7
	}
	A = 0
	B = f
	C = c
	D = 5749
	E = g
	goto b
j:
	A = 0
	B = f
	C = c
	D = ao
	E = ap
	goto b
aV:
	e0 = m.G5
	e1 = m.Env.PyNumber_Subtract(m, e0, x)
	a = m.M
	h = e1
	goto c
z:
	eZ = Fn422(m, c, x, 0)
	a = m.M
	h = eZ
	goto c
R:
	eX = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(eX)+48))
	if b8 == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto z
	}
	eY = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = eY
	goto c
aW:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if eW&1 == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
	h = c
	goto c
aX:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = m.Env.PyLong_FromSsize_t(m, eU*(1-b3&3)-b5)
	a = m.M
	h = eV
	goto c
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cc != 0 {
		goto a9
	}
	cf = ce
ba:
	fd = m.Env.PyLong_FromLong(m, cf+-2)
	a = m.M
	k = fd
	goto e
aY:
	fa = m.G35
	if ca != fa {
		goto bb
	}
	gc = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fb = m.Env.PyFloat_FromDouble(m, base.F64_add(gc, float64(-2)))
	a = m.M
	k = fb
	goto e
aZ:
	cc = a0 & 2
	cd = int32(uint32(a0) >> 3)
	if cd == 1 {
		goto a8
	}
	if cd != 2 {
		goto bc
	}
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	d3 = f8<<30 | f9
	if cc != 0 {
		goto bd
	}
	d4 = d3
be:
	e5 = m.Env.PyLong_FromLongLong(m, d4+-2)
	a = m.M
	k = e5
	goto e
bc:
	e6 = m.G36
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+48))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	e9 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	k = e9
	goto e
bd:
	d4 = 0 - d3
	goto be
bb:
	fc = m.Env.PyNumber_Subtract(m, h, cb)
	a = m.M
	k = fc
	goto e
a9:
	cf = 0 - ce
	goto ba
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if 1073741823 < a3 {
		goto W
	}
	cp = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	ae = a2
	goto a2
a0:
	co = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	if co != 0 {
		goto bf
	}
	A = k
	B = f
	C = c
	D = J
	E = 0
	goto b
a1:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	a2 = k
	a3 = cn
	goto V
bf:
	fe = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = co
	a3 = fe
	goto V
a3:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	ff = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[30])))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cy == cw {
		goto bg
	}
	fh = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	K = fh
bh:
	an = 5743
	a5 = 0
	if K != 0 {
		goto bi
	}
	i = a5
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = an
	q = g
	goto a
bg:
	fi = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	K = fi
	goto bh
bi:
	u = Fn646(m, f, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == 0 {
		i = a5
		j = K
		l = d
		n = e
		o = f
		p = c
		r = an
		q = g
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fj = m.G36
	fk = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[24])))
	if cB != fj {
		goto bj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a6&1 == 0 {
		goto bk
	}
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	y = fl
f:
	if y != 0 {
		goto bl
	}
	i = a5
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = an
	q = g
	goto a
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cD != 0 {
		goto bn
	}
	cG = cF
bo:
	fu = m.Env.PyLong_FromLong(m, cG+-1)
	a = m.M
	y = fu
	goto f
bj:
	fr = m.G35
	if cB != fr {
		goto bp
	}
	gd = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fs = m.Env.PyFloat_FromDouble(m, base.F64_add(gd, float64(-1)))
	a = m.M
	y = fs
	goto f
bk:
	cD = a6 & 2
	cE = int32(uint32(a6) >> 3)
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bq
	}
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	d5 = ga<<30 | gb
	if cD != 0 {
		goto br
	}
	d6 = d5
bs:
	fm = m.Env.PyLong_FromLongLong(m, d6+-1)
	a = m.M
	y = fm
	goto f
bq:
	fn = m.G36
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+48))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fq = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, u, cC)
	a = m.M
	y = fq
	goto f
br:
	d6 = 0 - d5
	goto bs
bp:
	ft = m.Env.PyNumber_Subtract(m, u, cC)
	a = m.M
	y = ft
	goto f
bn:
	cG = 0 - cF
	goto bo
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	cJ = Fn575(m, y, g)
	a = m.M
	if cJ < a7 {
		i = a7
		j = y
		l = d
		n = e
		o = f
		p = c
		r = an
		q = g
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	if cJ == 0 {
		goto ac
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[24])))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[31])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cP == 0 {
		goto bt
	}
	fw = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, cN)
	a = m.M
	cQ = fw
bu:
	cR = 0
	if cR <= cQ {
		goto bv
	}
	A = cR
	B = f
	C = c
	D = 5744
	E = g
	goto b
ac:
	fC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[31])))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cX == 0 {
		goto bw
	}
	fE = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	z = fE
bx:
	L = 5747
	a8 = 0
	if z != 0 {
		goto by
	}
	i = a8
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = L
	q = g
	goto a
bt:
	fx = m.Env.PyObject_SetAttr(m, d, cO, cN)
	a = m.M
	cQ = fx
	goto bu
bv:
	fy = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[30])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fz)+76))
	if cT == 0 {
		goto bz
	}
	fA = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, d, cS, g)
	a = m.M
	cU = fA
bA:
	cV = 0
	if cV <= cU {
		goto ac
	}
	A = cV
	B = f
	C = c
	D = 5745
	E = g
	goto b
bz:
	fB = m.Env.PyObject_SetAttr(m, d, cS, g)
	a = m.M
	cU = fB
	goto bA
bw:
	fF = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	z = fF
	goto bx
by:
	fG = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[30])))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cZ == 0 {
		goto bB
	}
	fI = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, e, cY)
	a = m.M
	N = fI
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if N == 0 {
		i = a8
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	fK = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[30])))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if c1 == 0 {
		goto bD
	}
	fM = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	O = fM
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O == 0 {
		i = a8
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	a9 = 0
	W = Fn395(m, N, O, a9)
	a = m.M
	if W == a9 {
		i = a9
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[33])))
	fQ = m.G5
	X = m.Env.PyNumber_Power(m, fP, W, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		goto bF
	}
	i = W
	j = z
	l = d
	n = e
	o = f
	p = c
	r = L
	q = g
	goto a
bB:
	fJ = m.Env.PyObject_GetAttr(m, e, cY)
	a = m.M
	N = fJ
	goto bC
bD:
	fN = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	O = fN
	goto bE
bF:
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	P = Fn574(m, z, X, 1)
	a = m.M
	if P == 0 {
		A = z
		B = f
		C = c
		D = L
		E = g
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	fR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[31])))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if de == dc {
		goto bG
	}
	fT = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, e, dd, P)
	a = m.M
	df = fT
bH:
	dg = 0
	if df < dg {
		i = P
		j = dg
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	fV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[30])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dk == 0 {
		goto bI
	}
	fX = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, d, dj)
	a = m.M
	G = fX
bJ:
	dl = 5748
	if G != 0 {
		goto a4
	}
	ao = dl
	ap = g
	goto j
bG:
	fU = m.Env.PyObject_SetAttr(m, e, dd, P)
	a = m.M
	df = fU
	goto bH
bI:
	fY = m.Env.PyObject_GetAttr(m, d, dj)
	a = m.M
	G = fY
	goto bJ
a5:
	f2 = m.Env.PyObject_SetAttr(m, e, dm, G)
	a = m.M
	do = f2
	goto a6
a7:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ds + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = t
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dt + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = s
	au = aq
	av = d
	aw = e
	ax = f
	ay = c
	az = g
	goto aB
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aK, b, G, aL, aM, H, aN, aO, aP, I, aQ, A, aR, o, J int32
	var K, aS, aT, aU, L, N, f, aV, O, aW, P, aX, aY, c, B, Q int32
	var R, S, aZ, T, C, a0, U, a1, a2, g, a3, V, a4, W, a5, a6 int32
	var e, X, Y, a7, Z, D, a8, aa, a9, ba, h, bb, bc, y, i, ab int32
	var ac, ad, ae, bd, af, E, be, ag, j, ah, ai, p, q, aj, r, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, z, ay, az int32
	var aA, aB, n, s, t, u, aC, aD, v, w, x, aE, aF, k, l, aG int32
	var aH, d, bf, aI, bg, aJ int32
	F = 0
	aK = m.G0
	b = aK - 16
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto u
	case 1:
		goto v
	default:
		aJ = F
	}
w:
	m.G0 = b + 16
	return aJ
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aJ = bg
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto h
a:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bf == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	aI = m.G1
	Fn2382(m, aI+50697, d, aI+2328)
	a = m.M
	goto b
c:
	aV = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[36])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if P == 0 {
		goto x
	}
	aX = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	c = aX
y:
	B = 720
	if c != 0 {
		goto z
	}
	Q = 0
	n = f
	s = B
	t = Q
	u = Q
d:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if u == 0 {
		k = s
		l = t
		goto e
	}
	v = s
	w = t
	x = u
j:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		k = v
		l = w
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		k = v
		l = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = v
	l = w
e:
	if l == 0 {
		d = k
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		d = k
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = k
	goto a
v:
	if l2 != 0 {
		goto A
	}
	d = 720
	goto a
u:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 719
	if l2 == 0 {
		d = H
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+79133)
	a = m.M
	d = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, A, aR)
	a = m.M
	if o == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		f = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
	f = o
	goto c
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	d = 720
	goto a
k:
	L = Fn2385(m, A)
	a = m.M
	if L != 0 {
		f = L
		goto c
	}
	d = 720
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
x:
	aY = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	c = aY
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aZ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	C = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if U == 0 {
		goto F
	}
	a1 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, C, T)
	a = m.M
	g = a1
G:
	if g != 0 {
		goto H
	}
	v = 721
	w = 0
	x = c
	goto j
F:
	a2 = m.Env.PyObject_GetAttr(m, C, T)
	a = m.M
	g = a2
	goto G
H:
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[38])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if W == 0 {
		goto I
	}
	a5 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	e = a5
J:
	if e != 0 {
		goto K
	}
	n = g
	s = 721
	t = 0
	u = c
	goto d
I:
	a6 = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	e = a6
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a7 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[39])))
	D = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aa == 0 {
		goto L
	}
	a9 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, D, Z)
	a = m.M
	h = a9
M:
	if h != 0 {
		goto N
	}
	v = 721
	w = e
	x = c
	goto j
L:
	ba = m.Env.PyObject_GetAttr(m, D, Z)
	a = m.M
	h = ba
	goto M
N:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G43
	if bb != bc {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	bd = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	if af == 0 {
		goto R
	}
	j = af
	ah = b
	ai = 2
	p = y
	q = i
S:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
T:
	r = m.Env.PyObject_Vectorcall(m, p, ah, ai, j)
	a = m.M
	if q == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	au = 720
	if r == 0 {
		d = au
		goto a
	}
	av = Fn2889(m, l0, r, b+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if av == 1 {
		goto U
	}
	if av != 0 {
		d = au
		goto a
	}
	goto b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	n = h
	s = B
	t = e
	u = y
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	be = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[40])))
	if ag == E {
		n = h
		s = B
		t = e
		u = c
		goto d
	}
	j = ag
	ah = b + 4
	ai = -2147483647
	p = c
	q = E
	goto S
U:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, dG, b, c, dH, dI, aS, dJ, dK, dL, dM, au, r, dN, aT, D int32
	var aU, N, aV, dO, av, aw, O, aW, j, aX, dP, dQ, dR, aY, dS, ax int32
	var dT, aZ, dU, a0, dV, dW, dX, x, a1, a2, a3, a4, a5, a6, dY, P int32
	var a7, a8, ay, a9, az, aA, ba, h, aB, Q, aC, bb, bc, bd, dZ, d0 int32
	var d1, d2, be, d3, bf, bg, d4, R, bh, bi, d5, S, bj, d6, d7, d8 int32
	var d9, bk, ea, bl, eb, ec, i, bm, bn, bo, ed, ee, E, bp, aD, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, ef, eg, y, bz, bA, bB, bC, bD int32
	var bE, bF, aE, bG, T, bH, bI, aF, bJ, bK, bL, bM, bN, bO, F, G int32
	var bP, bQ, U, bR, bS, V, bT, bU, z, bV, bW, eh, ei, W, bX, bY int32
	var bZ, b0, b1, b2, ej, X, Y, b3, b4, b5, ek, el, em, en, b6, b7 int32
	var b8, b9, eo, Z, t, s, ep, ca, eq, er, es, et, eu, aG, cb, aH int32
	var cc, ev, cd, aI, ce, ew, ex, aJ, cf, n, cg, ey, u, ch, ez, eA int32
	var eB, eC, ci, eD, eE, eF, cj, aa, ck, eG, eH, ab, cl, cm, eI, cn int32
	var co, aK, cp, cq, aL, cr, cs, ct, cu, aM, cv, cw, cx, cy, ac, eJ int32
	var ad, ae, cz, cA, cB, cC, cD, cE, A, cF, cG, eK, eL, af, cH, cI int32
	var cJ, cK, eM, H, aN, cL, cM, v, eN, eO, eP, eQ, eR, eS, k, l int32
	var eT, eU, eV, cN, I, J, K, cO, cP, ag, cQ, cR, cS, cT, cU, cV int32
	var g, w, ah, cW, cX, ai, cY, cZ, aj, c0, c1, c2, o, aO, eW, c3 int32
	var c4, aP, c5, L, c6, aQ, c7, p, q, aR, B, c8, c9, eX, eY, ak int32
	var da, db, dc, dd, de, al, df, dg, dh, di, dj, dk, C, am, an, eZ int32
	var e0, ao, dl, dm, dn, do, dp, dq, dr, ap, ds, dt, du, dv, dw, dx int32
	var aq, dy, dz, ar, dA, dB, as, at, dC, dD, d, e, e1, dE, e2, dF int32
	_, _, _, _, _, _, _ = dR, d1, d8, en, eB, eF, e0
	f = 0
	dG = m.G0
	b = dG - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dH {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
		dF = f
	}
an:
	m.G0 = b + 176
	return dF
h:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dF = e2
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3462(m, l0)
	a = m.M
	goto h
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if e1 == 0 {
		goto c
	}
	dE = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, dE+18673, e, dE+1025)
	a = m.M
	goto c
M:
	cP = *(*int32)(unsafe.Add(a, uint32(cN)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	if ag == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if I == 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto k
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == w {
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		goto l
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	if cX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+92))
	o = *(*int32)(unsafe.Add(a, uint32(c2)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = aO
	if o == aO {
		goto ao
	}
	eW = m.G5
	if o != eW {
		goto ap
	}
ao:
	if o == 0 {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto o
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	c7 = 0
	p = c7
	q = c7
	aR = aO
aq:
	Fn3647(m, g, b+160, b+164, b+168)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = c8 + 1
ar:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	ak = m.Env.PyObject_VectorcallMethod(m, eY, b+96, int32(-2147483647), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	if ak == 0 {
		goto as
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	de = *(*int32)(unsafe.Add(a, uint32(g)+92))
	al = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aR
	if al == 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto p
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	dj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dj {
		goto r
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dk
	if dk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+168))
	am = *(*int32)(unsafe.Add(a, uint32(b)+160))
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto P
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if eZ == C {
		goto P
	}
	e0 = m.Env.PyException_SetTraceback(m, an, C)
	a = m.M
P:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = an
	if ao == 0 {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto s
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if C == 0 {
		d = g
		e = J
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		d = g
		e = J
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		d = g
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = g
	e = J
	goto a
b:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cN = k
	I = eV
	J = l
	K = eU
	cO = eT
	goto M
e:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	eo = m.G67
	Z = 199
	if b9 == b8 {
		k = l1
		l = Z
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	if t == s {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if ca&67108864 == 0 {
		goto at
	}
	eq = Fn3646(m, t, s)
	a = m.M
	aJ = eq
Q:
	if aJ == 0 {
		k = l1
		l = Z
		goto b
	}
u:
	cf = m.G1
	Fn3449(m, cf+18640, 199, cf+1025)
	a = m.M
	Fn3647(m, l1, b+156, b+148, b+152)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cg + 1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ey)+68))
	if u != 0 {
		goto av
	}
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ch + 23986
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ch+77819, b)
	a = m.M
R:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3678(m, H, b+132, b+128, b+124)
	a = m.M
	Fn3647(m, H, b+144, b+140, b+136)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto S
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	eN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3653(m, H, eN, eO, eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3479(m, H, eQ, eR, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	k = H
	l = 201
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	ek = m.G1
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+77819, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b6 {
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b7
	if b7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
U:
	if G == 0 {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if U == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if V == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bV + 1
aw:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	W = m.Env.PyObject_VectorcallMethod(m, ei, b+96, int32(-2147483647), bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	if W == 0 {
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto W
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		goto c
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = b2 + 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = Q
	goto U
X:
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	F = bN
	goto d
ay:
	bL = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL
	bM = b + 172
	if bL != 0 {
		F = bM
		goto d
	}
	bN = bM
	bO = aE
	goto X
am:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	if l2 != 0 {
		G = aF
		goto U
	}
	cN = l1
	I = bJ
	J = 208
	K = aF
	cO = bK
	goto M
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+36))
	if bc != 0 {
		goto az
	}
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd + 53695
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, bd+77819, b+64)
	a = m.M
	k = l1
	l = 204
	goto b
al:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a9
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	if l2 == a9 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ba {
		h = l2
		aB = aA
		Q = ay
		aC = az
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ba + 1
	h = l2
	aB = aA
	Q = ay
	aC = az
	goto y
ak:
	dI = m.G5
	if l2 == dI {
		goto aA
	}
	aS = 196
	if l2 == 0 {
		d = l1
		e = aS
		goto a
	}
	dJ = m.G1
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.Env.PyErr_SetString(m, dL, dJ+79133)
	a = m.M
	d = l1
	e = aS
	goto a
aA:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	au = dM
aB:
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	if r == 0 {
		goto aC
	}
	dN = m.G5
	if r != dN {
		goto aD
	}
aC:
	aT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if aT != 0 {
		au = aT
		goto aB
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D
	av = D
	aw = D
	O = D
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	if j != 0 {
		goto aF
	}
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 93835
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, aX+77819, b+32)
	a = m.M
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aU + 1
aG:
	N = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aH:
	dO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	av = r
	aw = N
	O = dO
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		ax = aW
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aY + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = dS
aI:
	dT = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if aZ == 0 {
		b5 = dT + 8889
		goto T
	}
	dU = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if a0 == 0 {
		b5 = dU + 23379
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	dV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	x = m.Env.PyObject_VectorcallMethod(m, dX, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto Y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	if x == a3 {
		goto f
	}
	a4 = Fn3668(m, l0, x, b+172)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto Z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if a4 == 1 {
		goto aJ
	}
	if a4 != 0 {
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h = dY
	aB = av
	Q = aw
	aC = O
	goto y
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
az:
	d2 = m.G5
	if bc != d2 {
		goto aK
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be < 1073741824 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+36)) = h
	d3 = m.G5
	R = d3
aM:
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d5)+96))
	if S != 0 {
		goto aN
	}
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj + 62040
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, bj+77819, b+80)
	a = m.M
	k = l1
	l = 206
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bx + 1
aO:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	y = m.Env.PyObject_VectorcallMethod(m, eg, b+96, int32(-2147483647), by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto aa
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB
	bC = 208
	if y == bB {
		k = l1
		l = bC
		goto b
	}
	bD = Fn3668(m, l0, y, b+172)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto ab
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bD == 1 {
		goto aP
	}
	if bD != 0 {
		k = l1
		l = bC
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bG <= 1073741823 {
		goto ay
	}
	F = b + 172
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+36))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(bf)+36)) = d4
	if bg == 0 {
		goto A
	}
	R = bg
	goto aM
aN:
	d9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[44])))
	ea = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bl == 0 {
		goto aQ
	}
	eb = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, S, bk)
	a = m.M
	i = eb
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bm = 206
	if i == 0 {
		k = l1
		l = bm
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aS:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	E = m.Env.PyObject_VectorcallMethod(m, ee, b+96, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if bp < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
B:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	if E == bt {
		k = l1
		l = bm
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if bu <= 1073741823 {
		goto aU
	}
	F = b + 156
	goto d
aQ:
	ec = m.Env.PyObject_GetAttr(m, S, bk)
	a = m.M
	i = ec
	goto aR
aT:
	aD = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	br = aD
aW:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto B
aV:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto B
	}
	br = bq
	goto aW
aU:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	bw = b + 156
	if bv == 0 {
		bN = bw
		bO = E
		goto X
	}
	F = bw
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
ax:
	X = 210
	Y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Y == 0 {
		d = l1
		e = X
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		d = l1
		e = X
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		d = l1
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = l1
	e = X
	goto a
at:
	er = *(*int32)(unsafe.Add(a, uint32(t)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto g
	}
	if -1 < ca {
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if et&1073741824 == 0 {
		goto g
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if eu&64 == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aG == 0 {
		goto aX
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cb < 1 {
		k = l1
		l = Z
		goto b
	}
	aH = aG + 16
	cc = cb
aY:
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ev == s {
		goto u
	}
	cd = cc + -1
	if cd == 0 {
		k = l1
		l = Z
		goto b
	}
	aH = aH + 4
	cc = cd
	goto aY
g:
	ex = m.Env.PyErr_GivenExceptionMatches(m, t, s)
	a = m.M
	aJ = ex
	goto Q
aX:
	aI = t
aZ:
	if aI == 0 {
		goto a0
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	if ce != s {
		aI = ce
		goto aZ
	}
	goto u
a0:
	ew = m.G14
	aJ = base.B2i32(s == ew)
	goto Q
av:
	eC = m.G5
	if u == eC {
		ci = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci + 87147
		eD = m.G4
		eE = *(*int32)(unsafe.Add(a, uint32(eD)))
		eF = m.Env.PyErr_Format(m, eE, ci+125044, b+16)
		a = m.M
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cj <= aa {
		goto ac
	}
	if aa <= cj>>1 {
		goto ac
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aa + 1
	eG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+aa<<2))) = n
a2:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		goto a3
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = cm + 1
a3:
	if ab == 0 {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto ad
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cq
	if cq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(cy)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(cy))) = eJ
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ac == cx {
		goto E
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ad == 0 {
		goto G
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cF + 1
a4:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	af = m.Env.PyObject_VectorcallMethod(m, eL, b+96, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto ah
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	if af != 0 {
		goto a5
	}
	d = l1
	e = 210
	goto a
ac:
	eH = m.Env.PyList_Append(m, u, n)
	a = m.M
	if eH == -1 {
		goto R
	}
	goto a2
a5:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eM
	goto c
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = c5 + 1
a6:
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if L != 0 {
		goto a7
	}
	aQ = 0
aj:
	p = aQ
	q = aP
	aR = o
	goto aq
a7:
	c6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c6 {
		aQ = L
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c6 + 1
	aQ = L
	goto aj
as:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aR
	if ap == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if q == 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if p == 0 {
		goto J
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aq == 0 {
		goto K
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ar == 0 {
		goto L
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	as = 210
	at = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if at == 0 {
		d = g
		e = as
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		d = g
		e = as
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		d = g
		e = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = g
	e = as
	goto a
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, es, b, c, et, eu, bB, ev, ew, ex, a9, ey, ez, eA, X, eB int32
	var eC, G, bC, bD, bE, bF, bG, bH, bI, eD, ba, eE, aj, bJ, bK, eF int32
	var eG, eH, bb, bc, bd, bL, be, bf, bg, bh, bM, bN, bO, bP, bQ, bR int32
	var bS, eI, eJ, eK, bi, bj, bk, bT, bU, bV, A, eL, eM, aB, bl, bW int32
	var bX, bY, bZ, b0, ak, Y, b1, b2, H, b3, b4, b5, b6, b7, bm, eN int32
	var b8, b9, I, eO, ca, cb, cc, B, eP, cd, ce, J, cf, cg, ch, aC int32
	var eQ, K, ci, eR, aD, bn, cj, ck, cl, cm, al, Z, cn, co, cp, aa int32
	var cq, cr, cs, ct, cu, cv, cw, cx, eS, eT, i, am, j, cy, cz, eU int32
	var bo, L, eV, cA, bp, cB, bq, cC, eW, t, u, v, eX, eY, cD, br int32
	var cE, eZ, C, e0, e1, an, ao, cF, cG, bs, bt, cH, cI, D, N, aE int32
	var aF, cJ, ab, cK, cL, cM, cN, e2, e3, ac, cO, cP, cQ, cR, cS, cT int32
	var cU, aG, cV, cW, cX, ad, ap, aq, ar, as, bu, cY, cZ, aH, aI, aJ int32
	var aK, aL, aM, aN, c0, c1, e4, e5, O, bv, c2, c3, e6, e7, c4, c5 int32
	var at, au, av, aw, c6, bw, P, c7, c8, e8, e9, ae, c9, da, db, dc int32
	var dd, aO, de, df, fa, fb, Q, dg, fc, fd, fe, ff, ax, dh, di, dj int32
	var dk, dl, k, l, n, o, p, aP, dm, dn, R, q, h, r, s, aQ int32
	var do, dp, dq, fg, fh, fi, af, fj, dr, fk, fl, fm, ds, fn, fo, fp int32
	var fq, S, dt, du, dv, dw, dx, dy, dz, fr, dA, dB, fs, ft, fu, w int32
	var x, ay, E, F, fv, fw, fx, fy, fz, bx, dC, dD, fA, fB, fC, fD int32
	var by, ag, y, z, dE, aR, dF, dG, dH, dI, aS, dJ, dK, aT, dL, dM int32
	var dN, aU, dO, dP, dQ, aV, dR, dS, dT, aW, dU, dV, dW, dX, dY, dZ int32
	var d0, fE, d1, fF, d2, fG, fH, fI, d3, fJ, fK, fL, fM, T, d4, d5 int32
	var d6, d7, d8, d9, ea, fN, aX, eb, ec, bz, bA, ed, ah, U, ee, ef int32
	var fO, e, f, d, g, eg, aY, aZ, a0, a1, a2, eh, ei, az, a3, V int32
	var a4, a5, ej, ek, a6, el, em, fP, en, aA, a7, W, fQ, eo, ep int32
	var eq, er, a8 int64
	ai = 0
	es = m.G0
	b = es - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	et = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch et {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	default:
		eo = b
		ep = ai
	}
au:
	m.G0 = eo + 32
	return ep
d:
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+28))
	eo = W
	ep = fQ
	goto au
h:
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = -1
	Fn5738(m, aA)
	a = m.M
	W = a7
	goto d
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if a5 == 0 {
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if a6 == 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < el {
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = em
	if em != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	if fP == 0 {
		aA = az
		a7 = V
		goto h
	}
	en = m.G1
	Fn5928(m)
	a = m.M
	Fn5725(m, en+68599, a4, en+1056)
	a = m.M
	aA = az
	a7 = V
	goto h
F:
	eh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eh {
		az = aY
		a3 = aZ
		V = a0
		a4 = a2
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ei
	if ei != 0 {
		az = aY
		a3 = aZ
		V = a0
		a4 = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	az = aY
	a3 = aZ
	V = a0
	a4 = a2
	goto i
a:
	eg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eg == 0 {
		az = e
		a3 = f
		V = d
		a4 = g
		goto i
	}
	aY = e
	aZ = f
	a0 = d
	a1 = eg
	a2 = g
	goto F
f:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ef {
		aA = ah
		a7 = U
		goto h
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = ef + 1
	aA = ah
	a7 = U
	goto h
G:
	if 1073741823 < bA {
		ah = l0
		U = b
		goto f
	}
	ed = bA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ed
	if ed != 0 {
		ah = l0
		U = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ah = l0
	U = b
	goto f
av:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT == 0 {
		goto m
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dM
	if dM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dN
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU == dN {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dO {
		goto n
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dP
	if dP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dQ
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV == dQ {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ay
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dU
	if aW == dU {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dX {
		goto q
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if x == 0 {
		ah = l0
		U = b
		goto f
	}
	fE = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[46])))
	fF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if d2 != 0 {
		goto aw
	}
	fG = m.Env.PyObject_Call(m, x, d1, int32(0))
	a = m.M
	T = fG
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	d6 = 277
	if T == 0 {
		e = l0
		f = l1
		d = b
		g = d6
		goto a
	}
	d7 = Fn5927(m, l0, T, b+28)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto J
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if d7 == 1 {
		goto ax
	}
	if d7 != 0 {
		e = l0
		f = l1
		d = b
		g = d6
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(ea)))
	bz = ea
	bA = fN
	goto G
e:
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = ag
	if aR == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	if y == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	aS = 277
	if z == 0 {
		e = l0
		f = l1
		d = b
		g = aS
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dJ {
		e = l0
		f = l1
		d = b
		g = aS
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dK
	if dK != 0 {
		e = l0
		f = l1
		d = b
		g = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aS
	goto a
u:
	fv = m.G31
	if w == fv {
		goto K
	}
	fw = m.G30
	if w == fw {
		goto K
	}
	fx = m.G5
	if w != fx {
		goto ay
	}
K:
	fy = m.G31
	bx = base.B2i32(w == fy)
az:
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if bx < 0 {
		ag = ay
		y = E
		z = F
		goto e
	}
	if bx != 0 {
		goto av
	}
	fA = m.Env.PyThreadState_Get(m)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn5755(m, fA, fB, fC, fD)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = by
	ag = ay
	y = E
	z = F
	goto e
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aQ == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	dq = m.G1
	Fn5725(m, dq+68453, R, dq+1056)
	a = m.M
	Fn5902(m, l1, b+16, b+20, b+24)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fi
	af = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if af == 0 {
		ag = q
		y = r
		z = s
		goto e
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(fj)+64))
	if dr != 0 {
		goto aA
	}
	fk = m.Env.PyObject_Call(m, h, af, int32(0))
	a = m.M
	S = fk
M:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	if S == 0 {
		ag = q
		y = r
		z = s
		goto e
	}
	dx = Fn5927(m, l0, S, b+28)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto P
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if dx == 1 {
		goto aB
	}
	if dx != 0 {
		ag = q
		y = r
		z = s
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dA
	w = fr
	x = dA
	ay = q
	E = r
	F = s
	goto u
b:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aP == 0 {
		R = k
		q = l
		h = n
		r = o
		s = p
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dm {
		R = k
		q = l
		h = n
		r = o
		s = p
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dn
	if dn != 0 {
		R = k
		q = l
		h = n
		r = o
		s = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	R = k
	q = l
	h = n
	r = o
	s = p
	goto c
Q:
	c6 = c4
	bw = c5
R:
	switch bw {
	case 0:
		goto aC
	default:
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c6
	Fn5690(m, fb)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dg + 1
aD:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fd
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	ax = m.Env.PyObject_VectorcallMethod(m, ff, b+4, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ax != 0 {
		goto aE
	}
	R = 283
	q = at
	h = au
	r = av
	s = aw
	goto c
aF:
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.Env.PyErr_SetObject(m, e7, b9)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bm
	goto a
g:
	bv = 277
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		e = l0
		f = l1
		d = b
		g = bv
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		e = l0
		f = l1
		d = b
		g = bv
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bv
	goto a
aG:
	e4 = m.G4
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetObject(m, e5, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	O = B
	goto g
aH:
	aM = 279
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aN == 0 {
		k = aM
		l = t
		n = j
		o = u
		p = v
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c0 {
		k = aM
		l = t
		n = j
		o = u
		p = v
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c1
	if c1 != 0 {
		k = aM
		l = t
		n = j
		o = u
		p = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	k = aM
	l = t
	n = j
	o = u
	p = v
	goto b
j:
	c4 = aH
	c5 = 0
	at = aI
	au = aJ
	av = aK
	aw = aL
	goto Q
w:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	cY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cY {
		aH = ad
		aI = ap
		aJ = aq
		aK = ar
		aL = as
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = cZ
	if cZ != 0 {
		aH = ad
		aI = ap
		aJ = aq
		aK = ar
		aL = as
		goto j
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aH = ad
	aI = ap
	aJ = aq
	aK = ar
	aL = as
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bo = eU
aI:
	L = *(*int32)(unsafe.Add(a, uint32(bo)))
	if L == 0 {
		goto aJ
	}
	eV = m.G5
	if L != eV {
		goto aK
	}
aJ:
	cA = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cA != 0 {
		bo = cA
		goto aI
	}
	bp = 0
	t = bp
	u = bp
	v = bp
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = m.G5
	if eX != eY {
		aH = i
		aI = t
		aJ = j
		aK = u
		aL = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cD + 1
aM:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cE {
		C = br
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cE + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = eZ
aN:
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e1 = m.G43
	if e0 == e1 {
		goto aO
	}
	D = 0
	N = C
	aE = b + 8
	aF = -2147483648
y:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	ab = Fn5717(m, N, aE, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if D == cJ {
		goto z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if ab == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	ac = m.Env.PyObject_VectorcallMethod(m, e3, b+4, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ac != 0 {
		goto aP
	}
	R = 279
	q = t
	h = j
	r = u
	s = v
	goto c
X:
	eL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eM = m.G43
	if eL == eM {
		goto aQ
	}
	b0 = b + 8
	ak = A
	Y = 0
	b1 = -2147483648
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	H = Fn5717(m, ak, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if Y == b2 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b7
	bm = 277
	if H == b7 {
		e = l0
		f = l1
		d = b
		g = bm
		goto a
	}
	eN = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[49])))
	I = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if I == 0 {
		goto aF
	}
	eO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eO)+136))
	if ca != 0 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		B = I
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cb + 1
	B = I
Z:
	eP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[50])))
	J = m.Env.X_PyType_Lookup(m, cd, ce)
	a = m.M
	if J == 0 {
		goto aG
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+136))
	if cg != 0 {
		goto aT
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = J
	ci = cf
aV:
	eR = m.G43
	if ci == eR {
		goto aW
	}
	al = K
	Z = 0
	cn = -2147483648
	co = b + 8
aX:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aa = Fn5717(m, al, co, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if Z == cp {
		goto B
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	if aa == cu {
		O = B
		goto g
	}
	cv = Fn5927(m, l0, aa, b+28)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if cv == 1 {
		goto aY
	}
	if cv != 0 {
		O = B
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = eS
	am = eT
	j = B
	goto x
ac:
	c4 = l2
	c5 = 1
	at = bQ
	au = bO
	av = bN
	aw = bP
	goto Q
at:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		goto aZ
	}
	e = l0
	f = l1
	d = b
	g = 277
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a8
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a8
	bi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a8
	bk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	if l2 == 0 {
		ag = bi
		y = bj
		z = bk
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bT {
		w = l2
		x = bS
		ay = bi
		E = bj
		F = bk
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bT + 1
	w = l2
	x = bS
	ay = bi
	E = bj
	F = bk
	goto u
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	er = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = er
	bP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = er
	if l2 != 0 {
		goto a0
	}
	k = 282
	l = bQ
	n = bO
	o = bN
	p = bP
	goto b
aq:
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eq
	if l2 != 0 {
		goto a1
	}
	k = 279
	l = bh
	n = bf
	o = be
	p = bg
	goto b
ap:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	if l2 == 0 {
		O = bc
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		i = l2
		am = bd
		j = bc
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
	i = l2
	am = bd
	j = bc
	goto x
ao:
	eu = m.G5
	if l2 == eu {
		goto a2
	}
	bB = 270
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = bB
		goto a
	}
	ev = m.G1
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+79133)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bB
	goto a
a2:
	a9 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	eA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[53])))
	X = Fn5712(m, ez, b+4, 1, eA, 2)
	a = m.M
	if X == 0 {
		e = l0
		f = l1
		d = b
		g = 275
		goto a
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	G = Fn5713(m, X, eC)
	a = m.M
	if G == 0 {
		aY = l0
		aZ = l1
		a0 = b
		a1 = X
		a2 = 275
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto ad
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bF {
		goto ae
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bG
	if bG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	bI = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	ba = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	eE = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eD, ba, eE)
	a = m.M
	if aj == bH {
		goto a4
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bJ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	A = aj
	goto X
a4:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto af
	}
	eF = m.G11
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bK, eG)
	a = m.M
	if eH != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = l0
	f = l1
	d = b
	g = 277
	goto a
af:
	bb = Fn5728(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	if bb != 0 {
		A = bb
		goto X
	}
	e = l0
	f = l1
	d = b
	g = 277
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bM {
		ad = l2
		ap = bh
		aq = bf
		ar = be
		as = bg
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bM + 1
	ad = l2
	ap = bh
	aq = bf
	ar = be
	as = bg
	goto w
a0:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 1
	goto ac
aZ:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bU {
		ah = l0
		U = b
		goto f
	}
	bV = bU + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bV
	bz = l2
	bA = bV
	goto G
aQ:
	aB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bW {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bW + 1
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bX {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto ag
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	b0 = b + 4
	ak = aB
	Y = bl
	b1 = 1
	goto aR
aS:
	cc = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, I, H, b8)
	a = m.M
	if cc == 0 {
		e = l0
		f = l1
		d = b
		g = bm
		goto a
	}
	B = cc
	goto Z
aT:
	aC = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, J, H, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	if aC == 0 {
		O = B
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	K = aC
	ci = eQ
	goto aV
aW:
	aD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cj + 1
a9:
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ck {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ck + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cl {
		goto ah
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cm
	if cm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	al = aD
	Z = bn
	cn = 1
	co = b + 4
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	Fn5748(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = b
	goto d
aK:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cB + 1
bb:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
bc:
	eW = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	t = L
	u = bq
	v = eW
	goto aL
aO:
	an = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cF + 1
bd:
	cG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cG + 1
be:
	bs = 1
	bt = b + 4
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		D = ao
		N = an
		aE = bt
		aF = bs
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		D = ao
		N = an
		aE = bt
		aF = bs
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = ao
	N = an
	aE = bt
	aF = bs
	goto y
aP:
	cS = Fn5927(m, l0, ac, b+28)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cT {
		goto ai
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU
	if cU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if cS == 1 {
		goto bf
	}
	if cS != 0 {
		k = 279
		l = t
		n = j
		o = u
		p = v
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ad = cX
	ap = t
	aq = j
	ar = u
	as = v
	goto w
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	W = b
	goto d
aC:
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c7 + 1
bg:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	ae = m.Env.PyObject_VectorcallMethod(m, e9, b+4, int32(-2147483647), c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	c9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ae == 0 {
		R = 282
		q = at
		h = au
		r = av
		s = aw
		goto c
	}
	db = Fn5927(m, l0, ae, b+28)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if db == 1 {
		goto bh
	}
	if db != 0 {
		k = 282
		l = at
		n = au
		o = av
		p = aw
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c6 = fa
	bw = 1
	goto R
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aO == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	W = b
	goto d
aE:
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dl
	bw = dl
	goto R
aA:
	fl = m.G1
	fm = m.Env.Py_EnterRecursiveCall(m, fl+19531)
	a = m.M
	if fm != 0 {
		goto am
	}
	ds = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, h, af, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ds != 0 {
		S = ds
		goto M
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn != 0 {
		goto am
	}
	fo = m.G1
	fp = m.G12
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	m.Env.PyErr_SetString(m, fq, fo+56327)
	a = m.M
am:
	S = 0
	goto M
aB:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dB
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	fu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	W = b
	goto d
ay:
	fz = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bx = fz
	goto az
aw:
	fH = m.G1
	fI = m.Env.Py_EnterRecursiveCall(m, fH+19531)
	a = m.M
	if fI != 0 {
		goto an
	}
	d3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, x, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d3 != 0 {
		T = d3
		goto H
	}
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ != 0 {
		goto an
	}
	fK = m.G1
	fL = m.G12
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+56327)
	a = m.M
an:
	T = 0
	goto H
ax:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aX == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	W = b
	goto d
}
func Fn10532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, dP, b, c, dQ, dR, aU, dS, dT, dU, dV, aV, ar, dW, aW, dX int32
	var dY, q, dZ, aX, aY, y, d0, aZ, a0, a1, r, d1, a2, a3, z, a4 int32
	var a5, a6, aa, d2, A, a7, d3, ab, as, a8, a9, ba, bb, S, I, bc int32
	var bd, be, J, bf, bg, bh, bi, bj, bk, bl, bm, bn, d4, ac, bo, bp int32
	var at, d5, bq, br, au, av, ad, bs, e, aw, bt, bu, d6, ax, B, d7 int32
	var bv, ay, bw, az, bx, d8, i, j, k, d9, by, aA, ea, bz, eb, ec int32
	var s, ed, ee, bA, bB, bC, ef, bD, aB, eg, bE, eh, ei, t, bF, ej int32
	var aC, ek, T, bG, bH, el, em, en, aD, C, eo, bI, ep, bJ, eq, er int32
	var D, bK, bL, bM, bN, bO, bP, bQ, es, aE, et, U, bR, bS, eu, ev int32
	var ew, aF, E, ex, bT, ey, bU, ez, eA, n, bV, bW, bX, eB, bY, aG int32
	var eC, bZ, eD, eE, b0, b1, b2, b3, b4, eF, aH, eG, V, b5, b6, eH int32
	var eI, eJ, aI, b7, eK, eL, eM, aJ, aK, aL, b8, b9, ca, eN, eO, F int32
	var aM, cb, cc, eP, eQ, u, eR, cd, eS, ce, eT, eU, v, cf, cg, ch int32
	var eV, ci, aN, eW, cj, eX, eY, ck, cl, cm, cn, co, cp, W, eZ, cq int32
	var aO, e0, cr, e1, e2, g, cs, ct, cu, e3, e4, X, cv, aP, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, K, L, cJ, cK, h int32
	var ae, cL, cM, N, af, cN, cO, cP, e5, e6, e7, O, e8, cQ, e9, fa int32
	var fb, cR, fc, fd, fe, ff, G, cS, cT, cU, cV, cW, cX, cY, fg, cZ int32
	var c0, fh, fi, fj, l, Y, P, w, x, fk, fl, fm, fn, fo, aQ, c1 int32
	var c2, fp, fq, fr, fs, aR, Q, o, p, c3, ag, c4, c5, c6, c7, ah int32
	var c8, c9, ai, da, db, dc, aj, dd, de, df, ak, dg, dh, di, al, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, f, ft, ds, fu, dt, fv, fw, fx int32
	var du, fy, fz, fA, fB, H, dv, dw, dx, dy, dz, dA, dB, fC, am, dC int32
	var dD, aS, aT, dE, dF, dG, fD, d, an, dH, dI, Z, ao, dJ, dK, ap int32
	var dL, dM, fE, dN, fF, dO int32
	var aq int64
	R = 0
	dP = m.G0
	b = dP - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dQ {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	default:
		dO = R
	}
ar:
	m.G0 = b + 32
	return dO
j:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dO = fF
	goto ar
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	goto j
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap == 0 {
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fE == 0 {
		goto k
	}
	dN = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, dN+14836, Z, dN+1767)
	a = m.M
	goto k
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an == 0 {
		Z = d
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		Z = d
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		Z = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Z = d
	goto f
g:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < dG {
		goto k
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = dG + 1
	goto k
H:
	if 1073741823 < aT {
		goto g
	}
	dE = aT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dE
	if dE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto g
c:
	if f == 0 {
		goto g
	}
	ft = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[57])))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fu)+64))
	if dt != 0 {
		goto as
	}
	fv = m.Env.PyObject_Call(m, f, ds, int32(0))
	a = m.M
	H = fv
I:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	dx = 583
	if H == 0 {
		d = dx
		goto a
	}
	dy = Fn10450(m, l0, H, b+28)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if dy == 1 {
		goto at
	}
	if dy != 0 {
		d = dx
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aS = dB
	aT = fC
	goto H
L:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	f = dq
	goto c
au:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aj == dc {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ak == df {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dg {
		goto r
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	if dh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = Y
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	if al == dj {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto s
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	if x == 0 {
		f = P
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		f = P
		goto c
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		f = P
		goto c
	}
	dq = P
	dr = x
	goto L
d:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Q
	if ag == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	ah = 583
	if p == 0 {
		d = ah
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		d = ah
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		d = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = ah
	goto a
w:
	fk = m.G31
	if l == fk {
		goto M
	}
	fl = m.G30
	if l == fl {
		goto M
	}
	fm = m.G5
	if l != fm {
		goto av
	}
M:
	fn = m.G31
	aQ = base.B2i32(l == fn)
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if aQ < 0 {
		Q = Y
		o = w
		p = x
		goto d
	}
	if aQ != 0 {
		goto au
	}
	fp = m.Env.PyThreadState_Get(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10298(m, fp, fq, fr, fs)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	Q = Y
	o = w
	p = x
	goto d
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if af == 0 {
		goto x
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		goto x
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cO
	if cO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cP = m.G1
	Fn10270(m, cP+14786, N, cP+1767)
	a = m.M
	Fn10453(m, l1, b+16, b+20, b+24)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	O = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	if O == 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if cQ != 0 {
		goto ax
	}
	e9 = m.Env.PyObject_Call(m, e, O, int32(0))
	a = m.M
	G = e9
O:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if G == 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	cW = Fn10450(m, l0, G, b+28)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if cW == 1 {
		goto ay
	}
	if cW != 0 {
		Q = i
		o = j
		p = k
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	l = fg
	Y = i
	P = cZ
	w = j
	x = k
	goto w
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae == 0 {
		N = h
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		N = h
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cM
	if cM != 0 {
		N = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto e
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cJ {
		h = L
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cK
	if cK != 0 {
		h = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = L
	goto b
y:
	K = t
	L = 585
	goto l
z:
	h = 587
	goto b
S:
	eZ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[58])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cr == 0 {
		goto az
	}
	e1 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, aO, cq)
	a = m.M
	g = e1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	cs = 590
	if g == 0 {
		N = cs
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aB:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	X = m.Env.PyObject_VectorcallMethod(m, e4, b+4, int32(-2147483647), cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if cv < 1073741824 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
A:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cz
	if X == cz {
		N = cs
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cC
	if j == cC {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if k == 0 {
		f = e
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		f = e
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cI
	if cI == 0 {
		dq = e
		dr = k
		goto L
	}
	f = e
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	goto S
U:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	W = cp
	goto h
V:
	eR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[60])))
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ce == 0 {
		goto aD
	}
	eT = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, u, cd)
	a = m.M
	v = eT
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if v != 0 {
		goto aF
	}
	K = u
	L = 589
	goto l
D:
	d = 583
	goto a
aG:
	eP = m.G4
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetObject(m, eQ, aY)
	a = m.M
	goto D
i:
	aM = 583
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cb {
		d = aM
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cc
	if cc != 0 {
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d = aM
	goto a
aH:
	eN = m.G4
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	m.Env.PyErr_SetObject(m, eO, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	F = r
	goto i
aq:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	if l2 == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	aS = l2
	aT = ca
	goto H
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aq
	eL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = aq
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aq
	aL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	if l2 == 0 {
		Q = aJ
		o = aK
		p = aL
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b8 {
		l = l2
		Y = aJ
		P = b7
		w = aK
		x = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8 + 1
	l = l2
	Y = aJ
	P = b7
	w = aK
	x = aL
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bt {
		goto W
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bu
	if bu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ax = d6
aI:
	B = *(*int32)(unsafe.Add(a, uint32(ax)))
	if B == 0 {
		goto aJ
	}
	d7 = m.G5
	if B != d7 {
		goto aK
	}
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bv != 0 {
		ax = bv
		goto aI
	}
	ay = 0
	i = ay
	j = ay
	k = ay
aL:
	d9 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[61])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bz == 0 {
		goto aM
	}
	eb = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, aA, by)
	a = m.M
	s = eb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	if s != 0 {
		goto aO
	}
	h = 584
	goto b
X:
	if 1073741823 < av {
		e = ad
		goto m
	}
	bs = av + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bs
	if bs != 0 {
		e = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	e = ad
	goto m
ao:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	if l2 == 0 {
		F = at
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		e = at
		goto m
	}
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = br
	au = l2
	av = br
	ad = at
	goto X
an:
	dR = m.G5
	if l2 == dR {
		goto aP
	}
	aU = 577
	if l2 == 0 {
		d = aU
		goto a
	}
	dS = m.G1
	dT = m.G10
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+79133)
	a = m.M
	d = aU
	goto a
aP:
	dV = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[58])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if aW == 0 {
		goto aQ
	}
	dX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, ar, aV)
	a = m.M
	q = dX
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q != 0 {
		goto aS
	}
	Z = 583
	goto f
aQ:
	dY = m.Env.PyObject_GetAttr(m, ar, aV)
	a = m.M
	q = dY
	goto aR
aS:
	dZ = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[62])))
	y = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if y == 0 {
		goto aG
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d0)+136))
	if aZ != 0 {
		goto aT
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		r = y
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	r = y
Y:
	d1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[63])))
	z = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if z == 0 {
		goto aH
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aU
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = z
	a7 = a4
aW:
	d3 = m.G43
	if a7 == d3 {
		goto aX
	}
	S = A
	I = 0
	bc = b + 8
	bd = -2147483648
aY:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = Fn10269(m, S, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if I == be {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto Z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if J == bj {
		F = r
		goto i
	}
	bk = Fn10450(m, l0, J, b+28)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto aa
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if bk == 1 {
		goto aZ
	}
	if bk != 0 {
		F = r
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	au = bn
	av = d4
	ad = r
	goto X
aT:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, y, q, aX)
	a = m.M
	if a1 == 0 {
		goto D
	}
	r = a1
	goto Y
aU:
	aa = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, z, q, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	if aa == 0 {
		F = r
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	A = aa
	a7 = d2
	goto aW
aX:
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	as = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto ab
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	S = ab
	I = as
	bc = b + 4
	bd = 1
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
a2:
	az = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + 1
a3:
	d8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	i = B
	j = az
	k = d8
	goto aL
aM:
	ec = m.Env.PyObject_GetAttr(m, aA, by)
	a = m.M
	s = ec
	goto aN
aO:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[64])))
	bA = Fn10496(m, s, ee)
	a = m.M
	if !(0 <= bA) {
		K = s
		L = 584
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto ac
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if bA == 0 {
		goto a4
	}
	ef = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bE == 0 {
		goto a5
	}
	eh = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aB, bD)
	a = m.M
	t = eh
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t != 0 {
		goto a7
	}
	h = 585
	goto b
a4:
	b4 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[66])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[67])))
	eG = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aH, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	u = V
	goto V
a5:
	ei = m.Env.PyObject_GetAttr(m, aB, bD)
	a = m.M
	t = ei
	goto a6
a7:
	bF = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[67])))
	ek = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aC, ek)
	a = m.M
	if T == 0 {
		goto ba
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bG + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	C = T
bc:
	eo = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[68])))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bJ == 0 {
		goto bd
	}
	eq = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, C, bI)
	a = m.M
	D = eq
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if D == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto ad
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto ae
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bN
	if bN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if t == D {
		goto S
	}
	bQ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[66])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[67])))
	et = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, es, aE, et)
	a = m.M
	if U == 0 {
		goto bf
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bR + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	E = U
bh:
	ex = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[68])))
	ey = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bU == 0 {
		goto bi
	}
	ez = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, E, bT)
	a = m.M
	n = ez
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	if n == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto ag
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bX
	eB = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if bZ == bX {
		goto bk
	}
	eD = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, aG, bY, n)
	a = m.M
	b0 = eD
bl:
	if 0 <= b0 {
		goto bm
	}
	K = n
	L = 587
	goto l
ba:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ah
	}
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bH, em)
	a = m.M
	if en != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto y
ah:
	aD = Fn10277(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if aD == 0 {
		goto y
	}
	C = aD
	goto bc
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bd:
	er = m.Env.PyObject_GetAttr(m, C, bI)
	a = m.M
	D = er
	goto be
bf:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ai
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bS, ev)
	a = m.M
	if ew != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto z
ai:
	aF = Fn10277(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	if aF == 0 {
		goto z
	}
	E = aF
	goto bh
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bi:
	eA = m.Env.PyObject_GetAttr(m, E, bT)
	a = m.M
	n = eA
	goto bj
bk:
	eE = m.Env.PyObject_SetAttr(m, aG, bY, n)
	a = m.M
	b0 = eE
	goto bl
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(b1 <= 1073741823) {
		W = b + 24
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	b3 = b + 24
	if b2 == 0 {
		co = n
		cp = b3
		goto U
	}
	W = b3
	goto h
a8:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aj
	}
	eH = m.G11
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, b6, eI)
	a = m.M
	if eJ != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = 589
	goto b
aj:
	aI = Fn10277(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	if aI != 0 {
		u = aI
		goto V
	}
	h = 589
	goto b
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aD:
	eU = m.Env.PyObject_GetAttr(m, u, cd)
	a = m.M
	v = eU
	goto aE
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto ak
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ch
	eV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[65])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eW)+76))
	if cj == ch {
		goto bq
	}
	eX = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aN, ci, v)
	a = m.M
	ck = eX
br:
	if 0 <= ck {
		goto bs
	}
	h = 589
	goto b
bq:
	eY = m.Env.PyObject_SetAttr(m, aN, ci, v)
	a = m.M
	ck = eY
	goto br
bs:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(cl <= 1073741823) {
		W = b + 16
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	cn = b + 16
	if cm != 0 {
		W = cn
		goto h
	}
	co = v
	cp = cn
	goto U
az:
	e2 = m.Env.PyObject_GetAttr(m, aO, cq)
	a = m.M
	g = e2
	goto aA
aC:
	aP = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cx = aP
bu:
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto A
bt:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw
	goto bu
ax:
	fa = m.G1
	fb = m.Env.Py_EnterRecursiveCall(m, fa+19531)
	a = m.M
	if fb != 0 {
		goto al
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, e, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		G = cR
		goto O
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto al
	}
	fd = m.G1
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+56327)
	a = m.M
al:
	G = 0
	goto O
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c0
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	fj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fj
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
av:
	fo = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aQ = fo
	goto aw
as:
	fw = m.G1
	fx = m.Env.Py_EnterRecursiveCall(m, fw+19531)
	a = m.M
	if fx != 0 {
		goto am
	}
	du = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, f, ds, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		H = du
		goto I
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto am
	}
	fz = m.G1
	fA = m.G12
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+56327)
	a = m.M
am:
	H = 0
	goto I
at:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto j
}
func Fn11003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, dH, c, dI, ao, ap, aJ, dJ, dK, u, ab, dL, dM, dN, ac, aK int32
	var b, dO, aL, dP, aM, dQ, ad, dR, dS, dT, aN, aO, dU, r, aP, dV int32
	var aq, dW, O, aQ, aR, dX, dY, dZ, aS, i, d0, aT, d1, aU, d2, d3 int32
	var B, aV, aW, aX, aY, aZ, a0, a1, d4, d5, a2, d6, d7, P, a3, a4 int32
	var a5, a6, d8, a7, d9, a8, ea, eb, j, a9, ec, ar, ed, Q, ba, bb int32
	var ee, ef, eg, bc, k, eh, bd, ei, be, ej, ek, C, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, el, bp, em, bq, en, eo, D, br, bs, ep int32
	var bt, eq, as, er, R, bu, bv, es, et, eu, bw, bx, by, ev, ew, v int32
	var bz, bA, ex, bB, ey, bC, ez, eA, bD, bE, bF, bG, l, eB, bH, eC int32
	var bI, eD, eE, n, bJ, bK, eF, eG, at, au, bL, bM, bN, bO, S, E int32
	var bP, bQ, bR, w, bS, bT, bU, bV, eH, bW, eI, bX, eJ, eK, bY, bZ int32
	var b0, b1, eL, b2, eM, b3, eN, eO, f, eP, eQ, eR, eS, b4, b5, b6 int32
	var b7, b8, b9, eT, av, eU, T, ca, cb, eV, eW, eX, cc, o, eY, cd int32
	var eZ, ce, e0, e1, g, cf, cg, e2, ch, e3, ci, e4, e5, F, e6, e7 int32
	var aw, ax, cj, ck, cl, cm, U, G, cn, co, ae, cp, cq, cr, cs, ct int32
	var cu, cv, cw, e8, cx, e9, cy, fa, fb, fc, fd, cz, fe, cA, ff, cB int32
	var fg, fh, H, cC, cD, fi, fj, cE, fk, cF, fl, fm, e, cG, fn, cH int32
	var fo, cI, fp, fq, I, fr, fs, af, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, ft, ay, fu, V, cS, cT, fv, fw, fx, cU, h, fy, cV, fz, cW int32
	var fA, fB, p, ag, cX, fC, fD, az, aA, cY, cZ, c0, c1, J, W, c2 int32
	var c3, c4, x, c5, c6, c7, c8, fE, c9, fF, da, fG, fH, db, aB, dc int32
	var dd, de, fI, aC, fJ, X, df, dg, fK, fL, fM, dh, di, dj, q, fN int32
	var dk, fO, dl, fP, fQ, s, dm, dn, fR, do, fS, dp, fT, fU, dq, dr int32
	var ds, dt, du, dv, dw, ah, ai, aj, ak, al, K, am, dx, dy, aD, aE int32
	var aF, y, z, A, dz, dA, Y, Z, L, N, dB, dC, aG, aH, d, dD int32
	var t, an, dE, dF, dG, aa int32
	var fV int64
	_, _ = dN, dT
	aI = 0
	dH = m.G0
	c = dH - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	dI = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(dI)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fV
	if l3 == aI {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 12189
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad + 125401
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ad+124823, c)
	a = m.M
b:
	dG = m.G1
	Fn10888(m, dG+12166, 141, dG+1175)
	a = m.M
	aa = 0
d:
	m.G0 = c + 64
	return aa
s:
	if r != 0 {
		goto al
	}
	d = 142
a:
	dD = m.G1
	Fn10888(m, dD+12166, d, dD+1175)
	a = m.M
	t = 0
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if an == 0 {
		aa = t
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		aa = t
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dF
	if dF != 0 {
		aa = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aa = t
	goto d
am:
	dU = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	r = dU
	goto s
an:
	if u == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	dO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[70])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if aM == 0 {
		goto am
	}
	dQ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	r = dQ
	goto s
q:
	if l2 != 1 {
		goto ak
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ac
	b = ac
	goto i
r:
	dJ = m.G1
	dK = Fn10977(m, l3, l1+l2<<2, c+56, c+52, l2, ao, dJ+12189)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dK < 0 {
		goto an
	}
	if l2 != 0 {
		b = u
		goto i
	}
	if u != 0 {
		b = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab + 12189
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab + 125401
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ab+124823, c+32)
	a = m.M
	goto b
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	goto r
al:
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	aq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[72])))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aq, dW)
	a = m.M
	if O == 0 {
		goto aq
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		i = O
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
	i = O
t:
	d0 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[73])))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if aU == 0 {
		goto ar
	}
	d2 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	B = d2
as:
	if B != 0 {
		goto at
	}
	ak = 142
	al = 0
	K = r
	am = i
j:
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	aD = ak
	aE = al
	aF = am
au:
	if aF == 0 {
		Y = aD
		Z = aE
		goto k
	}
	y = aD
	z = aE
	A = aF
f:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		Y = y
		Z = z
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		Y = y
		Z = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Y = y
	Z = z
k:
	if Z == 0 {
		d = Y
		goto a
	}
	L = Y
	N = Z
l:
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		d = L
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		d = L
		goto a
	}
	aG = L
	aH = N
v:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aG
	goto a
g:
	ak = ah
	al = ai
	K = aj
	am = 0
	goto j
w:
	ah = 142
	ai = 0
	aj = r
	goto g
aq:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto av
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, aR, dY)
	a = m.M
	if dZ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aS = Fn10890(m, aq)
	a = m.M
	if aS == 0 {
		goto w
	}
	i = aS
	goto t
ar:
	d3 = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	B = d3
	goto as
at:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != B {
		goto aw
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5
	a2 = 143
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn10891(m, d7, c+60, -2147483647)
	a = m.M
	if P == a1 {
		d = a2
		goto a
	}
	a3 = 0
	Fn10920(m, P, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a4 {
		d = a2
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	a6 = 143
	if a5 == 0 {
		aG = a6
		aH = P
		goto v
	}
	d = a6
	goto a
aw:
	d8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[70])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if a8 == 0 {
		goto ax
	}
	ea = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	j = ea
ay:
	if j != 0 {
		goto az
	}
	d = 144
	goto a
ax:
	eb = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	j = eb
	goto ay
az:
	a9 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[71])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[72])))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ec, ar, ed)
	a = m.M
	if Q == 0 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		k = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
	k = Q
A:
	eh = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[74])))
	ei = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if be == 0 {
		goto aB
	}
	ej = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	C = ej
aC:
	bf = 0
	if C != 0 {
		goto aD
	}
	ak = 144
	al = j
	K = k
	am = bf
	goto j
aA:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto B
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bb, ef)
	a = m.M
	if eg != 0 {
		goto aE
	}
	L = 144
	N = j
	goto l
B:
	bc = Fn10890(m, ar)
	a = m.M
	if bc != 0 {
		k = bc
		goto A
	}
	L = 144
	N = j
	goto l
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aB:
	ek = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	C = ek
	goto aC
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if j != C {
		goto aF
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		t = bm
		goto e
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	t = bo
	goto e
aF:
	el = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bq == 0 {
		goto aG
	}
	en = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, b, bp)
	a = m.M
	D = en
aH:
	if D != 0 {
		goto aI
	}
	d = 146
	goto a
aG:
	eo = m.Env.PyObject_GetAttr(m, b, bp)
	a = m.M
	D = eo
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	ep = m.G5
	if D != ep {
		goto aJ
	}
	bt = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[71])))
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[81])))
	er = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eq, as, er)
	a = m.M
	if R == 0 {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		l = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bu + 1
	l = R
G:
	eB = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[82])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bI == 0 {
		goto aL
	}
	eD = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	n = eD
aM:
	if n != 0 {
		goto aN
	}
	ah = 147
	ai = 0
	aj = l
	goto g
c:
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[77])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cB == 0 {
		goto aO
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, b, cA)
	a = m.M
	H = fg
aP:
	if H != 0 {
		goto aQ
	}
	d = 155
	goto a
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 1
aR:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, ew, c+56, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	if v != 0 {
		goto aS
	}
	d = 154
	goto a
aK:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto I
	}
	es = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bv, et)
	a = m.M
	if eu != 0 {
		goto aT
	}
	d = 147
	goto a
I:
	bw = Fn10890(m, as)
	a = m.M
	if bw != 0 {
		l = bw
		goto G
	}
	d = 147
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aS:
	ex = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[76])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if bC == 0 {
		goto aU
	}
	ez = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, b, bB, v)
	a = m.M
	bD = ez
aV:
	bE = 0
	if bE <= bD {
		goto aW
	}
	y = 154
	z = bE
	A = v
	goto f
aU:
	eA = m.Env.PyObject_SetAttr(m, b, bB, v)
	a = m.M
	bD = eA
	goto aV
aW:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
aL:
	eE = m.Env.PyObject_GetAttr(m, l, bH)
	a = m.M
	n = eE
	goto aM
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eG = m.G43
	if eF == eG {
		goto aX
	}
	S = n
	E = 0
	bP = c + 60
	bQ = -2147483648
aY:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	w = Fn10891(m, S, bP, bQ)
	a = m.M
	if E == bR {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	if w != 0 {
		goto aZ
	}
	d = 147
	goto a
aX:
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
a0:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bM + 1
a1:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	S = at
	E = au
	bP = c + 56
	bQ = 1
	goto aY
aZ:
	eH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[76])))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eI)+76))
	if bX == 0 {
		goto a2
	}
	eJ = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, w)
	a = m.M
	bY = eJ
a3:
	bZ = 0
	if bZ <= bY {
		goto a4
	}
	y = 147
	z = bZ
	A = w
	goto f
a2:
	eK = m.Env.PyObject_SetAttr(m, b, bW, w)
	a = m.M
	bY = eK
	goto a3
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	eL = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[83])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b3 == 0 {
		goto a5
	}
	eN = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	f = eN
a6:
	if f != 0 {
		goto a7
	}
	d = 148
	goto a
a5:
	eO = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	f = eO
	goto a6
a7:
	eP = m.G31
	if f == eP {
		goto N
	}
	eQ = m.G30
	if f == eQ {
		goto N
	}
	eR = m.G5
	if f != eR {
		goto a8
	}
N:
	eS = m.G31
	b6 = base.B2i32(f == eS)
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if b6 != 0 {
		goto c
	}
	b9 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[71])))
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[81])))
	eU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eT, av, eU)
	a = m.M
	if T == 0 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		o = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
	o = T
P:
	eY = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[84])))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if ce == 0 {
		goto bb
	}
	e0 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, o, cd)
	a = m.M
	g = e0
bc:
	if g != 0 {
		goto bd
	}
	L = 151
	N = o
	goto l
a8:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto a9
	}
	aD = 148
	aE = b4
	aF = f
	goto au
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto Q
	}
	eV = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cb, eW)
	a = m.M
	if eX != 0 {
		goto be
	}
	d = 151
	goto a
Q:
	cc = Fn10890(m, av)
	a = m.M
	if cc != 0 {
		o = cc
		goto P
	}
	d = 151
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bb:
	e1 = m.Env.PyObject_GetAttr(m, o, cd)
	a = m.M
	g = e1
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[76])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ci == 0 {
		goto bf
	}
	e4 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	F = e4
bg:
	if F != 0 {
		goto bh
	}
	ah = 151
	ai = 0
	aj = g
	goto g
bf:
	e5 = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	F = e5
	goto bg
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e7 = m.G43
	if e6 == e7 {
		goto bi
	}
	U = g
	G = 0
	cn = c + 60
	co = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	ae = Fn10891(m, U, cn, co)
	a = m.M
	if G == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if ae != 0 {
		goto bk
	}
	d = 151
	goto a
bi:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	U = aw
	G = ax
	cn = c + 56
	co = 2
	goto bj
bk:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	e8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[83])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if cy == 0 {
		goto bn
	}
	fa = m.G31
	fb = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, fa)
	a = m.M
	cz = fb
bo:
	if 0 <= cz {
		goto c
	}
	d = 152
	goto a
bn:
	fc = m.G31
	fd = m.Env.PyObject_SetAttr(m, b, cx, fc)
	a = m.M
	cz = fd
	goto bo
aO:
	fh = m.Env.PyObject_GetAttr(m, b, cA)
	a = m.M
	H = fh
	goto aP
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	fi = m.G5
	if H == fi {
		goto h
	}
	fj = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[76])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cF == 0 {
		goto bp
	}
	fl = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, b, cE)
	a = m.M
	e = fl
bq:
	if e != 0 {
		goto br
	}
	d = 156
	goto a
h:
	cR = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[71])))
	ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[78])))
	fu = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ft, ay, fu)
	a = m.M
	if V == 0 {
		goto bs
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cS {
		h = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cS + 1
	h = V
X:
	fy = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[79])))
	fz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cW == 0 {
		goto bt
	}
	fA = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, h, cV)
	a = m.M
	p = fA
bu:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto bv
	}
	if 1073741823 < ag {
		goto Y
	}
	cX = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fD = m.G43
	if fC == fD {
		goto bw
	}
	J = 0
	W = p
	c2 = c + 60
	c3 = -2147483648
bx:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	x = Fn10891(m, W, c2, c3)
	a = m.M
	if J == c4 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if x != 0 {
		goto by
	}
	d = 157
	goto a
bp:
	fm = m.Env.PyObject_GetAttr(m, b, cE)
	a = m.M
	e = fm
	goto bq
br:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
bz:
	fn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[77])))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cI == 0 {
		goto bA
	}
	fp = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, b, cH)
	a = m.M
	I = fp
bB:
	if I != 0 {
		goto bC
	}
	ak = 156
	al = e
	K = e
	am = bf
	goto j
bA:
	fq = m.Env.PyObject_GetAttr(m, b, cH)
	a = m.M
	I = fq
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	af = m.Env.PyObject_VectorcallMethod(m, fs, c+56, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if af == 0 {
		d = 156
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto h
bs:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ad
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cT, fw)
	a = m.M
	if fx != 0 {
		goto bD
	}
	d = 157
	goto a
ad:
	cU = Fn10890(m, ay)
	a = m.M
	if cU != 0 {
		h = cU
		goto X
	}
	d = 157
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bt:
	fB = m.Env.PyObject_GetAttr(m, h, cV)
	a = m.M
	p = fB
	goto bu
p:
	fN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[74])))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dl == 0 {
		goto bE
	}
	fP = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, q, dk)
	a = m.M
	s = fP
bF:
	if s != 0 {
		goto bG
	}
	y = 158
	z = aB
	A = q
	goto f
bv:
	if ag <= 1073741823 {
		goto bH
	}
	d = 157
	goto a
bw:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cY {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY + 1
bI:
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cZ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cZ + 1
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	J = aA
	W = az
	c2 = c + 56
	c3 = 1
	goto bx
by:
	fE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[86])))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fF)+76))
	if da == 0 {
		goto bK
	}
	fG = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, b, c9, x)
	a = m.M
	db = fG
bL:
	aB = 0
	if aB <= db {
		goto bM
	}
	y = 157
	z = aB
	A = x
	goto f
bK:
	fH = m.Env.PyObject_SetAttr(m, b, c9, x)
	a = m.M
	db = fH
	goto bL
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	de = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[71])))
	aC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[72])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fI, aC, fJ)
	a = m.M
	if X == 0 {
		goto bN
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < df {
		q = X
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = df + 1
	q = X
	goto p
bN:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ag
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dg, fL)
	a = m.M
	if fM != 0 {
		goto bO
	}
	d = 158
	goto a
ag:
	dh = Fn10890(m, aC)
	a = m.M
	if dh != 0 {
		q = dh
		goto p
	}
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bH:
	di = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	dj = 157
	if di != 0 {
		d = dj
		goto a
	}
	aG = dj
	aH = h
	goto v
bE:
	fQ = m.Env.PyObject_GetAttr(m, q, dk)
	a = m.M
	s = fQ
	goto bF
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	fR = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[70])))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dp == 0 {
		goto bP
	}
	fT = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, b, do, s)
	a = m.M
	dq = fT
bQ:
	dr = 0
	if dr <= dq {
		goto bR
	}
	ah = 158
	ai = dr
	aj = s
	goto g
bP:
	fU = m.Env.PyObject_SetAttr(m, b, do, s)
	a = m.M
	dq = fU
	goto bQ
bR:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		t = du
		goto e
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	t = dw
	goto e
}
func Fn12917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dW, c, dX, aV, aW, bi, aX, dY, dZ, z, au, d0, d1, d2, av int32
	var bj, d, d3, bk, d4, bl, d5, aw, d6, d7, d8, bm, bn, d9, p, bo int32
	var ea, bp, eb, bq, ec, ed, ax, br, bs, b, ee, ef, bt, eg, bu, eh int32
	var ei, P, bv, bw, ej, bx, ay, ek, az, by, el, em, en, bz, eo, bA int32
	var ep, eq, n, er, es, et, eu, bB, bC, bD, bE, bF, aA, ev, aB, bG int32
	var ew, ex, ey, bH, ez, bI, eA, eB, h, aY, eC, bJ, bK, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, aC, eO, aD, aZ, bL, w, eP, eQ int32
	var q, bM, bN, bO, aE, bP, eR, eS, bQ, bR, eT, bS, eU, bT, eV, eW int32
	var A, aF, bU, eX, eY, eZ, e0, bV, e1, e2, bW, e, bX, bY, e3, bZ int32
	var e4, b0, e5, e6, Q, b1, b2, e7, e8, b3, e9, a0, fa, ae, b4, b5 int32
	var fb, fc, fd, b6, r, fe, b7, ff, b8, fg, fh, o, b9, ca, fi, cb int32
	var fj, cc, fk, fl, x, a1, cd, fm, a2, fn, af, ce, cf, fo, fp, fq int32
	var cg, s, fr, ch, fs, ci, ft, fu, R, cj, ck, fv, fw, a3, a4, cl int32
	var cm, cn, co, cp, ag, S, cq, cr, f, cs, ct, cu, cv, cw, cx, cy int32
	var cz, a5, fx, fy, fz, fA, cA, fB, cB, fC, cC, fD, fE, T, cD, cE int32
	var cF, U, cG, fF, fG, aG, cH, fH, cI, fI, fJ, aH, cJ, fK, cK, fL int32
	var cL, cM, cN, cO, aI, cP, fM, aJ, cQ, fN, fO, aK, cR, fP, cS, a6 int32
	var a7, fQ, cT, a8, fR, fS, g, cU, cV, a9, fT, cW, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, aL, B, f5, f6, t, cX, cY, cZ, aM int32
	var c0, f7, f8, c1, c2, u, v, f9, C, c3, ga, gb, ah, gc, gd, ai int32
	var c4, c5, c6, c7, c8, ge, c9, da, gf, gg, gh, gi, db, dc, dd, de int32
	var df, dg, dh, aN, di, dj, dk, ba, bb, bc, bd, be, aj, ak, al, am int32
	var an, dl, dm, D, E, F, G, dn, do, V, W, X, ao, bf, i, j int32
	var k, l, dp, dq, dr, ds, dt, aO, aP, aQ, aR, aS, du, dv, H, I int32
	var J, dw, dx, dy, Y, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var aT, ap, aq, ar, as, dK, bg, Z, aa, ab, ac, ad, dL, dM, K, L int32
	var N, O, dN, dO, dP, dQ, dR, dS, y, aU, dT, dU, dV, at int32
	var gj int64
	_, _, _ = d2, d8, gi
	bh = 0
	dW = m.G0
	c = dW - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bh
	dX = m.G1
	gj = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = gj
	if l3 == bh {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto b
	}
	if aV == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw + 125401
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aw+124823, c+16)
	a = m.M
b:
	dV = m.G1
	Fn12702(m, dV+106732, 682, dV+903)
	a = m.M
	at = 0
e:
	m.G0 = c + 96
	return at
u:
	if p != 0 {
		goto an
	}
	bo = m.G1
	Fn12702(m, bo+106732, 683, bo+903)
	a = m.M
	y = 0
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aU == 0 {
		at = y
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dT {
		at = y
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dU
	if dU != 0 {
		at = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	at = y
	goto e
ao:
	d9 = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	p = d9
	goto u
ap:
	if z == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
j:
	d3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[88])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bl == 0 {
		goto ao
	}
	d5 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	p = d5
	goto u
s:
	if l2 != 1 {
		goto am
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	d = av
	goto j
t:
	aX = 0
	dY = m.G1
	dZ = Fn12822(m, l3, l1+l2<<2, c+80, aX, c+76, l2, aV, dY+108023, aX)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dZ < aX {
		goto ap
	}
	if l2 != 0 {
		d = z
		goto j
	}
	if z != 0 {
		d = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au + 108023
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au + 125401
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, au+124823, c+48)
	a = m.M
	goto b
al:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bi + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aW
	goto t
an:
	ea = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[89])))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bq == 0 {
		goto as
	}
	ec = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, bp)
	a = m.M
	ax = ec
at:
	if ax != 0 {
		goto au
	}
	H = 683
	I = 0
	J = p
g:
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if dw <= 1073741823 {
		goto av
	}
	dx = 0
	aT = H
	ap = I
	aq = dx
	ar = 0
	as = dx
k:
	dK = m.G1
	Fn12702(m, dK+106732, aT, dK+903)
	a = m.M
	bg = 0
	if ap == bg {
		K = aq
		L = ar
		N = as
		O = bg
		goto l
	}
	Z = ap
	aa = aq
	ab = ar
	ac = as
	ad = bg
m:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		K = aa
		L = ab
		N = ac
		O = ad
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		K = aa
		L = ab
		N = ac
		O = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = aa
	L = ab
	N = ac
	O = ad
l:
	if N == 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto n
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if L == 0 {
		y = O
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dR {
		y = O
		goto f
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dS
	if dS != 0 {
		y = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = O
	goto f
as:
	ed = m.Env.PyObject_GetAttr(m, p, bp)
	a = m.M
	ax = ed
	goto at
v:
	aT = dF
	ap = dG
	aq = dJ
	ar = dI
	as = dH
	goto k
w:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	dF = dz
	dG = dA
	dH = dC
	dI = dD
	dJ = dE
	goto v
au:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b != 0 {
		goto aw
	}
	dq = 683
	dr = ax
	ds = 0
ax:
	dt = 0
	aO = dq
	aP = dr
	aQ = dt
	aR = ds
	aS = dt
ay:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		dF = aO
		dG = b
		dH = aQ
		dI = aR
		dJ = aS
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv == 0 {
		dz = aO
		dA = b
		dB = aP
		dC = aQ
		dD = aR
		dE = aS
		goto w
	}
	aT = aO
	ap = b
	aq = aS
	ar = aR
	as = aQ
	goto k
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ax
	ef = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[90])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bu == 0 {
		goto az
	}
	eh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	P = eh
aA:
	if P != 0 {
		goto aB
	}
	ao = 684
h:
	bf = 0
	i = ao
	j = bf
	k = bf
	l = bf
a:
	dp = m.G1
	Fn12702(m, dp+106732, i, dp+903)
	a = m.M
	Z = b
	aa = j
	ab = k
	ac = l
	ad = 0
	goto m
az:
	ei = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	P = ei
	goto aA
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	ej = m.G5
	if P != ej {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[97])))
	if bx <= ay {
		goto z
	}
	if ay <= bx>>1 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(el+ay<<2))) = az
i:
	ey = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[92])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bI == 0 {
		goto aE
	}
	eA = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	h = eA
aF:
	if h != 0 {
		goto aG
	}
	ao = 688
	goto h
aC:
	en = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[91])))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bA == 0 {
		goto aH
	}
	ep = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	n = ep
aI:
	if n != 0 {
		goto aJ
	}
	ao = 686
	goto h
z:
	em = m.Env.PyList_Append(m, b, az)
	a = m.M
	if em != -1 {
		goto i
	}
	ao = 685
	goto h
aH:
	eq = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	n = eq
	goto aI
aJ:
	er = m.G31
	if n == er {
		goto A
	}
	es = m.G30
	if n == es {
		goto A
	}
	et = m.G5
	if n != et {
		goto aK
	}
A:
	eu = m.G31
	bC = base.B2i32(n == eu)
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bC == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ev = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[101])))
	if bF <= aA {
		goto C
	}
	if aA <= bF>>1 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+aA<<2))) = aB
	goto i
aK:
	bB = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aL
	}
	H = 686
	I = b
	J = n
	goto g
C:
	ex = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if ex != -1 {
		goto i
	}
	ao = 687
	goto h
aE:
	eB = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	h = eB
	goto aF
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G17
	if aY != eC {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= 1073741823 {
		goto aO
	}
	w = h
p:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[94])))
	q = m.Env.PyUnicode_Concat(m, eQ, w)
	a = m.M
	if q != 0 {
		goto aP
	}
	dq = 688
	dr = w
	ds = 0
	goto ax
D:
	if 1073741823 < aZ {
		w = aD
		goto p
	}
	bL = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		w = aD
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = aD
	goto p
aN:
	eD = m.G36
	if aY != eD {
		goto aQ
	}
	eE = m.G36
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
	eG = m.T0[eF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aC = eG
E:
	if aC != 0 {
		goto aR
	}
	H = 688
	I = b
	J = h
	goto g
aO:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	aD = h
	aZ = bK
	goto D
aQ:
	eH = m.G35
	if aY == eH {
		eI = m.G35
		eJ = *(*int32)(unsafe.Add(a, uint32(eI)+44))
		eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aC = eK
		goto E
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[93])))
	eN = m.Env.PyObject_Format(m, h, eM)
	a = m.M
	aC = eN
	goto E
aR:
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = aC
	aZ = eO
	goto D
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO <= aE {
		goto G
	}
	if aE <= bO>>1 {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE + 1
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eR+aE<<2))) = q
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	eT = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[95])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bT == 0 {
		goto aU
	}
	eV = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	A = eV
aV:
	aF = 0
	if A != 0 {
		goto aW
	}
	bU = 0
	i = 689
	j = aF
	k = bU
	l = bU
	goto a
G:
	eS = m.Env.PyList_Append(m, b, q)
	a = m.M
	if eS != -1 {
		goto aT
	}
	H = 688
	I = b
	J = q
	goto g
aU:
	eW = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	A = eW
	goto aV
aW:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[96])))
	eZ = m.Env.PyObject_GetOptionalAttr(m, A, eY, c+80)
	a = m.M
	if eZ != 0 {
		goto aX
	}
	e0 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bV {
		goto aY
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bV + 1
aY:
	e2 = m.G5
	e = e2
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[90])))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto a0
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	Q = e5
a1:
	if Q != 0 {
		goto a2
	}
	i = 690
	j = aF
	k = 0
	l = e
	goto a
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bW != 0 {
		e = bW
		goto aZ
	}
	H = 689
	I = b
	J = A
	goto g
a0:
	e6 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	Q = e6
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	e7 = m.G5
	if e == e7 {
		goto K
	}
	e8 = m.G5
	if Q == e8 {
		goto K
	}
	b3 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[102])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[103])))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a0, fa)
	a = m.M
	if ae == 0 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		r = ae
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4 + 1
	r = ae
L:
	fe = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[104])))
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if b8 == 0 {
		goto a4
	}
	fg = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, r, b7)
	a = m.M
	o = fg
a5:
	if o != 0 {
		goto a6
	}
	df = 691
	dg = r
a7:
	dh = df
	aN = dg
	di = 0
a8:
	dj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	ba = dh
	bb = 0
	bc = o
	bd = 0
	be = di
a9:
	if bc == 0 {
		D = ba
		E = bb
		F = bd
		G = be
		goto q
	}
	aj = ba
	ak = bb
	al = bc
	am = bd
	an = be
N:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		D = aj
		E = ak
		F = am
		G = an
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		D = aj
		E = ak
		F = am
		G = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	D = aj
	E = ak
	F = am
	G = an
q:
	if G == 0 {
		V = D
		W = E
		X = F
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		V = D
		W = E
		X = F
		goto c
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		V = D
		W = E
		X = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	V = D
	W = E
	X = F
c:
	i = V
	j = W
	k = X
	l = e
	goto a
O:
	i = 691
	j = aF
	k = 0
	l = e
	goto a
P:
	df = 692
	dg = x
	goto a7
Q:
	aO = db
	aP = dc
	aQ = e
	aR = de
	aS = dd
	goto ay
d:
	f9 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[98])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c3 + 1
ba:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[99])))
	ah = m.Env.PyUnicode_Join(m, gb, b)
	a = m.M
	if ah != 0 {
		goto bb
	}
	db = 704
	dc = C
	dd = u
	de = v
	goto Q
R:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = base.B2i32(aI < cO) & base.B2i32(cO>>1 < aI)
	if cN == 0 {
		goto bc
	}
	fM = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[105])))
	if cP == 0 {
		goto bd
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= cQ {
		a7 = aJ
		goto S
	}
	cS = cQ
	a6 = aJ
be:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cS + 1
	a7 = a6
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fQ+aI<<2))) = a7
T:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
bf:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a8
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	g = m.Env.PyObject_VectorcallMethod(m, fS, c+80, int32(-2147483647), a8)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto U
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if g != 0 {
		goto bg
	}
	i = 698
	j = f
	k = a8
	l = e
	goto a
K:
	fB = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[90])))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cC == 0 {
		goto bh
	}
	fD = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, d, cB)
	a = m.M
	T = fD
bi:
	if T != 0 {
		goto bj
	}
	i = 700
	j = aF
	k = 0
	l = e
	goto a
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bk
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, b5, fc)
	a = m.M
	if fd == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b6 = Fn12705(m, a0)
	a = m.M
	if b6 == 0 {
		goto O
	}
	r = b6
	goto L
a4:
	fh = m.Env.PyObject_GetAttr(m, r, b7)
	a = m.M
	o = fh
	goto a5
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	fi = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[92])))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cc == 0 {
		goto bl
	}
	fk = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, d, cb)
	a = m.M
	x = fk
bm:
	if x != 0 {
		goto bn
	}
	a1 = 0
	aj = 692
	ak = a1
	al = o
	am = a1
	an = a1
	goto N
bl:
	fl = m.Env.PyObject_GetAttr(m, d, cb)
	a = m.M
	x = fl
	goto bm
bn:
	cd = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[107])))
	fn = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fm, a2, fn)
	a = m.M
	if af == 0 {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		s = af
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ce + 1
	s = af
W:
	fr = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[108])))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if ci == 0 {
		goto bp
	}
	ft = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, s, ch)
	a = m.M
	R = ft
bq:
	if R != 0 {
		goto br
	}
	dh = 692
	aN = x
	di = s
	goto a8
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bs
	}
	fo = m.G11
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cf, fp)
	a = m.M
	if fq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cg = Fn12705(m, a2)
	a = m.M
	if cg == 0 {
		goto P
	}
	s = cg
	goto W
bp:
	fu = m.Env.PyObject_GetAttr(m, s, ch)
	a = m.M
	R = fu
	goto bq
br:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = m.G43
	if fv == fw {
		goto bt
	}
	cp = c + 80 | 4
	ag = o
	S = 0
	cq = -2147483645
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	cr = 0
	f = Fn12691(m, ag, cp, cq, cr)
	a = m.M
	if S == cr {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	a5 = 0
	if f != 0 {
		goto bv
	}
	i = 691
	j = 0
	k = a5
	l = e
	goto a
bt:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cl + 1
bw:
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
bx:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	cp = c + 80
	ag = a3
	S = a4
	cq = 4
	goto bu
bv:
	fx = m.G31
	if f == fx {
		goto ac
	}
	fy = m.G30
	if f == fy {
		goto ac
	}
	fz = m.G5
	if f != fz {
		goto by
	}
ac:
	fA = m.G31
	cN = base.B2i32(f == fA)
	goto R
by:
	cA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cA {
		cN = cA
		goto R
	}
	i = 693
	j = f
	k = 0
	l = e
	goto a
bh:
	fE = m.Env.PyObject_GetAttr(m, d, cB)
	a = m.M
	T = fE
	goto bi
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = base.B2i32(U < cF) & base.B2i32(cF>>1 < U)
	fF = m.G5
	if T == fF {
		goto bz
	}
	fG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[109])))
	if cG == 0 {
		goto bA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+U<<2))) = aG
bC:
	cM = 0
	u = cM
	v = cM
	goto d
bD:
	i = 703
	j = cK
	k = 0
	l = e
	goto a
ae:
	u = cL
	v = 0
	goto d
bz:
	fJ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[97])))
	if cG == 0 {
		goto bE
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fK+U<<2))) = aH
	goto bC
bA:
	cI = 0
	fI = m.Env.PyList_Append(m, b, aG)
	a = m.M
	if fI != -1 {
		cL = cI
		goto ae
	}
	i = 701
	j = cI
	k = 0
	l = e
	goto a
bE:
	cK = 0
	fL = m.Env.PyList_Append(m, b, aH)
	a = m.M
	if fL == -1 {
		goto bD
	}
	cL = cK
	goto ae
bc:
	fO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[110])))
	if cP == 0 {
		goto bG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cR < 1073741824 {
		cS = cR
		a6 = aK
		goto be
	}
	a7 = aK
	goto S
bd:
	fN = m.Env.PyList_Append(m, b, aJ)
	a = m.M
	if fN != -1 {
		goto T
	}
	i = 694
	j = f
	k = a5
	l = e
	goto a
bG:
	fP = m.Env.PyList_Append(m, b, aK)
	a = m.M
	if fP != -1 {
		goto T
	}
	i = 696
	j = f
	k = a5
	l = e
	goto a
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fT = m.G17
	if a9 != fT {
		goto bH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		B = g
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
	B = g
af:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[111])))
	t = m.Env.PyUnicode_Concat(m, f6, B)
	a = m.M
	if t != 0 {
		goto bI
	}
	db = 699
	dc = B
	dd = f
	de = g
	goto Q
bH:
	fU = m.G36
	if a9 != fU {
		goto bJ
	}
	fV = m.G36
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+44))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aL = fX
ag:
	if aL != 0 {
		B = aL
		goto af
	}
	V = 699
	W = f
	X = g
	goto c
bJ:
	fY = m.G35
	if a9 == fY {
		fZ = m.G35
		f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
		f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aL = f1
		goto ag
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[93])))
	f4 = m.Env.PyObject_Format(m, g, f3)
	a = m.M
	aL = f4
	goto ag
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cZ <= aM {
		goto ai
	}
	if aM <= cZ>>1 {
		goto ai
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c0 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f7+aM<<2))) = t
bL:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		u = f
		v = g
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		u = f
		v = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = f
	v = g
	goto d
ai:
	f8 = m.Env.PyList_Append(m, b, t)
	a = m.M
	if f8 != -1 {
		goto bL
	}
	aj = 699
	ak = f
	al = t
	am = g
	an = 0
	goto N
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ah
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = C
	ai = m.Env.PyObject_VectorcallMethod(m, gd, c+80, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	if ai == 0 {
		V = 704
		W = u
		X = v
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ge = m.G17
	if c8 == ge {
		Z = b
		aa = u
		ab = v
		ac = e
		ad = ai
		goto m
	}
	c9 = m.G5
	if ai == c9 {
		Z = b
		aa = u
		ab = v
		ac = e
		ad = c9
		goto m
	}
	da = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 30862
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gf
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, da+30561, c)
	a = m.M
	ba = 704
	bb = u
	bc = ai
	bd = v
	be = 0
	goto a9
av:
	dy = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	Y = 0
	if dy != 0 {
		aT = H
		ap = I
		aq = Y
		ar = Y
		as = Y
		goto k
	}
	dz = H
	dA = I
	dB = J
	dC = Y
	dD = Y
	dE = Y
	goto w
}
func Fn13437(m *base.Module) int32 {
	a := m.M
	var be, b, af, c, L, bf, bg, bh, bi, bj, ag, h, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, ah, N, bt, bu, bv, bw, bx, ai, e, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, aj, bH, bI, bJ, bK, ak, O, bL, bM int32
	var bN, bO, bP, al, j, bQ, bR, bS, bT, bU, bV, bW, am, P, bX, bY int32
	var bZ, b0, b1, an, Q, b2, b3, b4, b5, b6, ao, r, b7, b8, b9, ca int32
	var cb, cc, ap, s, cd, ce, cf, cg, ch, ci, aq, t, cj, ck, cl, cm int32
	var cn, co, ar, R, cp, cq, cr, cs, ct, as, u, cu, cv, cw, cx, cy int32
	var cz, at, v, cA, cB, cC, cD, cE, cF, au, w, cG, cH, cI, cJ, cK int32
	var cL, av, x, cM, cN, cO, cP, cQ, cR, aw, y, cS, cT, cU, cV, cW int32
	var cX, ax, z, cY, cZ, c0, c1, c2, c3, ay, k, c4, c5, c6, c7, c8 int32
	var c9, da, az, S, db, dc, dd, de, df, aA, A, dg, dh, di, dj, dk int32
	var dl, aB, B, dm, dn, do, dp, dq, dr, aC, C, ds, dt, du, dv, dw int32
	var dx, aD, D, dy, dz, dA, dB, dC, dD, aE, E, dE, dF, dG, dH, dI int32
	var dJ, aF, l, dK, dL, dM, dN, dO, dP, dQ, aG, g, dR, dS, dT, dU int32
	var dV, aH, dW, dX, dY, dZ, aI, f, d0, d1, d2, d3, d4, d5, aJ, aK int32
	var d6, d7, d8, d9, aL, F, ea, eb, ec, ed, ee, ef, aM, T, eg, eh int32
	var ei, ej, ek, aN, G, el, em, en, eo, ep, eq, aO, U, er, es, et int32
	var eu, ev, aP, V, ew, ex, ey, ez, eA, aQ, W, eB, eC, eD, eE, eF int32
	var aR, X, eG, eH, eI, eJ, eK, aS, Y, eL, eM, eN, eO, eP, aT, Z int32
	var eQ, eR, eS, eT, eU, aU, H, eV, eW, eX, eY, eZ, e0, aV, I, e1 int32
	var e2, e3, e4, e5, e6, aW, J, e7, e8, e9, fa, fb, fc, aX, K, fd int32
	var fe, ff, fg, fh, fi, aY, n, fj, fk, fl, fm, fn, fo, fp, aZ, o int32
	var fq, fr, fs, ft, fu, fv, fw, a0, aa, fx, fy, fz, fA, fB, a1, i int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, a2, d, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, a3, a4, fU, fV, fW, fX, fY, a5, p, fZ, f0, f1 int32
	var f2, f3, f4, f5, a6, ab, f6, f7, f8, f9, ga, a7, q, gb, gc, gd int32
	var ge, gf, gg, a8, a9, ba, ad, bb, ae, bc, bd, ac int32
	var gh int64
	be = m.G0
	b = be - 272
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = af
		goto b
	}
	L = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[115])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	ag = Fn13462(m, b+204, b+208, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	ah = Fn13462(m, b+200, b+208, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125]))) = ah
	if ah == 0 {
		goto a
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	ai = Fn13462(m, b+196, b+208, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128]))) = ai
	if ai == 0 {
		goto a
	}
	e = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aj
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	ak = Fn13462(m, b+192, b+208, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = ak
	if ak == 0 {
		goto a
	}
	O = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[115])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	al = Fn13462(m, b+188, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141]))) = al
	if al == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	am = Fn13462(m, b+184, b+208, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	an = Fn13462(m, b+180, b+208, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[151]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	ao = Fn13462(m, b+176, b+208, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	ap = Fn13462(m, b+172, b+208, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	aq = Fn13462(m, b+168, b+208, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165])))
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	ar = Fn13462(m, b+164, b+208, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166]))) = ar
	if ar == 0 {
		goto a
	}
	R = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[168])))
	as = Fn13462(m, b+160, b+208, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	at = Fn13462(m, b+156, b+208, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	au = Fn13462(m, b+152, b+208, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[165])))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	av = Fn13462(m, b+148, b+208, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177]))) = av
	if av == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	aw = Fn13462(m, b+144, b+208, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	ax = Fn13462(m, b+140, b+208, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183]))) = ax
	if ax == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	ay = Fn13462(m, b+136, b+208, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[185]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	az = Fn13462(m, b+132, b+208, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	de = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	df = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
	aA = Fn13462(m, b+128, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[194]))) = aA
	if aA == 0 {
		goto a
	}
	A = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[158])))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[196])))
	aB = Fn13462(m, b+124, b+208, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199])))
	aC = Fn13462(m, b+120, b+208, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[200]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[165])))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	aD = Fn13462(m, b+116, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = aD
	if aD == 0 {
		goto a
	}
	D = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	aE = Fn13462(m, b+112, b+208, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	aF = Fn13462(m, b+108, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	aG = Fn13462(m, b+104, b+208, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214]))) = aG
	if aG == 0 {
		goto a
	}
	g = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dV
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	aI = Fn13462(m, b+100, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220]))) = aI
	if aI == 0 {
		goto a
	}
	f = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d5
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	aL = Fn13462(m, b+96, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	aM = Fn13462(m, b+92, b+208, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231]))) = aM
	if aM == 0 {
		goto a
	}
	T = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[233])))
	aN = Fn13462(m, b+88, b+208, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234]))) = aN
	if aN == 0 {
		goto a
	}
	G = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = em
	en = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237])))
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[238])))
	aO = Fn13462(m, b+84, b+208, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[239]))) = aO
	if aO == 0 {
		goto a
	}
	U = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[241])))
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
	aP = Fn13462(m, b+80, b+208, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[243]))) = aP
	if aP == 0 {
		goto a
	}
	V = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[245])))
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	aQ = Fn13462(m, b+76, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[247]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[249])))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[250])))
	aR = Fn13462(m, b+72, b+208, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[251]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[253])))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[254])))
	aS = Fn13462(m, b+68, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[255]))) = aS
	if aS == 0 {
		goto a
	}
	Y = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[221])))
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[257])))
	aT = Fn13462(m, b+64, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[258]))) = aT
	if aT == 0 {
		goto a
	}
	Z = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[260])))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[261])))
	aU = Fn13462(m, b+60, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[262]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	aV = Fn13462(m, b+56, b+208, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269])))
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[270])))
	aW = Fn13462(m, b+52, b+208, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[271]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	fc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[274])))
	aX = Fn13462(m, b+48, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275]))) = aX
	if aX == 0 {
		goto a
	}
	K = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[277])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278])))
	aY = Fn13462(m, b+44, b+208, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[279]))) = aY
	if aY == 0 {
		goto a
	}
	n = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	aZ = Fn13462(m, b+40, b+208, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[283]))) = aZ
	if aZ == 0 {
		goto a
	}
	o = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	fv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285])))
	fw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	a0 = Fn13462(m, b+36, b+208, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[289])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[290])))
	a1 = Fn13462(m, b+32, b+208, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[291]))) = a1
	if a1 == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	a2 = Fn13462(m, b+28, b+208, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296]))) = a2
	if a2 == 0 {
		goto a
	}
	d = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	a5 = Fn13462(m, b+24, b+208, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305]))) = a5
	if a5 == 0 {
		goto a
	}
	p = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	a6 = Fn13462(m, b+20, b+208, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310]))) = a6
	if a6 == 0 {
		goto a
	}
	ab = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[209])))
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[312])))
	a7 = Fn13462(m, b+16, b+208, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[313]))) = a7
	if a7 == 0 {
		goto a
	}
	q = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gb
	gh = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gh
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[317])))
	a8 = Fn13462(m, b+12, b+208, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[318]))) = a8
	if a8 == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		ac = 0
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	ad = 0
	if ba == ad {
		bd = ad
		goto c
	}
	ac = ad
b:
	m.G0 = b + 272
	return ac
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = bd
	goto b
a:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		ac = af
		goto b
	}
	ae = -1
	bc = bb + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		ac = ae
		goto b
	}
	bd = ae
	goto c
}
func Fn14002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eC, b, eD, aO, aP, bt, eE, eF, z, aq, eG, eH, eI, ar, bu int32
	var f, U, eJ, aQ, A, eK, bv, aR, as, eL, eM, eN, bw, bx, by, aS int32
	var bz, eO, B, g, h, eP, bA, eQ, bB, eR, eS, c, bC, eT, eU, bD int32
	var bE, at, bF, eV, bG, au, bH, bI, V, eW, eX, eY, eZ, bJ, bK, e0 int32
	var e1, e2, W, bL, X, bM, aT, aU, bN, bO, i, bP, bQ, aV, e3, aW int32
	var p, Y, bR, bS, bT, e4, bU, bV, e5, e6, e7, aX, e8, e9, Z, aa int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, C, D, aY, b6, b7, b8 int32
	var b9, aZ, ca, cb, a0, cc, cd, ce, cf, fa, ab, E, s, fb, cg, fc int32
	var fd, fe, ff, fg, a1, ch, ci, a2, fh, cj, a3, ck, fi, fj, a4, av int32
	var fk, a5, fl, ac, cl, cm, fm, fn, fo, cn, q, fp, co, fq, cp, fr int32
	var fs, n, N, cq, cr, ft, cs, fu, ct, fv, fw, O, fx, fy, a6, a7 int32
	var cu, cv, cw, cx, ad, P, cy, cz, d, cA, cB, cC, cD, cE, cF, a8 int32
	var cG, cH, fz, fA, cI, cJ, aw, cK, fB, cL, a9, cM, cN, ae, fC, fD int32
	var fE, fF, ba, cO, cP, fG, fH, fI, ax, cQ, bb, cR, cS, cT, bc, af int32
	var ag, cU, cV, j, ay, cW, cX, cY, fJ, bd, F, ah, cZ, fK, fL, c0 int32
	var c1, c2, c3, c4, k, o, c5, fM, fN, az, e, c6, c7, be, c8, fO int32
	var fP, c9, da, aA, db, fQ, dc, bf, dd, de, ai, fR, fS, fT, fU, bg int32
	var df, dg, fV, fW, fX, aB, dh, bh, di, bi, dj, dk, aj, ak, dl, dm int32
	var l, aC, dn, do, dp, fY, bj, t, al, dq, fZ, f0, dr, ds, dt, du int32
	var dv, u, v, dw, dx, aD, dy, dz, dA, aE, dB, dC, dD, aF, dE, dF int32
	var dG, aG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, G, r, H, dR int32
	var dS, dT, dU, dV, f1, dW, dX, f2, f3, f4, bk, bl, dY, dZ, d0, d1 int32
	var f5, d2, d3, f6, f7, f8, d4, d5, Q, R, S, T, bm, bn, bo, bp int32
	var bq, d6, am, I, J, an, K, L, aH, d7, aI, d8, d9, ea, eb, ec int32
	var ed, aJ, ee, ef, aK, eg, eh, aL, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, br, ao, w, aM, et, eu, ev, ew, x, y, ex, ey, aN int32
	var ez, eA, eB, ap int32
	var f9 int64
	_, _, _, _, _, _, _, _, _, _, _ = eI, eN, eZ, e2, e7, fF, fI, fU, fX, f4, f8
	bs = 0
	eC = m.G0
	b = eC - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	eD = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	if l3 == bs {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto a
	}
	if aO == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 25660
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 125401
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, as+124823, b+144)
	a = m.M
a:
	eB = m.G1
	Fn13916(m, eB+25622, 147, eB+1791)
	a = m.M
	ap = 0
e:
	m.G0 = b + 224
	return ap
Q:
	eP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[320])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bB == 0 {
		goto aA
	}
	eR = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, f, bA)
	a = m.M
	c = eR
aB:
	if c == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G21
	if bC == eT {
		goto aC
	}
	eU = m.G20
	if bC != eU {
		goto aD
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != 2 {
		V = bD
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bF {
		bG = bE
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bF + 1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = eV
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bH + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	aT = au
	aU = at
S:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	C = aT
	D = aU
p:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	if g == aY {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	aZ = 0
	if h == aZ {
		G = aZ
		r = C
		H = D
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		G = aZ
		r = C
		H = D
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	a0 = 0
	if cb == a0 {
		dO = a0
		dP = C
		dQ = D
		goto U
	}
	G = a0
	r = C
	H = D
b:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dR + 1
aG:
	ao = G
	w = r
	aM = H
aH:
	et = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	if w != 0 {
		goto aI
	}
	x = ao
	y = 0
g:
	if x == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto s
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aN == 0 {
		ap = y
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		ap = y
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		ap = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ap = y
	goto e
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = by + 1
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bz + 1
aL:
	eO = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	g = aS
	h = eO
	goto Q
aM:
	if z == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
t:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aQ = eJ
aN:
	A = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if A == 0 {
		goto aO
	}
	eK = m.G5
	if A != eK {
		goto aJ
	}
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bv != 0 {
		aQ = bv
		goto aN
	}
	aR = 0
	B = aR
	g = aR
	h = aR
	goto Q
O:
	if l2 != 1 {
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar
	f = ar
	goto t
P:
	eE = m.G1
	eF = Fn13962(m, l3, l1+l2<<2, b+200, b+196, l2, aO, eE+25660)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if eF < 0 {
		goto aM
	}
	if l2 != 0 {
		f = z
		goto t
	}
	if z != 0 {
		f = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq + 25660
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aq + 125401
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+124823, b+176)
	a = m.M
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	goto P
aA:
	eS = m.Env.PyObject_GetAttr(m, f, bA)
	a = m.M
	c = eS
	goto aB
h:
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	if aI == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aJ == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aK == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aL == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	if K == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	if L == 0 {
		goto B
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto B
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if J == 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eo {
		goto C
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ep
	if ep != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	es = m.G1
	Fn13916(m, es+25622, aH, es+1791)
	a = m.M
	br = 0
	if an == br {
		x = am
		y = br
		goto g
	}
	ao = am
	w = br
	aM = an
	goto aH
E:
	d6 = 0
	am = d6
	I = bm
	J = bn
	an = d6
	K = bo
	L = bp
	aH = bq
	goto h
c:
	bm = Q
	bn = R
	bo = 0
	bp = S
	bq = T
	goto E
i:
	d5 = 0
	Q = d5
	R = d5
	S = ab
	T = 150
	goto c
W:
	d4 = 0
	Q = d4
	R = d4
	S = ab
	T = 152
	goto c
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto Y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	f5 = Fn13970(m)
	a = m.M
	if f5 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	d2 = m.G1
	if F != 0 {
		goto aS
	}
	d3 = 30796
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2 + d3
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, d2+60307, b+80)
	a = m.M
aR:
	Q = F
	R = 0
	S = 0
	T = N
	goto c
F:
	dY = 0
	am = k
	I = bk
	J = bl
	an = o
	K = dY
	L = dY
	aH = be
	goto h
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto aa
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	dV = 0
	f1 = Fn13970(m)
	a = m.M
	if f1 != 0 {
		bk = dV
		bl = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	dW = m.G1
	if t != 0 {
		goto aU
	}
	dX = 30796
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW + dX
	f2 = m.G25
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, dW+60307, b+32)
	a = m.M
	bk = dV
	bl = t
	goto F
U:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = dO
	r = dP
	H = dQ
	goto b
d:
	cf = *(*int32)(unsafe.Add(a, uint32(U)+88))
	fa = m.G4
	ab = 0
	if cf == ab {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fa)))
	if E == s {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if cg&67108864 == 0 {
		goto aW
	}
	fc = Fn13994(m, E, s)
	a = m.M
	a4 = fc
ab:
	if a4 == 0 {
		goto i
	}
G:
	av = m.G1
	Fn13916(m, av+25622, 150, av+1791)
	a = m.M
	Fn13992(m, U, b+220, b+212, b+216)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[321])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[322])))
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a5, fl)
	a = m.M
	if ac == 0 {
		goto aX
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		q = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl + 1
	q = ac
ac:
	fp = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[323])))
	fq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cp == 0 {
		goto aY
	}
	fr = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, co)
	a = m.M
	n = fr
aZ:
	N = 152
	if n != 0 {
		goto a0
	}
	Q = 0
	R = q
	S = ab
	T = N
	goto c
ad:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ce
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto ad
j:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto ae
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aV
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	p = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == aV {
		bR = aV
		goto a1
	}
	Y = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		goto a2
	}
	bR = 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	e4 = Fn13970(m)
	a = m.M
	if e4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bU = m.G1
	if p != 0 {
		goto a4
	}
	bV = 30796
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU + bV
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, bU+60307, b+128)
	a = m.M
a3:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aX
	if p != 0 {
		Z = aX
		aa = aX
		goto ag
	}
	goto ad
a6:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bL + 1
a7:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		aT = X
		aU = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	aT = X
	aU = W
	goto S
R:
	if V < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	eW = m.G1
	eX = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, eW+124907, b+96)
	a = m.M
	goto j
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI == 2 {
		goto a6
	}
	V = bI
	goto R
a8:
	if V < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bJ = m.G1
	if V == 1 {
		goto a9
	}
	bK = 30796
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ + bK
	e0 = m.G25
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, bJ+60307, b+112)
	a = m.M
	goto j
a9:
	bK = 125401
	goto ba
bb:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		C = Y
		D = p
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		C = Y
		D = p
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = Y
	D = p
	goto p
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto ah
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bY
	if Z == bY {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b1
	if aa == b1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
a2:
	e8 = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	e9 = Fn13969(m, e8, 2)
	a = m.M
	if -1 < e9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Z = Y
	aa = i
	goto ag
a4:
	bV = 125401
	goto a5
aW:
	fd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto k
	}
	if -1 < cg {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if ff&1073741824 == 0 {
		goto k
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fg&64 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a1 == 0 {
		goto bc
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if ch < 1 {
		goto i
	}
	ci = ch
	a2 = a1 + 16
bd:
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fh == s {
		goto G
	}
	cj = ci + -1
	if cj == 0 {
		goto i
	}
	ci = cj
	a2 = a2 + 4
	goto bd
k:
	fj = m.Env.PyErr_GivenExceptionMatches(m, E, s)
	a = m.M
	a4 = fj
	goto ab
bc:
	a3 = E
be:
	if a3 == 0 {
		goto bf
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if ck != s {
		a3 = ck
		goto be
	}
	goto G
bf:
	fi = m.G14
	a4 = base.B2i32(s == fi)
	goto ab
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bg
	}
	fm = m.G11
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cm, fn)
	a = m.M
	if fo == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cn = Fn13918(m, a5)
	a = m.M
	if cn == 0 {
		goto W
	}
	q = cn
	goto ac
aY:
	fs = m.Env.PyObject_GetAttr(m, q, co)
	a = m.M
	n = fs
	goto aZ
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	ft = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[324])))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if ct == 0 {
		goto bh
	}
	fv = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, f, cs)
	a = m.M
	O = fv
bi:
	if O != 0 {
		goto bj
	}
	Q = n
	R = 0
	S = ab
	T = N
	goto c
bh:
	fw = m.Env.PyObject_GetAttr(m, f, cs)
	a = m.M
	O = fw
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fy = m.G43
	if fx == fy {
		goto bk
	}
	ad = n
	P = 0
	cy = b + 204
	cz = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	d = Fn13911(m, ad, cy, cz)
	a = m.M
	if P == 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto I
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	a8 = 0
	if d != 0 {
		goto bm
	}
	cG = 0
	Q = a8
	R = cG
	S = cG
	T = N
	goto c
bk:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cu {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu + 1
bn:
	cv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cv + 1
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	ad = a6
	P = a7
	cy = b + 200
	cz = 2
	goto bl
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G21
	if cH == fz {
		goto bp
	}
	fA = m.G20
	if cH != fA {
		goto bq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI != 2 {
		ae = cI
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		cL = cJ
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = fB
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cM <= 1073741823 {
		cS = aw
		cT = cM
		bc = a9
		goto an
	}
	af = aw
	ag = a9
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		k = af
		o = ag
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV == 0 {
		c2 = af
		c3 = ag
		c4 = d
		goto ap
	}
	k = af
	o = ag
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c5 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	az = 0
	e = m.Env.PyObject_VectorcallMethod(m, fN, b+200, int32(-2147483646), az)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	be = 153
	if e != 0 {
		goto bt
	}
	bk = az
	bl = 0
	goto F
ap:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	k = c2
	o = c3
	goto l
bu:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	F = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if F != 0 {
		goto bv
	}
	dZ = 0
	goto X
m:
	cW = 0
	bm = ay
	bn = cW
	bo = d
	bp = cW
	bq = N
	goto E
bq:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bu
	}
	ay = a8
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
	af = cS
	ag = bc
	goto ao
bw:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ + 1
bx:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cR {
		af = ax
		ag = bb
		goto ao
	}
	cS = ax
	cT = cR
	bc = bb
	goto an
am:
	if ae < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fC = m.G1
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, fC+124907, b+48)
	a = m.M
	ay = a8
	goto m
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cN == 2 {
		goto bw
	}
	ae = cN
	goto am
by:
	ba = 0
	if ae < ba {
		ay = ba
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cO = m.G1
	if ae == 1 {
		goto bz
	}
	cP = 30796
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fG = m.G25
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, cO+60307, b+64)
	a = m.M
	ay = ba
	goto m
bz:
	cP = 125401
	goto bA
bv:
	ah = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ah == 0 {
		dZ = 1
		goto X
	}
	cZ = 0
	fK = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fL = Fn13969(m, fK, 2)
	a = m.M
	if !(cZ <= fL) {
		bm = F
		bn = ah
		bo = cZ
		bp = j
		bq = N
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		k = F
		o = ah
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		k = F
		o = ah
		goto l
	}
	c2 = F
	c3 = ah
	c4 = j
	goto ap
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = m.G21
	if c8 == fO {
		goto bB
	}
	fP = m.G20
	if c8 != fP {
		goto bC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c9 != 2 {
		ai = c9
		goto as
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		dc = da
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = db + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = fQ
bD:
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dd <= 1073741823 {
		bi = bf
		dj = dd
		dk = aA
		goto at
	}
	aj = bf
	ak = aA
au:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		u = aj
		v = ak
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm == 0 {
		dt = aj
		du = ak
		dv = e
		goto av
	}
	u = aj
	v = ak
n:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aD == 0 {
		goto J
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dz
	if dz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dA
	aE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aE == dA {
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto K
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dC
	if dC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aF == dD {
		goto L
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dF
	if dF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dG = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = B
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dH
	if aG == dH {
		goto M
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto M
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto N
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if h == 0 {
		G = k
		r = u
		H = v
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		G = k
		r = u
		H = v
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		G = k
		r = u
		H = v
		goto b
	}
	dO = k
	dP = u
	dQ = v
	goto U
av:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	u = dt
	v = du
	goto n
bE:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto ax
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fY)+112))
	t = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if t != 0 {
		goto bF
	}
	dS = 0
	goto Z
o:
	dn = 0
	am = k
	I = aC
	J = dn
	an = o
	K = e
	L = dn
	aH = be
	goto h
bC:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bE
	}
	aC = az
	goto o
at:
	*(*int32)(unsafe.Add(a, uint32(bi))) = dj + 1
	aj = bi
	ak = dk
	goto au
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh + 1
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= di {
		aj = bh
		ak = aB
		goto au
	}
	bi = bh
	dj = di
	dk = aB
	goto at
as:
	if ai < 3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = m.G1
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+124907, b)
	a = m.M
	aC = az
	goto o
bB:
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de == 2 {
		goto bG
	}
	ai = de
	goto as
bI:
	bg = 0
	if ai < bg {
		aC = bg
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	df = m.G1
	if ai == 1 {
		goto bJ
	}
	dg = 30796
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df + dg
	fV = m.G25
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, df+60307, b+16)
	a = m.M
	aC = bg
	goto o
bJ:
	dg = 125401
	goto bK
bF:
	al = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if al == 0 {
		dS = 1
		goto Z
	}
	dq = 0
	fZ = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	f0 = Fn13969(m, fZ, 2)
	a = m.M
	if f0 < dq {
		am = k
		I = al
		J = t
		an = o
		K = dq
		L = l
		aH = be
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dr {
		u = al
		v = t
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		u = al
		v = t
		goto n
	}
	dt = al
	du = t
	dv = l
	goto av
aU:
	dX = 125401
	goto aV
aS:
	d3 = 125401
	goto aT
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		x = ao
		y = w
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		x = ao
		y = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = ao
	y = w
	goto g
}
