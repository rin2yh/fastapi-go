//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p69"
	"unsafe"
)

func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 15673
	d7 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto av
	}
	bo = B + 5792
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
	bq = B + 24710
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, B+98279, b)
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
	Fn393(m, bv+15654, 2733, bv+1936)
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
	Fn393(m, dE+15654, g, dE+1936)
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
	dR = Fn529(m, l3, l1+l2<<2, b+80, aw, b+64, l2, as, dQ+15673, aw)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 15673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 98896
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+98279, b+32)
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
	bo = B + 6863
	goto aw
ax:
	bp = 1
	goto ay
az:
	bq = B + 98896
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
	Fn393(m, dA+15654, t, dA+1936)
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
	dv = Fn404(m, U, dt, du)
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
	dc = Fn404(m, S, da, db)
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
	Fn393(m, c4+15654, aO, c4+1936)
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
	bJ = Fn600(m, A, es)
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
	bP = Fn415(m, aD)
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
	b7 = Fn404(m, N, b4, b5)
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
	bV = Fn415(m, aE)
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
	bZ = Fn415(m, aF)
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
	cm = Fn635(m, l, f)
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
	cr = Fn415(m, aJ)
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
	cC = Fn415(m, aK)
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
	cV = Fn404(m, Q, cS, cT)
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
	do = Fn415(m, aS)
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
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 3759
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	d6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bb = Q + 5792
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
	d9 = m.Env.PyErr_Format(m, d8, Q+98279, b)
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
	Fn393(m, dW+3740, 2880, dW+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 3759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 24710
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, al+98279, b+32)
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
	bL = Fn404(m, V, bI, bJ)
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
	Fn393(m, dw+3740, E, dw+1936)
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
	dZ = Fn529(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, dY+3759, au)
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
	bb = Q + 6863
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
	bi = Fn415(m, az)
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
	bD = Fn415(m, aB)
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
	cA = Fn428(m, e6)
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
	cE = Fn428(m, fb)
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
	cM = Fn428(m, fj)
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
	cQ = Fn428(m, fo)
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
	c9 = Fn428(m, fz)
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
	dj = Fn428(m, fH)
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
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 42563
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	d6 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	bb = Q + 5792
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
	d9 = m.Env.PyErr_Format(m, d8, Q+98279, b)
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
	Fn393(m, dW+42544, 2922, dW+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 42563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 24710
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, al+98279, b+32)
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
	bL = Fn404(m, V, bI, bJ)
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
	Fn393(m, dw+42544, E, dw+1936)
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
	dZ = Fn529(m, l3, l1+l2<<2, b+64, au, b+80, l2, aq, dY+42563, au)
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
	bb = Q + 6863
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
	bi = Fn415(m, az)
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
	bD = Fn415(m, aB)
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
	cA = Fn428(m, e6)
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
	cE = Fn428(m, fb)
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
	cM = Fn428(m, fj)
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
	cQ = Fn428(m, fo)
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
	c9 = Fn428(m, fz)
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
	dj = Fn428(m, fH)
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
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dL, b, a0, dM, ay, az, a1, aA, a2, aB, dN, dO, a3, dP, a4, dQ int32
	var a5, aC, dR, aj, dS, dT, dU, ak, a6, a7, al, a8, aD, aE, a9, dV int32
	var ba, dW, bb, w, d, bc, dX, bd, dY, aF, dZ, J, be, E, d0, bf int32
	var bg, bh, d1, d2, d3, am, bi, bj, bk, bl, d4, d5, d6, bm, p, d7 int32
	var d8, aG, aH, bn, bo, bp, bq, K, br, F, bs, bt, an, bu, bv, bw int32
	var bx, d9, by, ea, bz, eb, c, bA, ec, x, bB, ed, ee, f, bC, bD int32
	var bE, bF, bG, ef, eg, eh, ei, bH, bI, bJ, bK, ej, bL, bM, bN, bO int32
	var y, ek, el, k, bP, bQ, em, bR, bS, en, eo, ep, eq, bT, er, L int32
	var bU, bV, bW, es, aI, et, N, bX, bY, bZ, eu, ev, ew, b0, b1, b2 int32
	var b3, ex, ey, G, b4, b5, ez, eA, b6, ao, ap, b7, b8, b9, ca, eB int32
	var eC, l, eD, cb, eE, cc, eF, eG, z, aJ, cd, eH, eI, H, ce, cf int32
	var cg, aK, eJ, eK, O, ch, ci, eL, eM, aL, aM, cj, ck, cl, cm, aN int32
	var cn, P, co, eN, eO, cp, cq, cr, cs, ct, cu, cv, cw, cx, aO, eP int32
	var eQ, e, cy, cz, cA, cB, cC, eR, eS, Q, eT, eU, aq, cD, cE, cF int32
	var cG, cH, cI, cJ, aP, eV, eW, ar, cK, cL, cM, cN, cO, eX, eY, cP int32
	var j, cQ, cR, cS, cT, cU, as, eZ, e0, n, cV, cW, e1, e2, s, cX int32
	var cY, e3, e4, cZ, R, c0, c1, e5, e6, aQ, aR, c2, c3, c4, c5, S int32
	var c6, aS, c7, c8, e7, e8, T, c9, da, db, dc, e9, fa, dd, de, df int32
	var dg, dh, aT, di, dj, dk, dl, dm, dn, do, U, V, W, I, X, Y int32
	var dp, dq, Z, dr, A, aa, ab, ac, ad, ae, af, ds, dt, aU, aV, aW int32
	var ag, du, ah, dv, dw, dx, dy, dz, aX, dA, g, h, i, dB, q, t int32
	var u, v, fb, aY, aZ, at, au, av, dC, B, C, D, dD, dE, r, o int32
	var dF, dG, aw, dH, dI, ax, dJ, dK, ai int32
	var fc int64
	var fd float64
	_, _, _ = dU, d0, d3
	dL = m.G0
	b = dL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dM
	fc = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fc
	if l3 == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto l
	}
	if ay == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16393
	d0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	bf = E + 5792
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if l2 < 1 {
		goto as
	}
	bg = 2
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	if l2 < 1 {
		goto au
	}
	bh = E + 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, E+98279, b)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	bk = m.G1
	Fn393(m, bk+16374, 3575, bk+1936)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
c:
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		ai = o
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		ai = o
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dK
	if dK != 0 {
		ai = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ai = o
	goto f
g:
	if D == 0 {
		r = B
		o = C
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		r = B
		o = C
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		r = B
		o = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = B
	o = C
	goto c
x:
	if 1073741823 < aY {
		B = at
		C = au
		D = av
		goto g
	}
	dC = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dC
	if dC != 0 {
		B = at
		C = au
		D = av
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	B = at
	C = au
	D = av
	goto g
b:
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = fb
	aZ = q
	at = t
	au = u
	av = v
	goto x
a:
	dB = m.G1
	Fn393(m, dB+16374, g, dB+1936)
	a = m.M
	q = f
	t = h
	u = 0
	v = i
	goto b
y:
	g = dA
	h = e
	i = j
	goto a
z:
	q = f
	t = e
	u = j
	v = j
	goto b
A:
	if ah == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if ag == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	dz = m.G1
	Fn393(m, dz+16374, du, dz+1936)
	a = m.M
	aX = 0
	if aU == aX {
		B = aV
		C = aX
		D = aW
		goto g
	}
	q = aU
	t = aV
	u = aX
	v = aW
	goto b
d:
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	aU = aa
	aV = ab
	aW = ac
	ag = ad
	du = ae
	ah = af
	goto A
C:
	dr = 0
	A = d
	aa = f
	ab = e
	ac = j
	ad = dr
	ae = as
	af = dr
	goto d
h:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto D
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	Z = 0
	if U == Z {
		aU = V
		aV = W
		aW = Z
		ag = Z
		du = X
		ah = Y
		goto A
	}
	A = U
	aa = V
	ab = W
	ac = Z
	ad = Z
	ae = X
	af = Y
	goto d
E:
	U = dk
	V = dl
	W = dm
	I = dn
	X = do
	Y = 0
	goto h
F:
	if bL == 0 {
		goto aw
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM <= 1073741823 {
		goto ax
	}
	r = c
	o = f
	goto c
q:
	bK = m.G1
	Fn393(m, bK+16374, 3578, bK+1936)
	a = m.M
	ej = m.G5
	r = ej
	o = 0
	goto c
i:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ec = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[9])))
	if x == 0 {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bB + 1
aA:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[10])))
	f = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483647), x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if f != 0 {
		goto aB
	}
	bG = m.G1
	Fn393(m, bG+16374, 3580, bG+1936)
	a = m.M
	r = c
	o = 0
	goto c
r:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d8 = m.G43
	if d7 == d8 {
		goto aC
	}
	K = p
	br = b + 68
	F = 0
	bs = -2147483648
aD:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	an = Fn404(m, K, br, bs)
	a = m.M
	if F == bt {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if an == 0 {
		goto q
	}
	d9 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < by {
		c = an
		goto i
	}
	ea = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = bz
	if bz != 0 {
		c = an
		goto i
	}
	eb = m.G5
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	c = an
	goto i
aE:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aF
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bl, d5)
	a = m.M
	if d6 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bm = Fn415(m, aF)
	a = m.M
	if bm == 0 {
		goto q
	}
	p = bm
	goto r
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bc + 1
aG:
	dX = m.G5
	if w != dX {
		c = w
		goto i
	}
	bd = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	aF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aF, dZ)
	a = m.M
	if J == 0 {
		goto aE
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		p = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
	p = J
	goto r
t:
	switch l2 + -1 {
	case 0:
		aD = 0
		goto J
	case 1:
		goto aH
	default:
		goto ap
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
u:
	aB = 0
	dN = m.G1
	dO = Fn529(m, l3, l1+l2<<2, b+64, aB, b+56, l2, ay, dN+16393, aB)
	a = m.M
	if dO < aB {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 != 0 {
		aC = a3
		goto aI
	}
	dP = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a4 {
		goto aJ
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a4 + 1
aJ:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	aC = a5
aI:
	if l2 != 0 {
		w = aC
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dR != 0 {
		w = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 16393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 98896
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, aj+98279, b+32)
	a = m.M
	goto l
v:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	goto u
ao:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto v
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aD != 0 {
		w = aD
		goto j
	}
	dV = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ba {
		goto aN
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = ba + 1
aN:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	w = bb
	goto j
aH:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	aD = al
	goto J
aq:
	bf = E + 6863
	goto ar
as:
	bg = 1
	goto at
au:
	bh = E + 98896
	goto av
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aQ:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	K = aG
	br = b + 64
	F = aH
	bs = 1
	goto aD
az:
	bJ = 0
	dk = bJ
	dl = bJ
	dm = c
	dn = d
	do = 3580
	goto E
aB:
	ef = m.G31
	if f == ef {
		goto L
	}
	eg = m.G30
	if f == eg {
		goto L
	}
	eh = m.G5
	if f != eh {
		goto aR
	}
L:
	ei = m.G31
	bL = base.B2i32(f == ei)
	goto F
aR:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bH <= bI {
		bL = bI
		goto F
	}
	g = 3581
	h = c
	i = bH
	goto a
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bO + 1
aS:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483647), y)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if k != 0 {
		goto aT
	}
	g = 3584
	h = c
	i = y
	goto a
ax:
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	aY = bN
	aZ = f
	at = c
	au = f
	av = 0
	goto x
aT:
	em = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[26])))
	if k != bR {
		goto aU
	}
	L = 1
k:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if L == 0 {
		goto aV
	}
	bW = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	et = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aI, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		q = f
		t = c
		u = N
		v = bX
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
	q = f
	t = c
	u = N
	v = bX
	goto b
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if b6 == 0 {
		goto aY
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[12])))
	l = Fn387(m, eC)
	a = m.M
	if l != 0 {
		goto aZ
	}
	g = 3587
	h = c
	i = 0
	goto a
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b7 {
		g = ao
		h = c
		i = y
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b8
	if b8 != 0 {
		g = ao
		h = c
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	g = ao
	h = c
	i = y
	goto a
aU:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	en = m.G36
	if bS != en {
		goto a0
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eo&-6 != 10 {
		L = 0
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = base.B2i32(er == 1)
	goto k
a0:
	ep = m.G35
	if bS == ep {
		fd = *(*float64)(unsafe.Add(a, uint32(k)+8))
		L = base.F64_eq(fd, float64(-1))
		goto k
	}
	eq = m.Env.PyObject_RichCompare(m, k, bR, int32(2))
	a = m.M
	bT = Fn428(m, eq)
	a = m.M
	if 0 <= bT {
		L = bT
		goto k
	}
	ao = 3584
	ap = k
	goto P
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
a1:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	G = m.Env.PyObject_VectorcallMethod(m, ey, b+64, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if G != 0 {
		goto a2
	}
	g = 3586
	h = c
	i = 0
	goto a
aW:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto R
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto a3
	}
	g = 3585
	h = c
	i = y
	goto a
R:
	b0 = 0
	b1 = Fn415(m, aI)
	a = m.M
	if b1 != 0 {
		q = f
		t = c
		u = b1
		v = b0
		goto b
	}
	g = 3585
	h = c
	i = b0
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a2:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[24])))
	b6 = Fn551(m, G, eA, 1)
	a = m.M
	if 0 <= b6 {
		goto aX
	}
	ao = 3586
	ap = G
	goto P
aY:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a4:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483647), aO)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if e != 0 {
		goto a5
	}
	g = 3589
	h = c
	i = aO
	goto a
aZ:
	eD = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[36])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if cc == 0 {
		goto a6
	}
	eF = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	z = eF
a7:
	aJ = 3587
	cd = 0
	if z != 0 {
		goto a8
	}
	U = 0
	V = f
	W = c
	I = l
	X = aJ
	Y = cd
	goto h
a6:
	eG = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	z = eG
	goto a7
a8:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[37])))
	H = m.Env.PyNumber_Multiply(m, eI, z)
	a = m.M
	if H == 0 {
		U = z
		V = f
		W = c
		I = l
		X = aJ
		Y = cd
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a9:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483647), aK)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if O == 0 {
		U = aK
		V = f
		W = c
		I = l
		X = aJ
		Y = H
		goto h
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eM = m.G43
	if eL == eM {
		goto ba
	}
	aN = 0
	cn = b + 64 | 4
	P = l
	co = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	cp = Fn404(m, P, cn, co)
	a = m.M
	Fn373(m, aN)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	cs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	cw = 0
	if cp != 0 {
		q = f
		t = c
		u = cp
		v = cw
		goto b
	}
	g = 3587
	h = c
	i = cw
	goto a
ba:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cj + 1
bc:
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ck + 1
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	aN = aM
	cn = b + 64
	P = aL
	co = 4
	goto bb
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		goto Z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
be:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32])))
	Q = Fn387(m, eS)
	a = m.M
	if Q == 0 {
		dk = 0
		dl = f
		dm = e
		dn = e
		do = 3590
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, eU, b+64, int32(-2147483646), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if aq == 0 {
		g = 3590
		h = e
		i = 0
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ + 1
bf:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), aP)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if ar == 0 {
		g = 3591
		h = e
		i = aP
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cP = 0
	j = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483646), cP)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if j == 0 {
		g = 3592
		h = e
		i = cP
		goto a
	}
	cS = Fn635(m, j, d)
	a = m.M
	if !(0 <= cS) {
		dA = 3593
		goto y
	}
	if cS == 0 {
		goto bh
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cT + 1
	goto z
bh:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
bi:
	as = 3595
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[12])))
	n = Fn387(m, e0)
	a = m.M
	if n == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
bj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	s = m.Env.PyObject_VectorcallMethod(m, e2, b+64, int32(-2147483647), cW)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if s == 0 {
		goto ah
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[24])))
	cZ = 0
	R = Fn398(m, s, e4, 1, cZ)
	a = m.M
	if R == cZ {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G43
	if e5 == e6 {
		goto bk
	}
	S = n
	c6 = b + 64 | 4
	aS = 0
	c7 = -2147483645
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	c8 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	T = Fn404(m, S, c6, c7)
	a = m.M
	Fn373(m, aS)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c9 {
		goto aj
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = da
	if da != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	if T == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dd = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto am
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	if dd == 0 {
		goto bm
	}
	q = f
	t = e
	u = dd
	v = j
	goto b
ah:
	aT = 0
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if di <= 1073741823 {
		goto bn
	}
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
bk:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c3 + 1
bp:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	S = aQ
	c6 = b + 64
	aS = aR
	c7 = 4
	goto bl
bm:
	dA = 3595
	goto y
bn:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		A = d
		aa = f
		ab = e
		ac = j
		ad = s
		ae = as
		af = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = d
	aa = f
	ab = e
	ac = j
	ad = s
	ae = as
	af = aT
	goto d
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f6 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 56334
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 24710
	ee = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = Z + 5792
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
	eh = m.Env.PyErr_Format(m, eg, Z+98279, b)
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
	Fn393(m, d2+56323, 5723, d2+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 56334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 24710
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aD+98279, b+32)
	a = m.M
	goto k
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	ei = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[44])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[44])))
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
	bw = Fn578(m, H, I)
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
	bH = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[45])))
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
	ez = Fn712(m, b+64)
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
	Fn393(m, dE+56323, r, dE+1936)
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
	d9 = Fn529(m, l3, l1+l2<<2, b+64, aM, b+80, l2, aI, d8+56334, aM)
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
	bn = Z + 6863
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
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[45])))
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
	eK = Fn712(m, b+92)
	a = m.M
	if eK < b0 {
		ba = b0
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = eL
aS:
	eM = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[44])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[46])))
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
	cj = Fn405(m, k, V)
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
	g = Fn595(m, am, ae, cq)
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
	dm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[44])))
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
	eZ = Fn426(m, c, x, 0)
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
	cx = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[44])))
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
	u = Fn649(m, f, K)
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
	cJ = Fn578(m, y, g)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[45])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[45])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[44])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[44])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[44])))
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
	W = Fn399(m, N, O, a9)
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[47])))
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
	P = Fn577(m, z, X, 1)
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
	dd = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[45])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[44])))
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
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dJ, b, e, dK, dL, a7, ay, dM, dN, dO, v, a8, az, dP, dQ int32
	var j, a9, ba, bb, bc, dR, dS, dT, dU, bd, be, bf, bg, bh, aj, dV int32
	var dW, dX, dY, R, aA, bi, bj, bk, bl, dZ, aB, d0, S, bm, bn, d1 int32
	var d2, d3, bo, aC, aD, aE, aF, bp, bq, br, w, d4, bs, d5, bt, d6 int32
	var d7, k, bu, bv, d8, bw, d9, bx, ea, eb, l, by, bz, ec, ed, ee int32
	var ef, bA, aG, bB, bC, bD, bE, bF, eg, aH, eh, T, bG, bH, ei, ej int32
	var ek, bI, aI, x, el, bJ, em, bK, en, eo, n, bL, bM, ep, bN, eq int32
	var bO, er, es, y, bP, bQ, et, bR, bS, bT, eu, ev, ak, ew, ex, ey int32
	var bU, bV, ez, aJ, eA, U, bW, bX, eB, eC, eD, bY, aK, z, eE, bZ int32
	var eF, b0, eG, eH, o, b1, aL, b2, b3, eI, b4, eJ, b5, eK, eL, A int32
	var b6, b7, eM, b8, b9, eN, aM, B, eO, ca, aN, cb, aO, cc, eP, V int32
	var W, X, C, cd, eQ, eR, eS, eT, eU, eV, Y, ce, cf, cg, ch, ci int32
	var cj, eW, al, ck, cl, aP, aQ, D, E, cm, am, cn, co, cp, cq, cr int32
	var cs, ct, r, s, t, u, aR, cu, F, cv, G, cw, p, f, cx, eX int32
	var aS, eY, Z, cy, cz, eZ, e0, e1, cA, q, e2, cB, e3, cC, e4, e5 int32
	var g, cD, cE, e6, e7, e8, e9, cF, fa, cG, aT, cH, aU, aV, cI, cJ int32
	var aW, cK, fb, aa, cL, aX, aY, cM, fc, cN, aZ, H, fd, fe, ff, an int32
	var a0, cO, a1, cP, fg, cQ, a2, cR, fh, cS, ab, a3, fi, ao, cT, cU int32
	var fj, fk, ap, cV, cW, cX, cY, cZ, c0, aq, c1, ac, fl, fm, fn, fo int32
	var c2, c3, c4, fp, fq, fr, fs, ar, ft, a4, fu, fv, ad, fw, fx, fy int32
	var fz, c5, c6, c7, c8, fA, fB, ae, fC, fD, fE, a5, I, c9, fF, fG int32
	var fH, fI, fJ, fK, da, J, db, dc, dd, de, df, dg, dh, fL, as, di int32
	var dj, a6, af, fM, fN, ag, dk, dl, K, fO, fP, L, dm, dn, do, at int32
	var dp, dq, N, fQ, fR, O, dr, ds, ah, fS, fT, P, dt, du, dv, dw int32
	var au, dx, dy, c, d, av, dz, dA, h, i, aw, dB, dC, dD, dE, ai int32
	var ax, dF, dG, fU, dH, fV, dI int32
	_ = fk
	Q = 0
	dJ = m.G0
	b = dJ - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dK {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		dI = Q
	}
ap:
	m.G0 = b + 48
	return dI
h:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dI = fV
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
	goto h
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fU == 0 {
		goto c
	}
	dH = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, dH+66501, ai, dH+1003)
	a = m.M
	goto c
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aw == 0 {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dC
	if dC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j:
	if i == 0 {
		ai = h
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		ai = h
		goto d
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		ai = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ai = h
	goto d
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if av == 0 {
		h = c
		i = d
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		h = c
		i = d
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dA
	if dA != 0 {
		h = c
		i = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	h = c
	i = d
	goto b
x:
	h = 1278
	i = 0
	goto b
y:
	c = 1279
	d = 0
	goto a
z:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[48])))
	O = m.Env.PyUnicode_Concat(m, fR, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O != 0 {
		goto aq
	}
	c = 1281
	d = N
	goto a
A:
	Fn1960(m, l1, s, r, t)
	a = m.M
	c = 1286
	d = 0
	goto a
B:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[49])))
	ag = m.Env.PyUnicode_Concat(m, fN, af)
	a = m.M
	if ag != 0 {
		goto ar
	}
	c = 1292
	d = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	goto c
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fw = m.G31
	if ad == fw {
		goto D
	}
	fx = m.G30
	if ad == fx {
		goto D
	}
	fy = m.G5
	if ad != fy {
		goto as
	}
D:
	fz = m.G31
	c7 = base.B2i32(ad == fz)
at:
	if c7 != 0 {
		goto au
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c8
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ae = m.Env.PyObject_Repr(m, fB)
	a = m.M
	if ae != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = 1293
	i = c8
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 0 {
		goto aw
	}
	cu = 0
	p = cu
	f = cu
m:
	cx = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	eY = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aS, eY)
	a = m.M
	if Z == 0 {
		goto ax
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		q = Z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cy + 1
	q = Z
E:
	e2 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[52])))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cC == 0 {
		goto ay
	}
	e4 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, q, cB)
	a = m.M
	g = e4
az:
	if g != 0 {
		goto aA
	}
	Fn1960(m, l1, s, r, t)
	a = m.M
	c = 1286
	d = q
	goto a
n:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aQ
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	if am == cn {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ct
	if ct != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
F:
	d4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[53])))
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bt == 0 {
		goto aB
	}
	d6 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, w, bs)
	a = m.M
	k = d6
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if k != 0 {
		goto aD
	}
	c = 1278
	d = 0
	goto a
ao:
	if l2 != 0 {
		goto aE
	}
	c = 1294
	d = 0
	goto a
an:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bp
	if l2 == bp {
		r = aD
		s = aE
		t = aF
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		aP = l2
		aQ = aD
		D = aE
		E = aF
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq + 1
	aP = l2
	aQ = aD
	D = aE
	E = aF
	goto n
am:
	dL = m.G5
	if l2 == dL {
		goto aF
	}
	a7 = 1251
	ay = 0
	if l2 == ay {
		c = a7
		d = ay
		goto a
	}
	dM = m.G1
	dN = m.G10
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	m.Env.PyErr_SetString(m, dO, dM+64609)
	a = m.M
	c = a7
	d = ay
	goto a
aF:
	v = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aG:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	j = m.Env.PyObject_VectorcallMethod(m, dQ, b, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb
	bc = 1275
	if j == bb {
		c = bc
		d = az
		goto a
	}
	dR = m.G31
	if j == dR {
		goto H
	}
	dS = m.G30
	if j == dS {
		goto H
	}
	dT = m.G5
	if j != dT {
		goto aH
	}
H:
	dU = m.G31
	bf = base.B2i32(j == dU)
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if bf == 0 {
		goto aJ
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = m.G6
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	R = Fn1968(m, dY, b+4, -2147483647, aj)
	a = m.M
	Fn1910(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	if R != 0 {
		goto aK
	}
	ai = 1276
	goto d
aH:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if be < bd {
		c = bc
		d = bd
		goto a
	}
	bf = be
	goto aI
aJ:
	bl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[50])))
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aB, d0)
	a = m.M
	if S == 0 {
		goto aL
	}
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bm + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	w = S
	goto F
aK:
	aA = 0
	Fn2007(m, R, aA, aA, aA)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	h = 1276
	i = bk
	goto b
aL:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto K
	}
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bn, d2)
	a = m.M
	if d3 != 0 {
		goto aN
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	h = 1278
	i = bo
	goto b
K:
	aC = Fn1978(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	if aC != 0 {
		w = aC
		goto F
	}
	goto x
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aE:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < br {
		a6 = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = br + 1
	a6 = l2
	goto k
aB:
	d7 = m.Env.PyObject_GetAttr(m, w, bs)
	a = m.M
	k = d7
	goto aC
aD:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	d8 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[57])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bx == 0 {
		goto aO
	}
	ea = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	l = ea
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[58])))
	ef = m.Env.PyObject_GetOptionalAttr(m, ed, ee, b)
	a = m.M
	if ef != 0 {
		goto aQ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bA + 1
aR:
	bB = l
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bB
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	bF = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[50])))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[56])))
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aH, eh)
	a = m.M
	if T == bE {
		goto aT
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	x = T
aV:
	el = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
	em = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bK == 0 {
		goto aW
	}
	en = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, x, bJ)
	a = m.M
	n = en
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if n != 0 {
		goto aY
	}
	h = 1279
	i = 0
	goto b
aO:
	eb = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	l = eb
	goto aP
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	if aG != 0 {
		bB = aG
		goto aS
	}
	c = 1277
	d = 0
	goto a
aT:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto O
	}
	ei = m.G11
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bH, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	c = 1279
	d = bI
	goto a
O:
	aI = Fn1978(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	if aI == 0 {
		goto y
	}
	x = aI
	goto aV
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aW:
	eo = m.Env.PyObject_GetAttr(m, x, bJ)
	a = m.M
	n = eo
	goto aX
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ep = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[57])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bO == 0 {
		goto a0
	}
	er = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, n, bN)
	a = m.M
	y = er
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if et != y {
		goto a2
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ak = m.Env.PyObject_Repr(m, ev)
	a = m.M
	if ak != 0 {
		goto a3
	}
	h = 1281
	i = bT
	goto b
a0:
	es = m.Env.PyObject_GetAttr(m, n, bN)
	a = m.M
	y = es
	goto a1
a2:
	bV = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[50])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[56])))
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aJ, eA)
	a = m.M
	if U == 0 {
		goto a4
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	z = U
a6:
	eE = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[53])))
	eF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if b0 == 0 {
		goto a7
	}
	eG = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, z, bZ)
	a = m.M
	o = eG
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	b1 = 1282
	aL = 0
	if o == aL {
		c = b1
		d = aL
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	eI = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[59])))
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b5 == 0 {
		goto a9
	}
	eK = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, o, b4)
	a = m.M
	A = eK
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	if A == 0 {
		c = b1
		d = aL
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto T
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if eM != A {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aM = eN
bb:
	B = *(*int32)(unsafe.Add(a, uint32(aM)))
	if B == 0 {
		goto bc
	}
	eO = m.G5
	if B != eO {
		goto bd
	}
bc:
	ca = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if ca != 0 {
		aM = ca
		goto bb
	}
	aN = 0
	V = aN
	W = aN
	X = aN
be:
	C = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cd + 1
bf:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eT
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Y = m.Env.PyObject_VectorcallMethod(m, eV, b, int32(-2147483643), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	if Y == cg {
		r = V
		s = W
		t = X
		goto l
	}
	ch = Fn2298(m, l0, Y, b+44)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if ch == 1 {
		goto bg
	}
	if ch != 0 {
		r = V
		s = W
		t = X
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = eW
	aQ = V
	D = W
	E = X
	goto n
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[61])))
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ey = m.G17
	if ex == ey {
		N = ak
		goto z
	}
	bU = Fn2310(m, ak, ew)
	a = m.M
	if bU != 0 {
		N = bU
		goto z
	}
	c = 1281
	d = 0
	goto a
a4:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto X
	}
	eB = m.G11
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bX, eC)
	a = m.M
	if eD != 0 {
		goto bh
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bY
	c = 1282
	d = bY
	goto a
X:
	aK = Fn1978(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	if aK != 0 {
		z = aK
		goto a6
	}
	c = 1282
	d = 0
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a7:
	eH = m.Env.PyObject_GetAttr(m, z, bZ)
	a = m.M
	o = eH
	goto a8
a9:
	eL = m.Env.PyObject_GetAttr(m, o, b4)
	a = m.M
	A = eL
	goto ba
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cb + 1
bi:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc + 1
bj:
	eP = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	V = B
	W = aO
	X = eP
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = W
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
aw:
	F = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cv + 1
bk:
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	if G == 0 {
		p = 0
		f = F
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		p = G
		f = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cw + 1
	p = G
	f = F
	goto m
ax:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bl
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cz, e0)
	a = m.M
	if e1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cA = Fn1978(m, aS)
	a = m.M
	if cA == 0 {
		goto A
	}
	q = cA
	goto E
ay:
	e5 = m.Env.PyObject_GetAttr(m, q, cB)
	a = m.M
	g = e5
	goto az
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if f == g {
		ao = 1
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+84))
	if -1 < e7 {
		goto s
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if e8&64 == 0 {
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < cF {
		goto Z
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fa&64 == 0 {
		goto Z
	}
	cG = 1
	if f == g {
		aa = cG
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aT == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if 1 <= cH {
		goto bn
	}
	cL = 0
bo:
	ao = cL
r:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto aa
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if u == 0 {
		goto ab
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if fj == p {
		goto ab
	}
	fk = m.Env.PyException_SetTraceback(m, u, p)
	a = m.M
ab:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = u
	if ap == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	if ao != 0 {
		goto bp
	}
	Fn1960(m, l1, s, r, t)
	a = m.M
	c = 1284
	d = aq
	goto a
s:
	fi = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ao = fi
	goto r
Z:
	if cF&67108864 == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aX {
		goto bq
	}
	a3 = 0
ac:
	ao = a3
	goto r
e:
	cL = aa
	goto bo
bm:
	aW = f
br:
	if aW == 0 {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if cK != g {
		aW = cK
		goto br
	}
	aa = cG
	goto e
bn:
	aU = aT + 16
	aV = cH + -1
bt:
	cI = *(*int32)(unsafe.Add(a, uint32(aU)))
	cJ = base.B2i32(cI == g)
	if cI == g {
		aa = cJ
		goto e
	}
	if aV != 0 {
		aU = aU + 4
		aV = aV + -1
		goto bt
	}
	aa = cJ
	goto e
bs:
	fb = m.G14
	aa = base.B2i32(g == fb)
	goto e
bq:
	aY = g + 16
	cM = aX
bu:
	fc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f == fc {
		goto bv
	}
	cN = cM + -1
	if cN != 0 {
		aY = aY + 4
		cM = cN
		goto bu
	}
	aZ = 0
bw:
	H = *(*int32)(unsafe.Add(a, uint32(g+16+aZ<<2)))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto f
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if ff&64 == 0 {
		goto f
	}
	an = 1
	if f == H {
		ab = an
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if a0 == 0 {
		goto bx
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if cO < 1 {
		goto f
	}
	a1 = a0 + 16
	cP = cO
by:
	fg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fg == H {
		ab = an
		goto g
	}
	cQ = cP + -1
	if cQ == 0 {
		goto f
	}
	a1 = a1 + 4
	cP = cQ
	goto by
bv:
	a3 = 1
	goto ac
g:
	a3 = ab
	goto ac
bz:
	ab = 0
	goto g
f:
	cS = aZ + 1
	if cS != aX {
		aZ = cS
		goto bw
	}
	goto bz
bx:
	a2 = f
bA:
	if a2 == 0 {
		goto bB
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cR != H {
		a2 = cR
		goto bA
	}
	ab = an
	goto g
bB:
	fh = m.G14
	if H == fh {
		ab = an
		goto g
	}
	goto f
bp:
	c1 = m.G1
	Fn1958(m, c1+66467, 1284, c1+1003)
	a = m.M
	Fn1959(m, l1, b+40, b+32, b+36)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fl = m.G31
	if ac == fl {
		goto ad
	}
	fm = m.G30
	if ac == fm {
		goto ad
	}
	fn = m.G5
	if ac != fn {
		goto bC
	}
ad:
	fo = m.G31
	c4 = base.B2i32(ac == fo)
bD:
	if c4 != 0 {
		goto bE
	}
	fp = m.Env.PyThreadState_Get(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2003(m, fp, fq, fr, fs)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	Fn1960(m, l1, s, r, t)
	a = m.M
	c = 1288
	d = ar
	goto a
bC:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto bD
	}
	Fn1960(m, l1, s, r, t)
	a = m.M
	c = 1287
	d = c2
	goto a
bE:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1910(m, ft)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	fu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn1910(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	fv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1910(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	Fn1960(m, l1, s, r, t)
	a = m.M
	goto C
as:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto at
	}
	c = 1290
	d = c5
	goto a
au:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c9 + 1
bF:
	fF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	da = 0
	J = m.Env.PyObject_VectorcallMethod(m, fK, b, int32(-2147483643), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	dd = 1294
	if J == 0 {
		c = dd
		d = da
		goto a
	}
	de = Fn2298(m, l0, J, b+44)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	if de == 1 {
		goto bG
	}
	if de != 0 {
		c = dd
		d = dh
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a6 = fL
	goto k
av:
	fC = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[61])))
	fD = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fE = m.G17
	if fD == fE {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
		af = ae
		goto B
	}
	a5 = Fn2310(m, ae, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	if a5 != 0 {
		af = a5
		goto B
	}
	h = 1293
	i = 0
	goto b
bG:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	L = Fn1968(m, fP, b+4, -2147483647, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	Fn1910(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	dm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	do = 1291
	if L == 0 {
		c = do
		d = K
		goto a
	}
	at = 0
	Fn2007(m, L, at, at, at)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = do
	d = at
	goto a
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	fS = m.G6
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	P = Fn1968(m, fT, b+4, -2147483647, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	Fn1910(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	dw = 1280
	if P == dv {
		c = dw
		d = ah
		goto a
	}
	au = 0
	Fn2007(m, P, au, au, au)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto al
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = dw
	d = au
	goto a
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aS, b, e, aT, aU, I, aV, aW, aX, aY, J, v, aZ, K, a0 int32
	var a1, l, L, N, a2, p, a3, q, a4, O, a5, a6, w, a7, P, a8 int32
	var a9, f, Q, R, S, ba, bb, T, U, x, V, W, X, bc, Y, y int32
	var bd, Z, be, bf, g, aa, ab, bg, bh, bi, r, ac, z, ad, ae, af int32
	var ag, ah, bj, ai, bk, s, aj, ak, al, A, am, bl, an, B, bm, ao int32
	var bn, bo, n, k, ap, bp, aq, C, bq, ar, br, bs, o, as, at, bt int32
	var bu, au, D, bv, av, bw, bx, h, aw, ax, by, bz, bA, t, ay, E int32
	var az, aA, aB, aC, aD, bB, bC, bD, bE, bF, bG, aE, aF, bH, bI, aG int32
	var F, bJ, aH, bK, bL, i, aI, aJ, bM, bN, bO, u, aK, G, aL, aM int32
	var aN, aO, aP, H, bP, bQ, bR, bS, bT, bU, c, d, bV, aQ, bW, aR int32
	j = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aR = j
	}
t:
	m.G0 = b + 48
	return aR
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = bW
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2598(m, l0)
	a = m.M
	goto l
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bV == 0 {
		goto b
	}
	aQ = m.G1
	Fn2750(m)
	a = m.M
	Fn2586(m, aQ+13394, d, aQ+1061)
	a = m.M
	goto b
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2703(m, k, bP, bQ, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2564(m, bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2564(m, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2564(m, bU)
	a = m.M
	c = k
	d = H
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	bH = m.G5
	if n == bH {
		goto d
	}
	bI = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[66])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aH == 0 {
		goto v
	}
	bK = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, F, aG)
	a = m.M
	i = bK
w:
	aI = 276
	if i == 0 {
		c = l1
		d = aI
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ + 1
x:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bO, b+12, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto e
	}
	G = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		aM = G
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL
y:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		c = l1
		d = aI
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	goto b
n:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn2752(m, k, b+28, b+24, b+20)
	a = m.M
	Fn2702(m, k, b+40, b+36, b+32)
	a = m.M
	bp = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[66])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ar == ap {
		goto z
	}
	br = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, C, aq)
	a = m.M
	o = br
A:
	if o != 0 {
		goto B
	}
	H = 275
	goto c
f:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ao == am {
		goto C
	}
	bn = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, B, an)
	a = m.M
	n = bn
D:
	if n != 0 {
		goto u
	}
	c = l1
	d = 275
	goto a
s:
	if l2 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < al {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	A = l2
	goto f
r:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	I = 263
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aV = m.G1
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+64609)
	a = m.M
	c = l1
	d = I
	goto a
E:
	aY = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[63])))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if K == 0 {
		goto F
	}
	a0 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	l = a0
G:
	if l != 0 {
		goto H
	}
	c = l1
	d = 267
	goto a
F:
	a1 = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	l = a1
	goto G
H:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	a2 = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if l == a2 {
		goto I
	}
	a4 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[63])))
	if q == 0 {
		goto J
	}
	a5 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, O)
	a = m.M
	w = a5
K:
	if w != 0 {
		goto L
	}
	c = l1
	d = 268
	goto a
I:
	a7 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	if q == 0 {
		goto M
	}
	a8 = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, P)
	a = m.M
	f = a8
N:
	Q = 270
	if f == 0 {
		c = l1
		d = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
O:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	T = m.Env.PyObject_VectorcallMethod(m, bb, b+12, int32(-2147483647), S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	x = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		W = x
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V
P:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if T == 0 {
		c = l1
		d = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	bc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[66])))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if Z == 0 {
		goto Q
	}
	be = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, y, Y)
	a = m.M
	g = be
R:
	aa = 271
	if g == 0 {
		c = l1
		d = aa
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
S:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = m.Env.PyObject_VectorcallMethod(m, bi, b+12, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	z = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ae = z
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad
T:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if r == 0 {
		c = l1
		d = aa
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = Fn2749(m, l0, bj, b+44)
	a = m.M
	if ai == 1 {
		goto U
	}
	if ai != 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = bk
	goto f
J:
	a6 = m.Env.PyObject_GetAttr(m, p, O)
	a = m.M
	w = a6
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	goto b
M:
	a9 = m.Env.PyObject_GetAttr(m, p, P)
	a = m.M
	f = a9
	goto N
Q:
	bf = m.Env.PyObject_GetAttr(m, y, Y)
	a = m.M
	g = bf
	goto R
U:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
C:
	bo = m.Env.PyObject_GetAttr(m, B, an)
	a = m.M
	n = bo
	goto D
z:
	bs = m.Env.PyObject_GetAttr(m, C, aq)
	a = m.M
	o = bs
	goto A
B:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bt = m.G5
	if o == bt {
		goto j
	}
	bu = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if av == 0 {
		goto V
	}
	bw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, D, au)
	a = m.M
	h = bw
W:
	aw = 276
	if h == 0 {
		H = aw
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ax + 1
X:
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	t = m.Env.PyObject_VectorcallMethod(m, bA, b+12, int32(-2147483646), int32(0))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto k
	}
	E = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		aA = E
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto k
	}
	aA = az
Y:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if t == 0 {
		H = aw
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2703(m, k, bB, bC, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2614(m, k, bE, bF, bG)
	a = m.M
	c = k
	d = 273
	goto a
V:
	bx = m.Env.PyObject_GetAttr(m, D, au)
	a = m.M
	h = bx
	goto W
v:
	bL = m.Env.PyObject_GetAttr(m, F, aG)
	a = m.M
	i = bL
	goto w
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3044(m, l0)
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
	Fn3213(m)
	a = m.M
	Fn3033(m, dN+14123, Z, dN+1449)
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
	ds = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[69])))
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
	dy = Fn3212(m, l0, H, b+28)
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
	Fn3061(m, fp, fq, fr, fs)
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
	Fn3033(m, cP+14101, N, cP+1449)
	a = m.M
	Fn3215(m, l1, b+16, b+20, b+24)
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
	cW = Fn3212(m, l0, G, b+28)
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
	cq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[70])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[71])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[72])))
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
	by = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[73])))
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
	m.Env.PyErr_SetString(m, dU, dS+64609)
	a = m.M
	d = aU
	goto a
aP:
	dV = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[70])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[75])))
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
	J = Fn3032(m, S, bc, bd)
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
	bk = Fn3212(m, l0, J, b+28)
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[76])))
	bA = Fn3258(m, s, ee)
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
	bD = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[77])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[78])))
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[79])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[78])))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[80])))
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
	es = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[78])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[80])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[77])))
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
	aD = Fn3040(m, aC)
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
	aF = Fn3040(m, aE)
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
	aI = Fn3040(m, aH)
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
	ci = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[77])))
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
	fb = m.Env.Py_EnterRecursiveCall(m, fa+15237)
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
	m.Env.PyErr_SetString(m, ff, fd+46857)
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
	fx = m.Env.Py_EnterRecursiveCall(m, fw+15237)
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
	m.Env.PyErr_SetString(m, fB, fz+46857)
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
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, eH, b, eI, aJ, aK, bj, eJ, eK, A, am, eL, eM, eN, an, bk int32
	var c, Y, B, eO, aL, C, eP, bl, aM, ao, eQ, eR, eS, bm, bn, bo int32
	var aN, bp, eT, D, f, h, eU, bq, eV, br, eW, eX, p, bs, eY, aO int32
	var eZ, Z, bt, bu, e0, e1, e2, aP, aQ, E, e3, bv, e4, bw, e5, e6 int32
	var F, bx, by, bz, bA, bB, aR, bC, bD, bE, bF, bG, bH, bI, e7, aS int32
	var e8, aa, bJ, bK, e9, fa, fb, bL, s, fc, bM, fd, bN, fe, ff, t int32
	var bO, bP, fg, bQ, fh, bR, fi, fj, bS, bT, bU, bV, fk, bW, fl, bX int32
	var fm, fn, n, bY, bZ, fo, fp, g, b0, aT, b1, b2, b3, b4, fq, fr int32
	var fs, ft, b5, b6, aU, b7, b8, b9, fu, aV, fv, ab, ca, cb, fw, fx int32
	var fy, cc, u, fz, cd, fA, ce, fB, fC, q, cf, cg, fD, fE, ap, aq int32
	var ch, ci, cj, ck, ac, S, cl, cm, fF, fG, ad, cn, co, cp, cq, cr int32
	var cs, ct, T, cu, cv, cw, cx, cy, cz, aW, cA, cB, G, H, I, J int32
	var cC, cD, cE, cF, i, j, k, cG, ar, cH, cI, cJ, cK, cL, v, r int32
	var as, cM, cN, aX, cO, fH, e, fI, K, fJ, o, fK, fL, fM, ae, aY int32
	var aZ, cP, cQ, a0, a1, cR, a2, fN, a3, cS, fO, cT, a4, cU, a5, a6 int32
	var cV, cW, a7, cX, fP, l, at, fQ, fR, cY, cZ, c0, U, au, av, fS int32
	var fT, aw, c1, c2, c3, c4, c5, a8, c6, c7, c8, c9, da, db, dc, dd int32
	var de, a9, df, fU, af, L, x, fV, dg, fW, fX, fY, fZ, f0, ba, dh int32
	var bb, di, f1, dj, bc, dk, f2, f3, bd, dl, d, dm, dn, do, f4, f5 int32
	var ax, dp, dq, dr, ds, dt, du, ay, dv, dw, dx, dy, dz, az, dA, dB int32
	var dC, aA, dD, dE, dF, dG, dH, dI, dJ, ag, dK, w, be, f6, dL, dM int32
	var bf, dN, ah, dO, bg, dP, dQ, ai, aj, dR, dS, dT, aB, dU, dV, dW int32
	var dX, dY, dZ, V, aC, aD, f7, f8, aE, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, N, O, P int32
	var Q, R, bh, y, ak, ek, aF, el, em, en, eo, ep, eq, aG, er, es int32
	var aH, et, eu, ev, ew, ex, ey, z, ez, eA, eB, W, X, eC, eD, aI int32
	var eE, eF, eG, al int32
	var f9 int64
	_, _, _, _ = eN, eS, fT, f8
	bi = 0
	eH = m.G0
	b = eH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	eI = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f9
	if l3 == bi {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 71634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 98896
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, ao+98279, b)
	a = m.M
d:
	eG = m.G1
	Fn4117(m, eG+71605, 816, eG+1880)
	a = m.M
	al = 0
f:
	m.G0 = b + 96
	return al
Q:
	eU = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[82])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if br == 0 {
		goto aw
	}
	eW = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	p = eW
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto ay
	}
	cE = 818
az:
	cF = 0
	i = cF
	j = cF
	k = cE
b:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == cG {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	if i == cJ {
		v = j
		r = k
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		v = j
		r = k
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		v = j
		r = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = j
	r = k
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	cO = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if cO == aX {
		e = aX
		goto aA
	}
	fH = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	e = fH
aA:
	fI = m.G65
	K = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = m.G64
	if e == K {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if e == o {
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < fL {
		goto R
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fM&64 == 0 {
		goto R
	}
	if K == 0 {
		goto aB
	}
	ae = 1
	if e == K {
		l = ae
		goto a
	}
	if e == o {
		l = ae
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aY != 0 {
		goto aC
	}
	aZ = e
aD:
	if aZ == 0 {
		goto aE
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cP != K {
		aZ = cP
		goto aD
	}
	l = ae
a:
	at = l
n:
	cY = at
aF:
	if cY == 0 {
		goto aG
	}
m:
	cZ = m.G1
	Fn4117(m, cZ+71605, r, cZ+1880)
	a = m.M
	Fn4118(m, B, b+92, b+84, b+88)
	a = m.M
	c0 = m.Env.PyThreadState_Get(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto S
	}
	fS = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if fS == U {
		goto S
	}
	fT = m.Env.PyException_SetTraceback(m, av, U)
	a = m.M
S:
	aw = *(*int32)(unsafe.Add(a, uint32(c0)+88))
	*(*int32)(unsafe.Add(a, uint32(c0)+88)) = av
	if aw == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	if au == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	c5 = 825
	a8 = 0
	c6 = b + 88
	c7 = b + 84
	c8 = b + 92
	if U == a8 {
		N = a8
		O = c6
		P = c8
		Q = c5
		R = c7
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c9 {
		N = a8
		O = c6
		P = c8
		Q = c5
		R = c7
		goto e
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = da
	db = b + 88
	dc = b + 84
	dd = b + 92
	de = 825
	a9 = 0
	if da == a9 {
		ee = a9
		ef = U
		eg = db
		eh = dd
		ei = de
		ej = dc
		goto T
	}
	N = a9
	O = db
	P = dd
	Q = de
	R = dc
e:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	y = N
	ak = Q
h:
	ek = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = D
	if aF == 0 {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == 0 {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		goto t
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto u
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		goto u
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto v
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ex = m.G1
	Fn4117(m, ex+71605, ak, ex+1880)
	a = m.M
	W = 0
	X = v
U:
	if X == 0 {
		goto w
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eC {
		goto w
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eD
	if eD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI == 0 {
		al = W
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		al = W
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		al = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = W
	goto f
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bo + 1
aI:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bp + 1
aJ:
	eT = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	f = aN
	h = eT
	goto Q
aK:
	if A == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aL = eO
aL:
	C = *(*int32)(unsafe.Add(a, uint32(aL)))
	if C == 0 {
		goto aM
	}
	eP = m.G5
	if C != eP {
		goto aH
	}
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bl != 0 {
		aL = bl
		goto aL
	}
	aM = 0
	D = aM
	f = aM
	h = aM
	goto Q
O:
	if l2 != 1 {
		goto av
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bk + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	c = an
	goto x
P:
	eJ = m.G1
	eK = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, aJ, eJ+71634)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < 0 {
		goto aK
	}
	if l2 != 0 {
		c = A
		goto x
	}
	if A != 0 {
		c = A
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 71634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 98896
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, am+98279, b+32)
	a = m.M
	goto d
au:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	goto P
aw:
	eX = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	p = eX
	goto ax
c:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		W = ez
		X = z
		goto U
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	W = eB
	X = z
	goto U
V:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	z = ey
	goto c
ay:
	bs = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[83])))
	aO = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[84])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aO, eZ)
	a = m.M
	if Z == 0 {
		goto aP
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	E = Z
aR:
	e3 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[85])))
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bw == 0 {
		goto aS
	}
	e5 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, E, bv)
	a = m.M
	F = e5
aT:
	bx = 818
	if F != 0 {
		goto aU
	}
	by = bx
aV:
	bz = 0
	G = p
	H = bz
	I = bz
	J = by
i:
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		i = H
		j = I
		k = J
		goto b
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		i = H
		j = I
		k = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	j = I
	k = J
	goto b
W:
	cE = 819
	goto az
X:
	i = 0
	j = g
	k = 822
	goto b
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto Y
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	bC = Fn4240(m, p, F)
	a = m.M
	if bC < aR {
		G = p
		H = F
		I = aR
		J = bx
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto Z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto aa
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if bC == 0 {
		T = bF
		goto y
	}
	bI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[83])))
	aS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e7, aS, e8)
	a = m.M
	if aa == 0 {
		goto aW
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		s = aa
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
	s = aa
ab:
	fc = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[86])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bN == 0 {
		goto aX
	}
	fe = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, bM)
	a = m.M
	t = fe
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto aZ
	}
	i = s
	j = 0
	k = 819
	goto b
aP:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto ac
	}
	e0 = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bu, e1)
	a = m.M
	if e2 != 0 {
		goto a0
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	G = p
	H = aP
	I = aP
	J = 818
	goto i
ac:
	aQ = Fn4133(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	if aQ != 0 {
		E = aQ
		goto aR
	}
	by = 818
	goto aV
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
aS:
	e6 = m.Env.PyObject_GetAttr(m, E, bv)
	a = m.M
	F = e6
	goto aT
a1:
	aW = 0
	cA = 822
	cB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cB == aW {
		i = aW
		j = g
		k = cA
		goto b
	}
	G = cB
	H = aW
	I = g
	J = cA
	goto i
y:
	if f == 0 {
		goto z
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if h == 0 {
		z = T
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		z = T
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		z = T
		goto c
	}
	ey = T
	goto V
aW:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto a2
	}
	e9 = m.G11
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, bK, fa)
	a = m.M
	if fb == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bL = Fn4133(m, aS)
	a = m.M
	if bL == 0 {
		goto W
	}
	s = bL
	goto ab
aX:
	ff = m.Env.PyObject_GetAttr(m, s, bM)
	a = m.M
	t = ff
	goto aY
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto ad
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	fg = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[82])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fh)+76))
	if bR == 0 {
		goto a3
	}
	fi = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, t)
	a = m.M
	bS = fi
a4:
	bT = 0
	if bT <= bS {
		goto a5
	}
	G = t
	H = 0
	I = bT
	J = 819
	goto i
a3:
	fj = m.Env.PyObject_SetAttr(m, c, bQ, t)
	a = m.M
	bS = fj
	goto a4
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto ae
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	fk = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[87])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if bX == 0 {
		goto a6
	}
	fm = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	n = fm
a7:
	if n == 0 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bY + 1
a8:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	g = m.Env.PyObject_VectorcallMethod(m, fp, b+56, int32(-2147483647), bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto B
	}
	aT = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		b2 = aT
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto B
	}
	b2 = b1
a9:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if g == b4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fq = m.G31
	if g == fq {
		goto ag
	}
	fr = m.G30
	if g == fr {
		goto ag
	}
	fs = m.G5
	if g != fs {
		goto ba
	}
ag:
	ft = m.G31
	b7 = base.B2i32(g == ft)
bb:
	if b7 == 0 {
		T = g
		goto y
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[89])))
	fv = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aV, fv)
	a = m.M
	if ab == b8 {
		goto bc
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		u = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca + 1
	u = ab
ah:
	fz = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[90])))
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if ce == 0 {
		goto bd
	}
	fB = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, u, cd)
	a = m.M
	q = fB
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q != 0 {
		goto bf
	}
	i = u
	j = g
	k = 822
	goto b
a6:
	fn = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	n = fn
	goto a7
af:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	v = aU
	r = 820
	goto g
ba:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto bb
	}
	i = b5
	j = g
	k = 821
	goto b
bc:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto bg
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cb, fx)
	a = m.M
	if fy == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cc = Fn4133(m, aV)
	a = m.M
	if cc == 0 {
		goto X
	}
	u = cc
	goto ah
bd:
	fC = m.Env.PyObject_GetAttr(m, u, cd)
	a = m.M
	q = fC
	goto be
bf:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto ai
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	fD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fE = m.G43
	if fD == fE {
		goto bh
	}
	ac = q
	S = 0
	cl = b + 60
	cm = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fG
	ad = Fn4128(m, ac, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if S == 0 {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cr
	if ad == cr {
		goto a1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cs {
		goto ak
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ct
	if ct != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = g
	goto y
bh:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ch {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ch + 1
bj:
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ci {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ci + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto al
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	ac = aq
	S = ap
	cl = b + 56
	cm = 2
	goto bi
T:
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	N = ee
	O = eg
	P = eh
	Q = ei
	R = ej
	goto e
aG:
	df = *(*int32)(unsafe.Add(a, uint32(B)+88))
	fU = m.G71
	af = 0
	if df == af {
		y = af
		ak = r
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(df)+4))
	x = *(*int32)(unsafe.Add(a, uint32(fU)))
	if L == x {
		goto D
	}
	fV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fV)+84))
	if dg&67108864 == 0 {
		goto bl
	}
	fW = Fn4131(m, L, x)
	a = m.M
	bd = fW
am:
	if bd == 0 {
		y = af
		ak = r
		goto h
	}
D:
	dl = m.G1
	Fn4117(m, dl+71605, r, dl+1880)
	a = m.M
	Fn4118(m, B, b+88, b+84, b+92)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bm:
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	do = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, f5, b+56, int32(-2147483645), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto an
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if ax == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto ao
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto E
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto aq
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dz
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == dz {
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dB
	if dB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = D
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	if aA == dD {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if h == 0 {
		z = v
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		z = v
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ == 0 {
		ey = v
		goto V
	}
	z = v
	goto c
R:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, e, K)
	a = m.M
	if fQ != 0 {
		goto m
	}
	fR = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	cY = fR
	goto aF
aB:
	cT = 1
	if e == o {
		l = cT
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a4 == 0 {
		goto bp
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cU {
		goto bq
	}
	at = 0
	goto n
aE:
	fN = m.G14
	if K == fN {
		l = ae
		goto a
	}
	a3 = e
br:
	if a3 == 0 {
		goto bs
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cS != o {
		a3 = cS
		goto br
	}
	l = ae
	goto a
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if !(1 <= cQ) {
		at = 0
		goto n
	}
	a0 = aY + 16
	a1 = cQ + -1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = base.B2i32(cR == K) | base.B2i32(cR == o)
	if a2 != 0 {
		l = a2
		goto a
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto bt
	}
	l = a2
	goto a
bs:
	fO = m.G14
	at = base.B2i32(o == fO)
	goto n
bp:
	a7 = e
bu:
	if a7 == 0 {
		goto bv
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cX != o {
		a7 = cX
		goto bu
	}
	l = cT
	goto a
bq:
	a5 = a4 + 16
	a6 = cU + -1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(a5)))
	cW = base.B2i32(cV == o)
	if cV == o {
		l = cW
		goto a
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bw
	}
	l = cW
	goto a
bv:
	fP = m.G14
	l = base.B2i32(o == fP)
	goto a
bl:
	fX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if -1 < fY {
		goto j
	}
	if -1 < dg {
		goto j
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fZ&1073741824 == 0 {
		goto j
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if f0&64 == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if ba == 0 {
		goto bx
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if dh < 1 {
		y = af
		ak = r
		goto h
	}
	bb = ba + 16
	di = dh
by:
	f1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if f1 == x {
		goto D
	}
	dj = di + -1
	if dj == 0 {
		y = af
		ak = r
		goto h
	}
	bb = bb + 4
	di = dj
	goto by
j:
	f3 = m.Env.PyErr_GivenExceptionMatches(m, L, x)
	a = m.M
	bd = f3
	goto am
bx:
	bc = L
bz:
	if bc == 0 {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if dk != x {
		bc = dk
		goto bz
	}
	goto D
bA:
	f2 = m.G14
	bd = base.B2i32(x == f2)
	goto am
bo:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	w = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dK))) = be
	if w == be {
		goto bB
	}
	f6 = m.G5
	if w != f6 {
		goto bC
	}
bB:
	if w == 0 {
		goto I
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto I
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	dP = 0
	dQ = be
	ai = dP
	aj = dP
bD:
	Fn4118(m, ag, b+80, b+76, b+72)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dQ
	if aB == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aj == 0 {
		goto K
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto K
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if ai == 0 {
		goto L
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto L
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == 0 {
		goto as
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if f7 == V {
		goto as
	}
	f8 = m.Env.PyException_SetTraceback(m, aD, V)
	a = m.M
as:
	aE = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = aD
	if aE == 0 {
		goto M
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	d4 = 827
	d5 = b + 72
	d6 = b + 76
	d7 = b + 80
	if V == 0 {
		N = d
		O = d5
		P = d7
		Q = d4
		R = d6
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d8 {
		N = d
		O = d5
		P = d7
		Q = d4
		R = d6
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d9
	ea = b + 72
	eb = b + 76
	ec = b + 80
	ed = 827
	if d9 != 0 {
		N = d
		O = ea
		P = ec
		Q = ed
		R = eb
		goto e
	}
	ee = d
	ef = V
	eg = ea
	eh = ec
	ei = ed
	ej = eb
	goto T
bC:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dN {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN + 1
bE:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ah != 0 {
		goto bF
	}
	bg = 0
at:
	dQ = w
	ai = bg
	aj = bf
	goto bD
bF:
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dO {
		bg = ah
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dO + 1
	bg = ah
	goto at
}
func Fn6190(m *base.Module) int32 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[96])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	ag = Fn6215(m, b+204, b+208, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99]))) = ag
	if ag == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	ah = Fn6215(m, b+200, b+208, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = ah
	if ah == 0 {
		goto a
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	ai = Fn6215(m, b+196, b+208, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110]))) = ai
	if ai == 0 {
		goto a
	}
	e = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aj
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	ak = Fn6215(m, b+192, b+208, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))) = ak
	if ak == 0 {
		goto a
	}
	O = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	bO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[122])))
	al = Fn6215(m, b+188, b+208, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[123]))) = al
	if al == 0 {
		goto a
	}
	j = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	am = Fn6215(m, b+184, b+208, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	b0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	b1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[132])))
	an = Fn6215(m, b+180, b+208, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[133]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[136])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[137])))
	ao = Fn6215(m, b+176, b+208, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138]))) = ao
	if ao == 0 {
		goto a
	}
	r = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	ap = Fn6215(m, b+172, b+208, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	aq = Fn6215(m, b+168, b+208, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	cn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	co = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	ar = Fn6215(m, b+164, b+208, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148]))) = ar
	if ar == 0 {
		goto a
	}
	R = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96])))
	cs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	as = Fn6215(m, b+160, b+208, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	at = Fn6215(m, b+156, b+208, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154]))) = at
	if at == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	au = Fn6215(m, b+152, b+208, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157]))) = au
	if au == 0 {
		goto a
	}
	w = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[156])))
	av = Fn6215(m, b+148, b+208, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159]))) = av
	if av == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	aw = Fn6215(m, b+144, b+208, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	ax = Fn6215(m, b+140, b+208, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165]))) = ax
	if ax == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	ay = Fn6215(m, b+136, b+208, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	az = Fn6215(m, b+132, b+208, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96])))
	de = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	df = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	aA = Fn6215(m, b+128, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[176]))) = aA
	if aA == 0 {
		goto a
	}
	A = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	aB = Fn6215(m, b+124, b+208, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	aC = Fn6215(m, b+120, b+208, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96])))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
	aD = Fn6215(m, b+116, b+208, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[185]))) = aD
	if aD == 0 {
		goto a
	}
	D = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	dD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	aE = Fn6215(m, b+112, b+208, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	dJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	aF = Fn6215(m, b+108, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	dP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	aG = Fn6215(m, b+104, b+208, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196]))) = aG
	if aG == 0 {
		goto a
	}
	g = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dV
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aH
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	aI = Fn6215(m, b+100, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202]))) = aI
	if aI == 0 {
		goto a
	}
	f = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d5
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	aL = Fn6215(m, b+96, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	ef = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	aM = Fn6215(m, b+92, b+208, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213]))) = aM
	if aM == 0 {
		goto a
	}
	T = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	aN = Fn6215(m, b+88, b+208, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[216]))) = aN
	if aN == 0 {
		goto a
	}
	G = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = em
	en = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	aO = Fn6215(m, b+84, b+208, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221]))) = aO
	if aO == 0 {
		goto a
	}
	U = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = es
	et = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	eu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[223])))
	ev = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[224])))
	aP = Fn6215(m, b+80, b+208, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[225]))) = aP
	if aP == 0 {
		goto a
	}
	V = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	ez = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[227])))
	eA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[228])))
	aQ = Fn6215(m, b+76, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[229]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96])))
	eE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[231])))
	eF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	aR = Fn6215(m, b+72, b+208, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[233]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	eK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[236])))
	aS = Fn6215(m, b+68, b+208, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[237]))) = aS
	if aS == 0 {
		goto a
	}
	Y = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203])))
	eP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[239])))
	aT = Fn6215(m, b+64, b+208, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[240]))) = aT
	if aT == 0 {
		goto a
	}
	Z = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[96])))
	eT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[242])))
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[243])))
	aU = Fn6215(m, b+60, b+208, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[244]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	eZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	e0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
	aV = Fn6215(m, b+56, b+208, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	e6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	aW = Fn6215(m, b+52, b+208, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	fc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	aX = Fn6215(m, b+48, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257]))) = aX
	if aX == 0 {
		goto a
	}
	K = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[260])))
	aY = Fn6215(m, b+44, b+208, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261]))) = aY
	if aY == 0 {
		goto a
	}
	n = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	aZ = Fn6215(m, b+40, b+208, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265]))) = aZ
	if aZ == 0 {
		goto a
	}
	o = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	fv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267])))
	fw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	a0 = Fn6215(m, b+36, b+208, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[269]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	fA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[271])))
	fB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[272])))
	a1 = Fn6215(m, b+32, b+208, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[273]))) = a1
	if a1 == 0 {
		goto a
	}
	i = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	a2 = Fn6215(m, b+28, b+208, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278]))) = a2
	if a2 == 0 {
		goto a
	}
	d = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fT
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	a5 = Fn6215(m, b+24, b+208, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287]))) = a5
	if a5 == 0 {
		goto a
	}
	p = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[290])))
	f5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	a6 = Fn6215(m, b+20, b+208, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292]))) = a6
	if a6 == 0 {
		goto a
	}
	ab = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[191])))
	ga = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[294])))
	a7 = Fn6215(m, b+16, b+208, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[295]))) = a7
	if a7 == 0 {
		goto a
	}
	q = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gb
	gh = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = gh
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[299])))
	a8 = Fn6215(m, b+12, b+208, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[300]))) = a8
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
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, dl, c, dm, au, av, aG, dn, do, J, ad, dp, dq, dr, ae, aH int32
	var b, aw, f, ds, aI, dt, aJ, du, dv, s, dw, aK, dx, aL, dy, dz int32
	var K, af, ax, aM, aN, aO, O, aP, aQ, aR, aS, aT, aU, dA, aV, dB int32
	var aW, dC, dD, j, dE, aX, dF, aY, dG, dH, u, aZ, a0, a1, a2, dI int32
	var dJ, dK, dL, v, a3, a4, a5, a6, dM, a7, dN, a8, dO, dP, L, ay int32
	var a9, ba, bb, bc, bd, dQ, ag, dR, be, dS, dT, g, bf, dU, dV, P int32
	var az, bg, bh, bi, dW, dX, dY, dZ, d0, d1, d2, d3, d4, bj, d5, d6 int32
	var k, d7, bk, d8, bl, d9, ea, w, bm, bn, bo, bp, eb, ec, ed, ee int32
	var d, bq, br, bs, bt, bu, ef, bv, eg, eh, ei, ej, U, aA, bw, bx int32
	var ek, by, el, em, en, eo, ep, bz, eq, bA, er, V, bB, es, bC, bD int32
	var bE, et, ah, bF, bG, bH, bI, eu, ev, x, bJ, bK, bL, ai, bM, ew int32
	var ex, ey, bN, ez, bO, eA, eB, l, eC, bP, eD, bQ, eE, eF, y, bR int32
	var bS, bT, bU, eG, eH, eI, eJ, e, bV, bW, bX, bY, bZ, eK, b0, eL int32
	var eM, eN, eO, W, aB, b1, b2, eP, b3, eQ, eR, eS, eT, eU, b4, eV int32
	var b5, eW, X, eX, b6, Y, b7, b8, eY, aj, eZ, b9, e0, e1, h, ca int32
	var cb, e2, e3, t, cc, cd, e4, e5, ce, ak, cf, e6, cg, e7, e8, e9 int32
	var aC, al, ch, ci, cj, ck, cl, cm, fa, cn, fb, fc, n, fd, co, fe int32
	var cp, ff, fg, z, cq, aD, cr, cs, ct, cu, fh, fi, fj, fk, A, cv int32
	var cw, cx, cy, fl, cz, fm, cA, fn, fo, N, cB, cC, cD, cE, cF, cG int32
	var cH, cI, fp, cJ, fq, cK, fr, fs, Q, ft, fu, B, cL, cM, cN, cO int32
	var cP, am, cQ, fv, fw, cR, cS, cT, cU, cV, cW, cX, R, F, cY, cZ int32
	var fx, c0, fy, c1, fz, fA, c2, c3, c4, an, ao, ap, aq, o, p, q int32
	var r, c5, c6, Z, aa, ab, C, D, E, c7, c8, S, T, G, H, c9 int32
	var da, i, db, fB, aE, ar, dc, dd, I, as, de, df, dg, dh, at, fC int32
	var fD, fE, di, ac int32
	var fF, fG, fH, dj, dk int64
	var fI float64
	_, _ = dr, fE
	aF = 0
	dl = m.G0
	c = dl - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	dm = m.G1
	fF = *(*int64)(unsafe.Add(a, uint32(dm)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fF
	if l3 == aF {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto e
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 6623
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at + 98896
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, at+98279, c)
	a = m.M
e:
	di = m.G1
	Fn8378(m, di+6592, 495, di+1789)
	a = m.M
	ac = 0
i:
	m.G0 = c + 64
	return ac
al:
	if J == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
s:
	aw = 0
	f = m.Env.PyList_New(m, aw)
	a = m.M
	if f == aw {
		goto am
	}
b:
	ds = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[302])))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aJ == 0 {
		goto an
	}
	du = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	s = du
ao:
	if s != 0 {
		goto ap
	}
	i = 504
a:
	db = m.G1
	Fn8378(m, db+6592, i, db+1789)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = fB
	ar = 0
aq:
	if 1073741823 < aE {
		I = ar
		goto j
	}
	dc = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		I = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if as == 0 {
		ac = I
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		ac = I
		goto i
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		ac = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ac = I
	goto i
u:
	if l2 != 1 {
		goto ak
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	b = ae
	goto s
v:
	dn = m.G1
	do = Fn8419(m, l3, l1+l2<<2, c+56, c+52, l2, au, dn+6623)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if do < 0 {
		goto al
	}
	if l2 != 0 {
		b = J
		goto s
	}
	if J != 0 {
		b = J
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 6623
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad + 98896
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, ad+98279, c+32)
	a = m.M
	goto e
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	goto v
am:
	dd = m.G1
	Fn8378(m, dd+6592, 502, dd+1789)
	a = m.M
	I = aw
	goto j
f:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		i = H
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = H
	goto a
g:
	if S == 0 {
		i = T
		goto a
	}
	G = S
	H = T
	goto f
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		S = C
		T = E
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		S = C
		T = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	S = C
	T = E
	goto g
k:
	if aa == 0 {
		S = Z
		T = ab
		goto g
	}
	C = Z
	D = aa
	E = ab
	goto d
c:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		Z = o
		aa = q
		ab = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Z = o
	aa = q
	ab = r
	goto k
at:
	o = 0
	p = ao
	q = ap
	r = aq
	goto c
an:
	dv = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	s = dv
	goto ao
ap:
	dw = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[303])))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if aL == 0 {
		goto au
	}
	dy = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	K = dy
av:
	af = 504
	ax = 0
	if K != 0 {
		goto aw
	}
	o = ax
	p = s
	q = 0
	r = af
	goto c
au:
	dz = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	K = dz
	goto av
aw:
	aM = m.Env.PyObject_Size(m, K)
	a = m.M
	if aM == -1 {
		o = ax
		p = s
		q = K
		r = af
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	O = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if O == 0 {
		o = ax
		p = s
		q = 0
		r = af
		goto c
	}
	aP = 0
	aQ = Fn8448(m, s, O)
	a = m.M
	if aQ < aP {
		o = aP
		p = s
		q = O
		r = af
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	if aQ == 0 {
		goto z
	}
	dA = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[303])))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if aW == 0 {
		goto ax
	}
	dC = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = dC
ay:
	if j != 0 {
		goto az
	}
	i = 505
	goto a
l:
	goto at
m:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto b
t:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto A
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	fx = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[302])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fy)+76))
	if c1 == 0 {
		goto aA
	}
	fz = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, b, c0, F)
	a = m.M
	c2 = fz
aB:
	if 0 <= c2 {
		goto aC
	}
	G = F
	H = 506
	goto f
h:
	if R != 0 {
		F = R
		goto t
	}
	ao = g
	ap = 0
	aq = 506
	goto l
B:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto b
	}
	an = x
	goto m
C:
	o = h
	p = t
	q = cV
	r = 510
	goto c
D:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto b
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto b
	}
	an = B
	goto m
z:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if cR <= 1073741823 {
		goto aD
	}
	I = f
	goto j
ax:
	dD = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dD
	goto ay
az:
	dE = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[302])))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if aY == 0 {
		goto aE
	}
	dG = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, b, aX)
	a = m.M
	u = dG
aF:
	if u != 0 {
		goto aG
	}
	C = 0
	D = j
	E = 505
	goto d
aE:
	dH = m.Env.PyObject_GetAttr(m, b, aX)
	a = m.M
	u = dH
	goto aF
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto E
	}
	dI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, j, u)
	a = m.M
	v = dI
F:
	if v != 0 {
		goto aH
	}
	ao = u
	ap = j
	aq = 505
	goto l
E:
	if a0 == 0 {
		goto aI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if dJ != 0 {
		dK = Fn8460(m, j, u)
		a = m.M
		v = dK
		goto F
	}
aI:
	dL = Fn8461(m, j, u)
	a = m.M
	v = dL
	goto F
aH:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dM = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[304])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if a8 == 0 {
		goto aJ
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	L = dO
aK:
	if L != 0 {
		goto aL
	}
	G = v
	H = 505
	goto f
aJ:
	dP = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	L = dP
	goto aK
aL:
	ay = 0
	a9 = m.Env.PySequence_Contains(m, L, v)
	a = m.M
	if !(ay <= a9) {
		o = v
		p = L
		q = ay
		r = 505
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if a9 != 1 {
		goto aM
	}
	dR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[302])))
	if ag == 0 {
		goto aN
	}
	dS = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, be)
	a = m.M
	g = dS
aO:
	if g != 0 {
		goto aP
	}
	i = 506
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if ah == 0 {
		goto aQ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 1
aR:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ev, c+56, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
L:
	if x != 0 {
		goto aS
	}
	i = 508
	goto a
aT:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh != 0 {
		goto aU
	}
	bE = bD
aV:
	et = m.Env.PyLong_FromLong(m, bE+1)
	a = m.M
	R = et
	goto h
aM:
	d4 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[303])))
	if ag == 0 {
		goto aW
	}
	d5 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	k = d5
aX:
	if k != 0 {
		goto aY
	}
	i = 507
	goto a
aN:
	dT = m.Env.PyObject_GetAttr(m, b, be)
	a = m.M
	g = dT
	goto aO
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G36
	dV = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[306])))
	if bf != dU {
		goto aZ
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if az&1 == 0 {
		goto a0
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		F = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bg + 1
	F = P
	goto t
aZ:
	d1 = m.G35
	if bf != d1 {
		goto a1
	}
	fI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	d2 = m.Env.PyFloat_FromDouble(m, base.F64_add(fI, float64(1)))
	a = m.M
	R = d2
	goto h
a0:
	bh = az & 2
	bi = int32(uint32(az) >> 3)
	if bi == 1 {
		goto aT
	}
	if bi != 2 {
		goto a2
	}
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	dj = fG<<30 | fH
	if bh != 0 {
		goto a3
	}
	dk = dj
a4:
	dW = m.Env.PyLong_FromLongLong(m, dk+1)
	a = m.M
	R = dW
	goto h
a2:
	dX = m.G36
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	R = d0
	goto h
a3:
	dk = 0 - dj
	goto a4
a1:
	d3 = m.Env.PyNumber_InPlaceAdd(m, g, P)
	a = m.M
	R = d3
	goto h
aW:
	d6 = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	k = d6
	goto aX
aY:
	d7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[302])))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bl == 0 {
		goto a5
	}
	d9 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	w = d9
a6:
	if w != 0 {
		goto a7
	}
	G = k
	H = 507
	goto f
a5:
	ea = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	w = ea
	goto a6
a7:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+56))
	if bo == 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto M
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	d = eb
N:
	if d != 0 {
		goto a8
	}
	o = k
	p = w
	q = ay
	r = 507
	goto c
M:
	if bn == 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	if ec != 0 {
		ed = Fn8460(m, k, w)
		a = m.M
		d = ed
		goto N
	}
a9:
	ee = Fn8461(m, k, w)
	a = m.M
	d = ee
	goto N
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	bu = 1
	ef = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[307])))
	if d == bv {
		ah = bu
		goto n
	}
	eg = m.G5
	if d == eg {
		goto Q
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G17
	if eh != ei {
		goto ba
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ej != 1 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = U & 32
	bw = int32(uint32(U)>>2) & 7
	if bw == 1 {
		goto bb
	}
	if bw != 2 {
		goto bc
	}
	if aA == 0 {
		goto bd
	}
	if U&64 != 0 {
		goto be
	}
	bx = 28
bf:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(d+bx))))
	V = ek
o:
	if V == 34 {
		ah = bu
		goto n
	}
Q:
	ah = 0
	goto n
ba:
	bB = 0
	es = m.Env.PyObject_RichCompare(m, d, bv, int32(2))
	a = m.M
	bC = Fn8437(m, es)
	a = m.M
	if bB <= bC {
		ah = bC
		goto n
	}
	Z = bB
	aa = d
	ab = 507
	goto k
bc:
	if aA == 0 {
		goto bg
	}
	if U&64 != 0 {
		goto bh
	}
	bz = 28
bi:
	bA = d + bz
bj:
	er = *(*int32)(unsafe.Add(a, uint32(bA)))
	V = er
	goto o
bd:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(eo))))
	V = ep
	goto o
bb:
	if aA == 0 {
		goto bk
	}
	if U&64 != 0 {
		goto bl
	}
	by = 28
bm:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(d+by))))
	V = el
	goto o
be:
	bx = 20
	goto bf
bk:
	em = *(*int32)(unsafe.Add(a, uint32(d)+28))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	V = en
	goto o
bl:
	by = 20
	goto bm
bg:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = eq
	goto bj
bh:
	bz = 20
	goto bi
aU:
	bE = 0 - bD
	goto aV
aQ:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[303])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto bn
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	l = eA
bo:
	if l != 0 {
		goto bp
	}
	i = 509
	goto a
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= ai {
		goto R
	}
	if ai <= bL>>1 {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai + 1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+ai<<2))) = x
	goto B
R:
	ex = m.Env.PyList_Append(m, f, x)
	a = m.M
	if ex != -1 {
		goto B
	}
	C = 0
	D = x
	E = 508
	goto d
bn:
	eB = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	l = eB
	goto bo
bp:
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[302])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto br
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, b, bP)
	a = m.M
	y = eE
bs:
	if y != 0 {
		goto bt
	}
	C = 0
	D = l
	E = 509
	goto d
br:
	eF = m.Env.PyObject_GetAttr(m, b, bP)
	a = m.M
	y = eF
	goto bs
bt:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)+56))
	if bT == 0 {
		goto S
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto S
	}
	eG = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	e = eG
T:
	if e != 0 {
		goto bu
	}
	ao = y
	ap = l
	aq = 509
	goto l
S:
	if bS == 0 {
		goto bv
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if eH != 0 {
		eI = Fn8460(m, l, y)
		a = m.M
		e = eI
		goto T
	}
bv:
	eJ = Fn8461(m, l, y)
	a = m.M
	e = eJ
	goto T
bu:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto V
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bY
	if bY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	bZ = 1
	eK = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[308])))
	if e == b0 {
		Y = bZ
		goto p
	}
	eL = m.G5
	if e != eL {
		goto bw
	}
	Y = 0
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if Y == 0 {
		goto bx
	}
	eZ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[309])))
	if aj == 0 {
		goto by
	}
	e0 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	h = e0
bz:
	if h != 0 {
		goto bA
	}
	i = 510
	goto a
bw:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G17
	if eM != eN {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eO != 1 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = W & 32
	b1 = int32(uint32(W)>>2) & 7
	if b1 == 1 {
		goto bD
	}
	if b1 != 2 {
		goto bE
	}
	if aB == 0 {
		goto bF
	}
	if W&64 != 0 {
		goto bG
	}
	b2 = 28
bH:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(e+b2))))
	X = eP
q:
	if X == 40 {
		Y = bZ
		goto p
	}
bC:
	Y = 0
	goto p
bB:
	eX = m.Env.PyObject_RichCompare(m, e, b0, int32(2))
	a = m.M
	b6 = Fn8437(m, eX)
	a = m.M
	if b6 < 0 {
		S = e
		T = 509
		goto g
	}
	Y = b6
	goto p
bE:
	if aB == 0 {
		goto bI
	}
	if W&64 != 0 {
		goto bJ
	}
	b4 = 28
bK:
	b5 = e + b4
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	X = eW
	goto q
bF:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	X = eU
	goto q
bD:
	if aB == 0 {
		goto bM
	}
	if W&64 != 0 {
		goto bN
	}
	b3 = 28
bO:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+b3))))
	X = eQ
	goto q
bG:
	b2 = 20
	goto bH
bM:
	eR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	X = eS
	goto q
bN:
	b3 = 20
	goto bO
bI:
	eV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b5 = eV
	goto bL
bJ:
	b4 = 20
	goto bK
bx:
	fa = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[303])))
	if aj == 0 {
		goto bP
	}
	fb = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	n = fb
bQ:
	if n != 0 {
		goto bR
	}
	i = 511
	goto a
by:
	e1 = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	h = e1
	goto bz
bA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ca {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ca + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cb
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, e3, c+56, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	if t == 0 {
		G = h
		H = 510
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e5 = m.G20
	if e4 != e5 {
		goto bT
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce <= ak {
		goto Y
	}
	if ak <= ce>>1 {
		goto Y
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cf + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(e6+ak<<2))) = t
r:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto b
	}
	an = t
	goto m
bT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	aC = 0
	al = m.Env.PyObject_VectorcallMethod(m, e9, c+56, int32(-2147483646), aC)
	a = m.M
	if al == aC {
		cV = aC
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto r
Y:
	cg = 0
	e7 = m.Env.PyList_Append(m, h, t)
	a = m.M
	if cg <= e7 {
		goto r
	}
	cV = cg
	goto C
bP:
	fc = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	n = fc
	goto bQ
bR:
	fd = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[302])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cp == 0 {
		goto bV
	}
	ff = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	z = ff
bW:
	cq = 511
	aD = 0
	if z == aD {
		ao = n
		ap = aD
		aq = cq
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if ct == 0 {
		goto aa
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if cu == 0 {
		goto aa
	}
	fh = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	A = fh
ab:
	if A == 0 {
		o = z
		p = n
		q = aD
		r = cq
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[312])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cA == 0 {
		goto bX
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, b, cz)
	a = m.M
	N = fn
bY:
	cB = 511
	cC = 0
	if N != 0 {
		goto bZ
	}
	C = cC
	D = A
	E = cB
	goto d
bV:
	fg = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	z = fg
	goto bW
aa:
	if cs == 0 {
		goto b0
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	if fi != 0 {
		fj = Fn8460(m, n, z)
		a = m.M
		A = fj
		goto ab
	}
b0:
	fk = Fn8461(m, n, z)
	a = m.M
	A = fk
	goto ab
bX:
	fo = m.Env.PyObject_GetAttr(m, b, cz)
	a = m.M
	N = fo
	goto bY
bZ:
	cD = m.Env.PySequence_Contains(m, N, A)
	a = m.M
	if !(0 <= cD) {
		C = N
		D = A
		E = cB
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if cD == 1 {
		goto z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cI + 1
b1:
	fp = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[312])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cK == 0 {
		goto b2
	}
	fr = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, b, cJ)
	a = m.M
	Q = fr
b3:
	if Q != 0 {
		goto b4
	}
	C = cC
	D = b
	E = 514
	goto d
b2:
	fs = m.Env.PyObject_GetAttr(m, b, cJ)
	a = m.M
	Q = fs
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Q
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	B = m.Env.PyObject_VectorcallMethod(m, fu, c+56, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cL {
		goto ag
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM
	if cM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if B == 0 {
		i = 514
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cP <= am {
		goto ai
	}
	if am <= cP>>1 {
		goto ai
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am + 1
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fv+am<<2))) = B
	goto D
ai:
	fw = m.Env.PyList_Append(m, f, B)
	a = m.M
	if fw != -1 {
		goto D
	}
	G = B
	H = 514
	goto f
aD:
	cS = cR + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	aE = cS
	ar = f
	goto aq
aA:
	fA = m.Env.PyObject_SetAttr(m, b, c0, F)
	a = m.M
	c2 = fA
	goto aB
aC:
	c3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c4
	if c4 != 0 {
		goto b
	}
	an = F
	goto m
}
func Fn8820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, av, bh, aK, bi, aL, bj, dT, dU, aM, bk, aN, bl int32
	var aw, dV, dW, dX, dY, dZ, bm, aO, aP, bn, d0, bo, bp, aQ, I, J int32
	var d1, d2, d3, d4, bq, d5, br, bs, j, d6, bt, d7, d8, t, bu, d9 int32
	var aR, ea, V, bv, bw, eb, ec, ed, bx, y, by, bz, bA, bB, bC, bD int32
	var bE, ee, aS, ef, W, bF, bG, eg, eh, ei, bH, ej, bI, ek, bJ, el int32
	var em, u, bK, en, aT, eo, X, bL, bM, ep, eq, er, bN, z, bO, bP int32
	var bQ, bR, bS, bT, bU, es, aU, et, Y, bV, bW, eu, ev, ew, bX, ex int32
	var bY, ey, bZ, ez, eA, v, b0, eB, aV, eC, Z, b1, b2, eD, eE, eF int32
	var b3, A, b4, b5, b6, b7, b8, b9, ca, eG, aW, eH, aa, cb, cc, eI int32
	var eJ, eK, cd, ce, cf, cg, k, eL, ch, eM, ci, eN, eO, g, cj, ck int32
	var cl, cm, eP, eQ, d, cn, aX, co, cp, cq, cr, eR, aY, eS, ab, cs int32
	var ct, eT, eU, eV, cu, l, eW, cv, eX, cw, eY, eZ, h, cx, cy, cz int32
	var e0, e1, cA, c, cB, aZ, cC, cD, cE, ac, e2, cF, e3, e4, a0, e5 int32
	var cG, cH, n, e6, e7, e8, e9, fa, ax, cI, cJ, fb, cK, fc, ad, a1 int32
	var cL, a2, cM, cN, cO, cP, ae, cQ, a3, a4, a5, fd, fe, a6, cR, ff int32
	var a7, fg, cS, cT, o, fh, fi, fj, fk, fl, ay, cU, cV, fm, fn, fo int32
	var cW, fp, fq, cX, fr, fs, ft, fu, fv, cY, fw, fx, fy, fz, cZ, p int32
	var fA, fB, fC, fD, fE, az, c0, c1, a8, a9, w, fF, fG, af, c2, aA int32
	var B, c3, fH, ba, fI, ag, c4, c5, fJ, fK, fL, c6, q, fM, c7, fN int32
	var c8, fO, fP, ah, c9, da, fQ, fR, x, fS, db, fT, dc, fU, fV, ai int32
	var dd, de, df, dg, aj, ak, al, dh, aB, aC, aD, aE, di, dj, r, fW int32
	var dk, fX, dl, fY, fZ, am, dm, dn, do, s, f0, dp, f1, dq, f2, f3 int32
	var an, dr, ds, dt, bb, bc, bd, C, K, L, N, du, dv, be, O, P int32
	var Q, R, dw, dx, dy, dz, dA, dB, D, E, S, dC, bf, ao, ap, aq int32
	var ar, dD, dE, F, G, H, dF, dG, i, dH, f, e, aF, dI, dJ, aG int32
	var dK, dL, as, aH, f4, f5, f6, aI, dM, dN, aJ, dO, dP, dQ, at, au int32
	var f7 int64
	var f8, f9, T, U float64
	_, _ = dX, f6
	dR = m.G0
	b = dR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	f7 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f7
	if l3 == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto m
	}
	if av == 0 {
		goto B
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto C
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 35150
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 24710
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, aw+98279, b)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
s:
	dQ = m.G1
	Fn8725(m, dQ+35128, 398, dQ+801)
	a = m.M
	at = 0
	au = b
o:
	m.G0 = au + 80
	return at
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 35150
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 24710
	f4 = m.G10
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aH+98279, b+32)
	a = m.M
	goto m
al:
	as = I + 2
	goto h
am:
	as = I + 3
	goto h
p:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[316])))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bt == 0 {
		goto an
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, j, br)
	a = m.M
	t = d7
ao:
	if t != 0 {
		goto ap
	}
	i = 399
c:
	dH = m.G1
	Fn8725(m, dH+35128, i, dH+801)
	a = m.M
	f = 0
	e = b
b:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aF == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if aG == 0 {
		at = f
		au = e
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dK {
		at = f
		au = e
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dL
	if dL != 0 {
		at = f
		au = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	at = f
	au = e
	goto o
D:
	bm = (2 - l2) & 3
	if bm == 0 {
		aQ = l2
		goto aq
	}
	aO = l2
	aP = b + 72 + l2<<2
	bn = bm
ar:
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if d0 == 0 {
		as = aO
		goto h
	}
	bo = aO + 1
	bp = bn + -1
	if bp != 0 {
		aO = bo
		aP = aP + 4
		bn = bp
		goto ar
	}
	aQ = bo
aq:
	if uint32(l2+1) < 3 {
		goto p
	}
	I = aQ
	J = b + 72 + aQ<<2
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if d1 == 0 {
		as = I
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if d2 != 0 {
		goto at
	}
	as = I + 1
	goto h
ai:
	dY = m.G1
	dZ = Fn8772(m, l3, bh, b+56, b+72, l2, av, dY+35150)
	a = m.M
	if dZ < 0 {
		goto m
	}
	goto D
B:
	if l2 != 2 {
		goto ak
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	goto p
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	dT = m.G1
	dU = Fn8772(m, l3, bh, b+56, b+72, l2, av, dT+35150)
	a = m.M
	if dU < 0 {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto D
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto C
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if d3 == 0 {
		goto al
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if d4 == 0 {
		goto am
	}
	bq = I + 4
	if bq != 2 {
		I = bq
		J = J + 16
		goto as
	}
	goto p
an:
	d8 = m.Env.PyObject_GetAttr(m, j, br)
	a = m.M
	t = d8
	goto ao
ap:
	bu = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[317])))
	aR = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[318])))
	ea = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aR, ea)
	a = m.M
	if V == 0 {
		goto ay
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		y = V
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
	y = V
E:
	by = 0
	bz = Fn8773(m, t, y)
	a = m.M
	if by <= bz {
		goto az
	}
	C = t
	K = y
	L = by
	N = 399
q:
	du = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	be = 0
	if K == be {
		D = be
		E = L
		S = N
		goto i
	}
	O = be
	P = K
	Q = L
	R = N
u:
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dw {
		D = O
		E = Q
		S = R
		goto i
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dx
	if dx != 0 {
		D = O
		E = Q
		S = R
		goto i
	}
	dy = O
	dz = P
	dA = Q
	dB = R
aA:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	D = dy
	E = dA
	S = dB
i:
	dC = m.G1
	Fn8725(m, dC+35128, S, dC+801)
	a = m.M
	bf = 0
	if E == bf {
		F = bf
		G = D
		H = b
		goto v
	}
	ao = bf
	ap = D
	aq = b
	ar = E
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		F = ao
		G = ap
		H = aq
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		F = ao
		G = ap
		H = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	F = ao
	G = ap
	H = aq
v:
	if G == 0 {
		f = F
		e = H
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		f = F
		e = H
		goto b
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		f = F
		e = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = F
	e = H
	goto b
w:
	C = bb
	K = bc
	L = 0
	N = bd
	goto q
H:
	bb = t
	bc = 0
	bd = 399
	goto w
ay:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aB
	}
	eb = m.G11
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bw, ec)
	a = m.M
	if ed == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bx = Fn8727(m, aR)
	a = m.M
	if bx == 0 {
		goto H
	}
	y = bx
	goto E
az:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bz == 0 {
		goto aC
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[317])))
	aS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[319])))
	ef = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aS, ef)
	a = m.M
	if W == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		s = W
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	s = W
K:
	f0 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[320])))
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if dq == 0 {
		goto aE
	}
	f2 = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	an = f2
aF:
	if an != 0 {
		goto aG
	}
	dr = 0
	O = dr
	P = s
	Q = dr
	R = 400
	goto u
aC:
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[316])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bJ == 0 {
		goto aH
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, j, bI)
	a = m.M
	u = el
aI:
	if u != 0 {
		goto aJ
	}
	i = 401
	goto c
aD:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	eg = m.G11
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei != 0 {
		goto aK
	}
	i = 400
	goto c
L:
	bH = Fn8727(m, aS)
	a = m.M
	if bH != 0 {
		s = bH
		goto K
	}
	i = 400
	goto c
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aH:
	em = m.Env.PyObject_GetAttr(m, j, bI)
	a = m.M
	u = em
	goto aI
aJ:
	bK = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[317])))
	aT = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[321])))
	eo = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, en, aT, eo)
	a = m.M
	if X == 0 {
		goto aL
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		z = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bL + 1
	z = X
M:
	bO = 0
	bP = Fn8773(m, u, z)
	a = m.M
	if bO <= bP {
		goto aM
	}
	C = u
	K = z
	L = bO
	N = 401
	goto q
N:
	bb = u
	bc = 0
	bd = 401
	goto w
aL:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aN
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bM, eq)
	a = m.M
	if er == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bN = Fn8727(m, aT)
	a = m.M
	if bN == 0 {
		goto N
	}
	z = bN
	goto M
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if bP == 0 {
		goto aO
	}
	bU = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[317])))
	aU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[319])))
	et = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, es, aU, et)
	a = m.M
	if Y == 0 {
		goto aP
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bV {
		r = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV + 1
	r = Y
Q:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[322])))
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dl == 0 {
		goto aQ
	}
	fY = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	am = fY
aR:
	if am != 0 {
		goto aS
	}
	dm = 0
	O = dm
	P = r
	Q = dm
	R = 402
	goto u
aO:
	ex = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[316])))
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bZ == 0 {
		goto aT
	}
	ez = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	v = ez
aU:
	if v != 0 {
		goto aV
	}
	i = 403
	goto c
aP:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto R
	}
	eu = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bW, ev)
	a = m.M
	if ew != 0 {
		goto aW
	}
	i = 402
	goto c
R:
	bX = Fn8727(m, aU)
	a = m.M
	if bX != 0 {
		r = bX
		goto Q
	}
	i = 402
	goto c
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aT:
	eA = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	v = eA
	goto aU
aV:
	b0 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[317])))
	aV = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[323])))
	eC = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aV, eC)
	a = m.M
	if Z == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b1 {
		A = Z
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1 + 1
	A = Z
S:
	b4 = 0
	b5 = Fn8773(m, v, A)
	a = m.M
	if b4 <= b5 {
		goto aY
	}
	C = v
	K = A
	L = b4
	N = 403
	goto q
T:
	bb = v
	bc = 0
	bd = 403
	goto w
aX:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aZ
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, b2, eE)
	a = m.M
	if eF == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b3 = Fn8727(m, aV)
	a = m.M
	if b3 == 0 {
		goto T
	}
	A = b3
	goto S
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto U
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	if b5 == 0 {
		goto a0
	}
	ca = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[317])))
	aW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[319])))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aW, eH)
	a = m.M
	if aa == 0 {
		goto a1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		k = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb + 1
	k = aa
W:
	eL = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[320])))
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if ci == 0 {
		goto a2
	}
	eN = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, k, ch)
	a = m.M
	g = eN
a3:
	if g != 0 {
		goto a4
	}
	cj = 0
	aB = cj
	aC = k
	aD = cj
	aE = 404
a5:
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dj
	if dj != 0 {
		D = aB
		E = aD
		S = aE
		goto i
	}
	dy = aB
	dz = aC
	dA = aD
	dB = aE
	goto aA
a0:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		f = ce
		e = b
		goto b
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	f = cg
	e = b
	goto b
a1:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto X
	}
	eI = m.G11
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cc, eJ)
	a = m.M
	if eK != 0 {
		goto a6
	}
	i = 404
	goto c
X:
	cd = Fn8727(m, aW)
	a = m.M
	if cd != 0 {
		k = cd
		goto W
	}
	i = 404
	goto c
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	eO = m.Env.PyObject_GetAttr(m, k, ch)
	a = m.M
	g = eO
	goto a3
a4:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto x
	}
	aX = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		cp = aX
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto x
	}
	cp = co
a8:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 404
		goto c
	}
	cr = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[317])))
	aY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[319])))
	eS = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eR, aY, eS)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		l = ab
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
	l = ab
Z:
	eW = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[322])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cw == 0 {
		goto ba
	}
	eY = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, l, cv)
	a = m.M
	h = eY
bb:
	if h != 0 {
		goto bc
	}
	C = l
	K = 0
	L = d
	N = 405
	goto q
j:
	dh = m.G1
	Fn8725(m, dh+35128, al, dh+801)
	a = m.M
	ao = 0
	ap = ak
	aq = b
	ar = d
	goto G
aa:
	ak = 0
	al = 405
	goto j
a9:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bd
	}
	eT = m.G11
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, ct, eU)
	a = m.M
	if eV == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cu = Fn8727(m, aY)
	a = m.M
	if cu == 0 {
		goto aa
	}
	l = cu
	goto Z
ba:
	eZ = m.Env.PyObject_GetAttr(m, l, cv)
	a = m.M
	h = eZ
	goto bb
bc:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cz + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cA = 0
	c = m.Env.PyObject_VectorcallMethod(m, e1, b+56, int32(-2147483646), cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto y
	}
	aZ = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		cD = aZ
		goto bf
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto y
	}
	cD = cC
bf:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if c == 0 {
		ak = cA
		al = 405
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = m.G35
	if ac != e2 {
		goto bg
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = m.G35
	if cF != e3 {
		goto bh
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(f8, f9) == 0 {
		goto a
	}
d:
	c3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[317])))
	ba = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[319])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if ag == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		q = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c4 + 1
	q = ag
ac:
	fM = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[320])))
	fN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if c8 == 0 {
		goto bj
	}
	fO = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, q, c7)
	a = m.M
	ah = fO
bk:
	if ah != 0 {
		goto bl
	}
	O = c
	P = q
	Q = d
	R = 407
	goto u
k:
	ak = c
	al = 406
	goto j
l:
	ao = aj
	ap = c
	aq = b
	ar = d
	goto G
ad:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	aj = df
	goto l
a:
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[319])))
	x = Fn8720(m, fR)
	a = m.M
	if x != 0 {
		goto bm
	}
	ak = c
	al = 409
	goto j
e:
	if B == 0 {
		goto a
	}
	goto d
r:
	B = int32(uint32(aA) >> 31)
	goto e
z:
	if af == 0 {
		goto a
	}
	if ad&2 != 0 {
		goto bn
	}
	c2 = af
bo:
	aA = c2
	goto r
bp:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = fF - fG
	goto z
f:
	if w < 0 {
		goto k
	}
	B = w
	goto e
A:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a8
	goto f
g:
	cZ = 0
	p = m.Env.PyObject_RichCompare(m, d, c, cZ)
	a = m.M
	if p == cZ {
		goto k
	}
	fA = m.G31
	if p == fA {
		goto ae
	}
	fB = m.G30
	if p == fB {
		goto ae
	}
	fC = m.G5
	if p != fC {
		goto bq
	}
ae:
	fD = m.G31
	az = base.B2i32(p == fD)
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		w = az
		goto f
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		w = az
		goto f
	}
	a8 = az
	a9 = p
	goto A
bg:
	fb = m.G36
	if ac != fb {
		goto bs
	}
	if d == c {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = m.G36
	if cK != fc {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != a1 {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto a
	}
	if ae == 1 {
		goto bp
	}
	cQ = ae<<2 + 8
	a3 = d + cQ
	a4 = c + cQ
	a5 = ae
bw:
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = fd - fe
	if uint32(a5) < 2 {
		af = a6
		goto z
	}
	cR = -4
	if a6 == 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		a5 = a5 + -1
		goto bw
	}
	af = a6
	goto z
bh:
	e4 = m.G36
	if cF != e4 {
		goto g
	}
	T = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a0) {
		goto bx
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(T, base.F64_convert_i32_s(e5*(1-a0&3))) == 0 {
		goto a
	}
	goto d
bx:
	if uint64(base.I64_reinterpret_f64(T)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_lt(T, float64(0)) == 0 {
		goto a
	}
	goto d
by:
	cG = a0 & 3
	if base.F64_ge(T, float64(0)) == 0 {
		goto bz
	}
	if 1 < uint32(cG) {
		goto a
	}
	if base.F64_lt(T, float64(1.073741824e+09)) != 0 {
		goto d
	}
bA:
	cH = 0
	n = m.Env.PyObject_RichCompare(m, d, c, cH)
	a = m.M
	if n == cH {
		goto k
	}
	e6 = m.G31
	if n == e6 {
		goto af
	}
	e7 = m.G30
	if n == e7 {
		goto af
	}
	e8 = m.G5
	if n != e8 {
		goto bB
	}
af:
	e9 = m.G31
	ax = base.B2i32(n == e9)
bC:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		w = ax
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ == 0 {
		a8 = ax
		a9 = n
		goto A
	}
	w = ax
	goto f
bz:
	if cG == 0 {
		goto d
	}
	if base.F64_gt(T, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bA
bB:
	fa = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ax = fa
	goto bC
bs:
	fm = m.G17
	if ac != fm {
		goto bD
	}
	if d == c {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = m.G17
	if fn != fo {
		goto g
	}
	cW = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if cW != -1 {
		goto bE
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto k
	}
bE:
	B = int32(uint32(cW) >> 31)
	goto e
bt:
	ff = m.G35
	if cK != ff {
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(a7) {
		goto bF
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_gt(U, base.F64_convert_i32_s(fg*(1-a7&3))) != 0 {
		goto d
	}
	goto a
bu:
	cL = 3
	a2 = ad & cL
	cM = a1 & cL
	if !(uint32(a2) <= uint32(cM)) {
		aA = -1
		goto r
	}
	if !(uint32(cM) <= uint32(a2)) {
		aA = 1
		goto r
	}
	cN = 3
	cO = int32(uint32(ad) >> (uint(cN) % 32))
	cP = (cO - int32(uint32(a1)>>(uint(cN)%32))) * (1 - a2)
	if cP != 0 {
		aA = cP
		goto r
	}
	ae = cO
	goto bv
bF:
	if uint64(base.I64_reinterpret_f64(U)<<1) < 18437736874454810624 {
		goto bG
	}
	if base.F64_gt(U, float64(0)) == 0 {
		goto a
	}
	goto d
bG:
	cS = a7 & 3
	if base.F64_ge(U, float64(0)) == 0 {
		goto bH
	}
	if 1 < uint32(cS) {
		goto d
	}
	if base.F64_lt(U, float64(1.073741824e+09)) != 0 {
		goto a
	}
bI:
	cT = 0
	o = m.Env.PyObject_RichCompare(m, d, c, cT)
	a = m.M
	if o == cT {
		goto k
	}
	fh = m.G31
	if o == fh {
		goto ag
	}
	fi = m.G30
	if o == fi {
		goto ag
	}
	fj = m.G5
	if o != fj {
		goto bJ
	}
ag:
	fk = m.G31
	ay = base.B2i32(o == fk)
bK:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		w = ay
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV == 0 {
		a8 = ay
		a9 = o
		goto A
	}
	w = ay
	goto f
bH:
	if cS == 0 {
		goto a
	}
	if base.F64_gt(U, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bI
bJ:
	fl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ay = fl
	goto bK
bD:
	fq = m.G37
	if ac != fq {
		goto bL
	}
	if d == c {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = m.G37
	if cX != fr {
		goto bM
	}
	fs = Fn8821(m, d, c)
	a = m.M
	B = fs
	goto e
bL:
	fv = m.G38
	if ac != fv {
		goto g
	}
	if d == c {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = m.G38
	if cY != fw {
		goto bN
	}
	fx = Fn8823(m, d, c)
	a = m.M
	B = fx
	goto e
bM:
	ft = m.G38
	if cX != ft {
		goto g
	}
	fu = Fn8822(m, d, c)
	a = m.M
	B = fu
	goto e
bN:
	fy = m.G37
	if cY != fy {
		goto g
	}
	fz = Fn8824(m, d, c)
	a = m.M
	B = fz
	goto e
bq:
	fE = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	az = fE
	goto br
bn:
	c2 = 0 - af
	goto bo
ah:
	ak = c
	al = 407
	goto j
bi:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto bO
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, c5, fK)
	a = m.M
	if fL == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c6 = Fn8727(m, ba)
	a = m.M
	if c6 == 0 {
		goto ah
	}
	q = c6
	goto ac
bj:
	fP = m.Env.PyObject_GetAttr(m, q, c7)
	a = m.M
	ah = fP
	goto bk
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		aj = ah
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da == 0 {
		df = ah
		dg = q
		goto ad
	}
	aj = ah
	goto l
bm:
	fS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[322])))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if dc == 0 {
		goto bP
	}
	fU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, x, db)
	a = m.M
	ai = fU
bQ:
	if ai != 0 {
		goto bR
	}
	aB = c
	aC = x
	aD = d
	aE = 409
	goto a5
bP:
	fV = m.Env.PyObject_GetAttr(m, x, db)
	a = m.M
	ai = fV
	goto bQ
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		aj = ai
		goto l
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		aj = ai
		goto l
	}
	df = ai
	dg = x
	goto ad
aQ:
	fZ = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	am = fZ
	goto aR
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		f = am
		e = b
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		f = am
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = am
	e = b
	goto b
aE:
	f3 = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	an = f3
	goto aF
aG:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		f = an
		e = b
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		f = an
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = an
	e = b
	goto b
}
