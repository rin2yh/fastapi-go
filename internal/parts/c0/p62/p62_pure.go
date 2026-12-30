//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p61"
	"unsafe"
)

func Fn717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19730
	d7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bo = B + 6331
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
	bq = B + 30434
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, B+123345, b)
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
	Fn388(m, bv+19711, 2733, bv+2422)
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
	Fn388(m, dE+19711, g, dE+2422)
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
	dR = Fn524(m, l3, l1+l2<<2, b+80, aw, b+64, l2, as, dQ+19730, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 19730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 123923
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+123345, b+32)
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
	bo = B + 7301
	goto aw
ax:
	bp = 1
	goto ay
az:
	bq = B + 123923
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
	Fn388(m, dA+19711, t, dA+2422)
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
	dv = Fn399(m, U, dt, du)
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
	dc = Fn399(m, S, da, db)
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
	Fn388(m, c4+19711, aO, c4+2422)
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
	bJ = Fn595(m, A, es)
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
	bP = Fn410(m, aD)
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
	b7 = Fn399(m, N, b4, b5)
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
	bV = Fn410(m, aE)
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
	bZ = Fn410(m, aF)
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
	cm = Fn630(m, l, f)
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
	cr = Fn410(m, aJ)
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
	cC = Fn410(m, aK)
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
	cV = Fn399(m, Q, cS, cT)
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
	do = Fn410(m, aS)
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
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30434
	d6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bb = Q + 6331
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
	d9 = m.Env.PyErr_Format(m, d8, Q+123345, b)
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
	Fn388(m, dW+4681, 2880, dW+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 30434
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, al+123345, b+32)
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
	bL = Fn399(m, V, bI, bJ)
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
	Fn388(m, dw+4681, E, dw+2422)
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
	dZ = Fn524(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, dY+4700, au)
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
	bb = Q + 7301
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
	bi = Fn410(m, az)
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
	bD = Fn410(m, aB)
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
	cA = Fn423(m, e6)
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
	cE = Fn423(m, fb)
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
	cM = Fn423(m, fj)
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
	cQ = Fn423(m, fo)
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
	c9 = Fn423(m, fz)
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
	dj = Fn423(m, fH)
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
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3450(m, l0)
	a = m.M
	goto h
a:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if e1 == 0 {
		goto c
	}
	dE = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, dE+18516, e, dE+1025)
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
	Fn3634(m, g, b+160, b+164, b+168)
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[28])))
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
	eq = Fn3633(m, t, s)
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
	Fn3437(m, cf+18483, 199, cf+1025)
	a = m.M
	Fn3634(m, l1, b+156, b+148, b+152)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ch + 23654
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ch+76954, b)
	a = m.M
R:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	Fn3665(m, H, b+132, b+128, b+124)
	a = m.M
	Fn3634(m, H, b+144, b+140, b+136)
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
	Fn3640(m, H, eN, eO, eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3467(m, H, eQ, eR, eS)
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
	en = m.Env.PyErr_Format(m, em, ek+76954, b+48)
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
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd + 53017
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, bd+76954, b+64)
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
	m.Env.PyErr_SetString(m, dL, dJ+78268)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 92720
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, aX+76954, b+32)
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
		b5 = dT + 8860
		goto T
	}
	dU = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if a0 == 0 {
		b5 = dU + 23047
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	dV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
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
	a4 = Fn3655(m, l0, x, b+172)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj + 61287
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, bj+76954, b+80)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[30])))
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
	bD = Fn3655(m, l0, y, b+172)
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
	bk = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[31])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[32])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci + 86161
		eD = m.G4
		eE = *(*int32)(unsafe.Add(a, uint32(eD)))
		eF = m.Env.PyErr_Format(m, eE, ci+123566, b+16)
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
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[28])))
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
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5508(m, aA)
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
	Fn5697(m)
	a = m.M
	Fn5495(m, en+67846, a4, en+1056)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[33])))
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
	d7 = Fn5696(m, l0, T, b+28)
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
	Fn5525(m, fA, fB, fC, fD)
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
	Fn5495(m, dq+67700, R, dq+1056)
	a = m.M
	Fn5671(m, l1, b+16, b+20, b+24)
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
	dx = Fn5696(m, l0, S, b+28)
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
	Fn5460(m, fb)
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
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[34])))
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
	ab = Fn5487(m, N, aE, aF)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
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
	H = Fn5487(m, ak, b0, b1)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[36])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[37])))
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
	aa = Fn5487(m, al, co, cn)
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
	cv = Fn5696(m, l0, aa, b+28)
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
	m.Env.PyErr_SetString(m, ex, ev+78268)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bB
	goto a
a2:
	a9 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	eA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	X = Fn5482(m, ez, b+4, 1, eA, 2)
	a = m.M
	if X == 0 {
		e = l0
		f = l1
		d = b
		g = 275
		goto a
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[38])))
	G = Fn5483(m, X, eC)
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
	eD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[41])))
	ba = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[42])))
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
	bb = Fn5498(m, ba)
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
	Fn5518(m, l0+16)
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
	cS = Fn5696(m, l0, ac, b+28)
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[43])))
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
	db = Fn5696(m, l0, ae, b+28)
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
	fm = m.Env.Py_EnterRecursiveCall(m, fl+19374)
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
	m.Env.PyErr_SetString(m, fq, fo+55649)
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
	fI = m.Env.Py_EnterRecursiveCall(m, fH+19374)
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
	m.Env.PyErr_SetString(m, fM, fK+55649)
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
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, eg, b, bq, ad, br, aG, bs, aH, bt, aI, bu, eh, ei, aJ, bv int32
	var aK, bw, aL, bx, ae, ej, ek, el, em, en, by, bz, aM, aN, eo, aO int32
	var aP, w, x, ep, eq, er, es, bA, et, eu, aQ, G, u, ev, aR, v int32
	var ew, bB, aS, bC, aT, bD, ex, y, l, n, ey, bE, ez, bF, eA, eB int32
	var f, bG, bH, eC, aU, eD, H, bI, bJ, eE, eF, eG, aV, I, eH, eI int32
	var c, bK, bL, bM, bN, bO, bP, bQ, bR, eJ, eK, bS, bT, af, bU, eL int32
	var bV, ag, bW, bX, J, eM, eN, eO, eP, bY, bZ, eQ, eR, eS, K, b0 int32
	var L, b1, aW, aX, b2, b3, g, b4, b5, aY, eT, aZ, z, N, b6, b7 int32
	var b8, eU, b9, ca, eV, eW, eX, eY, eZ, cb, cc, h, i, a0, cd, ce int32
	var cf, cg, ch, ci, e0, e1, e2, e3, cj, ck, a1, cl, cm, cn, co, O int32
	var cp, cq, ah, cr, cs, ai, ct, cu, r, a2, cv, A, cw, B, cx, o int32
	var d, cy, e4, a3, e5, P, cz, cA, e6, e7, e8, cB, e, e9, fa, fb int32
	var fc, cC, fd, cD, a4, cE, a5, a6, cF, cG, a7, cH, fe, Q, cI, a8 int32
	var a9, cJ, ff, cK, ba, C, fg, fh, fi, aj, bb, cL, bc, cM, fj, cN int32
	var bd, cO, fk, cP, R, be, fl, ak, cQ, cR, fm, fn, al, cS, cT, cU int32
	var cV, cW, cX, bf, cY, p, cZ, c0, fo, bg, fp, S, c1, c2, fq, fr int32
	var fs, c3, j, ft, c4, fu, c5, fv, fw, D, fx, fy, bh, bi, c6, c7 int32
	var c8, c9, T, E, da, db, U, dc, dd, de, df, dg, dh, V, di, dj int32
	var dk, k, W, am, dl, dm, dn, q, do, fz, dp, dq, dr, bj, ds, X int32
	var dt, bk, du, Y, Z, dv, dw, dx, dy, an, dz, dA, dB, dC, dD, dE int32
	var F, ao, ap, fA, fB, aq, dF, dG, dH, dI, dJ, dK, bl, ar, dL, as int32
	var dM, dN, dO, dP, dQ, dR, dS, at, bm, aa, au, dT, dU, av, dV, dW int32
	var aw, dX, dY, dZ, fC, ax, ay, bn, bo, d0, s, t, d1, d2, az, d3 int32
	var d4, aA, d5, d6, aB, d7, d8, ab, aC, fD, fE, fF, aD, d9, ea, aE int32
	var eb, ec, aF, ed, ee, ef, ac int32
	var fG, fH int64
	_, _, _, _, _, _, _ = el, eP, eS, eX, fn, fB, fF
	bp = 0
	eg = m.G0
	b = eg - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bq = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fH
	if l3 == bp {
		goto U
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto h
	}
	if ad == 0 {
		goto U
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae + 30434
	ej = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ae+123345, b+48)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto n
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eb {
		goto n
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec
	if ec != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	ef = m.G1
	Fn8197(m, ef+55384, 47, ef+2113)
	a = m.M
	ac = 0
j:
	m.G0 = b + 176
	return ac
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 30434
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aC+123345, b+80)
	a = m.M
	goto h
aC:
	ab = x + 2
	goto d
aD:
	ab = x + 3
	goto d
aE:
	ab = l2 + aN
	goto d
k:
	et = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aR = ev
aF:
	v = *(*int32)(unsafe.Add(a, uint32(aR)))
	if v == 0 {
		goto aG
	}
	ew = m.G5
	if v != ew {
		goto aH
	}
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bB != 0 {
		aR = bB
		goto aF
	}
	aS = 0
	y = aS
	l = aS
	n = aS
aI:
	ey = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[46])))
	ez = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bF == 0 {
		goto aJ
	}
	eA = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aQ, bE)
	a = m.M
	f = eA
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	if f == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aL:
	bH = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[47])))
	aU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[48])))
	eD = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aU, eD)
	a = m.M
	if H == 0 {
		goto aM
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	I = H
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	c = m.Env.PyObject_VectorcallMethod(m, eI, b+128, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto Y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto Z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	if c == bQ {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = m.G21
	if bR == eJ {
		goto aP
	}
	eK = m.G20
	if bR != eK {
		goto aQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 2 {
		J = bS
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		bV = bT
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = eL
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ag
	aW = ag
	aX = af
ab:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ac
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	h = aW
	i = aX
p:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	if l == a0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	e0 = m.G31
	if h == e0 {
		goto ad
	}
	e1 = m.G30
	if h == e1 {
		goto ad
	}
	e2 = m.G5
	if h != e2 {
		goto aT
	}
ad:
	e3 = m.G31
	ck = base.B2i32(h == e3)
aU:
	if ck == 0 {
		goto aV
	}
	a1 = 0
	Fn8230(m, i, a1, a1, a1)
	a = m.M
	at = h
	bm = 58
	aa = i
ae:
	au = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if au == 0 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dT {
		goto t
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dU
	if dU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == 0 {
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		goto u
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dW
	if dW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aw == 0 {
		goto v
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dX {
		goto v
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY
	if dY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	dZ = m.G1
	Fn8197(m, dZ+55384, bm, dZ+2113)
	a = m.M
	if aa != 0 {
		goto aW
	}
	s = 0
	t = at
l:
	if t == 0 {
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto w
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		goto x
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB == 0 {
		ac = s
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		ac = s
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		ac = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = s
	goto j
af:
	by = 3
	bz = l2 & by
	if bz == by {
		aP = l2
		goto aX
	}
	aM = b + 112 + l2<<2
	aN = 0
aY:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if eo == 0 {
		goto aE
	}
	aO = aN + 1
	if bz^aO != 3 {
		aM = aM + 4
		aN = aO
		goto aY
	}
	aP = l2 + aO
aX:
	if uint32(l2) < 3 {
		goto k
	}
	w = b + 112 + aP<<2
	x = aP
aZ:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if ep == 0 {
		ab = x
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if eq != 0 {
		goto a0
	}
	ab = x + 1
	goto d
az:
	em = m.G1
	en = Fn8286(m, l3, br, b+128, b+112, l2, ad, em+55451)
	a = m.M
	if en < 0 {
		goto h
	}
	goto af
U:
	if l2 != 3 {
		goto aB
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bx {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bx + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	goto k
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bu {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	eh = m.G1
	ei = Fn8286(m, l3, br, b+128, b+112, l2, ad, eh+55451)
	a = m.M
	if ei < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto af
W:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	goto V
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	goto W
a0:
	er = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if er == 0 {
		goto aC
	}
	es = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if es == 0 {
		goto aD
	}
	bA = x + 4
	if bA != 3 {
		w = w + 16
		x = bA
		goto aZ
	}
	goto k
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
a7:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bD {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bD + 1
a8:
	ex = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	y = v
	l = aT
	n = ex
	goto aI
aJ:
	eB = m.Env.PyObject_GetAttr(m, aQ, bE)
	a = m.M
	f = eB
	goto aK
ag:
	if 1073741823 < bn {
		s = ax
		t = ay
		goto l
	}
	d0 = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = d0
	if d0 != 0 {
		s = ax
		t = ay
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	s = ax
	t = ay
	goto l
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ai == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	r = *(*int32)(unsafe.Add(a, uint32(u)+88))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	if r != 0 {
		goto a9
	}
	cv = 0
	o = cv
	d = cv
A:
	cy = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[50])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a3, e5)
	a = m.M
	if P == 0 {
		goto ba
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		e = P
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cz + 1
	e = P
ah:
	if d == e {
		ak = 1
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto C
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fb&64 == 0 {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if -1 < cC {
		goto ai
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fd&64 == 0 {
		goto ai
	}
	cD = 1
	if d == e {
		Q = cD
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a4 == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cE {
		goto bc
	}
	cI = 0
bd:
	ak = cI
B:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aj
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	if r == 0 {
		goto ak
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if fm == o {
		goto ak
	}
	fn = m.Env.PyException_SetTraceback(m, r, o)
	a = m.M
ak:
	al = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = r
	if al == 0 {
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto D
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto E
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	if ak != 0 {
		goto be
	}
	ar = 53
G:
	dL = *(*int32)(unsafe.Add(a, uint32(u)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = y
	if as == 0 {
		goto H
	}
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dM {
		goto H
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto I
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	dQ = 0
	if n == dQ {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	at = 0
	bm = ar
	aa = dQ
	goto ae
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ah == 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
aM:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto al
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bJ, eF)
	a = m.M
	if eG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	O = f
	goto K
al:
	aV = Fn8199(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	if aV == 0 {
		O = f
		goto K
	}
	I = aV
	goto aO
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
m:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto b
aQ:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto an
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aY
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	z = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	if z == aY {
		b6 = aY
		goto bg
	}
	N = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	if N != 0 {
		goto bh
	}
	b6 = 1
bg:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto ao
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	eU = Fn8299(m)
	a = m.M
	if eU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if z != 0 {
		goto bi
	}
	ca = 30434
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	eV = m.G25
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, b9+59554, b+32)
	a = m.M
	goto b
bk:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
bl:
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		aW = L
		aX = K
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	aW = L
	aX = K
	goto ab
aa:
	if J < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eM = m.G1
	eN = m.G25
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, eM+123429, b)
	a = m.M
	goto m
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 2 {
		goto bk
	}
	J = bX
	goto aa
bm:
	if J < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bY = m.G1
	if J != 0 {
		goto bn
	}
	bZ = 30434
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bZ
	eQ = m.G25
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, bY+59554, b+16)
	a = m.M
	goto m
bn:
	bZ = 123923
	goto bo
bh:
	eY = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eZ = Fn8300(m, eY)
	a = m.M
	if eZ < 0 {
		O = g
		goto K
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		h = N
		i = z
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		h = N
		i = z
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = N
	i = z
	goto p
bi:
	ca = 123923
	goto bj
aT:
	cj = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cj {
		ck = cj
		goto aU
	}
	at = h
	bm = 57
	aa = i
	goto ae
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(cl <= 1073741823) {
		s = i
		t = h
		goto l
	}
	cm = cl + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	ax = i
	ay = h
	bn = cm
	bo = i
	goto ag
a9:
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cw {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cw + 1
bp:
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	if B == 0 {
		o = 0
		d = A
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		o = B
		d = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cx + 1
	o = B
	d = A
	goto A
ba:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ap
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cA, e7)
	a = m.M
	if e8 != 0 {
		goto bq
	}
	ar = 54
	goto G
ap:
	cB = Fn8199(m, a3)
	a = m.M
	if cB != 0 {
		e = cB
		goto ah
	}
	ar = 54
	goto G
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
C:
	fl = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ak = fl
	goto B
ai:
	if cC&67108864 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= a8 {
		goto br
	}
	be = 0
aq:
	ak = be
	goto B
e:
	cI = Q
	goto bd
bb:
	a7 = d
bs:
	if a7 == 0 {
		goto bt
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cH != e {
		a7 = cH
		goto bs
	}
	Q = cD
	goto e
bc:
	a5 = a4 + 16
	a6 = cE + -1
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cG = base.B2i32(cF == e)
	if cF == e {
		Q = cG
		goto e
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bu
	}
	Q = cG
	goto e
bt:
	fe = m.G14
	Q = base.B2i32(e == fe)
	goto e
br:
	a9 = e + 16
	cJ = a8
bv:
	ff = *(*int32)(unsafe.Add(a, uint32(a9)))
	if d == ff {
		goto bw
	}
	cK = cJ + -1
	if cK != 0 {
		a9 = a9 + 4
		cJ = cK
		goto bv
	}
	ba = 0
bx:
	C = *(*int32)(unsafe.Add(a, uint32(e+16+ba<<2)))
	fg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+84))
	if -1 < fh {
		goto f
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if fi&64 == 0 {
		goto f
	}
	aj = 1
	if d == C {
		R = aj
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bb == 0 {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if cL < 1 {
		goto f
	}
	bc = bb + 16
	cM = cL
bz:
	fj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fj == C {
		R = aj
		goto g
	}
	cN = cM + -1
	if cN == 0 {
		goto f
	}
	bc = bc + 4
	cM = cN
	goto bz
bw:
	be = 1
	goto aq
g:
	be = R
	goto aq
bA:
	R = 0
	goto g
f:
	cP = ba + 1
	if cP != a8 {
		ba = cP
		goto bx
	}
	goto bA
by:
	bd = d
bB:
	if bd == 0 {
		goto bC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if cO != C {
		bd = cO
		goto bB
	}
	R = aj
	goto g
bC:
	fk = m.G14
	if C == fk {
		R = aj
		goto g
	}
	goto f
be:
	cY = m.G1
	Fn8197(m, cY+55384, 53, cY+2113)
	a = m.M
	Fn8289(m, u, b+168, b+164, b+172)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cZ + 1
bD:
	c0 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[47])))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[51])))
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bg, fp)
	a = m.M
	if S == 0 {
		goto bE
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		j = S
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c1 + 1
	j = S
ar:
	ft = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[52])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if c5 == 0 {
		goto bF
	}
	fv = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, p, c4)
	a = m.M
	D = fv
bG:
	if D == 0 {
		k = j
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fy = m.G43
	if fx == fy {
		goto bH
	}
	T = j
	E = 0
	da = -2147483647
	db = b + 132
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	U = Fn8195(m, T, db, da)
	a = m.M
	if E == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto as
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto at
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
at:
	V = 0
	if U == V {
		k = V
		goto c
	}
	di = 0
	Fn8230(m, U, di, di, p)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dj {
		k = V
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dk
	if dk != 0 {
		k = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	k = V
c:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	if k == am {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	if q == do {
		goto bJ
	}
	fz = m.G5
	if q != fz {
		goto bK
	}
bJ:
	dp = 0
	if q == dp {
		goto N
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto N
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	du = 0
	Y = du
	Z = du
	dv = dp
bL:
	Fn8289(m, W, b+160, b+156, b+152)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	dy = *(*int32)(unsafe.Add(a, uint32(W)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dv
	if an == 0 {
		goto O
	}
	dz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if Z == 0 {
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	if Y == 0 {
		goto Q
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dD {
		goto Q
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dE
	if dE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto av
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if fA == F {
		goto av
	}
	fB = m.Env.PyException_SetTraceback(m, ap, F)
	a = m.M
av:
	aq = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = ap
	if aq == 0 {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG
	if dG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	if ao == 0 {
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
S:
	if F == 0 {
		goto T
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		goto T
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	ar = 55
	goto G
bE:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aw
	}
	fq = m.G11
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, c2, fr)
	a = m.M
	if fs != 0 {
		goto bM
	}
	k = 0
	goto c
aw:
	c3 = Fn8199(m, bg)
	a = m.M
	if c3 != 0 {
		j = c3
		goto ar
	}
	k = 0
	goto c
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bF:
	fw = m.Env.PyObject_GetAttr(m, p, c4)
	a = m.M
	D = fw
	goto bG
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c6 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c6 + 1
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c7 + 1
bO:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto ax
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	T = bh
	E = bi
	da = 2
	db = b + 128
	goto bI
bK:
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ds {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ds + 1
bP:
	X = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if X != 0 {
		goto bQ
	}
	bk = 0
ay:
	Y = bk
	Z = bj
	dv = q
	goto bL
bQ:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		bk = X
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dt + 1
	bk = X
	goto ay
aW:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	ax = 0
	ay = at
	bn = fC
	bo = aa
	goto ag
}
func Fn10738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, w, p, q, x, r, y, W, X, z, Y, A, Z, B int32
	var d, aa, s, ab, t, C, u, D, ac, E, ad, F, e, ae, af, ag int32
	var f, ah, ai, g, h, G, H, i, I, J, j, K, L, N, k, aj int32
	var ak, al, l, O, P, n, Q, R, o, S, T, U, c int32
	var am, an int64
	_, _ = ag, al
	v = 0
	V = m.G0
	b = V - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	w = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == v {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30434
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, e+123345, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn10638(m, U+48826, 88, U+1175)
	a = m.M
	c = 0
b:
	m.G0 = b + 96
	return c
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+123345, b+32)
	a = m.M
	goto d
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = Fn10739(m, ah, ai, f)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		c = g
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		c = g
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		c = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = g
	goto b
i:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	ac = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < E {
		goto q
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = E + 1
q:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
	goto c
j:
	W = m.G1
	X = Fn10726(m, l3, l1+l2<<2, b+64, b+80, l2, p, W+48936)
	a = m.M
	if X < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z != 0 {
		d = z
		goto r
	}
	Y = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < A {
		goto s
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = A + 1
s:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	d = B
r:
	if 1 < uint32(l2) {
		f = d
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aa == 0 {
		N = l2
		goto l
	}
	s = l2 + 1
	if s == 2 {
		f = d
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+80+s<<2)))
	if ab == 0 {
		N = s
		goto l
	}
	f = d
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	goto j
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
}
func Fn10752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fV = *(*int64)(unsafe.Add(a, uint32(dI)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 12160
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad + 123923
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ad+123345, c)
	a = m.M
b:
	dG = m.G1
	Fn10638(m, dG+12137, 141, dG+1175)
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
	Fn10638(m, dD+12137, d, dD+1175)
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
	aL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[56])))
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
	dK = Fn10726(m, l3, l1+l2<<2, c+56, c+52, l2, ao, dJ+12160)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab + 12160
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab + 123923
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ab+123345, c+32)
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
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[57])))
	aq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[58])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[59])))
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
	aS = Fn10640(m, aq)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5
	a2 = 143
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn10641(m, d7, c+60, -2147483647)
	a = m.M
	if P == a1 {
		d = a2
		goto a
	}
	a3 = 0
	Fn10670(m, P, a3, a3)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[56])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[60])))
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
	bc = Fn10640(m, ar)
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
	bp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61])))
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
	eq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[57])))
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[67])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[68])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[63])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[61])))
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
	bw = Fn10640(m, as)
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
	bB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[62])))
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
	w = Fn10641(m, S, bP, bQ)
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
	bW = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[62])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[69])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[57])))
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[67])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[70])))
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
	cc = Fn10640(m, av)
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
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[62])))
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
	ae = Fn10641(m, U, cn, co)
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
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[69])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[62])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[57])))
	ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[64])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[65])))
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
	x = Fn10641(m, W, c2, c3)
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
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[63])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[71])))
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
	cU = Fn10640(m, ay)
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
	dk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[60])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[72])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[57])))
	aC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[58])))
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
	dh = Fn10640(m, aC)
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
	do = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[56])))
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
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, eq, b, er, aJ, aK, bh, es, et, F, am, eu, ev, ew, an, bi int32
	var c, ex, aL, bj, ey, ez, q, eA, aM, bk, eB, eC, w, ao, aN, eD int32
	var eE, P, bl, bm, ap, eF, eG, eH, bn, bo, eI, eJ, r, bp, bq, br int32
	var bs, bt, bu, bv, bw, aq, eK, eL, bx, eM, aO, eN, d, x, eO, aP int32
	var G, eP, by, aQ, bz, aR, bA, eQ, H, k, n, eR, bB, eS, bC, eT int32
	var eU, s, bD, bE, eV, eW, t, bF, aS, bG, bH, bI, bJ, bK, eX, eY int32
	var bL, bM, bN, bO, bP, bQ, bR, f, K, bS, eZ, ar, e0, bT, e1, e2 int32
	var h, bU, e3, e4, e5, bV, bW, e6, bX, bY, e7, e8, e9, bZ, fa, b0 int32
	var b1, fb, fc, fd, fe, i, b2, aT, ff, b3, Q, fg, R, b4, b5, fh int32
	var fi, y, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, fj, fk, cg, as int32
	var ch, ci, cj, fl, ck, fm, fn, j, aU, cl, fo, cm, fp, cn, fq, fr int32
	var L, fs, ft, S, co, cp, cq, cr, cs, ct, cu, cv, cw, T, U, cx int32
	var cy, cz, cA, cB, cC, aV, cD, aW, cE, fu, fv, fw, fx, fy, cF, aX int32
	var cG, at, aY, aZ, cH, au, a0, av, aw, cI, I, J, cJ, cK, z, o int32
	var p, A, B, cL, cM, N, cN, V, cO, u, e, cP, fz, a1, fA, W int32
	var cQ, cR, fB, fC, fD, cS, g, fE, fF, fG, fH, cT, fI, cU, a2, cV int32
	var a3, a4, cW, cX, a5, cY, fJ, X, cZ, a6, a7, c0, fK, c1, a8, O int32
	var fL, fM, fN, ax, a9, c2, ba, c3, fO, c4, bb, c5, fP, c6, Y, bc int32
	var fQ, ay, c7, c8, fR, fS, az, c9, da, db, dc, dd, de, aA, aB, df int32
	var dg, dh, di, aC, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aD, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, v, l, dC, fT, fU, dD, dE, fV int32
	var fW, dF, aE, dG, dH, dI, dJ, fX, fY, fZ, f0, dK, dL, dM, dN, bd int32
	var f1, f2, aF, dO, dP, dQ, dR, dS, be, f3, f4, aG, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, Z, aa, d1, bf, d2, d3, d4, d5, d6, C, ab, D int32
	var ac, ad, ae, E, af, aH, d7, d8, d9, ea, eb, ec, ed, ee, ef, ag int32
	var ah, ai, aj, ak, eg, eh, ei, ej, ek, el, em, en, aI, eo, ep, al int32
	var f5 int64
	_, _, _, _ = ew, eH, fy, fS
	bg = 0
	eq = m.G0
	b = eq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	er = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f5
	if l3 == bg {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 88870
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 123923
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ap+123345, b+16)
	a = m.M
d:
	d2 = m.G1
	Fn11106(m, d2+88841, 757, d2+2272)
	a = m.M
	al = 0
j:
	m.G0 = b + 96
	return al
R:
	if ag == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		al = ah
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		al = ah
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		al = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = ah
	goto j
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if D == 0 {
		goto v
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto v
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if E == 0 {
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ef = m.G1
	Fn11106(m, ef+88841, ae, ef+2272)
	a = m.M
	ag = ab
	ah = 0
	ai = ac
	aj = ad
	ak = af
	goto R
S:
	d6 = 0
	C = d3
	ab = q
	D = d4
	ac = d6
	ad = w
	ae = 761
	E = d5
	af = d6
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bt = 0
	if r != 0 {
		goto aH
	}
	bu = 0
	d3 = bu
	d4 = bt
	d5 = bu
	goto S
aI:
	if F == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ex = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[75])))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		q = aL
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[75])))
	q = ez
aJ:
	eA = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[76])))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		w = aM
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[76])))
	w = eC
aK:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	if ao == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 2
V:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, eE, b+80, int32(-2147483647), aN)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if P != 0 {
		goto aG
	}
	d3 = c
	d4 = aN
	d5 = 0
	goto S
P:
	if l2 != 1 {
		goto aF
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	c = an
	goto x
Q:
	es = m.G1
	et = Fn11177(m, l3, l1+l2<<2, b+80, b+76, l2, aJ, es+88870)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et < 0 {
		goto aI
	}
	if l2 != 0 {
		c = F
		goto x
	}
	if F != 0 {
		c = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 88870
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 123923
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, am+123345, b+48)
	a = m.M
	goto d
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto Q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bv = 762
	bw = m.Env.PyObject_Size(m, r)
	a = m.M
	if bw == -1 {
		goto X
	}
	aq = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == 0 {
		goto X
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eL = m.G36
	if eK == eL {
		d = aq
		goto Y
	}
	bx = 0
	eM = Fn11273(m, b+92)
	a = m.M
	if bx <= eM {
		goto aN
	}
	aO = 0
	C = aO
	ab = q
	D = aO
	ac = bx
	ad = w
	ae = bv
	E = aO
	af = r
	goto f
X:
	bf = 0
	C = bf
	ab = q
	D = bt
	ac = bf
	ad = w
	ae = bv
	E = bf
	af = r
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aP = eO
aO:
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	if G == 0 {
		goto aP
	}
	eP = m.G5
	if G != eP {
		goto aQ
	}
aP:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto aO
	}
	aQ = 0
	H = aQ
	k = aQ
	n = aQ
aR:
	eR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[78])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bC == 0 {
		goto aS
	}
	eT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	s = eT
aT:
	bD = 765
	if s != 0 {
		goto aU
	}
	o = q
	p = w
	A = bD
b:
	B = *(*int32)(unsafe.Add(a, uint32(x)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	if B != 0 {
		goto aV
	}
	cM = 0
	u = cM
	e = cM
y:
	cP = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[80])))
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fz, a1, fA)
	a = m.M
	if W == 0 {
		goto aW
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
	g = W
Z:
	if e == g {
		ay = 1
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto A
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fG&64 == 0 {
		goto A
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cT {
		goto aa
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fI&64 == 0 {
		goto aa
	}
	cU = 1
	if e == g {
		X = cU
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a2 == 0 {
		goto aX
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if 1 <= cV {
		goto aY
	}
	cZ = 0
aZ:
	ay = cZ
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if fR == u {
		goto ac
	}
	fS = m.Env.PyException_SetTraceback(m, B, u)
	a = m.M
ac:
	az = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = B
	if az == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto B
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto C
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	if ay == aA {
		dp = aA
		dq = A
		dr = aA
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = df
	if aB == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aC == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if n == 0 {
		v = o
		l = p
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		v = o
		l = p
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do == 0 {
		dA = o
		dB = p
		goto ae
	}
	v = o
	l = p
e:
	dC = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[75])))
	dD = Fn11281(m, v, fU)
	a = m.M
	if dC <= dD {
		goto a0
	}
	Z = dC
	aa = 779
k:
	d1 = 0
	C = d1
	ab = v
	D = Z
	ac = d
	ad = l
	ae = aa
	E = d1
	af = r
	goto f
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = eN
	goto Y
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bz + 1
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
a2:
	eQ = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = aR
	n = eQ
	goto aR
aS:
	eU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	s = eU
	goto aT
ae:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = dA
	l = dB
	goto e
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bE + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = m.Env.PyObject_VectorcallMethod(m, eW, b+80, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto H
	}
	aS = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		bH = aS
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG
a4:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		o = q
		p = w
		A = bD
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto af
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[75])))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = Fn11281(m, t, eY)
	a = m.M
	if !(bL <= bM) {
		o = q
		p = t
		A = 767
		goto b
	}
	if bM == 0 {
		T = q
		U = t
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto ah
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	bQ = 769
	bR = Fn11274(m, t, d)
	a = m.M
	if 0 <= bR {
		goto a6
	}
	o = t
	p = t
	A = bQ
	goto b
a:
	o = f
	p = K
	A = z
	goto b
ai:
	z = 770
	goto a
l:
	if I == 0 {
		z = J
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		z = J
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		z = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = J
	goto a
I:
	cI = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cI
	if cI != 0 {
		I = av
		J = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	I = av
	J = aw
	goto l
aj:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		I = aY
		J = aZ
		goto l
	}
	au = at
	a0 = cH
	av = aY
	aw = aZ
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		I = i
		J = 770
		goto l
	}
	aX = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	cG = 770
	if aX != 0 {
		au = h
		a0 = aX
		av = i
		aw = cG
		goto I
	}
	at = h
	aY = i
	aZ = cG
	goto aj
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	fv = m.G1
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+81690, b)
	a = m.M
	goto m
a7:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		z = aU
		goto a
	}
	aW = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	cE = 776
	if aW == 0 {
		at = j
		aY = aV
		aZ = cE
		goto aj
	}
	au = j
	a0 = aW
	av = aV
	aw = cE
	goto I
ag:
	if k == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if H == 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if n == 0 {
		v = T
		l = U
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		v = T
		l = U
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		v = T
		l = U
		goto e
	}
	dA = T
	dB = U
	goto ae
a6:
	f = t
	K = t
	bS = bR
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bS == 0 {
		goto a9
	}
	e0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[78])))
	if ar == 0 {
		goto ba
	}
	e1 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	h = e1
bb:
	if h == 0 {
		goto ai
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
bc:
	e3 = m.G5
	if d == e3 {
		goto bd
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e5 = m.G36
	if e4 != e5 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bV) {
		goto be
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bW) {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = e6 * (1 - bW&3)
	if bX != 0 {
		goto bf
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
	i = d
c:
	if i == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	if aT == 0 {
		goto ak
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ff == 0 {
		goto ak
	}
	b3 = m.G5
	Q = m.Env.PySlice_New(m, f, b3, b3)
	a = m.M
	if Q == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	R = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, r, Q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto am
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	y = m.Env.PyObject_VectorcallMethod(m, fi, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto an
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ao
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto ap
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aq
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if y == 0 {
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[75])))
	cg = Fn11281(m, y, fk)
	a = m.M
	if 0 <= cg {
		goto bg
	}
	o = f
	p = y
	A = 771
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = f
	U = cw
	goto ag
a9:
	fl = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[82])))
	if ar == 0 {
		goto bh
	}
	fm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	j = fm
bi:
	aU = 776
	if j == 0 {
		z = aU
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
bj:
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[83])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto bk
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	L = fq
bl:
	if L == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	S = m.Env.PyObject_VectorcallMethod(m, ft, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto at
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto au
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	if S == 0 {
		z = aU
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto aw
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	cw = K
	goto as
bm:
	o = as
	p = y
	A = bQ
	goto b
ba:
	e2 = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	h = e2
	goto bb
bd:
	fd = m.G5
	fe = m.Env.PyNumber_Subtract(m, fd, f)
	a = m.M
	i = fe
	goto c
L:
	fc = Fn11264(m, d, f, 0)
	a = m.M
	i = fc
	goto c
al:
	fa = m.G36
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+48))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 == 0 {
		goto L
	}
	fb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	i = fb
	goto c
be:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e9&1 == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
	i = d
	goto c
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = m.Env.PyLong_FromSsize_t(m, e7*(1-bV&3)-bX)
	a = m.M
	i = e8
	goto c
bg:
	if cg == 0 {
		cw = y
		goto as
	}
	as = Fn11282(m, f, y, 1)
	a = m.M
	if as == 0 {
		o = f
		p = y
		A = 772
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto ax
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	cj = Fn11274(m, as, d)
	a = m.M
	if 0 <= cj {
		f = as
		K = y
		bS = cj
		goto a8
	}
	goto bm
bh:
	fn = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	j = fn
	goto bi
bk:
	fr = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	L = fr
	goto bl
aV:
	N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
bn:
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V == 0 {
		u = 0
		e = N
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cO {
		u = V
		e = N
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cO + 1
	u = V
	e = N
	goto y
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = H
	if aD == 0 {
		goto M
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	dx = 0
	if n == dx {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	C = dx
	ab = o
	D = dp
	ac = d
	ad = p
	ae = dq
	E = dr
	af = r
	goto f
aW:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bo
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cR, fC)
	a = m.M
	if fD == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cS = Fn11122(m, a1)
	a = m.M
	if cS != 0 {
		g = cS
		goto Z
	}
bp:
	dp = u
	dq = 777
	dr = B
	goto ad
A:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ay = fQ
	goto z
aa:
	if cT&67108864 == 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a6 {
		goto bq
	}
	bc = 0
ay:
	ay = bc
	goto z
g:
	cZ = X
	goto aZ
aX:
	a5 = e
br:
	if a5 == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != g {
		a5 = cY
		goto br
	}
	X = cU
	goto g
aY:
	a3 = a2 + 16
	a4 = cV + -1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(a3)))
	cX = base.B2i32(cW == g)
	if cW == g {
		X = cX
		goto g
	}
	if a4 != 0 {
		a3 = a3 + 4
		a4 = a4 + -1
		goto bt
	}
	X = cX
	goto g
bs:
	fJ = m.G14
	X = base.B2i32(g == fJ)
	goto g
bq:
	a7 = g + 16
	c0 = a6
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if e == fK {
		goto bv
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bu
	}
	a8 = 0
bw:
	O = *(*int32)(unsafe.Add(a, uint32(g+16+a8<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto h
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if fN&64 == 0 {
		goto h
	}
	ax = 1
	if e == O {
		Y = ax
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a9 == 0 {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto h
	}
	ba = a9 + 16
	c3 = c2
by:
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fO == O {
		Y = ax
		goto i
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto h
	}
	ba = ba + 4
	c3 = c4
	goto by
bv:
	bc = 1
	goto ay
i:
	bc = Y
	goto ay
bz:
	Y = 0
	goto i
h:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bw
	}
	goto bz
bx:
	bb = e
bA:
	if bb == 0 {
		goto bB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != O {
		bb = c5
		goto bA
	}
	Y = ax
	goto i
bB:
	fP = m.G14
	if O == fP {
		Y = ax
		goto i
	}
	goto h
a0:
	if dD == 0 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dF = 0
	aE = m.Env.PyObject_VectorcallMethod(m, fW, b+80, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aE != 0 {
		goto bD
	}
	Z = dF
	aa = 780
	goto k
n:
	fX = m.G31
	if l == fX {
		goto aA
	}
	fY = m.G30
	if l == fY {
		goto aA
	}
	fZ = m.G5
	if l != fZ {
		goto bE
	}
aA:
	f0 = m.G31
	dM = base.B2i32(l == f0)
bF:
	if dM != 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, f2, b+80, int32(-2147483647), bd)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	if aF != 0 {
		goto bH
	}
	Z = bd
	aa = 783
	goto k
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto n
bE:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bF
	}
	Z = dK
	aa = 781
	goto k
o:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		d0 = dX
		goto bI
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 1
	d0 = dZ
bI:
	ag = v
	ah = d0
	ai = d
	aj = l
	ak = r
	goto R
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		goto aC
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
bJ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483647), be)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if aG == 0 {
		Z = be
		aa = 784
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
}
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ev, b, c, ew, ex, bj, ey, ez, eA, eB, bk, aG, eC, bl, eD int32
	var eE, k, bm, bn, bo, eF, eG, aH, bp, aI, bq, br, bs, bt, eH, aJ int32
	var D, eI, bu, aK, bv, aL, bw, eJ, d, e, f, eK, eL, eM, bx, aM int32
	var eN, by, eO, eP, r, bz, bA, eQ, eR, eS, al, bB, aN, bC, bD, bE int32
	var bF, bG, T, eT, eU, eV, eW, bH, bI, bJ, bK, bL, bM, eX, aO, eY int32
	var U, bN, bO, eZ, e0, e1, aP, E, e2, bP, e3, bQ, e4, e5, j, V int32
	var bR, bS, e6, bT, J, e7, e8, K, W, bU, bV, aQ, bW, bX, am, B int32
	var an, F, e9, fa, fb, bY, X, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var fc, b8, aR, fd, b9, fe, ff, s, ca, cb, cc, fg, fh, L, cd, aS int32
	var ce, cf, cg, ch, ci, cj, ck, ao, cl, cm, aT, cn, co, Y, Z, aa int32
	var cp, cq, cr, cs, ct, cu, ap, cv, cw, u, v, w, x, cx, aq, cy int32
	var cz, cA, aU, cB, cC, aV, cD, l, N, O, n, aW, cE, fi, i, fj int32
	var G, fk, t, fl, fm, fn, ab, aX, aY, cF, cG, aZ, a0, cH, a1, fo int32
	var a2, cI, fp, cJ, a3, cK, a4, a5, cL, cM, a6, cN, fq, o, ar, fr int32
	var fs, cO, cP, a7, cQ, ac, ft, fu, fv, fw, cR, cS, cT, cU, fx, a8 int32
	var fy, ad, cV, cW, fz, fA, fB, cX, y, fC, cY, fD, cZ, fE, fF, z int32
	var c0, c1, c2, fG, fH, a9, ba, c3, c4, c5, c6, P, c7, ae, c8, fI int32
	var fJ, fK, fL, c9, as, da, db, dc, dd, de, df, bb, dg, dh, di, at int32
	var dj, dk, dl, au, dm, dn, do, av, dp, dq, dr, aw, ds, dt, du, dv int32
	var dw, dx, dy, dz, af, fM, fN, fO, fP, dA, dB, dC, dD, fQ, bc, fR int32
	var ag, dE, dF, fS, fT, fU, bd, H, fV, dG, fW, dH, fX, fY, A, dI int32
	var dJ, dK, fZ, f0, ax, be, dL, dM, dN, dO, dP, dQ, ah, dR, f1, f2 int32
	var f3, dS, f4, ay, dT, dU, dV, dW, az, dX, dY, f5, dZ, bf, f6, d0 int32
	var f7, f8, p, d1, d2, d3, f9, ga, ai, d4, bg, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, gb, aA, aB, aj, C, bh, ed, ee, I, gc, gd, ge, gf int32
	var gg, gh, Q, ak, ef, aC, eg, eh, ei, ej, ek, el, g, h, aD, em int32
	var en, R, S, aE, eo, ep, aF, eq, er, gi, es, bi, gj, et, eu int32
	q = 0
	ev = m.G0
	b = ev - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ew {
	case 0:
		goto am
	case 1:
		goto an
	default:
		et = b
		eu = q
	}
ao:
	m.G0 = et + 64
	return eu
I:
	gj = *(*int32)(unsafe.Add(a, uint32(bi)+60))
	et = bi
	eu = gj
	goto ao
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11344(m, l0)
	a = m.M
	bi = b
	goto I
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aF == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eq {
		goto l
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = er
	if er != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	gi = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if gi == 0 {
		goto h
	}
	es = m.G1
	Fn11484(m)
	a = m.M
	Fn11333(m, es+51214, S, es+1119)
	a = m.M
	goto h
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		R = g
		S = h
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		R = g
		S = h
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		R = g
		S = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	R = g
	S = h
	goto e
J:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = O
	if aC == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto m
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto n
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		g = Q
		h = ak
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		g = Q
		h = ak
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		g = Q
		h = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = Q
	h = ak
	goto a
i:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn11306(m, aA)
	a = m.M
	Fn11306(m, C)
	a = m.M
	Fn11306(m, C)
	a = m.M
	Fn11492(m, aj, b+32, b+28, b+24)
	a = m.M
	Fn11486(m, aj, b+44, b+40, b+36)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
K:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn11493(m, aj, gc, gd, ge)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn11361(m, aj, gf, gg, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Q = aj
	ak = aB
	goto J
L:
	aA = 0
	aB = 162
	goto i
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = m.G31
	if af == fM {
		goto M
	}
	fN = m.G30
	if af == fN {
		goto M
	}
	fO = m.G5
	if af != fO {
		goto ap
	}
M:
	fP = m.G31
	dB = base.B2i32(af == fP)
aq:
	if dB == 0 {
		goto ar
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	dD = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[88])))
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[89])))
	fR = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bc, fR)
	a = m.M
	if ag == dC {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	H = ag
au:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[90])))
	fW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dH == 0 {
		goto av
	}
	fX = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, H, dG)
	a = m.M
	A = fX
aw:
	dI = 165
	if A == 0 {
		g = l1
		h = dI
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f0 = m.G43
	if fZ == f0 {
		goto ax
	}
	dP = -2147483646
	dQ = 0
	ah = A
	dR = b + 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	dS = 0
	f4 = Fn11330(m, ah, dR, dP, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == dS {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == 0 {
		g = l1
		h = dI
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dX {
		goto P
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dY
	if dY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
ar:
	f5 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if d0 == 0 {
		goto az
	}
	f7 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, bf, dZ)
	a = m.M
	p = f7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d1 = 166
	if p == 0 {
		g = l1
		h = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
aB:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ai = m.Env.PyObject_VectorcallMethod(m, ga, b, int32(-2147483647), d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto p
	}
	bg = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		d6 = bg
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5
aC:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	if ai == d8 {
		g = l1
		h = d1
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto Q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		goto h
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ec + 1
	goto h
R:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
f:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cE == aW {
		i = aW
		goto aD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	i = fi
aD:
	fj = m.G84
	G = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = m.G83
	if i == G {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(fk)))
	if i == t {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto S
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if fn&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aE
	}
	ab = 1
	if i == G {
		o = ab
		goto b
	}
	if i == t {
		o = ab
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aX != 0 {
		goto aF
	}
	aY = i
aG:
	if aY == 0 {
		goto aH
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cF != G {
		aY = cF
		goto aG
	}
	o = ab
b:
	ar = o
r:
	cO = ar
aI:
	if cO == 0 {
		Q = l1
		ak = N
		goto J
	}
q:
	cP = m.G1
	Fn11333(m, cP+51187, N, cP+1119)
	a = m.M
	Fn11486(m, l1, b+56, b+52, b+48)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = m.G31
	if ac == ft {
		goto T
	}
	fu = m.G30
	if ac == fu {
		goto T
	}
	fv = m.G5
	if ac != fv {
		goto aK
	}
T:
	fw = m.G31
	cT = base.B2i32(ac == fw)
aL:
	if cT == 0 {
		goto j
	}
	cU = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[88])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	fy = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a8, fy)
	a = m.M
	if ad == 0 {
		goto aM
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		y = ad
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV + 1
	y = ad
U:
	fC = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[90])))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cZ == 0 {
		goto aN
	}
	fE = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, y, cY)
	a = m.M
	z = fE
aO:
	c0 = 162
	if z == 0 {
		aA = y
		aB = c0
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	fG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fH = m.G43
	if fG == fH {
		goto aP
	}
	P = 0
	c7 = b | 4
	ae = z
	c8 = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	fI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	c9 = 0
	as = Fn11330(m, ae, c7, c8, c9)
	a = m.M
	if P == c9 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	if as != 0 {
		goto aR
	}
	aA = 0
	aB = c0
	goto i
t:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	l = d
	N = aV
	O = e
	n = f
	goto f
X:
	aV = 154
	goto t
Y:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	aU = 155
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = d
	N = aU
	O = e
	n = f
	goto f
c:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq == cx {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = u
	N = v
	O = w
	n = x
	goto f
aS:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cv {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	u = d
	v = V
	w = e
	x = f
	goto c
Z:
	if Y == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if aa == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu == 0 {
		dz = aa
		goto R
	}
	goto d
g:
	fc = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[92])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if b9 == 0 {
		goto aT
	}
	fe = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aR, b8)
	a = m.M
	s = fe
aU:
	ca = 157
	if s == 0 {
		aV = ca
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cb + 1
aV:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	L = m.Env.PyObject_VectorcallMethod(m, fh, b, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd < 1073741824 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
x:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if L == ch {
		aV = ca
		goto t
	}
	ci = Fn11483(m, l0, L, b+60)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if ci == 1 {
		goto aX
	}
	if ci == 0 {
		goto aY
	}
	u = d
	v = 157
	w = e
	x = f
	goto c
ab:
	if bL == 0 {
		goto g
	}
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[88])))
	aO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[89])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto aZ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	E = U
a1:
	e2 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[90])))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bQ == 0 {
		goto a2
	}
	e4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, E, bP)
	a = m.M
	j = e4
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	V = 154
	if j == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = m.Env.PyObject_Size(m, e6)
	a = m.M
	if bT == -1 {
		goto Y
	}
	J = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G43
	if e7 == e8 {
		goto a4
	}
	am = b | 4
	B = 0
	an = -2147483645
	F = j
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bY = 0
	X = Fn11330(m, F, am, an, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if B == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto ad
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto ae
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	if X == b5 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
an:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		Y = bJ
		Z = bI
		aa = bK
		goto Z
	}
	u = bJ
	v = 157
	w = bI
	x = bK
	goto c
am:
	ex = m.G5
	if l2 == ex {
		goto a5
	}
	bj = 148
	if l2 == 0 {
		g = l1
		h = bj
		goto a
	}
	ey = m.G1
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+78268)
	a = m.M
	g = l1
	h = bj
	goto a
a5:
	eB = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[97])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bl == 0 {
		goto a6
	}
	eD = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aG, bk)
	a = m.M
	k = eD
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	bm = 149
	if k == 0 {
		g = l1
		h = bm
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bn + 1
a8:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aH = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto A
	}
	aI = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		br = aI
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto A
	}
	br = bq
a9:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if aH == bt {
		g = l1
		h = bm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = eH
ba:
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if D == 0 {
		goto bb
	}
	eI = m.G5
	if D != eI {
		goto bc
	}
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bu != 0 {
		aJ = bu
		goto ba
	}
	aK = 0
	d = aK
	e = aK
	f = aK
bd:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = m.G5
	if eK == eL {
		goto g
	}
	eM = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[92])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if by == 0 {
		goto be
	}
	eO = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aM, bx)
	a = m.M
	r = eO
bf:
	bz = 152
	if r == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	al = m.Env.PyObject_VectorcallMethod(m, eS, b, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
B:
	if al == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto af
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eT = m.G31
	if T == eT {
		goto ag
	}
	eU = m.G30
	if T == eU {
		goto ag
	}
	eV = m.G5
	if T != eV {
		goto bi
	}
ag:
	eW = m.G31
	bL = base.B2i32(T == eW)
	goto ab
a6:
	eE = m.Env.PyObject_GetAttr(m, aG, bk)
	a = m.M
	k = eE
	goto a7
bc:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
bk:
	eJ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	d = aL
	e = D
	f = eJ
	goto bd
be:
	eP = m.Env.PyObject_GetAttr(m, aM, bx)
	a = m.M
	r = eP
	goto bf
bh:
	aN = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bD = aN
bm:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bl:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC
	goto bm
bi:
	bH = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= bH {
		bL = bH
		goto ab
	}
	u = d
	v = 153
	w = e
	x = f
	goto c
aZ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bn
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bO, e0)
	a = m.M
	if e1 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aP = Fn11336(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto X
	}
	E = aP
	goto a1
a2:
	e5 = m.Env.PyObject_GetAttr(m, E, bP)
	a = m.M
	j = e5
	goto a3
a4:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bU + 1
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bV + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	aQ = 4
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = b
	B = W
	an = aQ
	F = K
	goto y
aT:
	ff = m.Env.PyObject_GetAttr(m, aR, b8)
	a = m.M
	s = ff
	goto aU
aW:
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	cf = aS
br:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto x
bq:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce
	goto br
aY:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Y = d
	Z = e
	aa = f
	goto Z
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bi = b
	goto I
S:
	fr = m.Env.PyErr_GivenExceptionMatches(m, i, G)
	a = m.M
	if fr != 0 {
		goto q
	}
	fs = m.Env.PyErr_GivenExceptionMatches(m, i, t)
	a = m.M
	cO = fs
	goto aI
aE:
	cJ = 1
	if i == t {
		o = cJ
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if a3 == 0 {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cK {
		goto bt
	}
	ar = 0
	goto r
aH:
	fo = m.G14
	if G == fo {
		o = ab
		goto b
	}
	a2 = i
bu:
	if a2 == 0 {
		goto bv
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cI != t {
		a2 = cI
		goto bu
	}
	o = ab
	goto b
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= cG) {
		ar = 0
		goto r
	}
	aZ = aX + 16
	a0 = cG + -1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(cH == G) | base.B2i32(cH == t)
	if a1 != 0 {
		o = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bw
	}
	o = a1
	goto b
bv:
	fp = m.G14
	ar = base.B2i32(t == fp)
	goto r
bs:
	a6 = i
bx:
	if a6 == 0 {
		goto by
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cN != t {
		a6 = cN
		goto bx
	}
	o = cJ
	goto b
bt:
	a4 = a3 + 16
	a5 = cK + -1
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	cM = base.B2i32(cL == t)
	if cL == t {
		o = cM
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bz
	}
	o = cM
	goto b
by:
	fq = m.G14
	o = base.B2i32(t == fq)
	goto b
aK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aL
	}
	aA = cR
	aB = 161
	goto i
j:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ai:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == di {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
D:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == dl {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == do {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = O
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	if aw == ds {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if n == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto d
	}
	dz = n
	goto R
aM:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bA
	}
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cW, fA)
	a = m.M
	if fB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn11336(m, a8)
	a = m.M
	if cX == 0 {
		goto L
	}
	y = cX
	goto U
aN:
	fF = m.Env.PyObject_GetAttr(m, y, cY)
	a = m.M
	z = fF
	goto aO
aP:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c3 + 1
bB:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c4 + 1
bC:
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	P = ba
	c7 = b
	ae = a9
	c8 = 4
	goto aQ
aR:
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto j
ap:
	dA = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto aq
	}
	g = l1
	h = 164
	goto a
as:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ak
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dF, fT)
	a = m.M
	if fU != 0 {
		goto bD
	}
	R = l1
	S = 165
	goto e
ak:
	bd = Fn11336(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	if bd != 0 {
		H = bd
		goto au
	}
	R = l1
	S = 165
	goto e
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
av:
	fY = m.Env.PyObject_GetAttr(m, H, dG)
	a = m.M
	A = fY
	goto aw
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL + 1
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bF:
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dP = 3
	dQ = ax
	ah = be
	dR = b
	goto ay
az:
	f8 = m.Env.PyObject_GetAttr(m, bf, dZ)
	a = m.M
	p = f8
	goto aA
}
func Fn11909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, d1, c, e, d2, d3, a6, d4, d5, d6, a7, d7, aA, d8, H, a8 int32
	var a9, d9, ea, eb, ba, bb, o, ec, bc, ed, bd, ee, ef, p, be, bf int32
	var eg, eh, aB, aC, bg, bh, bi, bj, I, bk, bl, C, ei, bm, g, bn int32
	var bo, bp, bq, aD, ej, ek, el, em, br, bs, bt, bu, bv, bw, en, aE int32
	var eo, J, bx, by, ep, eq, er, bz, q, es, bA, et, bB, eu, ev, r int32
	var bC, bD, ew, ex, aF, aG, bE, bF, bG, bH, K, bI, bJ, D, ey, bK int32
	var h, bL, bM, bN, bO, ez, eA, eB, eC, bP, bQ, bR, bS, bT, L, eD int32
	var eE, eF, eG, eH, bU, eI, aH, eJ, bV, eK, eL, f, aI, eM, bW, bX int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, al, eY, aJ, am, bY int32
	var v, eZ, e0, N, bZ, b0, b1, e1, e2, O, b2, b3, an, aK, b4, b5 int32
	var b6, b7, aL, e3, e4, ao, e5, e6, P, aM, b8, b9, aN, ca, e7, d int32
	var cb, e8, aO, e9, Q, cc, cd, fa, fb, fc, ce, w, x, cf, cg, ch int32
	var ci, fd, aP, fe, R, cj, ck, ff, fg, fh, cl, y, cm, cn, co, cp int32
	var cq, cr, fi, aQ, fj, S, cs, ct, fk, fl, fm, cu, z, cv, cw, cx int32
	var cy, cz, fn, cA, A, aR, fo, cB, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, T, E, fB, fC, U, cC, cD, cE, fD, fE, V, cF int32
	var cG, ap, aS, cH, cI, aT, cJ, cK, cL, aq, aU, cM, fF, cN, cO, W int32
	var fG, fH, cP, cQ, cR, cS, B, cT, fI, X, fJ, fK, fL, fM, fN, i int32
	var cU, cV, fO, fP, aV, cW, fQ, fR, fS, fT, cX, Y, ar, cY, cZ, c0 int32
	var as, fU, fV, j, c1, c2, fW, fX, fY, fZ, c3, c4, c5, c6, aW, f0 int32
	var f1, at, f2, f3, Z, aX, c7, c8, c9, f4, aY, f5, aa, da, db, f6 int32
	var f7, f8, dc, s, f9, dd, ga, de, gb, gc, t, df, dg, gd, ge, aZ int32
	var a0, dh, di, dj, dk, F, ab, dl, dm, a1, dn, do, dp, dq, dr, ds int32
	var gf, a2, gg, ac, dt, du, gh, gi, gj, dv, u, gk, gl, a3, a4, dw int32
	var dx, dy, dz, G, ad, dA, dB, gm, gn, dC, ae, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, au, dL, dM, dN, af, ag, dO, dP, dQ, dR, k, l, n int32
	var av, aw, ax, dS, dT, ah, ai, aj, ak, dU, dV, ay, az, dW, dX, b int32
	var gp, dY, gq, dZ int32
	var d0, gr int64
	_, _ = fG, fV
	a5 = 0
	d1 = m.G0
	c = d1 - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		dZ = a5
	}
ar:
	m.G0 = c + 32
	return dZ
p:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = gq
	goto ar
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11712(m, l0)
	a = m.M
	goto p
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto c
	}
	dY = m.G1
	Fn11914(m)
	a = m.M
	Fn11698(m, dY+14406, b, dY+1714)
	a = m.M
	goto c
e:
	ec = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[102])))
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bd == 0 {
		goto as
	}
	ee = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, o, bc)
	a = m.M
	p = ee
at:
	if p != 0 {
		goto au
	}
	ay = o
	az = 428
av:
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		b = az
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		b = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = az
	goto a
aq:
	if l2 != 0 {
		goto aw
	}
	b = 441
	goto a
ap:
	d3 = m.G5
	if l2 == d3 {
		goto ax
	}
	a6 = 414
	if l2 == 0 {
		b = a6
		goto a
	}
	d4 = m.G1
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+78268)
	a = m.M
	b = a6
	goto a
ax:
	a7 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[100])))
	aA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[101])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aA, d8)
	a = m.M
	if H == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		o = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	o = H
	goto e
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto q
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a9, ea)
	a = m.M
	if eb != 0 {
		goto az
	}
	b = 428
	goto a
q:
	ba = Fn11701(m, aA)
	a = m.M
	if ba != 0 {
		o = ba
		goto e
	}
	b = 428
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto c
as:
	ef = m.Env.PyObject_GetAttr(m, o, bc)
	a = m.M
	p = ef
	goto at
au:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G43
	if eg == eh {
		goto aB
	}
	I = p
	bk = c + 4
	bl = -2147483647
	C = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ei
	bm = 0
	g = Fn11686(m, I, bk, bl, bm)
	a = m.M
	if C == bm {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	aD = 428
	if g == 0 {
		b = aD
		goto a
	}
	ej = m.G31
	if g == ej {
		goto t
	}
	ek = m.G30
	if g == ek {
		goto t
	}
	el = m.G5
	if g != el {
		goto aD
	}
t:
	em = m.G31
	bt = base.B2i32(g == em)
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if bt != 0 {
		goto v
	}
	bw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aE, eo)
	a = m.M
	if J == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		q = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	q = J
w:
	es = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[107])))
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bB == 0 {
		goto aG
	}
	eu = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	r = eu
aH:
	if r != 0 {
		goto aI
	}
	af = 428
	ag = q
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		b = af
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		b = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = af
	goto a
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	I = aB
	bk = c
	bl = 2
	C = aC
	goto aC
g:
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		b = ak
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		b = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	b = ak
	goto a
d:
	if ah == 0 {
		b = ai
		goto a
	}
	aj = ah
	ak = ai
	goto g
z:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		ah = av
		ai = ax
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		ah = av
		ai = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = av
	ai = ax
	goto d
b:
	if l == 0 {
		ah = k
		ai = n
		goto d
	}
	av = k
	aw = l
	ax = n
	goto z
A:
	k = dQ
	l = dR
	n = 428
	goto b
aD:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs < br {
		dQ = br
		dR = g
		goto A
	}
	bt = bs
	goto aE
B:
	if b7 != 0 {
		goto aL
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e4
	ao = 431
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	P = Fn11686(m, e6, c+4, -2147483647, aL)
	a = m.M
	if P == aL {
		b = ao
		goto a
	}
	aM = 0
	Fn11732(m, P, aM, aM, aM)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		b = ao
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = ao
	goto a
aM:
	b6 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto B
	}
	b = 430
	goto a
v:
	eH = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[103])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bV == 0 {
		goto aN
	}
	eK = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aH, bU)
	a = m.M
	f = eK
aO:
	if f != 0 {
		goto aP
	}
	b = 429
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aQ
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, by, eq)
	a = m.M
	if er == 0 {
		b = aD
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bz = Fn11701(m, aE)
	a = m.M
	if bz == 0 {
		b = aD
		goto a
	}
	q = bz
	goto w
aG:
	ev = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	r = ev
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G43
	if ew == ex {
		goto aR
	}
	K = r
	bI = c + 4
	bJ = -2147483647
	D = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ey
	bK = 0
	h = Fn11686(m, K, bI, bJ, bK)
	a = m.M
	if D == bK {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if h != 0 {
		goto aT
	}
	b = 428
	goto a
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	K = aF
	bI = c
	bJ = 2
	D = aG
	goto aS
aT:
	ez = m.G31
	if h == ez {
		goto F
	}
	eA = m.G30
	if h == eA {
		goto F
	}
	eB = m.G5
	if h != eB {
		goto aW
	}
F:
	eC = m.G31
	bR = base.B2i32(h == eC)
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if bR != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = m.G31
	if L == eD {
		goto H
	}
	eE = m.G30
	if L == eE {
		goto H
	}
	eF = m.G5
	if L != eF {
		goto aM
	}
H:
	eG = m.G31
	b7 = base.B2i32(L == eG)
	goto B
aW:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ < bP {
		dQ = bP
		dR = h
		goto A
	}
	bR = bQ
	goto aX
aN:
	eL = m.Env.PyObject_GetAttr(m, aH, bU)
	a = m.M
	f = eL
	goto aO
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eM = m.G17
	if aI != eM {
		goto aY
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if bW <= 1073741823 {
		goto aZ
	}
	v = f
i:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[105])))
	N = m.Env.PyUnicode_Concat(m, e0, v)
	a = m.M
	if N != 0 {
		goto a0
	}
	af = 429
	ag = v
	goto x
I:
	if 1073741823 < aJ {
		v = am
		goto i
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		v = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = am
	goto i
aY:
	eN = m.G36
	if aI != eN {
		goto a1
	}
	eO = m.G36
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	al = eQ
J:
	if al != 0 {
		goto a2
	}
	aj = f
	ak = 429
	goto g
aZ:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aJ = bX
	am = f
	goto I
a1:
	eR = m.G35
	if aI == eR {
		eS = m.G35
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		al = eU
		goto J
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[104])))
	eX = m.Env.PyObject_Format(m, f, eW)
	a = m.M
	al = eX
	goto J
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = eY
	am = al
	goto I
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	O = Fn11686(m, e2, c+4, -2147483647, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	an = 429
	if O == 0 {
		b = an
		goto a
	}
	aK = 0
	Fn11732(m, O, aK, aK, aK)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		b = an
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b = an
	goto a
aL:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ca {
		d = aN
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = e7
a3:
	cb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[100])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[109])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aO, e9)
	a = m.M
	if Q == 0 {
		goto a4
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		w = Q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc + 1
	w = Q
M:
	x = 432
	cf = Fn11911(m, d, w)
	a = m.M
	if cf < 0 {
		k = w
		l = d
		n = x
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if cf == 0 {
		goto a5
	}
	ci = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[100])))
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[110])))
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aP, fe)
	a = m.M
	if R == 0 {
		goto a6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		y = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	y = R
O:
	cm = Fn11911(m, d, y)
	a = m.M
	if cm < 0 {
		k = y
		l = d
		n = x
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if cm != 0 {
		goto a7
	}
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = m.Env.PySet_New(m, fn)
	a = m.M
	if cA != 0 {
		goto a8
	}
	b = 435
	goto a
Q:
	k = 0
	l = d
	n = 432
	goto b
a4:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a9
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cd, fb)
	a = m.M
	if fc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ce = Fn11701(m, aO)
	a = m.M
	if ce == 0 {
		goto Q
	}
	w = ce
	goto M
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cA
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	cL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[112])))
	if cM < 1 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fF != 16 {
		goto S
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[112]))) = cO
	W = *(*int32)(unsafe.Add(a, uint32(cN+985988+cO<<2)+2168))
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(W))) = d0
	fG = m.Env.PyObject_Init(m, W, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	B = W
ba:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aU
	cT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cT + 1
bb:
	fI = m.G2
	X = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[113])))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[116])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	i = Fn11910(m, fJ, fI+7244, fK, B, fL, fM, fN)
	a = m.M
	if i == 0 {
		Y = B
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+60)))
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(fP)
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if fO == aV {
		goto bc
	}
	cW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[118])))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fR == fQ {
		goto bd
	}
	cX = 61832
be:
	m.Env.PyErr_SetString(m, fT, cW+cX)
	a = m.M
	dN = aV
bf:
	av = dN
	aw = i
	ax = 437
	goto z
bg:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fo = m.G17
	if aR != fo {
		goto bh
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		E = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cB + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = fp
l:
	if T != 0 {
		E = T
		goto U
	}
	b = 433
	goto a
a7:
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[119])))
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aQ, fj)
	a = m.M
	if S == 0 {
		goto bi
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		z = S
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cs + 1
	z = S
V:
	cv = Fn11911(m, d, z)
	a = m.M
	if cv < 0 {
		k = z
		l = d
		n = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if cv != 0 {
		goto bg
	}
	goto j
a6:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto Y
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, ck, fg)
	a = m.M
	if fh != 0 {
		goto bj
	}
	k = 0
	l = d
	n = x
	goto b
Y:
	cl = Fn11701(m, aP)
	a = m.M
	if cl != 0 {
		y = cl
		goto O
	}
	k = 0
	l = d
	n = x
	goto b
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bi:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto Z
	}
	fk = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ct, fl)
	a = m.M
	if fm != 0 {
		goto bk
	}
	k = 0
	l = d
	n = x
	goto b
Z:
	cu = Fn11701(m, aQ)
	a = m.M
	if cu != 0 {
		z = cu
		goto V
	}
	k = 0
	l = d
	n = x
	goto b
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
U:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[120])))
	U = m.Env.PyUnicode_Concat(m, fC, E)
	a = m.M
	if U != 0 {
		goto bl
	}
	ay = E
	az = 433
	goto av
bh:
	fq = m.G36
	if aR == fq {
		fr = m.G36
		fs = *(*int32)(unsafe.Add(a, uint32(fr)+44))
		ft = m.T0[fs].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = ft
		goto l
	}
	fu = m.G35
	if aR == fu {
		fv = m.G35
		fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
		fx = m.T0[fw].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = fx
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[104])))
	fA = m.Env.PyObject_Format(m, A, fz)
	a = m.M
	T = fA
	goto l
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	V = Fn11686(m, fE, c+4, -2147483647, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	ap = 433
	if V == 0 {
		b = ap
		goto a
	}
	aS = 0
	Fn11732(m, V, aS, aS, aS)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		b = ap
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		b = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	b = ap
	goto a
bc:
	as = 0
	fU = m.G5
	fV = Fn11720(m, i, fU, c, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(as)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == as {
		dN = as
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fW = m.G31
	if j == fW {
		goto ad
	}
	fX = m.G30
	if j == fX {
		goto ad
	}
	fY = m.G5
	if j != fY {
		goto bm
	}
ad:
	fZ = m.G31
	c4 = base.B2i32(j == fZ)
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if c4 == 0 {
		goto bo
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f1
	at = 438
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	Z = Fn11686(m, f3, c+4, -2147483647, aW)
	a = m.M
	if Z == aW {
		b = at
		goto a
	}
	aX = 0
	Fn11732(m, Z, aX, aX, aX)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c7 {
		b = at
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8
	if c8 != 0 {
		b = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	b = at
	goto a
k:
	ar = 437
	cY = m.G1
	Fn11698(m, cY+32373, ar, cY+1714)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		b = ar
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = ar
	goto a
S:
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cP = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cP != 0 {
		B = cP
		goto ba
	}
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		Y = cQ
		goto k
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	Y = cS
	goto k
bd:
	cX = 61860
	goto be
bm:
	c3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bn
	}
	af = 437
	ag = j
	goto x
bo:
	c9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[100])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[122])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aY, f5)
	a = m.M
	if aa == 0 {
		goto bp
	}
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		s = aa
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
	s = aa
af:
	f9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[123])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if de == 0 {
		goto bq
	}
	gb = m.T0[de].(func(*base.Module, int32, int32) int32)(m, s, dd)
	a = m.M
	t = gb
br:
	if t != 0 {
		goto bs
	}
	aj = s
	ak = 440
	goto g
bp:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	f6 = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, db, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	b = 440
	goto a
ag:
	dc = Fn11701(m, aY)
	a = m.M
	if dc != 0 {
		s = dc
		goto af
	}
	b = 440
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bq:
	gc = m.Env.PyObject_GetAttr(m, s, dd)
	a = m.M
	t = gc
	goto br
bs:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ge = m.G43
	if gd == ge {
		goto bu
	}
	F = 0
	ab = t
	dl = -2147483648
	dm = c + 4
bv:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dn = Fn11686(m, ab, dm, dl, a1)
	a = m.M
	if F == a1 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if dn != 0 {
		goto bw
	}
	b = 440
	goto a
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dh {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dh + 1
bx:
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
by:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto aj
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	F = a0
	ab = aZ
	dl = 1
	dm = c
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dn
	ds = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[100])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[124])))
	gg = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, a2, gg)
	a = m.M
	if ac == 0 {
		goto bz
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		u = ac
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	u = ac
ak:
	gk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gl = m.G43
	if gk == gl {
		goto bA
	}
	G = 0
	ad = u
	dA = -2147483644
	dB = c | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	gm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gm
	gr = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(gr, int64(32))
	dC = 0
	ae = Fn11686(m, ad, dB, dA, dC)
	a = m.M
	if G == dC {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dH = 441
	if ae == 0 {
		b = dH
		goto a
	}
	dI = Fn11913(m, l0, ae, c+28)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	if dI == 1 {
		goto bC
	}
	if dI != 0 {
		b = dH
		goto a
	}
	goto c
bz:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto an
	}
	gh = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, du, gi)
	a = m.M
	if gj != 0 {
		goto bD
	}
	b = 441
	goto a
an:
	dv = Fn11701(m, a2)
	a = m.M
	if dv != 0 {
		u = dv
		goto ak
	}
	b = 441
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bA:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dw + 1
bE:
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dx + 1
bF:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	G = a4
	ad = a3
	dA = 5
	dB = c
	goto bB
bC:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
}
func Fn12659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gj = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + 106629
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw + 123923
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aw+123345, c+16)
	a = m.M
b:
	dV = m.G1
	Fn12445(m, dV+105377, 682, dV+903)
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
	Fn12445(m, bo+105377, 683, bo+903)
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
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[126])))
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
	dZ = Fn12564(m, l3, l1+l2<<2, c+80, aX, c+76, l2, aV, dY+106629, aX)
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au + 106629
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au + 3225
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au + 123923
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, au+123345, c+48)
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
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[127])))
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
	Fn12445(m, dK+105377, aT, dK+903)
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
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[128])))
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
	Fn12445(m, dp+105377, i, dp+903)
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
	az = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[135])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[130])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[129])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[139])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[132])))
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[131])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[133])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[134])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[128])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[141])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[142])))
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
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[136])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c3 + 1
ba:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[137])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[143])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[144])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[128])))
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
	b6 = Fn12448(m, a0)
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
	cb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[130])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[145])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[146])))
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
	cg = Fn12448(m, a2)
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
	f = Fn12434(m, ag, cp, cq, cr)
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
	aG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[147])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[135])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[148])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[149])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[131])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 30500
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gf
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, da+30205, c)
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
func Fn13743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f9 = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 25328
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 123923
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, as+123345, b+144)
	a = m.M
a:
	eB = m.G1
	Fn13657(m, eB+25290, 147, eB+1762)
	a = m.M
	ap = 0
e:
	m.G0 = b + 224
	return ap
Q:
	eP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[151])))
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
	eF = Fn13703(m, l3, l1+l2<<2, b+200, b+196, l2, aO, eE+25328)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq + 25328
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aq + 123923
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+123345, b+176)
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
	Fn13657(m, es+25290, aH, es+1762)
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
	f5 = Fn13711(m)
	a = m.M
	if f5 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	d2 = m.G1
	if F != 0 {
		goto aS
	}
	d3 = 30434
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2 + d3
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, d2+59554, b+80)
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
	f1 = Fn13711(m)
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
	dX = 30434
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW + dX
	f2 = m.G25
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, dW+59554, b+32)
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
	fc = Fn13735(m, E, s)
	a = m.M
	a4 = fc
ab:
	if a4 == 0 {
		goto i
	}
G:
	av = m.G1
	Fn13657(m, av+25290, 150, av+1762)
	a = m.M
	Fn13733(m, U, b+220, b+212, b+216)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[152])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[153])))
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
	co = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[154])))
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
	e4 = Fn13711(m)
	a = m.M
	if e4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bU = m.G1
	if p != 0 {
		goto a4
	}
	bV = 30434
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU + bV
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, bU+59554, b+128)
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
	eZ = m.Env.PyErr_Format(m, eY, eW+123429, b+96)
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
	bK = 30434
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ + bK
	e0 = m.G25
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, bJ+59554, b+112)
	a = m.M
	goto j
a9:
	bK = 123923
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
	e9 = Fn13710(m, e8, 2)
	a = m.M
	if -1 < e9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Z = Y
	aa = i
	goto ag
a4:
	bV = 123923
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
	cn = Fn13659(m, a5)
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
	cs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[155])))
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
	d = Fn13652(m, ad, cy, cz)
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[156])))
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
	fF = m.Env.PyErr_Format(m, fE, fC+123429, b+48)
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
	cP = 30434
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fG = m.G25
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, cO+59554, b+64)
	a = m.M
	ay = ba
	goto m
bz:
	cP = 123923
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
	fL = Fn13710(m, fK, 2)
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
	fU = m.Env.PyErr_Format(m, fT, fR+123429, b)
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
	dg = 30434
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df + dg
	fV = m.G25
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, df+59554, b+16)
	a = m.M
	aC = bg
	goto o
bJ:
	dg = 123923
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
	f0 = Fn13710(m, fZ, 2)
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
	dX = 123923
	goto aV
aS:
	d3 = 123923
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
