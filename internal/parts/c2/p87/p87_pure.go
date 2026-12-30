//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p86"
	"unsafe"
)

func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af + 63892
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 125320
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+124861, b+96)
	a = m.M
c:
	dP = m.G1
	Fn249(m, dP+63885, 510, dP+3523)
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
	dT = Fn346(m, l3, l1+l2<<2, b+152, b+148, l2, aE, dS+63892)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad + 63892
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad + 125320
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, ad+124861, b+128)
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
	Fn249(m, bk+63885, p, bk+3523)
	a = m.M
	Fn250(m, S, b+172, b+164, b+168)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fk
	ay = 535
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn253(m, fm, b+156, -2147483647)
	a = m.M
	if aa == dn {
		ab = ay
		goto h
	}
	do = 0
	fn = m.G5
	Fn294(m, aa, do, do, fn)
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
	Fn249(m, dE+63885, ab, dE+3523)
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
	e5 = Fn256(m)
	a = m.M
	if e5 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cT = m.G1
	if F != 0 {
		goto aB
	}
	cU = 27635
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT + cU
	e6 = m.G9
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, cT+53039, b+80)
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
	d9 = m.Env.PyErr_Format(m, d8, d6+124945, b+48)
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
	bD = 27635
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC + bD
	ea = m.G9
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bC+53039, b+64)
	a = m.M
	a7 = aK
	a8 = bB
	goto C
aI:
	bD = 125320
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
	ef = Fn257(m, ee, 2)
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
	ex = m.Env.Py_EnterRecursiveCall(m, ew+12782)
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
	m.Env.PyErr_SetString(m, eB, ez+51519)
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
	eN = Fn256(m)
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
	cj = 27635
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	eO = m.G9
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ci+53039, b+32)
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
	eI = m.Env.PyErr_Format(m, eH, eF+124945, b)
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
	b5 = 27635
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	eJ = m.G9
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, b4+53039, b+16)
	a = m.M
	a3 = b3
	a4 = aT
	goto E
a5:
	b5 = 125320
	goto a6
aZ:
	ck = 0
	eR = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eS = Fn257(m, eR, 2)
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
	cj = 125320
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
	l = Fn379(m, G, d, 0)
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
	a0 = Fn379(m, l, L, 1)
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
	cU = 125320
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
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ff = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[8])))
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
	dZ = Fn3584(m, l3, l1+l2<<2, d+56, 0, d+52, bc, aM, dY+94045, bd)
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
	Fn3457(m, bq+92862, 139, bq+4472)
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
	Fn3457(m, dV+92862, 138, dV+4472)
	a = m.M
	aq = d
	ar = aL
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK + 94045
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK + 7219
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aK + 125320
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aK+124861, d+32)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 94045
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at + 7219
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at + 125320
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, at+124861, d)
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
	dl = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[9])))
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
	Fn3457(m, do+92862, 158, do+4472)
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
	Fn3457(m, dI+92862, u, dI+4472)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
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
	bA = Fn3476(m, aS)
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
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[12])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[12])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[10])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[13])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[14])))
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
	ae = Fn3468(m, ad, cf, ce, cg)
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
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[15])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[16])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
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
	b6 = Fn3476(m, aW)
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
	eI = Fn3474(m, I, z)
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
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[17])))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eZ = m.G27
	if eY == eZ {
		U = aD
		goto bk
	}
	c0 = Fn3608(m, aD, eX)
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
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[18])))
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
	ah = Fn3468(m, e3, e+60, -2147483647, a5)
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
	Fn3505(m, ah, ai, ai, ai)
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
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ax, b, C, t, u, D, v, E, w, F, x, ay, az, G, aA int32
	var H, aB, I, h, aC, y, aD, i, J, z, A, K, B, L, aE, N int32
	var aF, O, f, aG, P, Q, aH, aI, aJ, d, aK, R, S, c, aL, T int32
	var aM, aN, U, V, aO, W, aP, X, aQ, aR, Y, aS, Z, aT, aa, aU int32
	var aV, aW, aX, ab, aY, ac, aZ, ad, a0, a1, a2, a3, ae, af, ag, ah int32
	var j, ai, e, k, aj, ak, l, al, am, n, an, ao, ap, o, a4, a5 int32
	var a6, p, aq, ar, q, as, at, r, au, av, aw, g int32
	var a7, a8 int64
	_, _, _ = aG, aJ, a6
	s = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == s {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27635
	aG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	P = f + 6745
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l2 < 2 {
		goto u
	}
	Q = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, f+124861, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aw = m.G1
	Fn3457(m, aw+91969, 624, aw+4472)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+124861, b+32)
	a = m.M
	goto d
a:
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if T == 0 {
		goto w
	}
	aM = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, R, S)
	a = m.M
	U = aM
x:
	V = 0
	if V <= U {
		goto y
	}
	j = 625
g:
	ai = m.G1
	Fn3457(m, ai+91969, j, ai+4472)
	a = m.M
	e = V
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		g = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		g = e
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	goto c
j:
	switch l2 + -2 {
	case 0:
		z = s
		goto p
	case 1:
		goto z
	default:
		goto r
	}
k:
	x = 0
	ay = m.G1
	az = Fn3584(m, l3, l1+l2<<2, b+64, x, b+80, l2, t, ay+94045, x)
	a = m.M
	if az < x {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G != 0 {
		h = G
		goto A
	}
	aA = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < H {
		goto B
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	h = I
A:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aC == 0 {
		ap = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		d = h
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aD == 0 {
		ap = y
		goto n
	}
	d = h
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		d = z
		goto a
	}
	aE = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < N {
		goto H
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = N + 1
H:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	d = O
	goto a
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	z = i
	goto p
s:
	P = f + 7219
	goto t
u:
	Q = 2
	goto v
w:
	aN = m.Env.PyObject_SetAttr(m, c, R, S)
	a = m.M
	U = aN
	goto x
y:
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if X == 0 {
		goto J
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, d)
	a = m.M
	Y = aQ
K:
	if 0 <= Y {
		goto L
	}
	j = 626
	goto g
J:
	aR = m.Env.PyObject_SetAttr(m, c, W, d)
	a = m.M
	Y = aR
	goto K
L:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto M
	}
	aU = m.G5
	aV = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aU)
	a = m.M
	ab = aV
N:
	if 0 <= ab {
		goto O
	}
	j = 627
	goto g
M:
	aW = m.G5
	aX = m.Env.PyObject_SetAttr(m, c, Z, aW)
	a = m.M
	ab = aX
	goto N
O:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ad == 0 {
		goto P
	}
	a0 = m.G5
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, a0)
	a = m.M
	ae = a1
Q:
	if 0 <= ae {
		goto R
	}
	j = 628
	goto g
P:
	a2 = m.G5
	a3 = m.Env.PyObject_SetAttr(m, c, ac, a2)
	a = m.M
	ae = a3
	goto Q
R:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto o
}
func Fn4405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dh, b, aT, di, X, aU, ap, aV, aq, aW, dj, dk, ar, aX, as, aY int32
	var Y, dl, dm, dn, do, dp, aZ, at, au, a0, dq, a1, a2, av, z, A int32
	var dr, ds, dt, du, a3, a4, v, h, dv, aw, dw, H, a5, a6, dx, dy int32
	var dz, a7, l, dA, a8, dB, a9, dC, dD, k, ba, bb, bc, dE, ax, dF int32
	var I, bd, be, dG, dH, dI, bf, B, dJ, dK, ay, az, bg, bh, bi, bj int32
	var J, bk, C, bl, c, bm, bn, bo, bp, bq, br, bs, dL, aA, dM, K int32
	var bt, bu, bv, dN, dO, dP, aB, dQ, aC, L, bw, dR, dS, bx, Z, by int32
	var dT, bz, dU, dV, dW, bA, aa, bB, bC, bD, bE, bF, bG, bH, bI, dX int32
	var aD, dY, N, bJ, bK, dZ, d0, d1, bL, n, d2, bM, d3, bN, d4, d5 int32
	var o, bO, bP, d6, d7, aE, aF, bQ, bR, bS, bT, O, bU, D, bV, d int32
	var bW, bX, bY, bZ, d8, d9, ea, eb, b0, b1, ec, ed, b2, aG, ee, ef int32
	var p, eg, eh, aH, aI, b3, b4, b5, b6, b7, P, aJ, b8, ei, ej, Q int32
	var b9, ca, aK, cb, cc, cd, ek, aL, el, ce, em, en, eo, ep, E, aM int32
	var eq, er, R, cf, cg, aN, ch, ci, cj, es, ck, et, cl, eu, ev, j int32
	var aO, ew, ex, cm, cn, co, q, ey, cp, ez, eA, cq, eB, eC, eD, eE int32
	var cr, cs, i, ct, cu, cv, cw, cx, cy, cz, eF, aP, eG, S, cA, cB int32
	var eH, eI, eJ, cC, w, eK, cD, cE, eL, eM, cF, ab, cG, eN, eO, eP int32
	var eQ, cH, ac, cI, cJ, cK, cL, cM, T, cN, cO, cP, cQ, cR, aQ, aR int32
	var e, f, g, cS, cT, ad, ae, af, ag, cU, cV, ah, ai, aj, cW, cX int32
	var cY, cZ, c0, c1, c2, F, G, U, c3, aS, r, s, t, c4, c5, x int32
	var y, c6, c7, u, ak, c8, c9, al, da, db, V, am, eR, eS, eT, an int32
	var dc, dd, ao, de, df, dg, W int32
	var eU int64
	_, _ = dn, eT
	dh = m.G0
	b = dh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aT = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = di
	eU = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto d
	}
	if X == 0 {
		goto w
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto x
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 49072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27635
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, Y+124861, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	dg = m.G1
	Fn4121(m, dg+49054, 1694, dg+3506)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 49072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27635
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, am+124861, b+32)
	a = m.M
	goto d
ai:
	V = z + 2
	goto b
aj:
	V = z + 3
	goto b
g:
	a4 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[27])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[28])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aw, dw)
	a = m.M
	if H == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		l = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
	l = H
y:
	dA = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[29])))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a9 == 0 {
		goto al
	}
	dC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	k = dC
am:
	if k != 0 {
		goto an
	}
	ah = l
	ai = 0
	aj = 1695
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		F = 0
		G = ai
		U = aj
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	cY = 0
	if cX != 0 {
		F = cY
		G = ai
		U = aj
		goto h
	}
	cZ = cY
	c0 = ah
	c1 = ai
	c2 = aj
ap:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	F = cZ
	G = c1
	U = c2
h:
	c3 = m.G1
	Fn4121(m, c3+49054, U, c3+3506)
	a = m.M
	aS = 0
	if G == aS {
		x = F
		y = aS
		goto m
	}
	r = F
	s = aS
	t = G
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		x = r
		y = s
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		x = r
		y = s
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = r
	y = s
m:
	if x == 0 {
		u = y
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		u = y
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		u = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = y
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = u
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		W = u
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		W = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = u
	goto f
z:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		av = l2
		goto aq
	}
	at = l2
	au = b + 56 + l2<<2
	a0 = aZ
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if dq == 0 {
		V = at
		goto b
	}
	a1 = at + 1
	a2 = a0 + -1
	if a2 != 0 {
		at = a1
		au = au + 4
		a0 = a2
		goto ar
	}
	av = a1
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = av
	A = b + 56 + av<<2
as:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if dr == 0 {
		V = z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ds != 0 {
		goto at
	}
	V = z + 1
	goto b
af:
	do = m.G1
	dp = Fn4214(m, l3, aU, b+64, b+56, l2, X, do+49072)
	a = m.M
	if dp < 0 {
		goto d
	}
	goto z
w:
	if l2 != 2 {
		goto ah
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dj = m.G1
	dk = Fn4214(m, l3, aU, b+64, b+56, l2, X, dj+49072)
	a = m.M
	if dk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
at:
	dt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dt == 0 {
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if du == 0 {
		goto aj
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto as
	}
	goto g
A:
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		F = ad
		G = af
		U = ag
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		F = ad
		G = af
		U = ag
		goto h
	}
	cZ = ad
	c0 = ae
	c1 = af
	c2 = ag
	goto ap
B:
	cT = 0
	ad = cT
	ae = k
	af = cT
	ag = 1695
	goto A
a:
	cS = m.G1
	Fn4121(m, cS+49054, g, cS+3506)
	a = m.M
	r = e
	s = 0
	t = f
	goto c
o:
	bI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	dY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aD, dY)
	a = m.M
	if N == 0 {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		n = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	n = N
C:
	d2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[29])))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bN == 0 {
		goto az
	}
	d4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	o = d4
aA:
	if o != 0 {
		goto aB
	}
	ah = n
	ai = c
	aj = 1699
	goto ao
D:
	e = 0
	f = c
	g = 1696
	goto a
p:
	bH = m.G1
	Fn4121(m, bH+49054, 1695, bH+3506)
	a = m.M
	u = 0
	goto i
ak:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aC
	}
	dx = m.G22
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a6, dy)
	a = m.M
	if dz == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a7 = Fn4134(m, aw)
	a = m.M
	if a7 == 0 {
		goto p
	}
	l = a7
	goto y
al:
	dD = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	k = dD
	goto am
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bc = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27])))
	ax = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[31])))
	dF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ax, dF)
	a = m.M
	if I == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		B = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
	B = I
F:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G12
	if dJ == dK {
		goto aE
	}
	J = k
	bk = b + 68
	C = 0
	bl = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn4130(m, J, bk, bl)
	a = m.M
	if C == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if c == 0 {
		goto p
	}
	bs = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aA, dM)
	a = m.M
	if K == 0 {
		goto aG
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if bt < 1073741824 {
		goto aH
	}
	if c != K {
		goto r
	}
	goto o
aD:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aI
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, be, dH)
	a = m.M
	if dI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bf = Fn4134(m, ax)
	a = m.M
	if bf == 0 {
		goto B
	}
	B = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	J = ay
	bk = b + 64
	C = az
	bl = 3
	goto aF
r:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = m.G14
	if dR != dS {
		goto aL
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bx <= Z {
		goto J
	}
	if Z <= bx>>1 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z + 1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(dT+Z<<2))) = c
j:
	bD = 0
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		r = bD
		s = bE
		t = c
		goto c
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	r = bD
	s = bG
	t = c
	goto c
K:
	if 1073741823 < aC {
		goto L
	}
	bw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto o
	}
	goto r
aG:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aN
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bv, dO)
	a = m.M
	if dP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aB = Fn4134(m, aA)
	a = m.M
	if aB == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dQ
	L = aB
	goto K
aH:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	aC = bu
	L = K
	goto K
L:
	if c == L {
		goto o
	}
	goto r
aL:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bA = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), bA)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = bA
	f = c
	g = 1697
	goto a
J:
	bz = 0
	dU = m.Env.PyList_Append(m, h, c)
	a = m.M
	if bz <= dU {
		goto j
	}
	e = bz
	f = c
	g = 1697
	goto a
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto j
s:
	e = 0
	f = c
	g = 1699
	goto a
ay:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aP
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bK, d0)
	a = m.M
	if d1 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bL = Fn4134(m, aD)
	a = m.M
	if bL == 0 {
		goto s
	}
	n = bL
	goto C
az:
	d5 = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	o = d5
	goto aA
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d7 = m.G12
	if d6 == d7 {
		goto aQ
	}
	O = o
	bU = b + 68
	D = 0
	bV = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	d = Fn4130(m, O, bU, bV)
	a = m.M
	if D == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	if d == 0 {
		goto s
	}
	d8 = m.G18
	if d == d8 {
		goto O
	}
	d9 = m.G17
	if d == d9 {
		goto O
	}
	ea = m.G5
	if d != ea {
		goto aS
	}
O:
	eb = m.G18
	b1 = base.B2i32(d == eb)
aT:
	if b1 != 0 {
		goto aU
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[33])))
	b2 = Fn4305(m, v, ed)
	a = m.M
	if 0 <= b2 {
		goto aV
	}
	e = d
	f = c
	g = 1701
	goto a
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + 1
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	O = aE
	bU = b + 64
	D = aF
	bV = 2
	goto aR
aS:
	b0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aT
	}
	e = d
	f = c
	g = 1700
	goto a
u:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = d
	f = c
	g = aR
	goto a
aU:
	es = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[34])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cl == 0 {
		goto aY
	}
	eu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	j = eu
aZ:
	aO = 1705
	if j == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G13
	if ew != ex {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		q = d
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	q = d
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cp == 0 {
		goto a1
	}
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+12782)
	a = m.M
	if eA != 0 {
		goto v
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, j, q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		i = cq
		goto R
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto v
	}
	eC = m.G1
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+51519)
	a = m.M
v:
	T = q
a2:
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if T == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		e = d
		f = c
		g = aO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	cR = 1705
	if cQ != 0 {
		e = d
		f = c
		g = cR
		goto a
	}
	aQ = T
	aR = cR
	goto u
aV:
	if b2 == 0 {
		goto a3
	}
	aG = 1703
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[35])))
	p = Fn4118(m, ef)
	a = m.M
	if p == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G12
	if eg == eh {
		goto a4
	}
	b7 = b + 68
	P = p
	aJ = 0
	b8 = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	Q = Fn4130(m, P, b7, b8)
	a = m.M
	Fn4106(m, aJ)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if Q == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	aK = 0
	Fn4169(m, Q, aK, aK, aK)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cb {
		e = d
		f = c
		g = aG
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc
	cd = 1703
	if cc == 0 {
		aQ = Q
		aR = cd
		goto u
	}
	e = d
	f = c
	g = cd
	goto a
a3:
	ek = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[37])))
	el = m.G5
	if aL == el {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	en = m.G27
	if ce == en {
		goto U
	}
	if em&268435456 == 0 {
		goto U
	}
a6:
	eo = m.Env.PyNumber_Remainder(m, aL, v)
	a = m.M
	E = eo
a7:
	aM = 1704
	if E == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eq = m.G9
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	R = Fn4130(m, er, b+68, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if R == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	aN = 0
	Fn4169(m, R, aN, aN, aN)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		e = d
		f = c
		g = aM
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	cj = 1704
	if ci == 0 {
		aQ = R
		aR = cj
		goto u
	}
	e = d
	f = c
	g = cj
	goto a
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b3 + 1
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b4 + 1
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	b7 = b + 64
	P = aH
	aJ = aI
	b8 = 2
	goto a5
U:
	ep = m.Env.PyUnicode_Format(m, aL, v)
	a = m.M
	E = ep
	goto a7
aY:
	ev = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	j = ev
	goto aZ
a0:
	cn = 0
	co = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if co == cn {
		T = cn
		goto a2
	}
	q = co
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cz = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27])))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[28])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aP, eG)
	a = m.M
	if S == 0 {
		goto ba
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		w = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cA + 1
	w = S
aa:
	eK = m.Env.PyObject_SetItem(m, w, v, i)
	a = m.M
	if 0 <= eK {
		goto bb
	}
	ad = d
	ae = w
	af = i
	ag = 1706
	goto A
a1:
	cr = 0
	cs = m.Env.PyObject_Call(m, j, q, cr)
	a = m.M
	if cs == cr {
		goto v
	}
	i = cs
	goto R
ab:
	e = d
	f = i
	g = 1706
	goto a
ba:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bc
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cB, eI)
	a = m.M
	if eJ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cC = Fn4134(m, aP)
	a = m.M
	if cC == 0 {
		goto ab
	}
	w = cC
	goto aa
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G14
	if eL != eM {
		goto bd
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF <= ab {
		goto ad
	}
	if ab <= cF>>1 {
		goto ad
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cG + 1
be:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab + 1
	eN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eN+ab<<2))) = i
k:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL <= 1073741823 {
		goto bf
	}
	r = d
	s = cK
	t = i
	goto c
ae:
	e = d
	f = i
	g = 1707
	goto a
bd:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cH = 0
	ac = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483646), cH)
	a = m.M
	if ac == cH {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto k
ad:
	eO = m.Env.PyList_Append(m, h, i)
	a = m.M
	if 0 <= eO {
		goto k
	}
	goto ae
bf:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	r = d
	s = cM
	t = i
	goto c
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var du, d, b, dv, dw, be, dx, dy, dz, h, au, bf, bg, dA, av, dB int32
	var aw, bh, X, bi, bj, K, D, dC, c, L, dD, e, bk, dE, dF, ax int32
	var bl, dG, bm, u, dH, dI, dJ, dK, dL, Y, bn, bo, dM, bp, dN, Z int32
	var ay, bq, br, bs, bt, bu, N, bv, bw, az, aA, aB, dO, dP, bx, by int32
	var dQ, aC, bz, dR, bA, v, dS, dT, dU, dV, dW, aa, bB, bC, dX, dY int32
	var dZ, d0, d1, bD, d2, aD, d3, d4, d5, aE, bE, d6, d7, aF, d8, d9 int32
	var bF, ea, aG, eb, ec, aH, bG, ed, ab, ee, bH, ef, bI, eg, aI, eh int32
	var ei, ac, ej, bJ, ek, bK, el, aJ, em, w, en, eo, ep, eq, er, ad int32
	var bL, bM, aK, aL, E, bN, es, et, f, bO, bP, G, bQ, bR, eu, ev int32
	var ae, bS, bT, bU, bV, bW, ew, ex, aM, bX, o, O, bY, ey, ez, bZ int32
	var b0, b1, aN, af, eA, b2, b3, p, aO, x, eB, eC, b4, eD, aP, b5 int32
	var aQ, b6, aR, b7, aS, b8, b9, eE, eF, eG, ca, cb, ag, cc, cd, eH int32
	var ah, eI, eJ, eK, ce, eL, ai, eM, cf, cg, g, aT, ch, ci, eN, aU int32
	var eO, aV, cj, aj, ck, cl, aW, eP, cm, aX, cn, co, H, cp, n, cq int32
	var k, aY, cr, cs, eQ, ct, aZ, cu, eR, a0, cv, ak, cw, cx, cy, eS int32
	var a1, eT, P, cz, cA, eU, eV, eW, cB, y, eX, eY, a2, a3, cC, cD int32
	var cE, cF, Q, I, cG, cH, eZ, e0, e1, e2, J, cI, cJ, cK, cL, a4 int32
	var e3, cM, cN, cO, al, e4, a5, cP, e5, e6, cQ, e7, e8, a6, cR, am int32
	var cS, cT, e9, fa, fb, cU, fc, a7, fd, cV, cW, cX, fe, ff, a8, cY int32
	var cZ, c0, R, fg, fh, fi, fj, c1, c2, c3, fk, fl, an, fm, fn, S int32
	var c4, c5, c6, a9, c7, fo, c8, ao, c9, da, ap, db, aq, dc, dd, T int32
	var fp, fq, fr, fs, de, df, dg, ar, ft, ba, dh, fu, fv, di, dj, dk int32
	var q, r, s, t, z, A, F, B, C, dl, dm, dn, do, dp, dq, dr int32
	var ds, i, j, l, bb, fw, dt, U, as, at, bc, bd int32
	var fx, fy, V, W float64
	du = m.G0
	d = du - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		bc = d
		bd = 0
	}
A:
	m.G0 = bc + 16
	return bd
i:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn5033(m, U)
	a = m.M
	bc = as
	bd = at
	goto A
c:
	bb = 0
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fw == bb {
		U = i
		as = j
		at = bb
		goto i
	}
	dt = m.G1
	Fn5145(m)
	a = m.M
	Fn5020(m, dt+18913, l, dt+1555)
	a = m.M
	U = i
	as = j
	at = bb
	goto i
f:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if z == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto m
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		i = l0
		j = d
		l = A
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = l0
	j = d
	l = A
	goto c
d:
	z = q
	A = r
	F = s
	B = t
	C = 0
	goto f
o:
	q = p
	r = 329
	s = o
	t = 0
	goto d
C:
	q = 0
	r = di
	s = dj
	t = dk
	goto d
j:
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto ab
	}
	i = l0
	j = d
	l = 329
	goto c
aa:
	if l2 != 0 {
		goto ac
	}
	i = l0
	j = d
	l = 344
	goto c
Z:
	dw = m.G5
	if l2 == dw {
		goto j
	}
	be = 327
	if l2 == 0 {
		i = l0
		j = d
		l = be
		goto c
	}
	dx = m.G1
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+36591)
	a = m.M
	i = l0
	j = d
	l = be
	goto c
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		bg = au
		goto ad
	}
	bf = au + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	bg = bf
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA < 1 {
		aM = bg
		goto D
	}
	av = 0
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(dB+av<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
af:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if X == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	K = 347
	D = 0
	dC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn5118(m, dC, D, D)
	a = m.M
	if c == D {
		di = K
		dj = h
		dk = D
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = m.G10
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != dD {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G10
	if bk != dE {
		goto ah
	}
	fx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(fx, fy) != 0 {
		goto a
	}
	f = 1
b:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if f == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
ai:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ae = m.Env.PyObject_VectorcallMethod(m, ev, d, int32(-2147483647), bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if ae != 0 {
		goto aj
	}
	q = 0
	r = 348
	s = h
	t = D
	goto d
D:
	if 1073741823 < aM {
		goto j
	}
	bX = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ak:
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = ex
	goto D
al:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = base.B2i32(es-et == 0)
	goto b
e:
	bN = 0
	if bN <= E {
		f = E
		goto b
	}
	z = c
	A = K
	F = h
	B = 0
	C = bN
	goto f
q:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	E = aK
	goto e
g:
	w = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if w == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	en = m.G18
	if w == en {
		goto G
	}
	eo = m.G17
	if w == eo {
		goto G
	}
	ep = m.G5
	if w != ep {
		goto am
	}
G:
	eq = m.G18
	ad = base.B2i32(w == eq)
an:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		E = ad
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		E = ad
		goto e
	}
	aK = ad
	aL = w
	goto q
a:
	f = 0
	goto b
ag:
	dM = m.G26
	if L != dM {
		goto ao
	}
	if c == e {
		f = 1
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G26
	if bp != dN {
		goto ap
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != ay {
		goto aq
	}
	N = int32(uint32(Z) >> 3)
ar:
	if N == 0 {
		f = 1
		goto b
	}
	if N == 1 {
		goto al
	}
	bv = N << 2
	bw = 8
	az = c + bv + bw
	aA = N
	aB = e + bv + bw
as:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = dO - dP
	if uint32(aA) < 2 {
		goto at
	}
	by = -4
	if bx == 0 {
		az = az + by
		aA = aA + -1
		aB = aB + by
		goto as
	}
at:
	f = base.B2i32(bx == 0)
	goto b
ah:
	dF = m.G26
	if bk != dF {
		goto g
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ax) {
		goto au
	}
	bl = 1
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(V, base.F64_convert_i32_s(dG*(bl-ax&3))) != 0 {
		f = bl
		goto b
	}
	goto a
au:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(V)<<1) {
		goto a
	}
	bm = ax & 3
	if base.F64_ge(V, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto a
	}
	if base.F64_lt(V, float64(1.073741824e+09)) != 0 {
		goto a
	}
aw:
	u = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if u == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dH = m.G18
	if u == dH {
		goto H
	}
	dI = m.G17
	if u == dI {
		goto H
	}
	dJ = m.G5
	if u != dJ {
		goto ax
	}
H:
	dK = m.G18
	Y = base.B2i32(u == dK)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		E = Y
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo == 0 {
		aK = Y
		aL = u
		goto q
	}
	E = Y
	goto e
av:
	if bm == 0 {
		goto a
	}
	if base.F64_gt(V, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aw
ax:
	dL = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	Y = dL
	goto ay
ao:
	dX = m.G27
	if L != dX {
		goto az
	}
	if c != e {
		goto aA
	}
	f = 1
	goto b
ap:
	dQ = m.G10
	if bp != dQ {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto aB
	}
	bz = 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(W, base.F64_convert_i32_s(dR*(bz-aC&3))) != 0 {
		f = bz
		goto b
	}
	goto a
aq:
	bq = 3
	br = Z & bq
	if br != ay&bq {
		f = 0
		goto b
	}
	bs = 0
	bt = 3
	bu = int32(uint32(Z) >> (uint(bt) % 32))
	if base.B2i32(bu-int32(uint32(ay)>>(uint(bt)%32)) != bs)&base.B2i32(br != 1) != 0 {
		f = bs
		goto b
	}
	N = bu
	goto ar
aB:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		goto a
	}
	bA = aC & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto aC
	}
	if 1 < uint32(bA) {
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto a
	}
aD:
	v = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if v == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dS = m.G18
	if v == dS {
		goto I
	}
	dT = m.G17
	if v == dT {
		goto I
	}
	dU = m.G5
	if v != dU {
		goto aE
	}
I:
	dV = m.G18
	aa = base.B2i32(v == dV)
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		E = aa
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC == 0 {
		aK = aa
		aL = v
		goto q
	}
	E = aa
	goto e
aC:
	if bA == 0 {
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aD
aE:
	dW = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aa = dW
	goto aF
az:
	d1 = m.G31
	if L != d1 {
		goto aG
	}
	if c != e {
		goto aH
	}
	f = 1
	goto b
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = m.G27
	if dY != dZ {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, c, e)
	a = m.M
	f = base.B2i32(d0 != 0)
	goto b
aG:
	ec = m.G32
	if L != ec {
		goto g
	}
	aH = 1
	if c == e {
		f = aH
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G32
	if bG != ed {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != ee {
		goto a
	}
	if ab == 0 {
		f = aH
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ef != eg {
		goto a
	}
	aI = 1
	if ab == aI {
		f = aI
		goto b
	}
	eh = m.Env.Memcmp(m, bH, bI, ab)
	a = m.M
	if eh != 0 {
		goto a
	}
	f = aI
	goto b
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = m.G31
	if bD != d2 {
		goto aJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != d3 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if d4 != d5 {
		goto a
	}
	aE = 1
	if aD == aE {
		f = aE
		goto b
	}
	bE = 16
	d6 = m.Env.Memcmp(m, c+bE, e+bE, aD)
	a = m.M
	if d6 == 0 {
		f = aE
		goto b
	}
	goto a
aJ:
	d7 = m.G32
	if bD != d7 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != d8 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if d9 != ea {
		goto a
	}
	aG = 1
	if aF == aG {
		f = aG
		goto b
	}
	eb = m.Env.Memcmp(m, c+16, bF, aF)
	a = m.M
	if eb == 0 {
		f = aG
		goto b
	}
	goto a
aI:
	ei = m.G31
	if bG != ei {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac != ej {
		goto a
	}
	if ac == 0 {
		f = aH
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = e + 16
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ek != el {
		goto a
	}
	aJ = 1
	if ac == aJ {
		f = aJ
		goto b
	}
	em = m.Env.Memcmp(m, bJ, bK, ac)
	a = m.M
	if em == 0 {
		f = aJ
		goto b
	}
	goto a
am:
	er = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ad = er
	goto an
k:
	bW = av + 1
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bW < ew {
		av = bW
		goto ae
	}
	goto ak
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
ab:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = m.G14
	if bY == ey {
		goto aK
	}
	ez = m.G13
	if bY != ez {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		b0 = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ + 1
	b0 = 0
aM:
	b3 = 0
	p = O
	aO = b0
aN:
	x = b3
r:
	if aO != 0 {
		goto aO
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G14
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eB != eC {
		goto aP
	}
	if b4 <= x {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eD+x<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto J
	}
	aS = aP
K:
	ap = x + 1
	db = aS
aQ:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = db
	if aq == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fp = m.G18
	if T == fp {
		goto L
	}
	fq = m.G17
	if T == fq {
		goto L
	}
	fr = m.G5
	if T != fr {
		goto aR
	}
L:
	fs = m.G18
	dg = base.B2i32(T == fs)
aS:
	if dg == 0 {
		x = ap
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ft <= ba {
		goto aT
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ba + 1
	fu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(fu+ba<<2))) = ar
	x = ap
	goto r
aL:
	b1 = 329
	aN = 0
	af = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if af == aN {
		di = b1
		dj = o
		dk = aN
		goto C
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	if b2 == 0 {
		q = af
		r = b1
		s = o
		t = aN
		goto d
	}
	b3 = -1
	p = af
	aO = b2
	goto aN
l:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if ag == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	eH = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if eJ != 0 {
		goto aV
	}
	eK = m.G5
	if 1073741823 < ah {
		U = l0
		as = d
		at = eK
		goto i
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = ah + 1
	U = l0
	as = d
	at = ce
	goto i
aO:
	b8 = m.T0[aO].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if b8 != 0 {
		ap = x
		db = b8
		goto aQ
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto l
	}
	eE = m.G25
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = Fn5044(m, b9, eF)
	a = m.M
	if eG == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto K
aP:
	if b4 <= x {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p+16+x<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto K
	}
	aR = aQ
	b7 = b6
	goto J
aV:
	if 1073741823 < ah {
		goto aW
	}
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(eL))) = ah + 1
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	if ai == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		ci = aT
		goto aX
	}
	ch = aT + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	ci = ch
aX:
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN < 1 {
		a8 = ci
		goto N
	}
	aU = 0
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eO+aU<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cj + 1
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	if aj == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	aW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = Fn5118(m, eP, aW, aW)
	a = m.M
	if cm != 0 {
		goto a0
	}
	q = aW
	r = 335
	s = g
	t = 0
	goto d
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fg = m.G18
	if R == fg {
		goto O
	}
	fh = m.G17
	if R == fh {
		goto O
	}
	fi = m.G5
	if R != fi {
		goto a1
	}
O:
	fj = m.G18
	c2 = base.B2i32(R == fj)
a2:
	if c2 != 0 {
		goto a3
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fl
	an = 343
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	S = Fn5014(m, fn, d+4, -2147483647)
	a = m.M
	if S == c3 {
		i = l0
		j = d
		l = an
		goto c
	}
	c4 = 0
	Fn5055(m, S, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		i = l0
		j = d
		l = an
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		i = l0
		j = d
		l = an
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = l0
	j = d
	l = an
	goto c
P:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
a4:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto h
	}
	goto P
N:
	if 1073741823 < a8 {
		goto h
	}
	cY = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY == 0 {
		goto P
	}
	goto h
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = ff
	goto N
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	H = 336
	cp = 0
	n = m.Env.PyList_New(m, cp)
	a = m.M
	if n == 0 {
		cq = 0
		z = cq
		A = H
		F = g
		B = cq
		C = cp
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		cs = aY
		goto a6
	}
	cr = aY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	cs = cr
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ < 1 {
		a6 = cs
		goto R
	}
	ct = 0
	aZ = ct
	cu = ct
a7:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(eR+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cv + 1
a8:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if ak == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[40])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
	eT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a1, eT)
	a = m.M
	if P == 0 {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		y = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cz + 1
	y = P
S:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eY = m.G12
	if eX == eY {
		goto ba
	}
	Q = y
	I = 0
	cG = -2147483645
	cH = d | 4
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e2
	J = Fn5014(m, Q, cH, cG)
	a = m.M
	if I == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	a4 = 0
	if J == a4 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = m.Env.PySequence_Contains(m, J, e3)
	a = m.M
	if 0 <= cM {
		goto bc
	}
	z = n
	A = H
	F = g
	B = k
	C = J
	goto f
R:
	if 1073741823 < a6 {
		goto U
	}
	cR = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if am == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if fa == 0 {
		goto a4
	}
	fb = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cU {
		goto bd
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cU + 1
bd:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
V:
	cX = aU + 1
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cX < fe {
		aU = cX
		goto aY
	}
	goto a5
be:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = e8
	goto R
a9:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bf
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cA, eV)
	a = m.M
	if eW == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cB = Fn5023(m, a1)
	a = m.M
	if cB == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	y = cB
	goto S
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC + 1
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cD + 1
bh:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	Q = a2
	I = a3
	cG = 4
	cH = d
	goto bb
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	if cM != 1 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e4 <= a5 {
		goto bi
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a5 + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+a5<<2))) = al
Y:
	cQ = cu + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cQ < e7 {
		aZ = aZ + 4
		cu = cQ
		goto a7
	}
	goto be
bi:
	e6 = m.Env.PyList_Append(m, n, al)
	a = m.M
	if e6 != 0 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	goto Y
a1:
	c1 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= c1 {
		c2 = c1
		goto a2
	}
	i = l0
	j = d
	l = 342
	goto c
a3:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		c8 = a9
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = fo
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = d
	bd = c8
	goto A
aR:
	de = 0
	df = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if de <= df {
		dg = df
		goto aS
	}
	q = p
	r = 329
	s = o
	t = de
	goto d
aT:
	fv = m.Env.PyList_Append(m, o, ar)
	a = m.M
	if fv == 0 {
		x = ap
		goto r
	}
	goto o
	goto o
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fc = *(*int64)(unsafe.Add(a, uint32(dQ)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 21321
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 125320
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, aK+124861, b)
	a = m.M
a:
	bD = m.G1
	Fn6399(m, bD+21288, 121, bD+2793)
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
	Fn6399(m, dK+21288, bo, dK+2793)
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
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45])))
	if bt < 1 {
		goto x
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if dW != 12 {
		goto x
	}
	bu = m.G1
	bv = bt + -1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45]))) = bv
	Y = *(*int32)(unsafe.Add(a, uint32(bu+1009796+bv<<2)+1052))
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
	dS = Fn6483(m, l3, l1+l2<<2, b+96, b+60, l2, aU, dR+21321)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 21321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 125320
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aH+124861, b+32)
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
	ea = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	eb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = Fn6499(m, b+96, 5, ed<<1+124, bL<<25>>31+int32(uint32(bL)>>2)&7)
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
	Fn6399(m, dA+21288, x, dA+2793)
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
	Fn6399(m, dD+21288, aS, dD+2793)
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
	ee = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50])))
	ef = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[51])))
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
	Fn6399(m, dy+21288, aQ, dy+2793)
	a = m.M
	z = d
	A = 0
	B = aR
	C = g
	goto e
aq:
	bO = 0
	bP = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	ei = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < bO {
		goto D
	}
	Z = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[54])))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[55])))
	em = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	en = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[57])))
	c = Fn6397(m, Z+864008, ek, e, el, em, en)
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
	eo = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[58])))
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
	et = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[59])))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[60])))
	I = Fn6397(m, ac+864024, et, bU, eu, ev, ew)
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
	bT = Fn6402(m, aZ)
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
	J = Fn6500(m, c, I)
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
	ez = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	p = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[63])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[64])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[56])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[65])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	eK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[55])))
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	eM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[66])))
	L = Fn6397(m, ae+864040, eJ, a5, eK, eL, eM)
	a = m.M
	if L == a5 {
		aw = cq
		ax = a5
		ay = c
		az = i
		goto C
	}
	N = Fn6500(m, c, L)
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
	cp = Fn6402(m, a4)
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
	eP = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	s = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[67])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[56])))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[65])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[59])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[55])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[56])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	P = Fn6397(m, ag+864056, e0, cU, e1, e2, e3)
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
	cT = Fn6402(m, bg)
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
	Q = Fn6500(m, c, P)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e7
	v = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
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
	df = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[69])))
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
func Fn6527(m *base.Module) int32 {
	a := m.M
	var aJ, b, S, d, D, aK, aL, aM, aN, T, E, aO, aP, aQ, aR, U int32
	var x, aS, aT, aU, aV, aW, V, F, aX, aY, aZ, a0, W, G, a1, a2 int32
	var a3, a4, X, H, a5, a6, a7, a8, Y, n, a9, ba, bb, bc, bd, be int32
	var bf, Z, I, bg, bh, bi, bj, aa, c, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ab, bP, O, P, bQ, bR, bS, bT int32
	var bU, ac, r, bV, bW, bX, bY, bZ, b0, ad, s, b1, b2, b3, b4, b5 int32
	var b6, ae, y, b7, b8, b9, ca, cb, af, h, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, ag, J, cl, cm, cn, co, ah, k, cp, cq, cr, cs, ai int32
	var ct, cu, cv, aj, z, cw, cx, cy, cz, cA, ak, i, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, al, o, cK, cL, cM, cN, cO, cP, cQ, am, f int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, an, p, c8, c9, da, db, dc, dd, de, ao, t, df, dg, ap, dh int32
	var di, dj, aq, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, ar, e, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, as, j, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, at, u, dZ, d0, d1, d2, d3, d4, au, v, d5, d6, d7, d8, d9 int32
	var ea, av, A, eb, ec, ed, ee, aw, w, ef, eg, eh, ei, ej, ek, ax int32
	var B, el, em, en, eo, ep, ay, K, eq, er, es, et, az, L, eu, ev int32
	var ew, ex, aA, l, ey, ez, eA, eB, eC, eD, eE, eF, aB, q, eG, eH int32
	var eI, eJ, eK, eL, eM, aC, C, eN, eO, eP, eQ, eR, aD, aE, aF, Q int32
	var aG, R, aH, aI, N int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq int64
	aJ = m.G0
	b = aJ - 448
	m.G0 = b
	S = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		N = S
		goto b
	}
	D = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aK
	eS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eS
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	T = Fn6547(m, b+264, b+272, aL, aM, aN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aO
	eT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	U = Fn6547(m, b+256, b+272, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aT
	eU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	V = Fn6547(m, b+248, b+272, aU, aV, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84]))) = V
	if V == 0 {
		goto a
	}
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aX
	eV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[73])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	W = Fn6547(m, b+240, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	eW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	X = Fn6547(m, b+232, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	eX = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eX
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	Y = Fn6547(m, b+224, b+272, a6, a7, a8, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97]))) = Y
	if Y == 0 {
		goto a
	}
	n = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bc
	eY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eY
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	Z = Fn6547(m, b+216, b+272, bd, be, bf, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = Z
	if Z == 0 {
		goto a
	}
	I = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bg
	eZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	bi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[107])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	aa = Fn6547(m, b+208, b+272, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))) = aa
	if aa == 0 {
		goto a
	}
	c = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bO
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ab
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bP
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	ac = Fn6547(m, b+200, b+272, bU, bT, bS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bX
	e1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	ad = Fn6547(m, b+192, b+272, bY, bZ, b0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b3
	e2 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	ae = Fn6547(m, b+184, b+272, b4, b5, b6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	af = Fn6547(m, b+176, b+272, b9, ca, cb, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160]))) = af
	if af == 0 {
		goto a
	}
	h = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ch
	e4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	ag = Fn6547(m, b+168, b+272, ci, cj, ck, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cl
	e5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	ah = Fn6547(m, b+160, b+272, cm, cn, co, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171]))) = ah
	if ah == 0 {
		goto a
	}
	k = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ai
	e6 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	aj = Fn6547(m, b+152, b+272, ct, cu, cv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cx
	e7 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	cy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[182])))
	ak = Fn6547(m, b+144, b+272, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183]))) = ak
	if ak == 0 {
		goto a
	}
	i = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	al = Fn6547(m, b+136, b+272, cH, cI, cJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cN
	e9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	am = Fn6547(m, b+128, b+272, cO, cP, cQ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195]))) = am
	if am == 0 {
		goto a
	}
	f = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c4
	fa = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	an = Fn6547(m, b+120, b+272, c5, c6, c7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = db
	fb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	ao = Fn6547(m, b+112, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	fc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	dh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	di = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	aq = Fn6547(m, b+104, b+272, dh, di, dj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = du
	fd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	ar = Fn6547(m, b+96, b+272, dv, dw, dx, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228]))) = ar
	if ar == 0 {
		goto a
	}
	e = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dM
	fe = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	as = Fn6547(m, b+88, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dV
	ff = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	at = Fn6547(m, b+80, b+272, dW, dX, dY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249]))) = at
	if at == 0 {
		goto a
	}
	u = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	fg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[253])))
	au = Fn6547(m, b+72, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	fh = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[256])))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[257])))
	av = Fn6547(m, b+64, b+272, d8, d9, ea, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[258]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eb
	fi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[260])))
	ee = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[261])))
	aw = Fn6547(m, b+56, b+272, ec, ed, ee, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[262]))) = aw
	if aw == 0 {
		goto a
	}
	w = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eh
	fk = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fk
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	ax = Fn6547(m, b+48, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266]))) = ax
	if ax == 0 {
		goto a
	}
	B = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	fl = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252])))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	ay = Fn6547(m, b+40, b+272, en, eo, ep, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[269]))) = ay
	if ay == 0 {
		goto a
	}
	K = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eq
	fm = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271])))
	et = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[272])))
	az = Fn6547(m, b+32, b+272, er, es, et, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[273]))) = az
	if az == 0 {
		goto a
	}
	L = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eu
	fn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[275])))
	ex = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[276])))
	aA = Fn6547(m, b+24, b+272, ev, ew, ex, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[277]))) = aA
	if aA == 0 {
		goto a
	}
	l = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eC
	fo = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[283])))
	aB = Fn6547(m, b+16, b+272, eD, eE, eF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[284]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eJ
	fp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fp
	eK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286])))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	aC = Fn6547(m, b+8, b+272, eK, eL, eM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eO
	fq = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[291])))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[292])))
	aD = Fn6547(m, b, b+272, eP, eQ, eR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[293]))) = aD
	if aD == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		N = 0
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	Q = 0
	if aF == Q {
		aI = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 448
	return N
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = aI
	goto b
a:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		N = S
		goto b
	}
	R = -1
	aH = aG + R
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		N = R
		goto b
	}
	aI = R
	goto c
}
func Fn7023(m *base.Module, l0 int32) int32 {
	a := m.M
	var db, d, dc, aW, dd, de, df, aX, aY, aa, aq, aZ, a0, a1, a2, a3 int32
	var a4, ar, dg, dh, di, dj, as, a5, at, a6, dk, a7, au, dl, a8, dm int32
	var a9, ba, bb, bc, bd, be, bf, av, p, T, bg, bh, aw, dn, do, J int32
	var ab, z, dp, dq, bi, bj, dr, bk, bl, ax, U, ds, dt, ay, ac, az int32
	var aA, ad, ae, aB, af, aC, aD, du, dv, bm, bn, ag, dw, ah, bo, bp int32
	var dx, bq, br, dy, bs, ai, aE, aF, bt, bu, aG, dz, dA, dB, bv, dC int32
	var bw, V, bx, by, bz, bA, dD, dE, bB, dF, dG, dH, dI, aH, dJ, dK int32
	var dL, dM, aI, dN, dO, bC, dP, dQ, s, aJ, dR, dS, bD, dT, K, dU int32
	var A, bE, dV, bF, L, bG, dW, dX, dY, bH, bI, bJ, bK, bL, dZ, d0 int32
	var B, bM, d1, bN, N, bO, d2, d3, d4, bP, bQ, bR, bS, bT, d5, r int32
	var bU, bV, aj, bW, O, bX, d6, d7, d8, bY, bZ, P, b0, d9, ea, eb int32
	var b1, b2, b3, b4, b5, ec, Q, aK, b6, ed, ee, ef, b7, b8, eg, eh int32
	var x, ei, b9, ej, ca, ek, el, C, cb, cc, aL, cd, em, en, eo, ce int32
	var cf, ep, eq, R, e, cg, ch, ci, ak, f, cj, ck, cl, i, cm, aM int32
	var cn, er, es, g, et, eu, co, cp, q, aN, cq, ev, ew, ex, cr, ey int32
	var ez, eA, eB, eC, eD, cs, eE, eF, ct, cu, cv, eG, eH, D, eI, cw int32
	var eJ, eK, eL, cx, cy, cz, cA, cB, cC, cD, cE, o, cF, al, cG, eM int32
	var eN, eO, cH, cI, eP, eQ, eR, aO, cJ, eS, eT, eU, am, eV, eW, eX int32
	var eY, y, eZ, W, cK, cL, e0, e1, e2, cM, cN, S, cO, cP, e3, e4 int32
	var e5, cQ, cR, an, ao, aP, aQ, aR, cS, j, h, k, l, n, cT, cU int32
	var t, u, v, w, cV, cW, X, Y, Z, E, F, G, cX, cY, H, I int32
	var cZ, c0, c1, e6, e7, e8, aS, aT, c2, c3, c4, c5, b, c, e9, c6 int32
	var fa, fb, aU, c7, ap, fc, c8, c9, fd, fe, ff, fg, fh, fi, da, aV int32
	var fj, fk int64
	_, _, _ = dk, eI, eZ
	db = m.G0
	d = db - 256
	m.G0 = d
	dc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[294])))
	if aW == 0 {
		goto L
	}
	if aW != l0 {
		goto M
	}
	aV = 0
m:
	m.G0 = d + 256
	return aV
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
N:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[294]))) = l0
	aa = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[295]))) = aa
	aq = 0
	if aa != 0 {
		goto O
	}
	b = aq
	c = 1
a:
	e9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[294])))
	if c6 == 0 {
		goto P
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[295])))
	if b^1|base.B2i32(fb == 0) != 0 {
		ap = c6
		goto Q
	}
	aU = m.G1
	Fn7036(m, aU+42849, c, aU+2836)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[294])))
	if c7 == 0 {
		goto c
	}
	ap = c7
Q:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[294]))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[294])))
	if fi != 0 {
		goto R
	}
	da = -1
S:
	aV = da
	goto m
M:
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+121898)
	a = m.M
	aV = -1
	goto m
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
T:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[296]))) = a1
	if a1 == 0 {
		b = aq
		c = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[297]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = 0
	ar = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[294])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[296])))
	di = m.Env.PyObject_SetAttrString(m, dg, ar+95811, dh)
	a = m.M
	if !(a4 <= di) {
		b = a4
		c = 1
		goto a
	}
	dj = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dj)))
	if as&-65536 == 51314688 {
		goto U
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 42854
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 54375
	a6 = d + 48
	dk = m.Env.PyOS_snprintf(m, a6, int32(200), at+72655, d+a5)
	a = m.M
	a7 = 1
	au = 0
	dl = m.Env.PyErr_WarnEx(m, au, a6, a7)
	a = m.M
	if dl < au {
		b = au
		c = a7
		goto a
	}
U:
	a8 = 0
	dm = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[298]))) = a9
	if a9 == 0 {
		b = a8
		c = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+125320, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[299]))) = bc
	if bc == 0 {
		b = ba
		c = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+125320, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[300]))) = bf
	if bf == 0 {
		b = bd
		c = 1
		goto a
	}
	av = 0
	p = m.Env.PyBytes_FromStringAndSize(m, av, int32(707))
	a = m.M
	if p == av {
		b = av
		c = 1
		goto a
	}
	T = p + 16
	bg = 0
	bh = bg
	aw = bg
V:
	dn = m.G1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+473488+aw))))
	J = bh
	ab = do | 65280
	z = aw + 1
W:
	if ab&1 == 0 {
		goto X
	}
	dp = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+473488+z))))
	*(*uint8)(unsafe.Add(a, uint32(T+J))) = uint8(dq)
	bi = 1
	ad = J + bi
	ae = z + bi
Y:
	if 707 <= uint32(ad) {
		goto Z
	}
	if ab&512 == 0 {
		bh = ad
		aw = ae
		goto V
	}
	J = ad
	ab = int32(uint32(ab) >> 1)
	z = ae
	goto W
Z:
	if ae != 507 {
		goto aa
	}
	aB = 0
	af = aB
	aC = aB
	aD = aB
ab:
	du = m.G1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+473312+af))))
	bm = dv & 63
	bn = 0
	ag = m.Env.PyUnicode_DecodeUTF8(m, T+aC, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	if ag == bn {
		ah = ag
		goto n
	}
	if uint32(aD) < 7 {
		ah = ag
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = dw
n:
	if ah != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	b = 0
	c = 1
	goto a
X:
	bj = z + 2
	dr = m.G1
	bk = dr + 473488 + z
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ax = bl & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto ad
	}
	ay = bj
	ac = U
	az = ax
o:
	aA = ac + 3
	if aA == 0 {
		goto ae
	}
	base.MemoryCopy(m, T+J, T+(J-(az+ac))+-3, aA)
ae:
	ad = aA + J
	ae = ay
	goto Y
ad:
	if !(base.I32_extend8_s(U) < 0) {
		ay = bj
		ac = U & 31
		az = U<<2&384 + ax
		goto o
	}
	ds = m.G1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+473488+z+2))))
	ay = z + 3
	ac = dt
	az = U<<7&16256 + ax
	goto o
p:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = c4
	c = c5
	goto a
aa:
	e6 = m.G1
	e7 = m.G6
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	m.Env.PyErr_SetString(m, e8, e6+71636)
	a = m.M
	aS = 0
	aT = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		b = aS
		c = aT
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		b = aS
		c = aT
		goto a
	}
	c4 = aS
	c5 = aT
	goto p
af:
	dy = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, T+bq, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[301]))) = bs
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		goto ag
	}
	aE = 0
	aF = 1
	if 1073741823 < ai {
		b = aE
		c = aF
		goto a
	}
	bt = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt == 0 {
		c4 = aE
		c5 = aF
		goto p
	}
	b = aE
	c = aF
	goto a
ac:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx+1015396+af+88))) = ah
	bq = aC + bm
	br = aD + 1
	if br != 44 {
		af = af + 4
		aC = bq
		aD = br
		goto ab
	}
	goto af
ag:
	if 1073741823 < ai {
		goto q
	}
	bu = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aG = 88
ah:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+1015396+aG)))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		goto h
	}
	bv = aG + 4
	if bv != 268 {
		aG = bv
		goto ah
	}
	dC = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	bw = 1
	V = m.Env.PyTuple_Pack(m, bw, d)
	a = m.M
	if V == 0 {
		goto ai
	}
	bx = m.G1
	by = Fn7024(m, 0, bx+871696, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[302]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		bB = by
		goto aj
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[302])))
	bB = dE
aj:
	if bB != 0 {
		goto al
	}
ai:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		b = 1
		c = bw
		goto a
	}
al:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG != 0 {
		goto d
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[303])))
	if dI == 0 {
		goto am
	}
	aH = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[294])))
	dK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[304])))
	dL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[305])))
	dM = m.Env.PyObject_SetAttr(m, dJ, dK, dL)
	a = m.M
	if dM < 0 {
		goto d
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto d
	}
	dN = m.G1
	dO = m.Env.PyDict_GetItemString(m, aI, dN+42854)
	a = m.M
	if dO != 0 {
		goto an
	}
	bC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[294])))
	dQ = m.Env.PyDict_SetItemString(m, aI, bC+42854, dP)
	a = m.M
	if dQ < 0 {
		goto d
	}
an:
	s = m.G1
	aJ = m.G16
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[309]))) = s + 1015656
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310]))) = s + 1015624
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[311]))) = s + 1015620
	dR = Fn7025(m)
	a = m.M
	if dR < 0 {
		goto d
	}
	dS = Fn7026(m)
	a = m.M
	if dS < 0 {
		goto d
	}
	bD = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dT
	K = 1
	dU = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[313])))
	A = Fn7027(m, dU, d+48, K)
	a = m.M
	if A != 0 {
		goto ao
	}
	b = K
	c = 3
	goto a
d:
	c1 = 1
	b = c1
	c = c1
	goto a
ao:
	bE = 3
	dV = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[312])))
	L = Fn7028(m, A, bF)
	a = m.M
	if L == 0 {
		an = bE
		ao = A
		goto f
	}
	bG = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[295])))
	dY = m.Env.PyDict_SetItem(m, dX, bF, L)
	a = m.M
	if bG <= dY {
		goto ap
	}
	j = bE
	h = A
	k = bG
	l = L
	n = 0
b:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if l == 0 {
		X = j
		Y = k
		Z = n
		goto i
	}
	t = j
	u = k
	v = l
	w = n
e:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		X = t
		Y = u
		Z = w
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		X = t
		Y = u
		Z = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	X = t
	Y = u
	Z = w
i:
	if Z == 0 {
		H = X
		I = Y
		goto j
	}
	E = X
	F = Y
	G = Z
g:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		H = E
		I = F
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		H = E
		I = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = E
	I = F
j:
	if I == 0 {
		b = K
		c = H
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		b = K
		c = H
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		b = K
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = K
	c = H
	goto a
k:
	cS = 0
	j = aP
	h = aQ
	k = aR
	l = cS
	n = cS
	goto b
f:
	aP = an
	aQ = ao
	aR = 0
	goto k
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	bL = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[315])))
	B = Fn7027(m, d0, d+48, 1)
	a = m.M
	if B == 0 {
		b = 1
		c = 5
		goto a
	}
	bM = 5
	d1 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[314])))
	N = Fn7028(m, B, bN)
	a = m.M
	if N == 0 {
		an = bM
		ao = B
		goto f
	}
	bO = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[295])))
	d4 = m.Env.PyDict_SetItem(m, d3, bN, N)
	a = m.M
	if !(bO <= d4) {
		j = bM
		h = B
		k = bO
		l = N
		n = 0
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bT = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fj
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[317])))
	r = Fn7027(m, d5, d+48, 2)
	a = m.M
	if r == 0 {
		b = 1
		c = 6
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[318])))
	aj = 6
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[316])))
	O = Fn7028(m, r, bW)
	a = m.M
	if O == 0 {
		an = aj
		ao = r
		goto f
	}
	bX = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[295])))
	d8 = m.Env.PyDict_SetItem(m, d7, bW, O)
	a = m.M
	if !(bX <= d8) {
		j = aj
		h = r
		k = bX
		l = O
		n = 0
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = Fn7028(m, r, bV)
	a = m.M
	if P == 0 {
		an = aj
		ao = r
		goto f
	}
	b0 = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[295])))
	eb = m.Env.PyDict_SetItem(m, ea, bV, P)
	a = m.M
	if !(b0 <= eb) {
		j = aj
		h = r
		k = b0
		l = P
		n = 0
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	b5 = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ec
	Q = Fn7029(m, d+48, 3)
	a = m.M
	if Q == 0 {
		b = 1
		c = 8
		goto a
	}
	aK = 0
	b6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[295])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[321])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, Q)
	a = m.M
	if !(aK <= ef) {
		aP = 8
		aQ = Q
		aR = aK
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[314])))
	x = Fn7030(m, eh)
	a = m.M
	if x == 0 {
		b = 1
		c = 14
		goto a
	}
	ei = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[322])))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ca == 0 {
		goto aq
	}
	ek = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, x, b9)
	a = m.M
	C = ek
ar:
	if C != 0 {
		goto as
	}
	aP = 14
	aQ = x
	aR = aK
	goto k
aq:
	el = m.Env.PyObject_GetAttr(m, x, b9)
	a = m.M
	C = el
	goto ar
as:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aL = 0
	cd = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[295])))
	en = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[322])))
	eo = m.Env.PyDict_SetItem(m, em, en, C)
	a = m.M
	if !(aL <= eo) {
		t = 14
		u = 0
		v = C
		w = aL
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[312])))
	R = Fn7030(m, eq)
	a = m.M
	if R == 0 {
		b = 1
		c = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = R
	e = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if e == 0 {
		t = 17
		u = 0
		v = R
		w = aL
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
at:
	ak = 17
	f = Fn7031(m, e)
	a = m.M
	if f == 0 {
		cj = 0
		j = ak
		h = e
		k = cj
		l = e
		n = cj
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	i = Fn7032(m, f)
	a = m.M
	if i == 0 {
		cm = 0
		j = ak
		h = e
		k = cm
		l = cm
		n = f
		goto b
	}
	aM = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[319])))
	er = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[323])))
	es = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[324])))
	g = Fn7033(m, i, f, cn, cn, er, es)
	a = m.M
	if g == 0 {
		j = ak
		h = e
		k = 0
		l = i
		n = f
		goto b
	}
	if f == e {
		goto au
	}
	et = m.G1
	eu = m.Env.PyDict_SetItemString(m, g, et+96764, e)
	a = m.M
	if eu < 0 {
		j = ak
		h = e
		k = g
		l = i
		n = f
		goto b
	}
au:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		t = 17
		u = g
		v = i
		w = f
		goto e
	}
	aN = 17
	cq = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[325])))
	ew = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[326])))
	ex = m.Env.PyDict_SetItem(m, q, ev, ew)
	a = m.M
	if ex < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cr = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[327])))
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[328])))
	eA = m.Env.PyDict_SetItem(m, q, ey, ez)
	a = m.M
	if eA < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = m.G16
	eD = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[329])))
	if eB != eC {
		goto av
	}
	eE = m.Env.PyDict_SetItem(m, g, cs, q)
	a = m.M
	ct = eE
aw:
	if ct < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[319])))
	D = Fn7034(m, i, eH, f, g)
	a = m.M
	if D != 0 {
		goto ax
	}
	t = 17
	u = g
	v = i
	w = f
	goto e
av:
	eF = m.Env.PyObject_SetItem(m, g, cs, q)
	a = m.M
	ct = eF
	goto aw
ax:
	eI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[295])))
	eK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[319])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, D)
	a = m.M
	if !(0 <= eL) {
		j = 17
		h = D
		k = g
		l = i
		n = f
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto G
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto H
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto I
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto J
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 32
		goto a
	}
	cF = 0
	al = 32
	cG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[330])))
	eN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[316])))
	eO = m.Env.PyDict_SetItem(m, o, eM, eN)
	a = m.M
	if eO < cF {
		E = al
		F = cF
		G = o
		goto g
	}
	cH = 0
	cI = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[331])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[332])))
	eR = m.Env.PyDict_SetItem(m, o, eP, eQ)
	a = m.M
	if eR < cH {
		E = al
		F = cH
		G = o
		goto g
	}
	aO = 0
	cJ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[333])))
	eT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[319])))
	eU = m.Env.PyDict_SetItem(m, o, eS, eT)
	a = m.M
	if eU < aO {
		E = al
		F = aO
		G = o
		goto g
	}
	am = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[320])))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[323])))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[295])))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[334])))
	y = Fn7035(m, eV, eW, eX, eY)
	a = m.M
	if y == 0 {
		E = al
		F = aO
		G = o
		goto g
	}
	eZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = o
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	if W == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	cK = 0
	cL = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[295])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[320])))
	e2 = m.Env.PyDict_SetItem(m, e0, e1, y)
	a = m.M
	if !(cK <= e2) {
		t = 32
		u = 0
		v = y
		w = cK
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto d
	}
	cO = 0
	cP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[295])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[335])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, S)
	a = m.M
	if !(cO <= e5) {
		t = 1
		u = 0
		v = S
		w = cO
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
P:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd != 0 {
		goto c
	}
	fe = m.G1
	ff = m.G3
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+42849)
	a = m.M
	goto c
R:
	da = 0
	goto S
}
func Fn7649(m *base.Module, l0 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[336])))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[337])))
	if bL < 1 {
		goto w
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if eh != 16 {
		goto w
	}
	bM = m.G1
	bN = bL + -1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[337]))) = bN
	aa = *(*int32)(unsafe.Add(a, uint32(bM+1019092+bN<<2)+1504))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 49355
	el = m.G11
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, bW+62705, b)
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
	Fn7487(m, d6+9651, i, d6+1676)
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
	bc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[338])))
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b7 {
		b8 = bc
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b7 + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[338])))
	b8 = ez
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	b9 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[339])))
	bd = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[340])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[341])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 61979
		et = m.G11
		eu = *(*int32)(unsafe.Add(a, uint32(et)))
		ev = m.Env.PyErr_Format(m, eu, b3+62705, b+16)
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
	cc = Fn7494(m, bd)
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
	o = Fn7484(m, ac, cl, cm)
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
	Fn7470(m, B)
	a = m.M
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[342])))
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
	fu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[339])))
	bx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[343])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[339])))
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[343])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[344])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[345])))
	eR = m.Env.PyDict_SetItem(m, t, eP, eQ)
	a = m.M
	if eR < bh {
		bF = t
		bG = cx
		bH = bh
		goto p
	}
	ad = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[346])))
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[347])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[339])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[348])))
	v = Fn7482(m, ad+879944, eS, c, eT, eU, eV)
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
	cE = Fn7494(m, bi)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[343])))
	A = Fn7483(m, e2)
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
	Fn7470(m, aJ)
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
	m.Env.PyErr_SetString(m, ff, fd+48711)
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
	cY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[349])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK + 14066
		e4 = m.G4
		e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
		e6 = m.Env.PyErr_Format(m, e5, cK+125025, b+32)
		a = m.M
		e7 = m.G5
		bj = e7
		goto U
	}
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[350])))
	f = Fn7652(m, A, e9, b+88, b+84)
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
	fn = Fn7596(m)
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
	c6 = Fn7494(m, bx)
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
		fB = Fn7650(m, p, d)
		a = m.M
		O = fB
		goto P
	}
a0:
	fC = Fn7651(m, p, d)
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[351])))
	n = Fn7483(m, fG)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj + 61979
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, dj+62705, b+48)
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[352])))
	q = f1
a3:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dm + 1
a4:
	bA = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[355])))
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
	dv = Fn7595(m, b+64, 5, dn, du)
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
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[356])))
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
	ak = Fn7653(m, b+60, f7)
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
	ao = Fn7484(m, D, aL, aM)
	a = m.M
	Fn7470(m, an)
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
	Fn7520(m, ao, bE, bE, bE)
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
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, cj, b, d, ck, c, g, r, s, aS, cl, cm, cn, t, aT, co int32
	var u, aU, cp, v, aV, cq, w, aW, cr, x, aX, cs, y, aY, ct, z int32
	var aZ, cu, A, a0, cv, B, a1, cw, C, a2, cx, D, a3, cy, E, a4 int32
	var cz, F, a5, cA, G, a6, cB, H, a7, cC, I, a8, cD, J, a9, cE int32
	var K, ba, cF, L, bb, cG, N, bc, cH, O, bd, cI, P, be, cJ, Q int32
	var bf, cK, R, bg, cL, S, bh, cM, T, bi, cN, U, bj, cO, V, bk int32
	var cP, W, bl, cQ, X, bm, cR, Y, bn, cS, Z, bo, cT, aa, bp, cU int32
	var ab, bq, cV, ac, br, cW, ad, bs, bt, h, bu, ae, cX, i, cY, cZ int32
	var c0, j, bv, c1, af, bw, c2, ag, bx, c3, ah, by, c4, ai, bz, c5 int32
	var aj, bA, c6, ak, bB, c7, al, bC, c8, am, bD, c9, an, bE, da, ao int32
	var bF, db, ap, bG, dc, aq, bH, dd, ar, bI, de, as, bJ, df, at, bK int32
	var dg, au, bL, dh, av, bM, di, aw, bN, dj, ax, bO, dk, ay, bP, dl int32
	var az, bQ, dm, aA, bR, dn, aB, bS, do, aC, bT, dp, aD, bU, dq, aE int32
	var bV, dr, aF, bW, ds, aG, bX, dt, aH, bY, du, aI, bZ, dv, aJ, b0 int32
	var dw, aK, b1, dx, aL, b2, dy, aM, b3, dz, aN, b4, dA, aO, b5, b6 int32
	var k, b7, l, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, aP, aQ, n, b8, b9, ca, cb, cc int32
	var o, ec, ed, ee, p, aR, q, cd, ce, cf, cg, ch, ci, e int32
	_, _ = c0, ee
	f = 0
	cj = m.G0
	b = cj - 384
	m.G0 = b
	base.MemoryFill(m, b+224, f, int32(152))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == f {
		e = f
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+892736, int32(156))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < g {
		p = g
		goto c
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, o+124861, b)
	a = m.M
	p = 0
c:
	aR = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+224+aR)))
	if q == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	cf = aR + 4
	if cf != 152 {
		aR = cf
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ci = m.G1
	Fn8325(m, ci+91896, 220, ci+2515)
	a = m.M
	e = f
a:
	m.G0 = b + 384
	return e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aP = Fn8452(m, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, l, d)
	a = m.M
	aQ = 0
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+224+aQ)))
	if n == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	ca = aQ + 4
	if ca != 152 {
		aQ = ca
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		e = aP
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		e = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aP
	goto a
f:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv < 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = af
p:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c2 != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
q:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c3 != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c4 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ai
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c5 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c6 != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c7 != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c8 != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = am
C:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = an
E:
	da = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if da != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
G:
	db = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if db != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
I:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dc != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
K:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dd != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ar
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if de != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
O:
	df = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if df != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = at
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dg != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = au
S:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dh != 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = av
U:
	di = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if di != 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aw
W:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dj != 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bO + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dk != 0 {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dl != 0 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = az
ac:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dm != 0 {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dn != 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aB
ag:
	do = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if do != 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aC
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dp != 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dq != 0 {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
am:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr != 0 {
		goto ao
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aF
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ds != 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aG
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dt != 0 {
		goto as
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aH
as:
	du = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if du != 0 {
		goto au
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aI
au:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if dv != 0 {
		goto aw
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if dw != 0 {
		goto ay
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aK
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if dx != 0 {
		goto aA
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aL
aA:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dy != 0 {
		goto aC
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aM
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dz != 0 {
		goto aE
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = aN
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dA != 0 {
		goto aG
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aO
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if b6 != 0 {
		l = b6
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = k
	l = k
	goto b
g:
	cl = m.G1
	cm = Fn8451(m, l3, l1+l2<<2, b+64, d, b+224, l2, r, cl+94045, 1)
	a = m.M
	if cm < 0 {
		p = g
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto aJ
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto aL
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = u
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto aN
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v
aN:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto aP
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aR
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto aT
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto aV
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = z
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto aX
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = A
aX:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cv != 0 {
		goto aZ
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cw != 0 {
		goto a1
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cx != 0 {
		goto a3
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = D
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cy != 0 {
		goto a5
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = E
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cz != 0 {
		goto a7
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = F
a7:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cA != 0 {
		goto a9
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cB != 0 {
		goto bb
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = H
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cC != 0 {
		goto bd
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = I
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cD != 0 {
		goto bf
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = J
bf:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cE != 0 {
		goto bh
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K
bh:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cF != 0 {
		goto bj
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
bj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cG != 0 {
		goto bl
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bc + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cH != 0 {
		goto bn
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cI != 0 {
		goto bp
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cJ != 0 {
		goto br
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Q
br:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cK != 0 {
		goto bt
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cL != 0 {
		goto bv
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = S
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cM != 0 {
		goto bx
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
bx:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cN != 0 {
		goto bz
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cO != 0 {
		goto bB
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = V
bB:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if cP != 0 {
		goto bD
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = W
bD:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cQ != 0 {
		goto bF
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = X
bF:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if cR != 0 {
		goto bH
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = Y
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cS != 0 {
		goto bJ
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Z
bJ:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cT != 0 {
		goto bL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aa
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cU != 0 {
		goto bN
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ab
bN:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cV != 0 {
		goto bP
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+144))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ac
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cW != 0 {
		goto bR
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ad
bR:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bt != 0 {
		ae = bt
		goto bT
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bu + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h
	ae = h
bT:
	if l2 != 0 {
		l = ae
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cX != 0 {
		l = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, i+124861, b+32)
	a = m.M
	p = g
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c1 != 0 {
		goto p
	}
	goto i
	goto i
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, cp+893168, int32(144))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	dJ = m.G15
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, i+124861, b)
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
	Fn8325(m, cm+70593, 1082, cm+2515)
	a = m.M
	cn = 0
m:
	m.G0 = b + 352
	return cn
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, k+124861, b+32)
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
	cu = Fn8453(m, aV, b+64, p, b+348, ct+70634)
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
	cx = Fn8455(m, l3, b+64, b+208, l2, g, cw+70634, 1)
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
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+64, cn+893168, int32(144))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	dN = m.G15
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, i+124861, b)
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
	Fn8325(m, ck+70593, 1162, ck+2515)
	a = m.M
	cl = 0
m:
	m.G0 = b + 352
	return cl
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, k+124861, b+32)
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
	cs = Fn8453(m, aT, b+64, p, b+348, cr+70634)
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
	cv = Fn8455(m, l3, b+64, b+208, l2, g, cu+70634, 1)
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
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	db = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	el = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[358])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 77892
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad + 27635
	de = m.G15
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, ad+124861, b+16)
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
	Fn8765(m, c9+77852, 1876, c9+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 77892
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27635
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, as+124861, b+48)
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
	Fn8765(m, cS+77852, U, cS+3787)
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
	di = Fn8903(m, l3, aU, b+88, b+80, l2, ac, dh+77892)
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
	dd = Fn8903(m, l3, aU, b+88, b+80, l2, ac, dc+77892)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[359])))
	if a4 == do {
		goto as
	}
	dq = m.G35
	if a4 != dq {
		goto at
	}
as:
	dr = Fn8924(m, f, a5)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a6 + 20102
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, a6+125025, b)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[360])))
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
	dD = Fn8923(m, D, bh, b+108, b+100, b+104, bi)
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
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[361])))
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
	v = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[362])))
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
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[363])))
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
	Fn8733(m, s)
	a = m.M
	Fn8733(m, r)
	a = m.M
	dR = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[364])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[365])))
	bO = Fn8929(m, w, dW)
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
	dX = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[367])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[368])))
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
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[369])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[367])))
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
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[370])))
	y = Fn8801(m, x, d9)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[371])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[372])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[373])))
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
func Fn10209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eG = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[374])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 71248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 125320
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ag+124861, b+32)
	a = m.M
c:
	aY = m.G1
	Fn10060(m, aY+71204, 176, aY+1596)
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
	Fn10060(m, cT+71204, ab, cT+1596)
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
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[377])))
	at = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[378])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[379])))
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
	Fn10060(m, cN+71204, ao, cN+1596)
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
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[375])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[376])))
	if aO < 1 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if c7 != 12 {
		goto F
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[376]))) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(aP+1049380+aQ<<2)+1456))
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
	c3 = Fn10181(m, l3, l1+l2<<2, b+96, b+84, l2, ar, c2+71248)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 71248
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 125320
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, ad+124861, b+64)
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
	a3 = Fn10063(m, at)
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
	Fn10060(m, cS+71204, F, cS+1596)
	a = m.M
	t = e
	l = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	z = Fn10059(m, T, cd, ce)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[382])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[383])))
	if bO < 1 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ei != 36 {
		goto M
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[383]))) = bQ
	w = *(*int32)(unsafe.Add(a, uint32(bP+1049380+bQ<<2)+1492))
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
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[384])))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[385])))
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[386])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[387])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[388])))
	R = Fn10191(m, em, el+5561, en, x, eo, ep, eq)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[380])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[381])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[389])))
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
	dR = m.Env.PyErr_Format(m, dQ, dO+125165, b)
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
	ef = m.Env.PyErr_Format(m, ee, ec+125165, b+16)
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
	Fn10060(m, b1+34651, al, b1+1596)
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
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[390])))
	A = m.Env.PyUnicode_Join(m, ev, s)
	a = m.M
	if A != 0 {
		goto aP
	}
	H = 188
h:
	cD = m.G1
	Fn10060(m, cD+71204, H, cD+1596)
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
	Fn10060(m, cJ+71204, 177, cJ+1596)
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
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[391])))
	i = Fn10053(m, ex)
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
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[392])))
	j = eA
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
aS:
	cn = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	eD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	V = Fn10200(m, b+96, 3, eD+121, co<<25>>31+int32(uint32(co)>>2)&7)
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
	X = Fn10059(m, W, cu, cv)
	a = m.M
	Fn10036(m, aF)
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
	Fn10095(m, X, cA, cA)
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
