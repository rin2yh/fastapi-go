//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p86"
	"unsafe"
)

func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dQ, b, dR, aE, aF, bm, dS, dT, D, ad, dU, dV, dW, ae, bn int32
	var o, bo, S, dX, aG, E, dY, bp, aH, af, dZ, d0, d1, bq, br, bs int32
	var aI, bt, d2, aJ, q, r, bu, d3, d4, bv, bw, ag, bx, d5, by, ah int32
	var bz, bA, T, d6, d7, d8, d9, aK, bB, bC, bD, ea, eb, ec, ai, bE int32
	var aj, bF, h, ed, aL, F, aM, bG, ee, ef, bH, bI, bJ, J, d, bK int32
	var eg, eh, aN, bL, ei, ej, ak, ek, bM, el, bN, em, c, en, al, bO int32
	var aO, eo, ep, bP, eq, bQ, er, bR, es, et, s, U, eu, bS, ev, bT int32
	var ew, ex, am, aP, ey, ez, eA, eB, aQ, aR, e, bU, bV, bW, eC, eD int32
	var bX, bY, an, bZ, eE, b0, aS, b1, b2, V, eF, eG, eH, eI, aT, b3 int32
	var b4, b5, eJ, eK, eL, W, b6, aU, b7, aV, b8, b9, i, ca, cb, aW int32
	var eM, aX, K, cc, cd, ce, cf, cg, ch, eN, ci, cj, eO, eP, eQ, ck int32
	var eR, eS, cl, cm, ao, cn, co, cp, eT, eU, aY, cq, eV, eW, cr, g int32
	var t, eX, eY, G, l, cs, ct, cu, eZ, e0, e1, e2, cv, cw, cx, e3 int32
	var e4, L, cy, aZ, a0, cz, cA, cB, cC, ap, a1, cD, cE, a2, cF, cG int32
	var cH, a3, a4, X, Y, a5, cI, N, O, P, Q, cJ, aq, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, a6, e5, cT, cU, e6, e7, e8, cV, H, R int32
	var ar, as, at, au, cW, cX, a7, a8, cY, cZ, c0, c1, c2, c3, u, v int32
	var w, x, p, j, c4, av, c5, c6, c7, aw, c8, c9, a9, da, db, dc int32
	var e9, f, fa, I, fb, n, fc, fd, fe, Z, ba, bb, dd, de, bc, bd int32
	var df, be, ff, bf, dg, fg, dh, bg, di, bh, bi, dj, dk, bj, dl, fh int32
	var k, ax, fi, fj, dm, bk, dn, fk, ay, fl, fm, aa, do, fn, dp, dq int32
	var ab, dr, az, ds, dt, du, dv, dw, dx, aA, dy, dz, aB, dA, dB, aC int32
	var dC, dD, dE, y, z, A, B, C, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var aD, dN, dO, dP, ac int32
	var fo int64
	_, _, _, _, _, _, _, _ = dW, d1, d9, ec, eI, eL, eQ, e8
	bl = 0
	dQ = m.G0
	b = dQ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dR = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fo
	if l3 == bl {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto c
	}
	if aE == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af + 63647
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 124857
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+124398, b+96)
	a = m.M
c:
	dP = m.G1
	Fn248(m, dP+63640, 510, dP+3496)
	a = m.M
	ac = 0
e:
	m.G0 = b + 176
	return ac
I:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = m.G13
	if bu == d3 {
		goto ah
	}
	d4 = m.G14
	if bu != d4 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv != 2 {
		T = bv
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		by = bw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = d5
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		J = ag
		d = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
	J = ag
	d = ah
f:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eg = m.G5
	if J != eg {
		c = J
		goto j
	}
	eh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		ak = aN
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	ak = ej
ak:
	ek = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bM {
		c = ak
		goto j
	}
	el = m.G5
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = bN
	if bN != 0 {
		c = ak
		goto j
	}
	em = m.G5
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	c = ak
j:
	en = m.G5
	if d != en {
		goto al
	}
	al = 0
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO < 1073741824 {
		cE = al
		a2 = c
		cF = al
		cG = c
		cH = bO
		goto K
	}
	N = al
	O = c
	P = al
	Q = c
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aJ
	if aq == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = N
	z = O
	A = P
	B = d
	C = Q
g:
	if C == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aD == 0 {
		ac = z
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = z
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = z
	goto e
am:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
an:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
ao:
	d2 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aJ = E
	q = aI
	r = d2
	goto I
ap:
	if D == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aG = dX
aq:
	E = *(*int32)(unsafe.Add(a, uint32(aG)))
	if E == 0 {
		goto ar
	}
	dY = m.G5
	if E != dY {
		goto am
	}
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bp != 0 {
		aG = bp
		goto aq
	}
	aH = 0
	aJ = aH
	q = aH
	r = aH
	goto I
G:
	if l2 != 1 {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	o = ae
	goto q
H:
	dS = m.G1
	dT = Fn344(m, l3, l1+l2<<2, b+152, b+148, l2, aE, dS+63647)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT < 0 {
		goto ap
	}
	if l2 != 0 {
		o = D
		goto q
	}
	if D != 0 {
		o = D
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad + 63647
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad + 124857
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, ad+124398, b+128)
	a = m.M
	goto c
af:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	goto H
b:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c4
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == c4 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aw == c7 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	if j == a9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dc == 0 {
		f = a9
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f = e9
au:
	fa = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = m.G9
	if f == I {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(fb)))
	if f == n {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if -1 < fd {
		goto M
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fe&64 == 0 {
		goto M
	}
	if I == 0 {
		goto av
	}
	Z = 1
	if f == I {
		k = Z
		goto a
	}
	if f == n {
		k = Z
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ba != 0 {
		goto aw
	}
	bb = f
ax:
	if bb == 0 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dd != I {
		bb = dd
		goto ax
	}
	k = Z
a:
	ax = k
v:
	dm = ax
az:
	if dm == 0 {
		ab = p
		goto h
	}
u:
	bk = m.G1
	Fn248(m, bk+63640, p, bk+3496)
	a = m.M
	Fn249(m, S, b+172, b+164, b+168)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fk
	ay = 535
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn252(m, fm, b+156, -2147483647)
	a = m.M
	if aa == dn {
		ab = ay
		goto h
	}
	do = 0
	fn = m.G5
	Fn293(m, aa, do, do, fn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		ab = ay
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		ab = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = ay
h:
	dr = *(*int32)(unsafe.Add(a, uint32(S)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aJ
	if az == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aA == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aB == 0 {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto A
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	dE = m.G1
	Fn248(m, dE+63640, ab, dE+3496)
	a = m.M
	y = u
	z = 0
	A = v
	B = w
	C = x
	goto g
N:
	c3 = 0
	u = cZ
	v = c3
	w = c0
	x = c1
	p = c2
	j = c3
	goto b
C:
	cY = 0
	cZ = cY
	c0 = cY
	c1 = a7
	c2 = a8
	goto N
i:
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto O
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	u = au
	v = 0
	w = at
	x = ar
	p = as
	j = 0
	goto b
P:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	e5 = Fn255(m)
	a = m.M
	if e5 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cT = m.G1
	if F != 0 {
		goto aB
	}
	cU = 27538
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT + cU
	e6 = m.G9
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, cT+52812, b+80)
	a = m.M
aA:
	cV = 519
	H = 0
	if F == H {
		u = H
		v = H
		w = H
		x = a6
		p = cV
		j = H
		goto b
	}
	R = F
	ar = a6
	as = cV
	at = H
	au = H
	goto i
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	F = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	if F != 0 {
		goto aE
	}
	cQ = 0
	goto P
R:
	a7 = 0
	a8 = 519
	goto C
ai:
	h = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	if h != 0 {
		goto aD
	}
	goto R
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		J = ai
		d = aj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
	J = ai
	d = aj
	goto f
J:
	if T < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	d6 = m.G1
	d7 = m.G9
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+124482, b+48)
	a = m.M
	goto R
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bA == 2 {
		goto aF
	}
	T = bA
	goto J
aH:
	aK = 0
	bB = 519
	if T < aK {
		a7 = aK
		a8 = bB
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bC = m.G1
	if T == 1 {
		goto aI
	}
	bD = 27538
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC + bD
	ea = m.G9
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bC+52812, b+64)
	a = m.M
	a7 = aK
	a8 = bB
	goto C
aI:
	bD = 124857
	goto aJ
aE:
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	if aM == 0 {
		cQ = 1
		goto P
	}
	bG = 0
	ee = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ef = Fn256(m, ee, 2)
	a = m.M
	if !(bG <= ef) {
		bH = 0
		R = F
		ar = bG
		as = 519
		at = bH
		au = bH
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	J = F
	d = aM
	goto f
D:
	cI = 0
	u = cI
	v = aO
	w = d
	x = c
	p = a5
	j = cI
	goto b
d:
	cZ = X
	c0 = d
	c1 = c
	c2 = Y
	goto N
E:
	R = e
	ar = c
	as = a3
	at = d
	au = a4
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH + 1
	N = cE
	O = a2
	P = cF
	Q = cG
	goto L
al:
	aO = 0
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[3])))
	bP = m.Env.PySequence_Contains(m, c, ep)
	a = m.M
	if !(aO <= bP) {
		a5 = 526
		goto D
	}
	if bP != 1 {
		goto aK
	}
	eq = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[4])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bR == 0 {
		goto aL
	}
	es = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	s = es
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	U = 527
	if s == 0 {
		a5 = U
		goto D
	}
	eu = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[5])))
	ev = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if bT == 0 {
		goto aN
	}
	ew = m.G1
	ex = m.Env.Py_EnterRecursiveCall(m, ew+12755)
	a = m.M
	if ex != 0 {
		a5 = U
		goto D
	}
	am = 0
	aP = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, s, bS, am)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aP == am {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	e = aP
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G13
	if bW == eC {
		goto aQ
	}
	eD = m.G14
	if bW != eD {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bX != 2 {
		V = bX
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bZ {
		b0 = bY
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ + 1
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = eE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aS
	aV = an
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ao = aV
F:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
	eT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	g = eT
	t = ao
aU:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[6])))
	G = m.Env.PyNumber_Add(m, t, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G != 0 {
		goto aV
	}
	u = g
	v = aO
	w = d
	x = t
	p = 530
	j = 0
	goto b
aK:
	eU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[7])))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cq {
		cr = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cq + 1
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[7])))
	cr = eW
aW:
	g = cr
	t = c
	goto aU
aL:
	et = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	s = et
	goto aM
aN:
	aQ = 0
	aR = m.Env.PyObject_Call(m, s, bS, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	if aR == aQ {
		X = aQ
		Y = U
		goto d
	}
	e = aR
	goto aP
aO:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey != 0 {
		X = am
		Y = U
		goto d
	}
	ez = m.G1
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+51292)
	a = m.M
	X = am
	Y = U
	goto d
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	eM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	if K == aW {
		cd = aW
		goto aY
	}
	cc = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	if cc != 0 {
		goto aZ
	}
	cd = 1
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = 527
	ch = 0
	eN = Fn255(m)
	a = m.M
	if eN != 0 {
		X = ch
		Y = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	ci = m.G1
	if K != 0 {
		goto a0
	}
	cj = 27538
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	eO = m.G9
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ci+52812, b+32)
	a = m.M
	X = ch
	Y = cg
	goto d
aa:
	a3 = 527
	a4 = 0
	goto E
aR:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aX
	}
	goto aa
a2:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		aV = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
	aV = W
	goto V
U:
	if V < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eF = m.G1
	eG = m.G9
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+124482, b)
	a = m.M
	goto aa
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 2 {
		goto a2
	}
	V = b2
	goto U
a4:
	aT = 0
	b3 = 527
	if V < aT {
		a3 = b3
		a4 = aT
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	b4 = m.G1
	if V == 1 {
		goto a5
	}
	b5 = 27538
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	eJ = m.G9
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, b4+52812, b+16)
	a = m.M
	a3 = b3
	a4 = aT
	goto E
a5:
	b5 = 124857
	goto a6
aZ:
	ck = 0
	eR = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eS = Fn256(m, eR, 2)
	a = m.M
	if ck <= eS {
		goto a7
	}
	u = ck
	v = 0
	w = d
	x = c
	p = 527
	j = i
	goto b
a0:
	cj = 124857
	goto a1
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		ao = K
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		ao = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ao = K
	goto F
aV:
	l = Fn377(m, G, d, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l == 0 {
		R = G
		ar = t
		as = 530
		at = d
		au = g
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	eZ = m.G18
	if g == eZ {
		goto ac
	}
	e0 = m.G17
	if g == e0 {
		goto ac
	}
	e1 = m.G5
	if g != e1 {
		goto a8
	}
ac:
	e2 = m.G18
	cx = base.B2i32(g == e2)
a9:
	if cx != 0 {
		goto ba
	}
	ap = l
	a1 = l
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= cD {
		N = g
		O = ap
		P = a1
		Q = t
		goto L
	}
	cE = g
	a2 = ap
	cF = a1
	cG = t
	cH = cD
	goto K
a8:
	cv = 0
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv <= cw {
		cx = cw
		goto a9
	}
	u = g
	v = l
	w = d
	x = t
	p = 531
	j = cv
	goto b
ba:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[3])))
	L = m.Env.PyNumber_Add(m, e4, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	cy = 532
	aZ = 0
	if L == aZ {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	a0 = Fn377(m, l, L, 1)
	a = m.M
	if a0 == 0 {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ap = a0
	a1 = a0
	goto bb
aB:
	cU = 124857
	goto aC
M:
	fi = m.Env.PyErr_GivenExceptionMatches(m, f, I)
	a = m.M
	if fi != 0 {
		goto u
	}
	fj = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	dm = fj
	goto az
av:
	dh = 1
	if f == n {
		k = dh
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bg == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= di {
		goto bd
	}
	ax = 0
	goto v
ay:
	ff = m.G24
	if I == ff {
		k = Z
		goto a
	}
	bf = f
be:
	if bf == 0 {
		goto bf
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if dg != n {
		bf = dg
		goto be
	}
	k = Z
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= de) {
		ax = 0
		goto v
	}
	bc = ba + 16
	bd = de + -1
bg:
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(df == I) | base.B2i32(df == n)
	if be != 0 {
		k = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto bg
	}
	k = be
	goto a
bf:
	fg = m.G24
	ax = base.B2i32(n == fg)
	goto v
bc:
	bj = f
bh:
	if bj == 0 {
		goto bi
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if dl != n {
		bj = dl
		goto bh
	}
	k = dh
	goto a
bd:
	bh = bg + 16
	bi = di + -1
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(bh)))
	dk = base.B2i32(dj == n)
	if dj == n {
		k = dk
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bj
	}
	k = dk
	goto a
bi:
	fh = m.G24
	k = base.B2i32(n == fh)
	goto a
}
func Fn583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fl = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 10498
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	if -1 < l2 {
		goto ak
	}
	a8 = K + 7192
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	if -1 < l2 {
		goto am
	}
	a9 = K + 27538
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, K+124398, c)
	a = m.M
e:
	dE = m.G1
	Fn433(m, dE+10488, 413, dE+2336)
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
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[9])))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[10])))
	dP = m.G18
	dQ = m.Env.PyDict_SetItem(m, dN, dO, dP)
	a = m.M
	if be <= dQ {
		goto ap
	}
	C = 416
b:
	dz = m.G1
	Fn433(m, dz+10488, C, dz+2336)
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
	dI = Fn537(m, l3, l1+l2<<2, c+24, c+20, l2, aF, dH+10498)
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
	a8 = K + 6718
	goto al
am:
	a9 = K + 124857
	goto an
ap:
	dR = m.G5
	if f == dR {
		goto i
	}
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[11])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[11])))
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
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[12])))
	g = Fn429(m, eu, av, av)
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
	Fn433(m, do+10488, z, do+2336)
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
	Fn433(m, dn+10488, aD, dn+2336)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[9])))
	aO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[13])))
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
	h = Fn443(m, Y, bt, bu)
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
	aM = Fn450(m, aL)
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
	bo = Fn450(m, aO)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[14])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[15])))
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
	bI = Fn450(m, as)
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
	bN = Fn450(m, as)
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
	b2 = Fn450(m, aV)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[16])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[17])))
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
	eD = Fn471(m, ce, eC)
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
	eI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[9])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[17])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[18])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[9])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[18])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[19])))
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
	N = Fn553(m, G, 1, cv)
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
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[9])))
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[19])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[19])))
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
	O = Fn553(m, H, cD, cD)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[9])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[20])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[9])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[11])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[21])))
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
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[22])))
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
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 43611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 27538
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, V+124398, b)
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
	Fn1486(m, da+43559, 176, da+4243)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 43611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27538
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ao+124398, b+32)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[25])))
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
	Fn1486(m, cW+43559, 177, cW+4243)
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
	dj = Fn1535(m, l3, aP, b+72, b+64, l2, U, di+43611, aV)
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
	de = Fn1535(m, l3, aP, b+72, b+64, l2, U, dd+43611, aS)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[26])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[27])))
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
	N = Fn1478(m, L, bj, bk, aB)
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
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[28])))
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
	Fn1486(m, ci+43559, y, ci+4243)
	a = m.M
	Fn1541(m, Y, b+88, b+92, b+84)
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
	Fn1542(m, el, G, H, o)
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
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[29])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[30])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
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
	dU = Fn1545(m, bN, dT)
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
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12755)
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
	m.Env.PyErr_SetString(m, d3, d1+51292)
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
	eb = m.Env.Py_EnterRecursiveCall(m, ea+12755)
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
	m.Env.PyErr_SetString(m, ef, ed+51292)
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
func Fn3594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, dW, d, a8, a9, p, dX, aM, aN, ba, bb, bc, dY, bd, dZ, w int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, as, bo, at, d0, d1, d2 int32
	var Y, bp, aO, bq, aP, br, bs, d3, bt, aQ, Z, c, e, g, aR, au int32
	var f, d4, d5, b, bu, bv, bw, bx, d6, aS, d7, aa, by, bz, d8, d9 int32
	var ea, bA, C, bB, bC, bD, bE, eb, bF, ec, bG, ed, ee, D, bH, ab int32
	var ef, bI, eg, bJ, eh, ei, S, bK, bL, bM, bN, bO, bP, ej, ek, x int32
	var bQ, bR, bS, bT, av, bU, el, em, en, bV, eo, bW, ep, eq, E, bX int32
	var er, bY, bZ, F, es, aT, G, et, b0, aU, b1, aV, b2, eu, H, n int32
	var o, b3, ev, aW, ew, ac, b4, b5, ex, ey, ez, b6, v, eA, b7, eB int32
	var b8, eC, eD, y, aw, b9, eE, eF, aX, aY, ca, cb, cc, cd, T, ce int32
	var ad, cf, cg, ae, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, af, eG, I, z, eH, cu, eI, eJ, eK, eL, eM, aZ, cv, a0, cw int32
	var eN, cx, a1, cy, eO, eP, a2, eQ, ax, cz, ay, cA, cB, cC, cD, cE int32
	var cF, az, cG, cH, cI, cJ, cK, cL, cM, aA, cN, cO, cP, cQ, cR, aB int32
	var cS, cT, cU, a3, cV, h, aC, eR, eS, cW, eT, cX, eU, eV, J, cY int32
	var a4, cZ, eW, aD, eX, eY, eZ, c0, U, c1, c2, e0, e1, ag, c3, c4 int32
	var a5, e2, e3, ah, c5, c6, ai, c7, c8, c9, da, db, dc, dd, de, aE int32
	var df, e4, e5, dg, dh, di, A, dj, e6, e7, aF, a6, V, aG, W, aH int32
	var aI, dk, e8, dl, e9, dm, fa, fb, dn, do, dp, dq, dr, a7, ds, dt int32
	var du, dv, dw, dx, dy, aj, ak, al, am, an, ao, ap, dz, q, i, r int32
	var s, j, k, t, u, l, dA, dB, dC, dD, dE, dF, dG, dH, dI, K int32
	var X, L, N, O, P, dJ, dK, dL, dM, dN, dO, B, Q, R, aJ, dP int32
	var dQ, dR, dS, aK, fc, fd, fe, dT, dU, dV, aq, ar int32
	var ff int64
	_, _ = d2, fe
	aL = 0
	dW = m.G0
	d = dW - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aL
	a8 = 1
	if a8 < l2 {
		goto af
	}
	a9 = a8
ag:
	p = m.Env.PyTuple_FromArray(m, l1+4, a9+-1)
	a = m.M
	if p == 0 {
		aq = d
		ar = aL
		goto g
	}
	dX = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ff
	if l3 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto D
	}
	if l2 == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ba + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aN
ah:
	bb = 1
	if l2 < bb {
		goto aj
	}
	bc = bb
ak:
	dY = m.G1
	bd = 0
	dZ = Fn3571(m, l3, l1+l2<<2, d+56, 0, d+52, bc, aM, dY+93776, bd)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dZ < bd {
		goto al
	}
	if 0 < l2 {
		Y = w
		goto k
	}
	be = (1 - l2) & 7
	if be == 0 {
		bj = l2
		goto am
	}
	bf = l2
	bg = be
an:
	if w == 0 {
		goto E
	}
	bh = bf + 1
	bi = bg + -1
	if bi != 0 {
		bf = bh
		bg = bi
		goto an
	}
	bj = bh
am:
	if uint32(l2+6) < 7 {
		Y = w
		goto k
	}
	bk = bj + -1
ao:
	if w == 0 {
		goto E
	}
	bl = bk + 8
	if bl != 0 {
		bk = bl
		goto ao
	}
	Y = w
k:
	bp = 0
	aO = m.Env.PyList_New(m, bp)
	a = m.M
	if aO != 0 {
		goto ap
	}
	bq = m.G1
	Fn3445(m, bq+92593, 139, bq+4445)
	a = m.M
	B = d
	Q = bp
	R = p
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if aJ == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	dR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dR {
		aq = B
		ar = Q
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dS
	if dS != 0 {
		aq = B
		ar = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aq = B
	ar = Q
g:
	m.G0 = aq + 64
	return ar
af:
	a9 = l2
	goto ag
b:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	dV = m.G1
	Fn3445(m, dV+92593, 138, dV+4445)
	a = m.M
	aq = d
	ar = aL
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK + 93776
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK + 7192
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aK + 124857
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aK+124398, d+32)
	a = m.M
	goto b
D:
	if l2 < 1 {
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	Y = as
	goto k
aj:
	bc = l2
	goto ak
al:
	if w == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 93776
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at + 7192
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at + 124857
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, at+124398, d)
	a = m.M
	goto b
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		bs = aP
		goto as
	}
	br = aP + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	bs = br
as:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= d3 {
		goto at
	}
	bt = 0
	aF = bt
	a6 = bs
	V = aO
	aG = d
	W = p
	aH = Y
	aI = bt
au:
	if 1073741823 < a6 {
		goto G
	}
	dk = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	e8 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[33])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if dm == 0 {
		goto av
	}
	fa = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, aH, dl, V)
	a = m.M
	dn = fa
aw:
	if -1 < dn {
		goto ax
	}
	do = m.G1
	Fn3445(m, do+92593, 158, do+4445)
	a = m.M
	K = aF
	X = V
	L = aG
	N = 0
	O = W
	P = aI
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if K == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if P == 0 {
		B = L
		Q = N
		R = O
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dN {
		B = L
		Q = N
		R = O
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dO
	if dO != 0 {
		B = L
		Q = N
		R = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = L
	Q = N
	R = O
	goto h
a:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if i == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	dI = m.G1
	Fn3445(m, dI+92593, u, dI+4445)
	a = m.M
	K = q
	X = r
	L = s
	N = 0
	O = k
	P = t
	goto m
f:
	dz = 0
	q = aj
	i = ak
	r = al
	s = am
	j = dz
	k = an
	t = ao
	u = ap
	l = dz
	goto a
J:
	aj = dt
	ak = 0
	al = du
	am = dv
	an = dw
	ao = dx
	ap = dy
	goto f
K:
	dt = b
	du = c
	dv = e
	dw = g
	dx = f
	dy = 141
	goto J
r:
	ds = 0
	q = b
	i = ds
	r = c
	s = e
	j = ds
	k = g
	t = f
	u = a7
	l = ab
	goto a
at:
	aQ = 0
	Z = aQ
	c = aO
	e = d
	g = p
	aR = aQ
	au = Y
	f = aQ
	d4 = d + 60
	d5 = p + 16
ay:
	b = *(*int32)(unsafe.Add(a, uint32(d5+aR<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
az:
	if Z == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	bx = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[34])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aS, d7)
	a = m.M
	if aa == 0 {
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < by {
		C = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = by + 1
	C = aa
L:
	bB = m.Env.PyObject_IsInstance(m, b, C)
	a = m.M
	if bB != -1 {
		goto aB
	}
	bC = 0
	q = b
	i = C
	r = c
	s = e
	j = bC
	k = g
	t = f
	u = 141
	l = bC
	goto a
aC:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = b
	a6 = e7
	V = c
	aG = e
	W = g
	aH = au
	aI = A
	goto au
aA:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aD
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bz, d9)
	a = m.M
	if ea == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bA = Fn3464(m, aS)
	a = m.M
	if bA == 0 {
		goto K
	}
	C = bA
	goto L
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if bB == 0 {
		goto aE
	}
	eb = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[36])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bG == 0 {
		goto aF
	}
	ed = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, bF)
	a = m.M
	D = ed
aG:
	bH = 142
	ab = 0
	if D == ab {
		a7 = bH
		goto r
	}
	ef = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[36])))
	eg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bJ == 0 {
		goto aH
	}
	eh = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, au, bI)
	a = m.M
	S = eh
aI:
	if S != 0 {
		goto aJ
	}
	q = b
	i = D
	r = c
	s = e
	j = 0
	k = g
	t = f
	u = bH
	l = ab
	goto a
c:
	dj = aR + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dj < e6 {
		Z = b
		aR = dj
		f = A
		goto ay
	}
	goto aC
N:
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		A = f
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		A = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = f
	goto c
aE:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aT = es
aK:
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	if G == 0 {
		goto aL
	}
	et = m.G5
	if G != et {
		goto aM
	}
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if b0 != 0 {
		aT = b0
		goto aK
	}
	aU = 0
	H = aU
	n = aU
	o = aU
aN:
	b3 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aW, ew)
	a = m.M
	if ac == 0 {
		goto aO
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		v = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4 + 1
	v = ac
O:
	eA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[38])))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b8 == 0 {
		goto aP
	}
	eC = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, v, b7)
	a = m.M
	y = eC
aQ:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if y == 0 {
		goto aR
	}
	if 1073741823 < aw {
		goto P
	}
	b9 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	eE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eF = m.G12
	if eE == eF {
		goto aS
	}
	T = 0
	ce = -2147483647
	ad = y
	cf = d4
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	cg = 0
	ae = Fn3456(m, ad, cf, ce, cg)
	a = m.M
	if T == cg {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	if ae == 0 {
		goto d
	}
	if f == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if o == 0 {
		h = ae
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		h = ae
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		h = ae
		goto e
	}
	cV = ae
aU:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = cV
e:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if eR&16 != 0 {
		goto aV
	}
	eS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[39])))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cX == 0 {
		goto aW
	}
	eU = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, aC, cW)
	a = m.M
	J = eU
aX:
	cY = 156
	a4 = 0
	if J != 0 {
		goto aY
	}
	cZ = 0
	q = b
	i = cZ
	r = c
	s = e
	j = a4
	k = g
	t = h
	u = cY
	l = cZ
	goto a
aF:
	ee = m.Env.PyObject_GetAttr(m, b, bF)
	a = m.M
	D = ee
	goto aG
aH:
	ei = m.Env.PyObject_GetAttr(m, au, bI)
	a = m.M
	S = ei
	goto aI
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if D == S {
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bO + 1
a0:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bP
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ek, e+56, int32(-2147483647), bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
T:
	bS = 144
	if x == 0 {
		a7 = bS
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT <= av {
		goto U
	}
	if av <= bT>>1 {
		goto U
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(el+av<<2))) = x
	goto N
aZ:
	en = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[33])))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bW == 0 {
		goto a2
	}
	ep = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	E = ep
a3:
	bX = 146
	if E == 0 {
		a7 = bX
		goto r
	}
	er = m.Env.PyList_Extend(m, c, E)
	a = m.M
	if er != -1 {
		goto a4
	}
	q = b
	i = 0
	r = c
	s = e
	j = E
	k = g
	t = f
	u = bX
	l = ab
	goto a
U:
	em = m.Env.PyList_Append(m, c, x)
	a = m.M
	if em != -1 {
		goto N
	}
	q = b
	i = 0
	r = c
	s = e
	j = x
	k = g
	t = f
	u = bS
	l = ab
	goto a
a2:
	eq = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	E = eq
	goto a3
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		A = f
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		A = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = f
	goto c
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + 1
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
a6:
	eu = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	n = aV
	o = eu
	goto aN
V:
	q = b
	i = J
	r = c
	s = e
	j = a4
	k = g
	t = h
	u = cY
	l = 0
	goto a
W:
	aj = b
	ak = dg
	al = c
	am = e
	an = g
	ao = h
	ap = 153
	goto f
aV:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if de <= aE {
		goto X
	}
	if aE <= de>>1 {
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = df + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e4+aE<<2))) = h
a8:
	A = h
	goto c
Y:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	dt = b
	du = c
	dv = e
	dw = g
	dx = db
	dy = dc
	goto J
d:
	af = *(*int32)(unsafe.Add(a, uint32(F)+88))
	eG = m.G15
	if af == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = *(*int32)(unsafe.Add(a, uint32(eG)))
	if I != z {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	ay = af
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 1
bb:
	if f == 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = H
	if az == 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		goto z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cH
	if cH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		h = b
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		h = b
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL == 0 {
		cV = b
		goto aU
	}
	h = b
	goto e
aO:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bc
	}
	ex = m.G22
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b5, ey)
	a = m.M
	if ez == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b6 = Fn3464(m, aW)
	a = m.M
	if b6 == 0 {
		goto d
	}
	v = b6
	goto O
aP:
	eD = m.Env.PyObject_GetAttr(m, v, b7)
	a = m.M
	y = eD
	goto aQ
aR:
	if 1073741823 < aw {
		goto d
	}
	ct = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
aS:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb + 1
be:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	T = aY
	ce = 2
	ad = aX
	cf = e + 56
	goto aT
i:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = H
	if aA == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	cR = 149
	aB = 0
	if o == aB {
		aj = b
		ak = aB
		al = c
		am = e
		an = g
		ao = f
		ap = cR
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		aj = b
		ak = aB
		al = c
		am = e
		an = g
		ao = f
		ap = cR
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	cU = 149
	a3 = 0
	if cT == a3 {
		db = f
		dc = cU
		dd = o
		goto Y
	}
	q = b
	i = aB
	r = c
	s = e
	j = a3
	k = g
	t = f
	u = cU
	l = a3
	goto a
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if cu&67108864 == 0 {
		goto bf
	}
	eI = Fn3462(m, I, z)
	a = m.M
	a2 = eI
aa:
	if a2 == 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+88))
	ax = eQ
ab:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cz
	if ax == cz {
		goto x
	}
	ay = ax
	goto ba
bf:
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if -1 < eK {
		goto j
	}
	if -1 < cu {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if eL&1073741824 == 0 {
		goto j
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if eM&64 == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aZ == 0 {
		goto bg
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cv < 1 {
		goto i
	}
	a0 = aZ + 16
	cw = cv
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eN == z {
		ax = af
		goto ab
	}
	cx = cw + -1
	if cx == 0 {
		goto i
	}
	a0 = a0 + 4
	cw = cx
	goto bh
j:
	eP = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	a2 = eP
	goto aa
bg:
	a1 = I
bi:
	if a1 == 0 {
		goto bj
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cy != z {
		a1 = cy
		goto bi
	}
	ax = af
	goto ab
bj:
	eO = m.G24
	a2 = base.B2i32(z == eO)
	goto aa
aW:
	eV = m.Env.PyObject_GetAttr(m, aC, cW)
	a = m.M
	J = eV
	goto aX
aY:
	eW = m.G1
	aD = m.Env.PyObject_Repr(m, J)
	a = m.M
	if aD == 0 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[41])))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eZ = m.G27
	if eY == eZ {
		U = aD
		goto bk
	}
	c0 = Fn3595(m, aD, eX)
	a = m.M
	if c0 == 0 {
		goto V
	}
	U = c0
bk:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[42])))
	ag = m.Env.PyUnicode_Concat(m, e1, U)
	a = m.M
	if ag == 0 {
		q = b
		i = 0
		r = c
		s = e
		j = a4
		k = g
		t = h
		u = 154
		l = U
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ag
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ah = Fn3456(m, e3, e+60, -2147483647, a5)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	if ah == 0 {
		dg = a5
		goto W
	}
	ai = 0
	Fn3493(m, ah, ai, ai, ai)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		dg = ai
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	c9 = 153
	da = 0
	if c8 != 0 {
		q = b
		i = ai
		r = c
		s = e
		j = da
		k = g
		t = h
		u = c9
		l = da
		goto a
	}
	db = h
	dc = c9
	dd = ah
	goto Y
bl:
	aj = b
	ak = 0
	al = c
	am = e
	an = g
	ao = h
	ap = 157
	goto f
X:
	e5 = m.Env.PyList_Append(m, c, h)
	a = m.M
	if e5 == -1 {
		goto bl
	}
	goto a8
av:
	fb = m.Env.PyObject_SetAttr(m, aH, dl, V)
	a = m.M
	dn = fb
	goto aw
ax:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		K = aF
		X = V
		L = aG
		N = dp
		O = W
		P = aI
		goto m
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	K = aF
	X = V
	L = aG
	N = dr
	O = W
	P = aI
	goto m
}
func Fn4627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eR = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 56347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 124857
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ak+124398, b)
	a = m.M
c:
	c2 = m.G1
	Fn4502(m, c2+56320, 314, c2+3222)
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
	Fn4502(m, cV+56320, h, cV+3222)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[45])))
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
	da = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[45])))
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
	c6 = Fn4585(m, l3, l1+l2<<2, b+64, b+60, l2, av, c5+56347)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 56347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 124857
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ah+124398, b+32)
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
	dg = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[45])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[45])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	ax = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	ay = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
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
	m.Env.PyErr_SetString(m, dy, dw+62359)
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
	a8 = Fn4505(m, ax)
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
	bc = Fn4505(m, ay)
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
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[47])))
	dE = m.G18
	dF = m.Env.PyDict_SetItem(m, r, dD, dE)
	a = m.M
	if dF < 0 {
		D = r
		E = q
		goto q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44])))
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
	al = Fn4501(m, T, bk, bl)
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
	bf = Fn4501(m, dB, b+68, -2147483647)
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[48])))
	dS = m.G5
	k = Fn4496(m, dR)
	a = m.M
	if k == 0 {
		cU = dS
		goto y
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[49])))
	dV = m.G5
	w = Fn4496(m, dU)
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
		m.Env.PyErr_SetString(m, dZ, dX+62359)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44])))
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
	bJ = Fn4501(m, d3, b+68, -2147483647)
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
	am = Fn4501(m, V, bQ, bP)
	a = m.M
	Fn4485(m, aD)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[51])))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	if b3 == 0 {
		goto aP
	}
	el = m.G1
	em = m.Env.Py_EnterRecursiveCall(m, el+12755)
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
	m.Env.PyErr_SetString(m, eq, eo+51292)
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
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[45])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[52])))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+64))
	if cg == 0 {
		goto aV
	}
	aF = 326
	eB = m.G1
	eC = m.Env.Py_EnterRecursiveCall(m, eB+12755)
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
	m.Env.PyErr_SetString(m, eG, eE+51292)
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
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[53])))
	x = Fn4496(m, eM)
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
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	A = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[56])))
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
	Fn4485(m, an)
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
	Fn4535(m, W, aK, aK, aK)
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
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, dP, b, dQ, aU, aV, bq, dR, dS, n, aH, dT, dU, dV, aI, br int32
	var H, bs, aJ, bt, dW, bu, bv, Y, dX, aK, dY, dZ, d0, bw, bx, d1 int32
	var by, bz, bA, bB, bC, bD, e, bE, d2, aL, d3, bF, d4, bG, d5, d6 int32
	var f, d7, d8, bH, bI, bJ, aW, d9, aX, aM, bK, d, aY, ea, eb, ec int32
	var ed, bL, g, k, bM, bN, ee, ef, eg, bO, bP, eh, ei, ej, Z, ek int32
	var el, em, en, c, aa, bQ, eo, aZ, ep, ab, bR, bS, eq, er, es, bT int32
	var h, bU, bV, ac, et, eu, ev, ew, I, J, bW, bX, ex, ey, a0, a1 int32
	var bY, bZ, b0, b1, o, K, b2, b3, b4, ez, p, b5, q, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, a2, ce, cf, cg, eA, ch, a3, eB, ci, eC, eD int32
	var cj, ck, cl, cm, eE, a4, eF, ad, cn, co, eG, eH, eI, cp, i, cq int32
	var a5, ae, eJ, eK, eL, eM, L, N, cr, cs, eN, eO, a6, a7, ct, cu int32
	var cv, cw, r, O, cx, cy, a8, eP, eQ, s, cz, t, cA, cB, cC, cD int32
	var cE, cF, cG, cH, a9, cI, cJ, cK, ba, bb, bc, bd, be, eR, cL, bf int32
	var eS, cM, eT, eU, cN, cO, cP, cQ, eV, bg, eW, af, cR, cS, eX, eY int32
	var eZ, cT, j, cU, ag, e0, e1, e2, e3, P, Q, cV, cW, e4, e5, bh int32
	var bi, cX, cY, cZ, c0, R, c1, u, c2, bj, e6, e7, v, c3, w, c4 int32
	var c5, c6, c7, c8, c9, da, db, bk, dc, dd, de, e8, df, bl, e9, dg int32
	var fa, fb, dh, di, dj, dk, dl, dm, dn, do, dp, ah, ai, aj, ak, al int32
	var am, dq, dr, S, T, U, V, W, an, ao, ap, aq, ar, ds, dt, as int32
	var at, au, av, aw, ax, ay, az, du, dv, aA, aB, aC, aN, aO, aP, dw int32
	var dx, aQ, aR, dy, dz, x, y, dA, aS, X, aD, aE, aF, dB, dC, dD int32
	var bm, z, A, B, C, dE, dF, D, E, F, dG, dH, dI, dJ, bn, bo int32
	var dK, G, l, dL, dM, aT, dN, dO, aG int32
	var fc int64
	_, _, _ = dV, dX, d0
	bp = 0
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	dQ = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(dQ)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fc
	if l3 == bp {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 21230
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 124857
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, aK+124398, b)
	a = m.M
a:
	bD = m.G1
	Fn6377(m, bD+21197, 121, bD+2793)
	a = m.M
	aG = 0
d:
	m.G0 = b + 128
	return aG
c:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		aG = l
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dN {
		aG = l
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dO
	if dO != 0 {
		aG = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aG = l
	goto d
h:
	dK = m.G1
	Fn6377(m, dK+21197, bo, dK+2793)
	a = m.M
	G = bn
	l = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		aL = H
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = d2
ae:
	d3 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[60])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bG == 0 {
		goto af
	}
	d5 = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, aL, bF)
	a = m.M
	f = d5
ag:
	if f != 0 {
		goto ah
	}
	bn = e
	bo = 127
	goto h
x:
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	by = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if by != 0 {
		e = by
		goto w
	}
	bz = 121
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		bn = bA
		bo = bz
		goto h
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	bn = bC
	bo = bz
	goto h
ai:
	if n == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
i:
	bs = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[58])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[59])))
	if bt < 1 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if dW != 12 {
		goto x
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[59]))) = bv
	Y = *(*int32)(unsafe.Add(a, uint32(bu+1005156+bv<<2)+1052))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	dX = m.Env.PyObject_Init(m, Y, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	e = Y
	goto w
t:
	if l2 != 1 {
		goto ad
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	H = aI
	goto i
u:
	dR = m.G1
	dS = Fn6461(m, l3, l1+l2<<2, b+96, b+60, l2, aU, dR+21230)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dS < 0 {
		goto ai
	}
	if l2 != 0 {
		H = n
		goto i
	}
	if n != 0 {
		H = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 21230
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 124857
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aH+124398, b+32)
	a = m.M
	goto a
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bq {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bq + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto u
af:
	d6 = m.Env.PyObject_GetAttr(m, aL, bF)
	a = m.M
	f = d6
	goto ag
ah:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G27
	if d7 != d8 {
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if bH <= 1073741823 {
		goto am
	}
	d = f
j:
	aY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn6477(m, b+96, 5, ed<<1+124, bL<<25>>31+int32(uint32(bL)>>2)&7)
	a = m.M
	if g != 0 {
		goto an
	}
	dz = 129
ao:
	x = dz
	y = 0
b:
	dA = m.G1
	Fn6377(m, dA+21197, x, dA+2793)
	a = m.M
	z = d
	A = 0
	B = y
	C = g
e:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		D = A
		E = B
		F = C
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		D = A
		E = B
		F = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	D = A
	E = B
	F = C
k:
	if F == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if E == 0 {
		G = e
		l = D
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		G = e
		l = D
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		G = e
		l = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	G = e
	l = D
	goto c
f:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dB {
		goto y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dC
	if dC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	dD = m.G1
	Fn6377(m, dD+21197, aS, dD+2793)
	a = m.M
	bm = 0
	if aD == bm {
		D = bm
		E = aE
		F = aF
		goto k
	}
	z = aD
	A = bm
	B = aE
	C = aF
	goto e
z:
	if 1073741823 < aX {
		d = aM
		goto j
	}
	bK = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK != 0 {
		d = aM
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = aM
	goto j
al:
	bJ = m.Env.PyObject_Str(m, f)
	a = m.M
	if bJ != 0 {
		goto ap
	}
	aW = 0
	aS = 127
	X = f
	aD = aW
	aE = aW
	aF = aW
	goto f
am:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	aX = bI
	aM = f
	goto z
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = d9
	aM = bJ
	goto z
an:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		dz = 133
		goto ao
	}
	bM = 0
	bN = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	ef = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[65])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if bM <= eg {
		goto aq
	}
	dn = 0
	do = bM
ar:
	dp = 0
	ah = k
	ai = 133
	aj = dp
	ak = dn
	al = do
	am = dp
A:
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dr
	if dr != 0 {
		S = ai
		T = aj
		U = ak
		V = al
		W = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	S = ai
	T = aj
	U = ak
	V = al
	W = am
g:
	if T == 0 {
		as = S
		at = U
		au = V
		av = W
		goto m
	}
	an = S
	ao = T
	ap = U
	aq = V
	ar = W
B:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		as = an
		at = ap
		au = aq
		av = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	as = an
	at = ap
	au = aq
	av = ar
m:
	if av == 0 {
		aA = as
		aB = at
		aC = au
		goto n
	}
	aw = as
	ax = at
	ay = au
	az = av
C:
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		aA = aw
		aB = ax
		aC = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aA = aw
	aB = ax
	aC = ay
n:
	if aB == 0 {
		aQ = aA
		aR = aC
		goto o
	}
	aN = aA
	aO = aB
	aP = aC
as:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		aQ = aN
		aR = aP
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		aQ = aN
		aR = aP
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aQ = aN
	aR = aP
o:
	dy = m.G1
	Fn6377(m, dy+21197, aQ, dy+2793)
	a = m.M
	z = d
	A = 0
	B = aR
	C = g
	goto e
aq:
	bO = 0
	bP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[66])))
	ei = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[67])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < bO {
		goto D
	}
	Z = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[70])))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[71])))
	c = Fn6375(m, Z+860664, ek, e, el, em, en)
	a = m.M
	if c == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	if aa == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	bQ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[70])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[72])))
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aZ, ep)
	a = m.M
	if ab == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bR {
		h = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bR + 1
	h = ab
E:
	bU = 0
	bV = 144
	ac = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[73])))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[70])))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	I = Fn6375(m, ac+860680, et, bU, eu, ev, ew)
	a = m.M
	if I != 0 {
		goto au
	}
	an = bV
	ao = h
	ap = 0
	aq = c
	ar = bU
	goto B
D:
	dn = bO
	do = 0
	goto ar
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto F
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bS, er)
	a = m.M
	if es != 0 {
		goto av
	}
	x = 141
	y = c
	goto b
F:
	bT = Fn6380(m, aZ)
	a = m.M
	if bT != 0 {
		h = bT
		goto E
	}
	x = 141
	y = c
	goto b
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	J = Fn6478(m, c, I)
	a = m.M
	if J == 0 {
		an = bV
		ao = h
		ap = 0
		aq = c
		ar = I
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ey = m.G12
	if ex == ey {
		goto aw
	}
	o = 0
	K = h
	b2 = b + 64 | 4
	b3 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	b4 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	p = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	if p == 0 {
		ce = o
		cf = K
		cg = J
		goto ay
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b5 + 1
az:
	q = m.Env.PyObject_Vectorcall(m, K, b2, b3, p)
	a = m.M
	if o == 0 {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		goto J
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if q != 0 {
		goto aA
	}
	a2 = 0
	ce = a2
	cf = a2
	cg = a2
ay:
	ba = ce
	bb = 141
	bc = cf
	bd = cg
	be = 0
aB:
	if ba == 0 {
		S = bb
		T = bc
		U = bd
		V = c
		W = be
		goto g
	}
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = c
	am = be
	goto A
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bY {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bY + 1
aC:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	o = a1
	K = a0
	b2 = b + 64
	b3 = 2
	goto ax
aE:
	eR = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[77])))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if cM == 0 {
		goto aF
	}
	eT = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, bf, cL, t)
	a = m.M
	cN = eT
aG:
	if 0 <= cN {
		goto aH
	}
	aS = 146
	X = t
	aD = d
	aE = c
	aF = g
	goto f
aA:
	eA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[78])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if ci == 0 {
		goto aI
	}
	eC = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, a3, ch, q)
	a = m.M
	cj = eC
aJ:
	if 0 <= cj {
		goto aK
	}
	aS = 141
	X = q
	aD = d
	aE = c
	aF = g
	goto f
aI:
	eD = m.Env.PyObject_SetAttr(m, a3, ch, q)
	a = m.M
	cj = eD
	goto aJ
aK:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	cm = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[79])))
	eF = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eE, a4, eF)
	a = m.M
	if ad == 0 {
		goto aL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		i = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cn + 1
	i = ad
M:
	cq = 150
	a5 = 0
	ae = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[73])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[80])))
	L = Fn6375(m, ae+860696, eJ, a5, eK, eL, eM)
	a = m.M
	if L == a5 {
		aw = cq
		ax = a5
		ay = c
		az = i
		goto C
	}
	N = Fn6478(m, c, L)
	a = m.M
	if N != 0 {
		goto aM
	}
	aw = cq
	ax = L
	ay = c
	az = i
	goto C
aL:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto N
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, co, eH)
	a = m.M
	if eI != 0 {
		goto aN
	}
	x = 146
	y = c
	goto b
N:
	cp = Fn6380(m, a4)
	a = m.M
	if cp != 0 {
		i = cp
		goto M
	}
	x = 146
	y = c
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aM:
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eO = m.G12
	if eN == eO {
		goto aO
	}
	r = 0
	O = i
	cx = b + 64 | 4
	cy = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	a8 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	if s == 0 {
		cI = N
		cJ = r
		cK = O
		goto aQ
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cz + 1
aR:
	t = m.Env.PyObject_Vectorcall(m, O, cx, cy, s)
	a = m.M
	if r == 0 {
		goto r
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cA {
		goto r
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cB
	if cB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if t != 0 {
		goto aE
	}
	a9 = 0
	cI = a9
	cJ = a9
	cK = a9
aQ:
	ba = cI
	bb = 146
	bc = cJ
	bd = 0
	be = cK
	goto aB
aO:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ct {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ct + 1
aS:
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cu + 1
aT:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	r = a7
	O = a6
	cx = b + 64
	cy = 2
	goto aP
aF:
	eU = m.Env.PyObject_SetAttr(m, bf, cL, t)
	a = m.M
	cN = eU
	goto aG
aH:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto T
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cQ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[70])))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[79])))
	eW = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eV, bg, eW)
	a = m.M
	if af == 0 {
		goto aU
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		j = af
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cR + 1
	j = af
U:
	cU = 0
	ag = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[69])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
	P = Fn6375(m, ag+860712, e0, cU, e1, e2, e3)
	a = m.M
	if P != 0 {
		goto aV
	}
	aN = 156
	aO = j
	aP = c
	goto as
aU:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto V
	}
	eX = m.G22
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cS, eY)
	a = m.M
	if eZ != 0 {
		goto aW
	}
	x = 152
	y = c
	goto b
V:
	cT = Fn6380(m, bg)
	a = m.M
	if cT != 0 {
		j = cT
		goto U
	}
	x = 152
	y = c
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	Q = Fn6478(m, c, P)
	a = m.M
	if Q == 0 {
		ah = P
		ai = 156
		aj = 0
		ak = j
		al = c
		am = cU
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto W
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G12
	if e4 == e5 {
		goto aX
	}
	R = j
	c1 = b + 64 | 4
	u = 0
	c2 = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bj = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	v = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[81])))
	if v == 0 {
		dc = Q
		dd = R
		de = u
		goto aZ
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c3 + 1
a0:
	w = m.Env.PyObject_Vectorcall(m, R, c1, c2, v)
	a = m.M
	if u == 0 {
		goto s
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c4 {
		goto s
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c5
	if c5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	if w != 0 {
		goto a1
	}
	bk = 0
	dc = bk
	dd = bk
	de = bk
aZ:
	S = 152
	T = dc
	U = dd
	V = c
	W = de
	goto g
aX:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cX + 1
a2:
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + 1
a3:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	R = bh
	c1 = b + 64
	u = bi
	c2 = 2
	goto aY
a1:
	e8 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[83])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if dg == 0 {
		goto a4
	}
	fa = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, bl, df, w)
	a = m.M
	dh = fa
a5:
	if 0 <= dh {
		goto a6
	}
	aS = 152
	X = w
	aD = d
	aE = c
	aF = g
	goto f
a4:
	fb = m.Env.PyObject_SetAttr(m, bl, df, w)
	a = m.M
	dh = fb
	goto a5
a6:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		z = d
		A = dk
		B = c
		C = g
		goto e
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	z = d
	A = dm
	B = c
	C = g
	goto e
}
func Fn7623(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, b, bK, aC, bL, eh, bM, bN, aa, ei, ej, bO, bP, bQ, bR, bS int32
	var bT, c, aD, bU, ek, bV, K, bW, el, em, en, eo, ep, eq, er, bX int32
	var bY, bZ, aE, b0, b1, es, b2, bb, b3, et, eu, ev, b4, ew, b5, b6 int32
	var ex, d, bc, b7, ey, ez, b8, b9, eA, bd, eB, ab, ca, cb, eC, eD int32
	var eE, cc, r, eF, cd, eG, ce, eH, eI, s, be, cf, cg, eJ, eK, bf int32
	var bg, ch, ci, cj, ck, L, cl, ac, cm, o, cn, co, cp, cq, aF, eL int32
	var eM, eN, eO, cr, cs, ct, cu, cv, cw, t, bh, cx, cy, eP, eQ, eR int32
	var ad, eS, eT, eU, eV, v, ae, cz, cA, cB, eW, bi, eX, af, cC, cD int32
	var eY, eZ, e0, cE, z, cF, cG, cH, cI, N, k, cJ, e1, e2, A, e3 int32
	var cK, e4, e5, e6, e7, e8, e9, f, bj, cL, cM, cN, B, fa, fb, fc int32
	var fd, fe, ff, fg, cO, bk, cP, cQ, fh, cR, fi, bl, fj, fk, bm, fl int32
	var fm, bn, cS, cT, fn, ag, C, bo, cU, cV, bp, u, cW, cX, fo, cY int32
	var fp, cZ, fq, fr, w, fs, bq, ft, br, c0, c1, aG, c2, aH, aI, aJ int32
	var aK, bs, bt, bu, bv, bw, c3, fu, bx, fv, ah, c4, c5, fw, fx, fy int32
	var c6, p, c7, c8, c9, da, fz, fA, fB, fC, O, by, db, dc, dd, de int32
	var df, fD, fE, l, dg, dh, di, ai, fF, fG, n, fH, x, dj, fI, fJ int32
	var fK, bz, fL, dk, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, aj, dl, y, fZ, f0, f1, q, dm, bA, f2, f3, f4, f5, f6, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, f7, ak, dA, bB int32
	var dB, dC, dD, f8, f9, al, am, dE, dF, bC, bD, dG, dH, D, an, aL int32
	var aM, ao, dI, dJ, dK, dL, bE, dM, dN, bF, bG, bH, dO, aN, aO, aP int32
	var aQ, aR, dP, dQ, ap, aq, ar, as, at, dR, dS, dT, dU, aS, dV, dW int32
	var dX, aT, aU, aV, aW, aX, P, Q, R, S, T, dY, dZ, au, av, aw int32
	var ax, ay, az, aA, aY, aZ, a0, a1, a2, a3, a4, d0, d1, E, F, G int32
	var H, I, J, d2, d3, U, V, W, e, g, h, i, j, a5, d4, d5 int32
	var d6, a6, a7, a8, a9, ba, bI, bJ, aB, X, Y, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee int32
	var ef int64
	_, _, _, _, _ = ei, en, ev, e6, fK
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bK = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[84])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[85])))
	if bL < 1 {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if eh != 16 {
		goto w
	}
	bM = m.G1
	bN = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[85]))) = bN
	aa = *(*int32)(unsafe.Add(a, uint32(bM+1014452+bN<<2)+1504))
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = ef
	*(*int64)(unsafe.Add(a, uint32(aa))) = ef
	ei = m.Env.PyObject_Init(m, aa, aC)
	a = m.M
	m.Env.PyObject_GC_Track(m, aa)
	a = m.M
	c = aa
af:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		bV = aD
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = ek
ag:
	K = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if K != 0 {
		goto ah
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 49128
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, bW+62460, b)
	a = m.M
ai:
	U = c
	V = 466
	W = 0
b:
	e = b
	g = U
	h = 0
	i = V
	j = W
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if a5 == 0 {
		goto f
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto f
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d5
	if d5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
f:
	d6 = m.G1
	Fn7462(m, d6+9624, i, d6+1676)
	a = m.M
	a6 = 0
	a7 = e
	a8 = g
	a9 = h
	ba = j
g:
	bI = a6
	bJ = a7
	aB = a8
	X = 0
	Y = a9
	Z = ba
x:
	if Z == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto h
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	if X == 0 {
		goto i
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto i
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if Y == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	m.G0 = bJ + 96
	return bI
w:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+152))
	bO = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, aC, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto af
	}
	bP = 465
	bQ = 0
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < bS {
		U = bR
		V = bP
		W = bQ
		goto b
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = bS + 1
	U = bT
	V = bP
	W = bQ
	goto b
ah:
	eo = m.G18
	if K == eo {
		goto z
	}
	ep = m.G17
	if K == ep {
		goto z
	}
	eq = m.G5
	if K != eq {
		goto aj
	}
z:
	er = m.G18
	bZ = base.B2i32(K == er)
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ == 0 {
		goto al
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		b2 = aE
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 + 1
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = es
am:
	b6 = b2 + 16
an:
	ex = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b6)))
	bc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[86])))
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b7 {
		b8 = bc
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b7 + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
	b8 = ez
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	b9 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[87])))
	bd = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[88])))
	eB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eA, bd, eB)
	a = m.M
	if ab == 0 {
		goto ap
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ca {
		r = ab
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca + 1
	r = ab
A:
	eF = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[89])))
	eG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if ce == 0 {
		goto aq
	}
	eH = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, r, cd)
	a = m.M
	s = eH
ar:
	if s != 0 {
		goto as
	}
	be = 0
	P = r
	Q = be
	R = be
	S = 468
	T = be
k:
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		au = b
		av = c
		aw = Q
		ax = R
		ay = S
		az = d
		aA = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	au = b
	av = c
	aw = Q
	ax = R
	ay = S
	az = d
	aA = T
l:
	if aA == 0 {
		E = au
		F = av
		G = aw
		H = ax
		I = ay
		J = az
		goto m
	}
	aY = au
	aZ = av
	a0 = aw
	a1 = ax
	a2 = ay
	a3 = az
	a4 = aA
at:
	d0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d1
	if d1 != 0 {
		E = aY
		F = aZ
		G = a0
		H = a1
		I = a2
		J = a3
		goto m
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	E = aY
	F = aZ
	G = a0
	H = a1
	I = a2
	J = a3
m:
	if G == 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		e = E
		g = F
		h = H
		i = I
		j = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	e = E
	g = F
	h = H
	i = I
	j = J
	goto a
aj:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto ak
	}
	U = c
	V = 466
	W = bX
	goto b
al:
	bb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bb == 0 {
		b3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 61734
		et = m.G11
		eu = *(*int32)(unsafe.Add(a, uint32(et)))
		ev = m.Env.PyErr_Format(m, eu, b3+62460, b+16)
		a = m.M
		goto ai
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		b5 = aE
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 + 1
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = ew
au:
	b6 = b5 + 12
	goto an
B:
	U = c
	V = 468
	W = d
	goto b
ap:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto av
	}
	eC = m.G22
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, cb, eD)
	a = m.M
	if eE == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	cc = Fn7469(m, bd)
	a = m.M
	if cc == 0 {
		goto B
	}
	r = cc
	goto A
aq:
	eI = m.Env.PyObject_GetAttr(m, r, cd)
	a = m.M
	s = eI
	goto ar
as:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cf {
		goto C
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eK = m.G12
	if eJ == eK {
		goto aw
	}
	L = 0
	cl = b + 68
	ac = s
	cm = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	o = Fn7459(m, ac, cl, cm)
	a = m.M
	if L == 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		goto n
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = co
	if co != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto D
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	aF = 0
	if o != 0 {
		goto ay
	}
	e = b
	g = c
	h = aF
	i = 468
	j = d
	goto a
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ch {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ch + 1
az:
	ci = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ci {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ci + 1
aA:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	L = bg
	cl = b + 64
	ac = bf
	cm = 2
	goto ax
ay:
	eL = m.G18
	if o == eL {
		goto F
	}
	eM = m.G17
	if o == eM {
		goto F
	}
	eN = m.G5
	if o != eN {
		goto aB
	}
F:
	eO = m.G18
	cu = base.B2i32(o == eO)
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if cu == 0 {
		goto aD
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aE
	}
	e = b
	g = c
	h = aF
	i = 470
	j = d
	goto a
o:
	if aT == 0 {
		au = b
		av = c
		aw = aU
		ax = aV
		ay = aW
		az = d
		aA = aX
		goto l
	}
	P = aT
	Q = aU
	R = aV
	S = aW
	T = aX
	goto k
H:
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	aT = dR
	aU = dS
	aV = dV
	aW = dT
	aX = dU
	goto o
c:
	at = 0
	if as == at {
		aT = ap
		aU = at
		aV = at
		aW = aq
		aX = ar
		goto o
	}
	dR = ap
	dS = at
	dT = aq
	dU = ar
	aS = as
	dV = at
	goto H
J:
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		ap = aN
		aq = aP
		ar = aQ
		as = aR
		goto c
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ap = aN
	aq = aP
	ar = aQ
	as = aR
	goto c
p:
	dO = 0
	aN = dO
	aO = bF
	aP = bG
	aQ = bH
	aR = dO
	goto J
K:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	Fn7445(m, B)
	a = m.M
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[90])))
	l = m.Env.PyUnicode_Join(m, fE, k)
	a = m.M
	if l != 0 {
		goto aF
	}
	dg = 0
	aT = dd
	aU = dg
	aV = dg
	aW = 479
	aX = k
	goto o
M:
	dd = 0
	goto K
aG:
	c3 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[87])))
	bx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[91])))
	fv = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bx, fv)
	a = m.M
	if ah == 0 {
		goto aH
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		p = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4 + 1
	p = ah
N:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto O
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto O
	}
	fz = m.T0[da].(func(*base.Module, int32, int32) int32)(m, p, d)
	a = m.M
	O = fz
P:
	if O != 0 {
		goto aI
	}
	bF = p
	bG = 485
	bH = 0
	goto p
Q:
	if bt == 0 {
		ap = bs
		aq = bu
		ar = bv
		as = bw
		goto c
	}
	aN = bs
	aO = bt
	aP = bu
	aQ = bv
	aR = bw
	goto J
aB:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cr <= cs {
		cu = cs
		goto aC
	}
	ct = 0
	bs = cr
	bt = o
	bu = 468
	bv = ct
	bw = ct
	goto Q
aD:
	cB = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[87])))
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[91])))
	eX = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eW, bi, eX)
	a = m.M
	if af == 0 {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		z = af
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cC + 1
	z = af
R:
	cF = 0
	cG = m.Env.PySequence_Contains(m, z, d)
	a = m.M
	if cF <= cG {
		goto aK
	}
	aY = b
	aZ = c
	a0 = cF
	a1 = 0
	a2 = 477
	a3 = d
	a4 = z
	goto at
aE:
	bh = 0
	cx = 470
	cy = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[93])))
	eR = m.Env.PyDict_SetItem(m, t, eP, eQ)
	a = m.M
	if eR < bh {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	ad = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[94])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[95])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	v = Fn7457(m, ad+876536, eS, c, eT, eU, eV)
	a = m.M
	if v == 0 {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = t
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	if ae == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(cA <= 1073741823) {
		bI = v
		bJ = b
		aB = c
		X = v
		Y = cz
		Z = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
	bI = v
	bJ = b
	aB = c
	X = v
	Y = cz
	Z = d
	goto x
aJ:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto S
	}
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cD, eZ)
	a = m.M
	if e0 != 0 {
		goto aL
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
S:
	cE = Fn7469(m, bi)
	a = m.M
	if cE != 0 {
		z = cE
		goto R
	}
	e = b
	g = c
	h = aF
	i = 477
	j = d
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if cG != 0 {
		goto aG
	}
	N = 0
	k = m.Env.PyList_New(m, N)
	a = m.M
	if k == N {
		aH = N
		aI = N
		aJ = N
		aK = N
		goto r
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cJ
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[91])))
	A = Fn7458(m, e2)
	a = m.M
	if A != 0 {
		goto aM
	}
	bj = 0
U:
	cL = 0
	aH = cJ
	aI = cL
	aJ = cL
	aK = bj
r:
	Fn7445(m, aJ)
	a = m.M
	bs = aH
	bt = aI
	bu = 479
	bv = k
	bw = aK
	goto Q
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	B = 0
aO:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fa == 0 {
		goto aP
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fc = m.Env.PyDict_Size(m, f)
	a = m.M
	if fb == fc {
		goto aQ
	}
	fd = m.G1
	fe = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+48484)
	a = m.M
	ag = -1
	C = 0
d:
	switch ag + 1 {
	case 0:
		aH = C
		aI = f
		aJ = B
		aK = 0
		goto r
	case 1:
		dd = C
		goto K
	default:
		u = C
	}
e:
	if B == 0 {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	fo = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[97])))
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cZ == 0 {
		goto aR
	}
	fq = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, u, cY)
	a = m.M
	w = fq
aS:
	if w != 0 {
		goto aT
	}
	c2 = 0
aU:
	aH = c2
	aI = f
	aJ = u
	aK = 0
	goto r
aM:
	e3 = m.G5
	if A == e3 {
		cK = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK + 13975
		e4 = m.G4
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, cK+124562, b+32)
		a = m.M
		e7 = m.G5
		bj = e7
		goto U
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[98])))
	f = Fn7626(m, A, e9, b+88, b+84)
	a = m.M
	if f != 0 {
		goto aN
	}
	bj = A
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cV + 1
	u = bp
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 1
	bo = *(*int32)(unsafe.Add(a, uint32(f+16+bl<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= cU {
		u = bo
		goto e
	}
	cV = cU
	bp = bo
	goto W
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fi = m.G13
	if cR != fi {
		goto aW
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bl < fj {
		goto aV
	}
	goto M
aQ:
	fg = m.Env.PyDict_Next(m, f, b+92, b+64, b+52)
	a = m.M
	if fg == 0 {
		cO = 0
		ag = cO
		C = cO
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		ag = 1
		C = bk
		goto d
	}
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + cQ
	fh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = cQ
	C = fh
	goto d
aW:
	fk = m.G14
	if cR != fk {
		goto aX
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fl <= bm {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm + 1
	fm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fm+bm<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cS {
		u = bn
		goto e
	}
	cV = cS
	bp = bn
	goto W
aX:
	cT = m.Env.PyIter_Next(m, f)
	a = m.M
	if cT != 0 {
		u = cT
		goto e
	}
	fn = Fn7570(m)
	a = m.M
	ag = fn
	C = 0
	goto d
aR:
	fr = m.Env.PyObject_GetAttr(m, u, cY)
	a = m.M
	w = fr
	goto aS
aT:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fs <= bq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bq + 1
	ft = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(ft+bq<<2))) = w
	aG = 0
t:
	if aG == 0 {
		B = u
		goto aO
	}
	c2 = w
	goto aU
aY:
	br = m.Env.PyList_Append(m, k, w)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		aG = br
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		aG = br
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aG = br
	goto t
X:
	U = c
	V = 485
	W = d
	goto b
aH:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aZ
	}
	fw = m.G22
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, c5, fx)
	a = m.M
	if fy == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c6 = Fn7469(m, bx)
	a = m.M
	if c6 == 0 {
		goto X
	}
	p = c6
	goto N
O:
	if c8 == 0 {
		goto a0
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if fA != 0 {
		fB = Fn7624(m, p, d)
		a = m.M
		O = fB
		goto P
	}
a0:
	fC = Fn7625(m, p, d)
	a = m.M
	O = fC
	goto P
aI:
	by = 0
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		a6 = O
		a7 = b
		a8 = c
		a9 = by
		ba = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	a6 = O
	a7 = b
	a8 = c
	a9 = by
	ba = d
	goto g
aF:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	ai = 480
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[99])))
	n = Fn7458(m, fG)
	a = m.M
	if n == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	if x != 0 {
		goto a1
	}
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj + 61734
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, dj+62460, b+48)
	a = m.M
a2:
	dl = 0
	P = n
	Q = dl
	R = l
	S = 481
	T = dl
	goto k
Z:
	fZ = m.G5
	if l != fZ {
		q = l
		goto a3
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[100])))
	q = f1
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dm + 1
a4:
	bA = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	f6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dn = f5 + f6 + 124
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dp = 25
	dq = 31
	dr = 2
	ds = 7
	dt = *(*int32)(unsafe.Add(a, uint32(y)+16))
	du = do<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(do)>>(uint(dr)%32))&ds | (dt<<(uint(dp)%32)>>(uint(dq)%32) + int32(uint32(dt)>>(uint(dr)%32))&ds)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = du
	dv = Fn7569(m, b+64, 5, dn, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	if dv != 0 {
		goto a5
	}
	dR = n
	dS = q
	dT = 481
	dU = 0
	aS = y
	dV = l
	goto H
a1:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fL = m.G27
	if bz != fL {
		goto a6
	}
	dk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dk {
		y = x
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dk + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	aj = fN
u:
	if aj != 0 {
		y = aj
		goto Z
	}
	goto a2
a6:
	fO = m.G26
	if bz == fO {
		fP = m.G26
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fR
		goto u
	}
	fS = m.G10
	if bz == fS {
		fT = m.G10
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aj = fV
		goto u
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[104])))
	fY = m.Env.PyObject_Format(m, x, fX)
	a = m.M
	aj = fY
	goto u
a5:
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = Fn7627(m, b+60, f7)
	a = m.M
	if ak == 0 {
		dA = 0
		P = n
		Q = dA
		R = l
		S = 483
		T = dA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto ac
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	if dC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f9 = m.G12
	if f8 == f9 {
		goto a7
	}
	D = n
	an = dD
	aL = b + 56
	aM = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	ao = Fn7459(m, D, aL, aM)
	a = m.M
	Fn7445(m, an)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto ad
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ae
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	if ao == 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	bE = 0
	Fn7495(m, ao, bE, bE, bE)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dM {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dN
	if dN != 0 {
		e = b
		g = c
		h = l
		i = ai
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	e = b
	g = c
	h = l
	i = ai
	j = d
	goto a
a7:
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dE + 1
a8:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dF + 1
a9:
	bC = 2
	bD = b + 52
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		D = al
		an = am
		aL = bD
		aM = bC
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = al
	an = am
	aL = bD
	aM = bC
	goto v
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, co, b, cp, c, g, n, aT, cq, cr, o, aU, p, q, r, aV int32
	var aW, s, t, aX, cs, aY, aZ, ct, cu, u, a0, v, a1, cv, a2, cw int32
	var cx, cy, w, a3, cz, x, a4, cA, y, a5, cB, z, a6, cC, A, a7 int32
	var cD, B, a8, cE, C, a9, cF, D, ba, cG, E, bb, cH, F, bc, cI int32
	var G, bd, cJ, H, be, cK, I, bf, cL, J, bg, cM, K, bh, cN, L int32
	var bi, cO, N, bj, cP, O, bk, cQ, P, bl, cR, Q, bm, cS, R, bn int32
	var cT, S, bo, cU, T, bp, cV, U, bq, cW, V, br, cX, W, bs, cY int32
	var X, bt, cZ, Y, bu, c0, Z, bv, c1, aa, bw, c2, ab, bx, c3, ac int32
	var by, c4, ad, bz, c5, ae, bA, bB, bC, af, ag, c6, bD, bE, ah, d int32
	var e, c7, c8, c9, da, bF, h, bG, db, ai, bH, dc, aj, bI, dd, ak int32
	var bJ, de, al, bK, df, am, bL, dg, an, bM, dh, ao, bN, di, ap, bO int32
	var dj, aq, bP, dk, ar, bQ, dl, as, bR, dm, at, bS, dn, au, bT, do int32
	var av, bU, dp, aw, bV, dq, ax, bW, dr, ay, bX, ds, az, bY, dt, aA int32
	var bZ, du, aB, b0, dv, aC, b1, dw, aD, b2, dx, aE, b3, dy, aF, b4 int32
	var dz, aG, b5, dA, aH, b6, dB, aI, b7, dC, aJ, b8, dD, aK, b9, dE int32
	var aL, ca, dF, aM, cb, dG, aN, cc, dH, aO, cd, dI, aP, ce, i, dJ int32
	var dK, dL, dM, cf, dN, aQ, j, cg, ch, dO, ci, f, k, dP, dQ, dR int32
	var aR, l, cj, ck, cl, cm, cn int32
	_, _ = dL, dR
	aS = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aS, int32(140))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+889728, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aS {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 124857
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, i+124398, b)
	a = m.M
c:
	aR = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aR)))
	if l == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cl = aR + 4
	if cl != 140 {
		aR = cl
		goto l
	}
	cm = m.G1
	Fn8298(m, cm+70348, 1082, cm+2515)
	a = m.M
	cn = 0
m:
	m.G0 = b + 352
	return cn
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, k+124398, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dM = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < cf {
		goto p
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = cf + 1
p:
	aQ = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aQ)))
	if j == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dO = m.G5
	ci = aQ + 4
	if ci != 140 {
		aQ = ci
		goto q
	}
	cn = dO
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
t:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dc != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
u:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dd != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
w:
	de = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if de != 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if df != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bL + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dg != 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
C:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dh != 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
E:
	di = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if di != 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
G:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dj != 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
I:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
K:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dl != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bR {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bR + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
M:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dm != 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
O:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dn != 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bT + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if do != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
S:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dp != 0 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
U:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dq != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
W:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dr != 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ds != 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
aa:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dt != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
ac:
	du = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if du != 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
ae:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dv != 0 {
		goto ag
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dw != 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
ai:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dx != 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dy != 0 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
am:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dz != 0 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dA != 0 {
		goto aq
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dB != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
as:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dC != 0 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
au:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dD != 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dE != 0 {
		goto ay
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dF != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aM
aA:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dG != 0 {
		goto aC
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aN
aC:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dH != 0 {
		goto aE
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aO
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dI != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ce {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aP
	goto b
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aU = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aV = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if aW == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aX = aW
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cs == aV {
		goto aL
	}
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aZ != 0 {
		s = s + aY
		t = t + aY
		aX = aZ
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ct = m.G1
	cu = Fn8425(m, aV, b+64, p, b+348, ct+70389)
	a = m.M
	switch cu + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a2 = q + 1
	if a2 != g {
		q = a2
		goto aI
	}
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cy != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cz != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cA != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cI != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cJ != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cK != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cL != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bg + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bg
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
bg:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cN != 0 {
		goto bi
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = L
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cO != 0 {
		goto bk
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bj + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = N
bk:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cP != 0 {
		goto bm
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cQ != 0 {
		goto bo
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR != 0 {
		goto bq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = Q
bq:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS != 0 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT != 0 {
		goto bu
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = S
bu:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU != 0 {
		goto bw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = T
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV != 0 {
		goto by
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = U
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW != 0 {
		goto bA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = V
bA:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX != 0 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = W
bC:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cY != 0 {
		goto bE
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = X
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cZ != 0 {
		goto bG
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Y
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c0 != 0 {
		goto bI
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c1 != 0 {
		goto bK
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aa
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c2 != 0 {
		goto bM
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ab
bM:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c3 != 0 {
		goto bO
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ac
bO:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c4 != 0 {
		goto bQ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ad
bQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c5 != 0 {
		goto bS
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ae
bS:
	if 0 < l2 {
		goto b
	}
	bB = (1 - l2) & 3
	if bB == 0 {
		ah = l2
		goto bU
	}
	bC = bB
	af = l2
	ag = b + 208 + l2<<2
bV:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c6 == 0 {
		f = af
		goto a
	}
	bD = af + 1
	bE = bC + -1
	if bE != 0 {
		bC = bE
		af = bD
		ag = ag + 4
		goto bV
	}
	ah = bD
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ah
	e = b + 208 + ah<<2
bW:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c7 == 0 {
		f = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c8 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cw = m.G1
	cx = Fn8427(m, l3, b+64, b+208, l2, g, cw+70389, 1)
	a = m.M
	if cx < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a1 + 1
bZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+cv<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if c9 == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if da == 0 {
		goto o
	}
	bF = d + 4
	if bF != 1 {
		d = bF
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	db = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if db != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn8482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cm, b, cn, c, g, n, aR, co, cp, o, aS, p, q, r, aT int32
	var aU, s, t, aV, cq, aW, aX, cr, cs, u, aY, v, aZ, ct, a0, cu int32
	var cv, cw, w, a1, cx, x, a2, cy, y, a3, cz, z, a4, cA, A, a5 int32
	var cB, B, a6, cC, C, a7, cD, D, a8, cE, E, a9, cF, F, ba, cG int32
	var G, bb, cH, H, bc, cI, I, bd, cJ, J, be, cK, cL, bf, cM, cN int32
	var cO, K, bg, cP, L, bh, cQ, N, bi, cR, O, bj, cS, P, bk, cT int32
	var Q, bl, cU, R, bm, cV, S, bn, cW, T, bo, cX, U, bp, cY, V int32
	var bq, cZ, W, br, c0, X, bs, c1, Y, bt, c2, Z, bu, c3, aa, bv int32
	var c4, ab, bw, c5, ac, bx, c6, ad, by, bz, bA, ae, af, c7, bB, bC int32
	var ag, d, e, c8, c9, da, db, bD, h, bE, dc, ah, bF, dd, ai, bG int32
	var de, aj, bH, df, ak, bI, dg, al, bJ, dh, am, bK, di, an, bL, dj int32
	var ao, bM, dk, ap, bN, dl, aq, bO, dm, ar, bP, dn, as, bQ, do, at int32
	var bR, dp, au, bS, dq, dr, bT, ds, dt, du, av, bU, dv, aw, bV, dw int32
	var ax, bW, dx, ay, bX, dy, az, bY, dz, aA, bZ, dA, aB, b0, dB, aC int32
	var b1, dC, aD, b2, dD, aE, b3, dE, aF, b4, dF, aG, b5, dG, aH, b6 int32
	var dH, aI, b7, dI, aJ, b8, dJ, aK, b9, dK, aL, ca, dL, aM, cb, dM int32
	var aN, cc, i, dN, dO, dP, dQ, cd, dR, aO, j, ce, cf, dS, cg, f int32
	var k, dT, dU, dV, aP, l, ch, ci, cj, ck, cl int32
	_, _ = dP, dV
	aQ = 0
	cm = m.G0
	b = cm - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	cn = m.G1
	base.MemoryCopy(m, b+64, cn+889728, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 124857
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, i+124398, b)
	a = m.M
c:
	aP = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aP)))
	if l == 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cj = aP + 4
	if cj != 140 {
		aP = cj
		goto l
	}
	ck = m.G1
	Fn8298(m, ck+70348, 1162, ck+2515)
	a = m.M
	cl = 0
m:
	m.G0 = b + 352
	return cl
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 124857
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, k+124398, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dQ = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < cd {
		goto p
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = cd + 1
p:
	aO = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aO)))
	if j == 0 {
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto e
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dS = m.G5
	cg = aO + 4
	if cg != 140 {
		aO = cg
		goto q
	}
	cl = dS
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if bE < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bF + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ah
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dd != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if de != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bH + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aj
w:
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bI {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bI + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ak
y:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dg != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bJ + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
A:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dh != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bK {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bK + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
C:
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if di != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
E:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bM + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao
G:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dk != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ap
I:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dl != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
K:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dm != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bP {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bP + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
M:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dn != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bQ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bQ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = as
O:
	do = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if do != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bR {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bR + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dp != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bS {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bS + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = au
S:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dq != 0 {
		goto U
	}
	dr = m.G52
	bT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bT {
		goto V
	}
	ds = m.G52
	*(*int32)(unsafe.Add(a, uint32(ds))) = bT + 1
V:
	dt = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dt
U:
	du = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if du != 0 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
W:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dv != 0 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dw != 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
aa:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dx != 0 {
		goto ac
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
ac:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dy != 0 {
		goto ae
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dz != 0 {
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
ag:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dA != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dB != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dC != 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
am:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dD != 0 {
		goto ao
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
ao:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dE != 0 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
aq:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dF != 0 {
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aG
as:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dG != 0 {
		goto au
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aH
au:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dH != 0 {
		goto aw
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aI
aw:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dI != 0 {
		goto ay
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aJ
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dJ != 0 {
		goto aA
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aK
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dK != 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aL
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dL != 0 {
		goto aE
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aM
aE:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aN
	goto b
g:
	co = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+87)))
	if cp&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aS = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aT = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aV = aU
aK:
	cq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cq == aT {
		goto aL
	}
	aW = 4
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		s = s + aW
		t = t + aW
		aV = aX
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	cr = m.G1
	cs = Fn8425(m, aT, b+64, p, b+348, cr+70389)
	a = m.M
	switch cs + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a0 = q + 1
	if a0 != g {
		q = a0
		goto aI
	}
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cw != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a1 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cx != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cy != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cz != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a4 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cA != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cB != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cC != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cD != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cE != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cG != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cH != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cI != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cJ != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = be + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cK != 0 {
		goto bg
	}
	cL = m.G52
	bf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < bf {
		goto bh
	}
	cM = m.G52
	*(*int32)(unsafe.Add(a, uint32(cM))) = bf + 1
bh:
	cN = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cN
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cO != 0 {
		goto bi
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = K
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cP != 0 {
		goto bk
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bh + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = L
bk:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cQ != 0 {
		goto bm
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bi + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cR != 0 {
		goto bo
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cS != 0 {
		goto bq
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bk + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = P
bq:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cT != 0 {
		goto bs
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Q
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cU != 0 {
		goto bu
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cV != 0 {
		goto bw
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bn {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bn + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = S
bw:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cW != 0 {
		goto by
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bo {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bo + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = T
by:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cX != 0 {
		goto bA
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bp {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bp + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = U
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cY != 0 {
		goto bC
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bq + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = V
bC:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cZ != 0 {
		goto bE
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = br + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = W
bE:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c0 != 0 {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = X
bG:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c1 != 0 {
		goto bI
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bt + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Y
bI:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c2 != 0 {
		goto bK
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Z
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c3 != 0 {
		goto bM
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bv {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aa
bM:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c4 != 0 {
		goto bO
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ab
bO:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c5 != 0 {
		goto bQ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ac
bQ:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c6 != 0 {
		goto bS
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ad
bS:
	if 0 < l2 {
		goto b
	}
	bz = (1 - l2) & 3
	if bz == 0 {
		ag = l2
		goto bU
	}
	bA = bz
	ae = l2
	af = b + 208 + l2<<2
bV:
	c7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c7 == 0 {
		f = ae
		goto a
	}
	bB = ae + 1
	bC = bA + -1
	if bC != 0 {
		bA = bC
		ae = bB
		af = af + 4
		goto bV
	}
	ag = bB
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ag
	e = b + 208 + ag<<2
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c8 == 0 {
		f = d
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c9 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cu = m.G1
	cv = Fn8427(m, l3, b+64, b+208, l2, g, cu+70389, 1)
	a = m.M
	if cv < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
bZ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+ct<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aS+r)))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	da = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if da == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if db == 0 {
		goto o
	}
	bD = d + 4
	if bD != 1 {
		d = bD
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	dc = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dc != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eO = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 58180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	dI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto av
	}
	bm = O + 6718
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
	dL = m.Env.PyErr_Format(m, dK, O+124398, b)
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
	Fn8736(m, dy+58140, 607, dy+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 58180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 27538
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+124398, b+32)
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
	Fn8736(m, dk+58140, dj, dk+3760)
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
	dB = Fn8873(m, l3, l1+l2<<2, b+64, b+80, l2, aq, dA+58180)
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
	bm = O + 7192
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
	Fn8736(m, c8+58140, a5, c8+3760)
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
	Fn8736(m, c7+58140, a4, c7+3760)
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[107])))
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
	P = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[108])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[109])))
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
	d4 = Fn8760(m, bH, d3)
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
	R = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[110])))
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
	eB = Fn8760(m, cv, eA)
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
		eE = Fn8740(m, d, n)
		a = m.M
		v = eE
		goto U
	}
bm:
	eF = Fn8741(m, d, n)
	a = m.M
	v = eF
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	eG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[111])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[109])))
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
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var da, b, aT, db, ac, aU, av, aV, aw, aW, dc, dd, ax, aX, ay, aY int32
	var ad, de, df, dg, dh, di, aZ, az, aA, a0, dj, a1, a2, aB, B, C int32
	var dk, dl, dm, dn, a3, f, c, ae, d, af, a4, do, dp, a5, dq, dr int32
	var ds, e, ag, dt, a6, du, dv, dw, a7, dx, dy, a8, dz, a9, ba, bb int32
	var bc, u, bd, be, dA, dB, aC, aD, bf, bg, dC, ah, ai, N, aE, aF int32
	var D, bh, bi, bj, bk, aj, r, s, dD, t, bl, bm, h, bn, bo, bp int32
	var dE, dF, i, bq, br, bs, bt, dG, dH, dI, dJ, bu, bv, bw, bx, by int32
	var bz, dK, dL, v, bA, dM, dN, aG, bB, bC, bD, bE, j, bF, bG, dO int32
	var aH, dP, dQ, bH, bI, bJ, bK, dR, bL, dS, bM, dT, dU, w, bN, dV int32
	var dW, bO, bP, bQ, bR, bS, bT, aI, E, bU, dX, dY, O, bV, bW, bX int32
	var bY, aJ, dZ, d0, F, bZ, b0, b1, b2, d1, aK, b3, b4, b5, d2, d3 int32
	var aL, g, b6, b7, d4, b8, d5, b9, d6, d7, x, ca, d8, d9, y, cb int32
	var cc, cd, ea, ce, eb, ec, cf, z, cg, ch, ci, ed, ee, G, cj, ck int32
	var cl, ef, eg, eh, cm, cn, ak, co, cp, cq, cr, cs, aM, aN, aO, aP int32
	var aQ, aR, ct, al, cu, cv, cw, cx, cy, P, cz, cA, cB, cC, am, aS int32
	var H, I, A, J, K, L, cD, cE, cF, cG, an, cH, cI, cJ, cK, cL int32
	var k, l, n, o, p, q, ao, cM, cN, ap, cO, cP, cQ, cR, Q, R int32
	var S, T, U, cS, V, W, X, Y, Z, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, aq, c1, c2, ar, c3, c4, aa, as, ei, ej, ek, at, c5, c6, au int32
	var c7, c8, c9, ab int32
	var el int64
	_, _, _ = dg, dw, ek
	da = m.G0
	b = da - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aT = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	el = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	if l3 == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto A
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto B
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 77647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 27538
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ad+124398, b+16)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	c9 = m.G1
	Fn8736(m, c9+77607, 1876, c9+3760)
	a = m.M
	ab = 0
e:
	m.G0 = b + 112
	return ab
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c6
	if c6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 77647
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27538
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, as+124398, b+48)
	a = m.M
	goto c
ag:
	aa = B + 2
	goto b
ah:
	aa = B + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	d = m.Env.PyList_New(m, ae)
	a = m.M
	if d != 0 {
		goto ai
	}
	af = 0
	Q = af
	R = af
	S = af
	T = af
	U = 1885
g:
	cS = m.G1
	Fn8736(m, cS+77607, U, cS+3760)
	a = m.M
	V = Q
	W = R
	X = S
	Y = T
	Z = ae
aj:
	if W == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		ab = Z
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		ab = Z
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		ab = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = Z
	goto e
C:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		aB = l2
		goto ak
	}
	az = l2
	aA = b + 80 + l2<<2
	a0 = aZ
al:
	dj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dj == 0 {
		aa = az
		goto b
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		az = a1
		aA = aA + 4
		a0 = a2
		goto al
	}
	aB = a1
ak:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aB
	C = b + 80 + aB<<2
am:
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if dk == 0 {
		aa = B
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dl != 0 {
		goto an
	}
	aa = B + 1
	goto b
ad:
	dh = m.G1
	di = Fn8873(m, l3, aU, b+88, b+80, l2, ac, dh+77647)
	a = m.M
	if di < 0 {
		goto c
	}
	goto C
A:
	if l2 != 2 {
		goto af
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto f
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	dc = m.G1
	dd = Fn8873(m, l3, aU, b+88, b+80, l2, ac, dc+77647)
	a = m.M
	if dd < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
ae:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	goto B
an:
	dm = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dm == 0 {
		goto ag
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dn == 0 {
		goto ah
	}
	a3 = B + 4
	if a3 != 2 {
		B = a3
		C = C + 16
		goto am
	}
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	do = m.G16
	dp = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[114])))
	if a4 == do {
		goto as
	}
	dq = m.G35
	if a4 != dq {
		goto at
	}
as:
	dr = Fn8894(m, f, a5)
	a = m.M
	e = dr
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	ag = 0
	if e == ag {
		am = ag
		goto q
	}
	dt = m.G5
	if e != dt {
		goto av
	}
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 20011
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, a6+124562, b)
	a = m.M
	am = ag
q:
	aS = 0
	H = aS
	I = aS
	A = d
	J = aS
	K = am
	L = 1887
h:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if J == 0 {
		goto aw
	}
	cF = H
	cG = I
	an = J
	cH = K
	cI = L
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	k = cF
	l = cG
	n = cH
	o = 0
	p = 0
	q = cI
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto s
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if k == 0 {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cQ {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		Q = l
		R = n
		S = o
		T = p
		U = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = l
	R = n
	S = o
	T = p
	U = q
	goto g
at:
	ds = m.Env.PyObject_GetItem(m, f, a5)
	a = m.M
	e = ds
	goto au
aw:
	cL = 0
	k = H
	l = I
	n = K
	o = cL
	p = cL
	q = L
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = m.G16
	dy = m.G1
	if a7 == dx {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[115])))
	dz = m.G35
	if a7 != dz {
		goto az
	}
ay:
	a9 = m.Env.PyDict_Size(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if ba <= 1073741823 {
		goto aA
	}
	N = e
	aE = a9
	aF = 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	if N == 0 {
		am = ag
		goto q
	}
	D = N
	bh = aE
	bi = aF
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	r = aj
	s = aj
t:
	dD = Fn8893(m, D, bh, b+108, b+100, b+104, bi)
	a = m.M
	switch dD + 1 {
	case 0:
		aO = r
		aP = s
		aQ = 1887
		goto H
	case 1:
		goto aC
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, dF, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = 1888
	if i == bs {
		aN = bt
		goto w
	}
	dG = m.G18
	if i == dG {
		goto J
	}
	dH = m.G17
	if i == dH {
		goto J
	}
	dI = m.G5
	if i != dI {
		goto aE
	}
J:
	dJ = m.G18
	bv = base.B2i32(i == dJ)
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	if bv == by {
		r = t
		s = h
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aG:
	dK = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dL = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[117])))
	if v == 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bA + 1
aH:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[118])))
	aG = m.Env.PyObject_VectorcallMethod(m, dN, b+88, int32(-2147483646), v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if aG == 0 {
		goto x
	}
	j = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if j == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bF + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dO <= aH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dP+aH<<2))) = j
	r = t
	s = h
	goto t
N:
	D = u
	bh = 0
	bi = bc
	goto aB
az:
	if a8 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bc = 0
	u = m.Env.PyObject_VectorcallMethod(m, a8, b+88, int32(-2147483647), bc)
	a = m.M
	if u != 0 {
		goto aM
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	am = bd
	goto q
aA:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba + bb
	N = e
	aE = a9
	aF = bb
	goto F
i:
	N = ah
	aE = ai
	aF = 0
	goto F
aL:
	dC = m.Env.PyObject_GetIter(m, e)
	a = m.M
	ah = dC
	ai = 0
	goto i
aM:
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dA = m.G13
	if be == dA {
		goto N
	}
	dB = m.G14
	if be == dB {
		goto N
	}
	aC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	aD = 0
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bf {
		ah = aC
		ai = aD
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		ah = aC
		ai = aD
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ah = aC
	ai = aD
	goto i
O:
	cA = 0
	if P == cA {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cC
	if cC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	H = cy
	I = 0
	A = d
	J = D
	K = cA
	L = cz
	goto h
P:
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cw {
		goto Q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cx
	if cx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	cy = ct
	P = cv
	cz = cu
	goto O
H:
	aR = 0
	if aP == aR {
		cy = aR
		P = aO
		cz = aQ
		goto O
	}
	ct = aR
	al = aP
	cu = aQ
	cv = aO
	goto P
w:
	aO = t
	aP = h
	aQ = aN
	goto H
x:
	aN = 1886
	goto w
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	Fn8704(m, s)
	a = m.M
	Fn8704(m, r)
	a = m.M
	dR = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[119])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bM == 0 {
		goto aN
	}
	dT = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	w = dT
aO:
	if w != 0 {
		goto aP
	}
	cq = 1890
aQ:
	cr = 0
	cs = cq
aR:
	aM = 0
	k = cr
	l = aM
	n = d
	o = aM
	p = aM
	q = cs
	goto a
aE:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bu < 0 {
		aN = bt
		goto w
	}
	bv = bu
	goto aF
aK:
	dQ = m.Env.PyList_Append(m, d, j)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if dQ == 0 {
		r = t
		s = h
		goto t
	}
	ct = j
	al = h
	cu = 1885
	cv = t
	goto P
aN:
	dU = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	w = dU
	goto aO
aP:
	bN = 0
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[120])))
	bO = Fn8899(m, w, dW)
	a = m.M
	if !(bN <= bO) {
		bP = 0
		H = bP
		I = bN
		A = w
		J = bP
		K = d
		L = 1890
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if bO == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bT + 1
aT:
	aI = 0
	E = m.Env.PyList_New(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if E == aI {
		cp = aI
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bU = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	O = m.Env.PyObject_VectorcallMethod(m, dY, b+88, int32(-2147483645), int32(0))
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if O == aJ {
		cp = aJ
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	F = m.Env.PyObject_VectorcallMethod(m, d0, b+88, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if F != 0 {
		goto aU
	}
	cq = 1891
	goto aQ
U:
	cF = cp
	cG = 0
	an = c
	cH = d
	cI = 1891
	goto ax
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, d3, b+88, int32(-2147483646), aL)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if g != 0 {
		goto aW
	}
	cr = aL
	cs = 1892
	goto aR
aU:
	d1 = m.Env.PyList_Extend(m, d, F)
	a = m.M
	if d1 == -1 {
		aK = 0
		H = aK
		I = aK
		A = F
		J = aK
		K = d
		L = 1891
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto j
aW:
	d4 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[122])))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b9 == 0 {
		goto aX
	}
	d6 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	x = d6
aY:
	if x != 0 {
		goto aZ
	}
	ca = 0
	k = aL
	l = g
	n = d
	o = ca
	p = ca
	q = 1893
	goto a
aX:
	d7 = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	x = d7
	goto aY
aZ:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[125])))
	y = Fn8772(m, x, d9)
	a = m.M
	if y == 0 {
		cb = 0
		H = cb
		I = g
		A = x
		J = cb
		K = d
		L = 1893
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	ea = m.G5
	if y != ea {
		goto a0
	}
	ak = 0
z:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = co + 1
a1:
	V = g
	W = d
	X = y
	Y = ak
	Z = g
	goto aj
a0:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cf = 0
	z = m.Env.PyObject_VectorcallMethod(m, ec, b+88, int32(-2147483646), cf)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if z == 0 {
		k = cf
		l = g
		n = d
		o = y
		p = 0
		q = 1895
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	G = m.Env.PyObject_VectorcallMethod(m, ee, b+88, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ac
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cl = 1896
	if G == 0 {
		k = 0
		l = g
		n = d
		o = y
		p = z
		q = cl
		goto a
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[128])))
	eh = m.Env.PyObject_SetItem(m, z, eg, G)
	a = m.M
	if eh < 0 {
		k = G
		l = g
		n = d
		o = y
		p = z
		q = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cm {
		ak = z
		goto z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	if cn != 0 {
		ak = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ak = z
	goto z
}
func Fn9748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dK, b, be, ap, bf, aM, bg, aN, bh, aO, bi, dL, dM, aP, bj int32
	var aQ, bk, aR, bl, aq, dN, dO, dP, dQ, dR, bm, bn, aS, aT, dS, aU int32
	var aV, y, z, dT, dU, dV, dW, bo, bp, h, bq, ar, dX, aW, dY, T int32
	var br, bs, dZ, d0, d1, bt, i, d2, bu, d3, bv, d4, d5, f, aX, bw int32
	var bx, d6, by, d7, bz, d8, d9, q, bA, ea, eb, aY, aZ, bB, bC, bD int32
	var bE, A, r, bF, bG, bH, ec, s, bI, c, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, a0, bR, bS, bT, bU, bV, ed, as, ee, g, bW, bX, ef, eg int32
	var eh, bY, j, ei, bZ, ej, b0, ek, el, e, b1, b2, b3, em, a1, en int32
	var U, b4, b5, eo, ep, eq, b6, k, er, b7, es, b8, et, eu, t, b9 int32
	var ca, ev, ew, a2, a3, cb, cc, cd, ce, u, B, cf, cg, ex, v, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, a4, cr, cs, ct, cu, cv, ey int32
	var ez, eA, cw, cx, l, eB, cy, eC, cz, eD, eE, d, cA, cB, cC, eF int32
	var a5, eG, V, cD, cE, eH, eI, eJ, cF, n, eK, cG, eL, cH, eM, eN int32
	var o, cI, cJ, cK, cL, cM, eO, eP, a6, a7, cN, cO, cP, cQ, cR, C int32
	var W, cS, D, cT, cU, cV, cW, cX, eQ, eR, a8, a9, cY, cZ, c0, c1 int32
	var w, E, c2, c3, eS, x, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, at, dg, dh, di, dj, au, av, aw, ax, ay, az, ba, F, G int32
	var H, I, J, K, dk, dl, X, Y, Z, aa, ab, dm, L, N, O, P int32
	var Q, dn, do, ac, ad, ae, af, aA, aB, aC, aD, dp, dq, ag, ah, ai int32
	var aj, ak, al, dr, ds, am, aE, dt, bb, bc, du, R, S, dv, dw, p int32
	var aF, dx, dy, aG, dz, dA, aH, dB, dC, an, aI, eT, eU, eV, aJ, dD int32
	var dE, aK, dF, dG, aL, dH, dI, dJ, ao int32
	var eW, eX int64
	_, _ = dP, eV
	bd = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	if l3 == bd {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto y
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 27538
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+124398, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dH {
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dI
	if dI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
j:
	dJ = m.G1
	Fn9626(m, dJ+108851, 1010, dJ+2429)
	a = m.M
	ao = 0
d:
	m.G0 = b + 96
	return ao
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 27538
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aI+124398, b+32)
	a = m.M
	goto b
aj:
	an = z + 2
	goto a
ak:
	an = z + 3
	goto a
al:
	an = l2 + aT
	goto a
e:
	bp = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[131])))
	aW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[132])))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aW, dY)
	a = m.M
	if T == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		i = T
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = br + 1
	i = T
B:
	d2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[133])))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bv == 0 {
		goto an
	}
	d4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = d4
ao:
	if f != 0 {
		goto ap
	}
	aX = 0
	L = aX
	N = aX
	O = i
	P = aX
	Q = 1014
k:
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = L
	ad = N
	ae = P
	af = Q
l:
	if ad == 0 {
		ag = ac
		ah = ae
		ai = af
		goto m
	}
	aA = ac
	aB = ad
	aC = ae
	aD = af
aq:
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dp {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dq
	if dq != 0 {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ag = aA
	ah = aC
	ai = aD
m:
	if ag == 0 {
		am = ah
		aE = ai
		goto n
	}
	aj = ag
	ak = ah
	al = ai
C:
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		am = ak
		aE = al
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		am = ak
		aE = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	am = ak
	aE = al
n:
	dt = m.G1
	Fn9626(m, dt+108851, aE, dt+2429)
	a = m.M
	bb = 0
	if am == bb {
		p = bb
		goto f
	}
	R = am
	S = bb
o:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		p = S
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = S
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = p
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dB {
		ao = p
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dC
	if dC != 0 {
		ao = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = p
	goto d
D:
	bm = 3
	bn = l2 & bm
	if bn == bm {
		aV = l2
		goto ar
	}
	aS = b + 64 + l2<<2
	aT = 0
as:
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dS == 0 {
		goto al
	}
	aU = aT + 1
	if bn^aU != 3 {
		aS = aS + 4
		aT = aU
		goto as
	}
	aV = l2 + aU
ar:
	if uint32(l2) < 3 {
		goto e
	}
	y = b + 64 + aV<<2
	z = aV
at:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT == 0 {
		an = z
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dU != 0 {
		goto au
	}
	an = z + 1
	goto a
ag:
	dQ = m.G1
	dR = Fn9730(m, l3, bf, b+80, b+64, l2, ap, dQ+109564)
	a = m.M
	if dR < 0 {
		goto b
	}
	goto D
y:
	if l2 != 3 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto e
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	dL = m.G1
	dM = Fn9730(m, l3, bf, b+80, b+64, l2, ap, dL+109564)
	a = m.M
	if dM < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto D
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto z
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto A
au:
	dV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dV == 0 {
		goto aj
	}
	dW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dW == 0 {
		goto ak
	}
	bo = z + 4
	if bo != 3 {
		y = y + 16
		z = bo
		goto at
	}
	goto e
r:
	du = m.G1
	Fn9626(m, du+108851, bc, du+2429)
	a = m.M
	R = c
	S = 0
	goto o
E:
	bc = 1017
	goto r
F:
	dm = 0
	L = dm
	N = dm
	O = e
	P = c
	Q = 1018
	goto k
g:
	if Z == 0 {
		ac = X
		ad = Y
		ae = aa
		af = ab
		goto l
	}
	L = X
	N = Y
	O = Z
	P = aa
	Q = ab
	goto k
h:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = F
	Y = G
	Z = H
	aa = J
	ab = K
	goto g
G:
	ba = 0
	F = ba
	G = ba
	H = ba
	I = d
	J = c
	K = 1022
	goto h
s:
	if ax == 0 {
		X = au
		Y = av
		Z = aw
		aa = ay
		ab = az
		goto g
	}
	F = au
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	goto h
t:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[134])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto aB
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l, cy)
	a = m.M
	d = eD
aC:
	if d != 0 {
		goto aD
	}
	aj = l
	ak = c
	al = 1021
	goto C
H:
	cx = m.G1
	Fn9626(m, cx+108851, 1014, cx+2429)
	a = m.M
	p = 0
	goto f
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aE
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bs, d0)
	a = m.M
	if d1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bt = Fn9629(m, aW)
	a = m.M
	if bt == 0 {
		goto H
	}
	i = bt
	goto B
an:
	d5 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = d5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[135])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto aF
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ar, by)
	a = m.M
	q = d8
aG:
	if q != 0 {
		goto aH
	}
	bA = 0
	aA = bA
	aB = f
	aC = bA
	aD = 1014
	goto aq
aF:
	d9 = m.Env.PyObject_GetAttr(m, ar, by)
	a = m.M
	q = d9
	goto aG
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G12
	if ea == eb {
		goto aI
	}
	A = f
	r = 0
	bF = b + 84
	bG = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	s = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[137])))
	if s == 0 {
		bR = A
		bS = q
		bT = r
		goto aK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bI + 1
aL:
	c = m.Env.PyObject_Vectorcall(m, A, bF, bG, s)
	a = m.M
	if r == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if c != 0 {
		goto aM
	}
	a0 = 0
	bR = a0
	bS = a0
	bT = a0
aK:
	bU = 0
	au = bU
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = 1014
	goto s
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bC + 1
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	A = aY
	r = aZ
	bF = b + 80
	bG = 2
	goto aJ
aM:
	bV = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[131])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[132])))
	ee = *(*int32)(unsafe.Add(a, uint32(as)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ed, as, ee)
	a = m.M
	if ar != bq {
		goto aP
	}
	if g == 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		j = g
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
	j = g
N:
	ei = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[138])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if b0 == 0 {
		goto aR
	}
	ek = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	e = ek
aS:
	if e != 0 {
		goto aT
	}
	aj = j
	ak = c
	al = 1017
	goto C
aP:
	if g == 0 {
		goto aU
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		l = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	l = g
	goto t
aQ:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aV
	}
	ef = m.G22
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bX, eg)
	a = m.M
	if eh == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bY = Fn9629(m, as)
	a = m.M
	if bY == 0 {
		goto E
	}
	j = bY
	goto N
aR:
	el = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	e = el
	goto aS
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	b3 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[131])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[139])))
	en = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, a1, en)
	a = m.M
	if U == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		k = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	k = U
P:
	er = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[140])))
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b8 == 0 {
		goto aX
	}
	et = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, k, b7)
	a = m.M
	t = et
aY:
	if t != 0 {
		goto aZ
	}
	L = k
	N = 0
	O = e
	P = c
	Q = 1018
	goto k
aW:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a0
	}
	eo = m.G22
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b5, ep)
	a = m.M
	if eq == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b6 = Fn9629(m, a1)
	a = m.M
	if b6 == 0 {
		goto F
	}
	k = b6
	goto P
aX:
	eu = m.Env.PyObject_GetAttr(m, k, b7)
	a = m.M
	t = eu
	goto aY
aZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G12
	if ev == ew {
		goto a1
	}
	u = 0
	B = e
	cf = b + 84
	cg = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ex = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[141])))
	if v == 0 {
		cr = u
		cs = B
		ct = t
		goto a3
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
a4:
	ci = m.Env.PyObject_Vectorcall(m, B, cf, cg, v)
	a = m.M
	if u == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if ci != 0 {
		R = c
		S = ci
		goto o
	}
	a4 = 0
	cr = a4
	cs = a4
	ct = a4
a3:
	au = 0
	av = cr
	aw = cs
	ax = ct
	ay = c
	az = 1017
	goto s
a1:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	u = a3
	B = a2
	cf = b + 80
	cg = 1
	goto a2
aU:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto V
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cv, ez)
	a = m.M
	if eA != 0 {
		goto a7
	}
	bc = 1021
	goto r
V:
	cw = Fn9629(m, as)
	a = m.M
	if cw != 0 {
		l = cw
		goto t
	}
	bc = 1021
	goto r
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aB:
	eE = m.Env.PyObject_GetAttr(m, l, cy)
	a = m.M
	d = eE
	goto aC
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cC = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[131])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[139])))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, a5, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		n = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cD + 1
	n = V
X:
	eK = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[140])))
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cH == 0 {
		goto a9
	}
	eM = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, n, cG)
	a = m.M
	o = eM
ba:
	cI = 1022
	if o != 0 {
		goto bb
	}
	cJ = 0
	F = n
	G = cJ
	H = cJ
	I = d
	J = c
	K = cI
	goto h
a8:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bc
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cE, eI)
	a = m.M
	if eJ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cF = Fn9629(m, a5)
	a = m.M
	if cF == 0 {
		goto G
	}
	n = cF
	goto X
a9:
	eN = m.Env.PyObject_GetAttr(m, n, cG)
	a = m.M
	o = eN
	goto ba
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cM + 1
bd:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G12
	if eO == eP {
		goto be
	}
	cR = b + 84
	C = 0
	W = h
	cS = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = Fn9612(m, W, cR, cS)
	a = m.M
	if C == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if D != 0 {
		goto bg
	}
	cX = 0
	F = cX
	G = o
	H = cX
	I = d
	J = c
	K = cI
	goto h
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cR = b + 80
	C = a7
	W = a6
	cS = 2
	goto bf
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G12
	if eQ == eR {
		goto bj
	}
	w = 0
	E = d
	c2 = b + 80 | 4
	c3 = -2147483648
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	eS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[142])))
	if x == 0 {
		dg = D
		dh = o
		di = w
		dj = E
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c4 + 1
bm:
	c5 = m.Env.PyObject_Vectorcall(m, E, c2, c3, x)
	a = m.M
	if w == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if c5 != 0 {
		R = c
		S = c5
		goto o
	}
	at = 0
	dg = at
	dh = at
	di = at
	dj = at
bl:
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = c
	az = 1021
	goto s
bj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cZ + 1
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	w = a9
	E = a8
	c2 = b + 80
	c3 = 1
	goto bk
}
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, R, aS, t, S, D, T, E, U, aT, aU, F, V, G, W int32
	var u, aV, aW, aX, aY, aZ, X, H, I, Y, a0, Z, aa, J, l, n int32
	var a1, a2, a3, a4, ab, a5, p, a6, g, c, ac, K, a7, a8, a9, ba int32
	var ad, h, bb, bc, bd, be, bf, L, ae, af, ag, v, bg, ah, bh, ai int32
	var bi, bj, e, bk, bl, bm, bn, aj, ak, al, am, bo, an, bp, ao, bq int32
	var br, N, j, bs, q, bt, bu, O, bv, bw, bx, by, ap, i, bz, bA int32
	var bB, bC, bD, P, aq, ar, as, bE, at, bF, au, bG, bH, f, bI, bJ int32
	var bK, bL, av, aw, ax, ay, bM, o, az, bN, bO, aA, aB, aC, bP, aD int32
	var bQ, aE, bR, bS, Q, w, x, aF, aG, d, aH, k, y, aI, aJ, z int32
	var aK, aL, r, A, bT, bU, bV, B, aM, aN, C, aO, aP, aQ, s int32
	var bW int64
	_, _ = aX, bV
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto n
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	aQ = m.G1
	Fn9626(m, aQ+97129, 2929, aQ+2429)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 97162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+124398, b+32)
	a = m.M
	goto c
G:
	r = l + 2
	goto b
H:
	r = l + 3
	goto b
f:
	a5 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
	a6 = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p != a6 {
		goto I
	}
	ac = m.G5
	if g == ac {
		v = ac
		goto i
	}
j:
	ad = 2931
	h = m.Env.PyObject_RichCompare(m, g, p, int32(2))
	a = m.M
	if h == 0 {
		d = ad
		goto a
	}
	bb = m.G18
	if h == bb {
		goto p
	}
	bc = m.G17
	if h == bc {
		goto p
	}
	bd = m.G5
	if h != bd {
		goto J
	}
p:
	be = m.G18
	L = base.B2i32(h == be)
K:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if L < 0 {
		d = ad
		goto a
	}
	ag = L
L:
	if ag == 0 {
		j = g
		goto r
	}
	v = g
i:
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[146])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto M
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = bi
N:
	if e != 0 {
		goto O
	}
	d = 2931
a:
	aH = m.G1
	Fn9626(m, aH+97129, d, aH+2429)
	a = m.M
	k = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		s = k
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		s = k
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		s = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = k
	goto e
s:
	X = (2 - l2) & 3
	if X == 0 {
		J = l2
		goto P
	}
	H = l2
	I = b + 56 + l2<<2
	Y = X
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		H = Z
		I = I + 4
		Y = aa
		goto Q
	}
	J = Z
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = J
	n = b + 56 + J<<2
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1 == 0 {
		r = l
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a2 != 0 {
		goto S
	}
	r = l + 1
	goto b
D:
	aY = m.G1
	aZ = Fn9730(m, l3, S, b+64, b+56, l2, t, aY+97162)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto F
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aT = m.G1
	aU = Fn9730(m, l3, S, b+64, b+56, l2, t, aT+97162)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
E:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto o
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a3 == 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a4 == 0 {
		goto H
	}
	ab = l + 4
	if ab != 2 {
		l = ab
		n = n + 16
		goto R
	}
	goto f
t:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		d = x
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = x
	goto a
r:
	bs = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[147])))
	bt = m.G5
	if q != bt {
		goto X
	}
	bu = m.G5
	if j != bu {
		goto g
	}
m:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[148])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto Y
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	f = bG
Z:
	if f != 0 {
		goto aa
	}
	d = 2933
	goto a
I:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G10
	if K == a7 {
		goto j
	}
	a8 = m.G26
	if K != a8 {
		goto ab
	}
	if g != p {
		goto j
	}
	v = g
	goto i
ab:
	a9 = m.G27
	if K != a9 {
		goto j
	}
	if g == p {
		v = g
		goto i
	}
	ba = m.Env.PyUnicode_Equal(m, g, p)
	a = m.M
	ag = base.B2i32(ba != 0)
	goto L
J:
	bf = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	L = bf
	goto K
M:
	bj = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = bj
	goto N
O:
	bk = m.G18
	if e == bk {
		goto u
	}
	bl = m.G17
	if e == bl {
		goto u
	}
	bm = m.G5
	if e != bm {
		goto ac
	}
u:
	bn = m.G18
	ak = base.B2i32(e == bn)
ad:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ak == 0 {
		j = v
		goto r
	}
	bo = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[146])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ao == 0 {
		goto ae
	}
	bq = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	N = bq
af:
	if N != 0 {
		k = N
		goto k
	}
	d = 2932
	goto a
ac:
	aj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aj {
		ak = aj
		goto ad
	}
	w = e
	x = 2931
	goto t
ae:
	br = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	N = br
	goto af
ag:
	bP = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[148])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aE == 0 {
		goto ah
	}
	bR = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	Q = bR
ai:
	if Q != 0 {
		k = Q
		goto k
	}
	d = 2934
	goto a
w:
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[149])))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aA = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if aA != 0 {
		k = aA
		goto k
	}
	d = 2936
	goto a
y:
	if as == 0 {
		goto w
	}
	goto m
g:
	ap = 2933
	i = m.Env.PyObject_RichCompare(m, j, q, int32(2))
	a = m.M
	if i == 0 {
		d = ap
		goto a
	}
	bz = m.G18
	if i == bz {
		goto z
	}
	bA = m.G17
	if i == bA {
		goto z
	}
	bB = m.G5
	if i != bB {
		goto ak
	}
z:
	bC = m.G18
	P = base.B2i32(i == bC)
al:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto A
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if P < 0 {
		d = ap
		goto a
	}
	as = P
	goto y
X:
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = m.G10
	if O == bv {
		goto g
	}
	bw = m.G26
	if O != bw {
		goto am
	}
	if j == q {
		goto m
	}
	goto g
am:
	bx = m.G27
	if O != bx {
		goto g
	}
	if j == q {
		goto m
	}
	by = m.Env.PyUnicode_Equal(m, j, q)
	a = m.M
	as = base.B2i32(by != 0)
	goto y
ak:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	P = bD
	goto al
Y:
	bH = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	f = bH
	goto Z
aa:
	bI = m.G18
	if f == bI {
		goto B
	}
	bJ = m.G17
	if f == bJ {
		goto B
	}
	bK = m.G5
	if f != bK {
		goto an
	}
B:
	bL = m.G18
	aw = base.B2i32(f == bL)
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if aw != 0 {
		goto ag
	}
	goto w
an:
	av = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= av {
		aw = av
		goto ao
	}
	w = f
	x = 2933
	goto t
ah:
	bS = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	Q = bS
	goto ai
}
func Fn10175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c0, b, c1, ar, as, aL, c2, c3, y, ad, c4, c5, c6, ae, aM int32
	var N, aN, af, aO, c7, aP, aQ, O, c8, ag, c9, da, db, aR, aS, dc int32
	var aT, aU, aV, aW, aX, aY, e, aZ, a0, dd, at, de, P, a1, a2, df int32
	var dg, dh, a3, n, di, a4, dj, a5, dk, dl, g, a6, a7, dm, a8, au int32
	var dn, a9, do, dp, h, ba, bb, bc, av, dq, dr, c, bd, aw, be, bf int32
	var bg, bh, ds, bi, ax, dt, bj, du, dv, d, D, bk, dw, ah, dx, dy int32
	var dz, bl, dA, bm, bn, dB, dC, dD, dE, bo, bp, dF, bq, br, dG, bs int32
	var dH, bt, dI, bu, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ay, dT int32
	var bv, bw, dU, bx, by, dV, dW, dX, bz, dY, bA, bB, dZ, d0, bC, d1 int32
	var d2, d3, bD, bE, d4, bF, d5, bG, d6, bH, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, k, eh, u, o, v, bI, bJ, ai, aj, az, bK, f int32
	var bL, bM, bN, ak, bO, ei, bP, bQ, w, ej, ek, bR, bS, bT, bU, x int32
	var bV, bW, el, Q, em, en, eo, ep, eq, R, bX, bY, bZ, b0, er, es int32
	var S, al, b1, aA, b2, b3, p, q, r, b4, b5, b6, b7, E, F, b8 int32
	var aB, aC, b9, ca, cb, cc, G, cd, T, ce, z, cf, cg, ch, ci, cj int32
	var ck, s, am, cl, et, eu, ev, A, U, ew, ex, i, ey, ez, eA, j int32
	var cm, cn, eB, eC, eD, co, V, an, cp, eE, eF, aD, aE, cq, cr, cs int32
	var ct, W, cu, aF, cv, X, cw, cx, cy, cz, cA, cB, cC, H, cD, cE int32
	var cF, cG, cH, cI, cJ, aG, cK, I, Y, Z, ao, cL, cM, cN, aH, J int32
	var K, L, cO, cP, B, C, cQ, cR, cS, aa, ab, cT, t, l, cU, cV int32
	var ap, cW, cX, ac int32
	var eG, aq int64
	var eH, eI, cY, aI, eJ, cZ, aJ, eK float64
	_, _, _, _, _, _ = c6, c8, db, dR, ef, ej
	aK = 0
	c0 = m.G0
	b = c0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	c1 = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	if l3 == aK {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 71003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 124857
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ag+124398, b+32)
	a = m.M
c:
	aY = m.G1
	Fn10027(m, aY+70959, 176, aY+1596)
	a = m.M
	ac = 0
i:
	m.G0 = b + 112
	return ac
b:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		ac = l
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		ac = l
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		ac = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ac = l
	goto i
f:
	cT = m.G1
	Fn10027(m, cT+70959, ab, cT+1596)
	a = m.M
	t = aa
	l = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
ab:
	a0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[154])))
	at = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[155])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if P == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		n = P
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	n = P
B:
	di = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[156])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a5 == 0 {
		goto ad
	}
	dk = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, n, a4)
	a = m.M
	g = dk
ae:
	if g != 0 {
		goto af
	}
	u = 0
	o = n
	v = 178
d:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if g == 0 {
		E = u
		F = v
		goto j
	}
	p = u
	q = 0
	r = v
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto D
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if q == 0 {
		E = p
		F = r
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		E = p
		F = r
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		E = p
		F = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = p
	F = r
j:
	b8 = 0
	if E == b8 {
		goto ag
	}
	I = E
	Y = 0
	Z = b8
	ao = F
m:
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cN = m.G1
	Fn10027(m, cN+70959, ao, cN+1596)
	a = m.M
	aH = 0
	if Y == aH {
		B = aH
		C = Z
		goto n
	}
	J = aH
	K = Y
	L = Z
o:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cO {
		B = J
		C = L
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cP
	if cP != 0 {
		B = J
		C = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = J
	C = L
n:
	if C == 0 {
		t = e
		l = B
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		t = e
		l = B
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		t = e
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = e
	l = B
	goto b
F:
	dc = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if aT != 0 {
		e = aT
		goto A
	}
	aU = 176
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		aa = aV
		ab = aU
		goto f
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	aa = aX
	ab = aU
	goto f
ah:
	if y == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
p:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[152])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[153])))
	if aO < 1 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if c7 != 12 {
		goto F
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[153]))) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(aP+1044740+aQ<<2)+1456))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	c8 = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	e = O
	goto A
x:
	if l2 != 1 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	N = ae
	goto p
y:
	c2 = m.G1
	c3 = Fn10147(m, l3, l1+l2<<2, b+96, b+84, l2, ar, c2+71003)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c3 < 0 {
		goto ah
	}
	if l2 != 0 {
		N = y
		goto p
	}
	if y != 0 {
		N = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 71003
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 124857
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, ad+124398, b+64)
	a = m.M
	goto c
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto y
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto G
	}
	df = m.G22
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a2, dg)
	a = m.M
	if dh != 0 {
		goto ak
	}
	aa = e
	ab = 178
	goto f
G:
	a3 = Fn10030(m, at)
	a = m.M
	if a3 != 0 {
		n = a3
		goto B
	}
	aa = e
	ab = 178
	goto f
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ad:
	dl = m.Env.PyObject_GetAttr(m, n, a4)
	a = m.M
	g = dl
	goto ae
ag:
	cS = m.G1
	Fn10027(m, cS+70959, F, cS+1596)
	a = m.M
	t = e
	l = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	z = Fn10026(m, T, cd, ce)
	a = m.M
	if G == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if z != 0 {
		goto al
	}
	aa = e
	ab = 178
	goto f
am:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b9 + 1
an:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	G = aC
	cd = b + 96
	T = aB
	ce = 2
	goto H
e:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bN = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[159])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[160])))
	if bO < 1 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ei != 36 {
		goto M
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[160]))) = bQ
	w = *(*int32)(unsafe.Add(a, uint32(bP+1044740+bQ<<2)+1492))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(w))) = aq
	ej = m.Env.PyObject_Init(m, w, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	x = w
ap:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
ar:
	el = m.G2
	Q = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	R = Fn10157(m, em, el+5529, en, x, eo, ep, eq)
	a = m.M
	if R == 0 {
		S = x
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G12
	if er == es {
		goto am
	}
	G = 0
	cd = b + 100
	T = g
	ce = -2147483647
	goto H
P:
	if 1073741823 < az {
		f = aj
		goto e
	}
	bK = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aj
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = c
	az = ai
	goto P
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	dm = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[157])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a9 == 0 {
		goto as
	}
	do = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, au, a8)
	a = m.M
	h = do
at:
	ba = 184
	if h != 0 {
		goto au
	}
	bb = 0
	p = bb
	q = bb
	r = ba
	goto g
as:
	dp = m.Env.PyObject_GetAttr(m, au, a8)
	a = m.M
	h = dp
	goto at
au:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
av:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dr, b+96, int32(-2147483647), av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	aw = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		bf = aw
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto t
	}
	bf = be
aw:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bh = 0
	if c == bh {
		p = bh
		q = av
		r = ba
		goto g
	}
	ds = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[166])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bj == 0 {
		goto ax
	}
	du = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ax, bi)
	a = m.M
	d = du
ay:
	D = 184
	if d != 0 {
		goto az
	}
	u = 0
	o = c
	v = D
	goto d
ax:
	dv = m.Env.PyObject_GetAttr(m, ax, bi)
	a = m.M
	d = dv
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G10
	if bk != dw {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G10
	if ah != dx {
		goto aB
	}
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dy = m.Env.PyFloat_FromDouble(m, base.F64_sub(eH, eI))
	a = m.M
	k = dy
a:
	if k == 0 {
		u = d
		o = c
		v = D
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = k
	az = eh
	goto P
aA:
	dS = m.G26
	if bk != dS {
		goto aC
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G26
	if ay != dT {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bv) {
		goto aE
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bw) {
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = dU * (1 - bw&3)
	if bx != 0 {
		goto aF
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aG
	}
	f = c
	goto e
aB:
	dz = m.G26
	if ah != dz {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bl) {
		goto aI
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = dA * (1 - bl&3)
	if bm != 0 {
		goto aJ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn <= 1073741823 {
		goto aK
	}
	f = c
	goto e
aH:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if dD&1 == 0 {
		goto u
	}
	dE = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	if bo == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto u
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dF
	goto a
v:
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dC = m.Env.PyFloat_FromDouble(m, base.F64_sub(eJ, aI))
	a = m.M
	k = dC
	goto a
aJ:
	aI = base.F64_convert_i32_s(bm)
	goto v
aI:
	cY = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(cY, float64(-1)) != 0 {
		aI = cY
		goto v
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		aI = float64(-1)
		goto v
	}
	u = d
	o = c
	v = D
	goto d
aK:
	ai = bn + 1
	goto s
u:
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto k
	}
	dG = m.G33
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dG != bs {
		k = bs
		goto a
	}
	dH = m.G33
	bt = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bt {
		goto k
	}
	dI = m.G33
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = bu
	if bu != 0 {
		goto k
	}
	dJ = m.G33
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, dO+124702, b)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aC:
	eg = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	k = eg
	goto a
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if bD == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE == 0 {
		goto l
	}
	d4 = m.G33
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if d4 != bF {
		k = bF
		goto a
	}
	d5 = m.G33
	bG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bG {
		goto l
	}
	d6 = m.G33
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = bH
	if bH != 0 {
		goto l
	}
	d7 = m.G33
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+124702, b+16)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aD:
	d0 = m.G10
	if ay != d0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = base.F64_convert_i32_s(d1 * (1 - bC&3))
S:
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d3 = m.Env.PyFloat_FromDouble(m, base.F64_sub(aJ, eK))
	a = m.M
	k = d3
	goto a
R:
	dY = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bA == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bB == 0 {
		goto w
	}
	dZ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dZ
	goto a
aE:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dX&1 == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto aM
	}
	f = c
	goto e
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dW = m.Env.PyLong_FromSsize_t(m, dV*(1-bv&3)-bx)
	a = m.M
	k = dW
	goto a
aG:
	ai = by + 1
	goto s
aM:
	ai = bz + 1
	goto s
aL:
	cZ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cZ, float64(-1)) != 0 {
		aJ = cZ
		goto S
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		u = d
		o = c
		v = D
		goto d
	}
	aJ = float64(-1)
	goto S
r:
	al = 180
	b1 = m.G1
	Fn10027(m, b1+34554, al, b1+1596)
	a = m.M
	aA = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		p = aA
		q = f
		r = al
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		p = aA
		q = f
		r = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = aA
	q = f
	r = al
	goto g
M:
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	bR = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if bR != 0 {
		x = bR
		goto ap
	}
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		S = bS
		goto r
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	S = bU
	goto r
al:
	s = m.Env.PySet_New(m, z)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if s == 0 {
		goto aN
	}
	if 1073741823 < am {
		goto T
	}
	cl = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if et == 0 {
		goto aO
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[167])))
	A = m.Env.PyUnicode_Join(m, ev, s)
	a = m.M
	if A != 0 {
		goto aP
	}
	H = 188
h:
	cD = m.G1
	Fn10027(m, cD+70959, H, cD+1596)
	a = m.M
	J = 0
	K = s
	L = A
	goto o
aQ:
	aG = 190
	if 1073741823 < an {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	cK = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = i
	Y = s
	Z = A
	ao = aG
	goto m
aN:
	if 1073741823 < am {
		goto U
	}
	cI = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cJ = m.G1
	Fn10027(m, cJ+70959, 177, cJ+1596)
	a = m.M
	t = e
	l = 0
	goto b
aO:
	cE = 0
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		J = cF
		K = s
		L = cE
		goto o
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	J = cH
	K = s
	L = cE
	goto o
aP:
	U = 189
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	i = Fn10020(m, ex)
	a = m.M
	if i == 0 {
		H = U
		goto h
	}
	ey = m.G5
	if A != ey {
		j = A
		goto aR
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[169])))
	j = eA
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
aS:
	cn = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	eD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	V = Fn10166(m, b+96, 3, eD+121, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == 0 {
		goto aQ
	}
	if 1073741823 < an {
		goto V
	}
	cp = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	eE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eF = m.G12
	if eE == eF {
		goto aT
	}
	W = i
	cu = b + 92
	aF = 0
	cv = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	X = Fn10026(m, W, cu, cv)
	a = m.M
	Fn10003(m, aF)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if X == 0 {
		H = U
		goto h
	}
	cA = 0
	Fn10062(m, X, cA, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		H = U
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		H = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = U
	goto h
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq + 1
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	W = aD
	cu = b + 88
	aF = aE
	cv = 2
	goto aU
}
