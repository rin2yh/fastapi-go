//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p72"
	"unsafe"
)

func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aY, dc, aj, aZ, aA, a0, aB, a1, dd, de, aC, a2, aD, a3 int32
	var ak, df, dg, dh, di, dj, a4, aE, aF, a5, dk, a6, a7, aG, y, z int32
	var dl, dm, dn, do, a8, c, e, a9, dp, ba, dq, bb, dr, ds, h, aH int32
	var dt, du, dv, dw, bc, bd, be, bf, bg, bh, q, dx, bi, dy, bj, dz int32
	var dA, r, bk, bl, bm, bn, bo, bp, dB, bq, dC, br, dD, dE, n, bs int32
	var aI, dF, bt, aJ, bu, F, dG, bv, bw, bx, by, bz, bA, bB, d, dH int32
	var bC, dI, bD, dJ, dK, i, dL, dM, dN, dO, bE, bF, dP, dQ, dR, dS int32
	var dT, bG, bH, bI, bJ, dU, aK, dV, G, bK, bL, dW, dX, dY, bM, o int32
	var dZ, bN, d0, bO, d1, d2, k, bP, bQ, bR, d3, bS, d4, bT, d5, d6 int32
	var A, d7, d8, aL, aM, bU, bV, bW, bX, bY, B, H, bZ, b0, l, b1 int32
	var b2, b3, b4, b5, b6, d9, ea, eb, ec, b7, b8, b9, ca, cb, ed, ee int32
	var p, ef, cc, eg, cd, eh, ei, j, ce, cf, cg, ch, ej, ci, ek, cj int32
	var el, em, C, ck, cl, en, eo, D, cm, cn, co, cp, ep, eq, aN, aO int32
	var cq, cr, cs, ct, cu, E, al, cv, er, s, cw, I, cx, cy, cz, cA int32
	var cB, cC, aP, cD, cE, cF, cG, cH, cI, cJ, cK, cL, am, an, ao, ap int32
	var cM, J, t, K, L, cN, cO, aQ, aR, aS, aT, aU, aV, N, O, P int32
	var Q, R, S, cP, cQ, T, U, V, W, X, Y, Z, aa, ab, ac, cR int32
	var cS, ad, ae, af, ag, aq, ar, as, at, cT, cU, u, v, w, cV, cW int32
	var cX, cY, cZ, f, g, c0, es, aW, au, aX, c1, x, av, c2, c3, aw int32
	var c4, c5, ah, ax, et, eu, ev, ay, c6, c7, az, c8, c9, da, ai int32
	var ew int64
	_, _, _ = dh, dT, ev
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	ew = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	if l3 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto q
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto r
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 18628
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ak+88888, b+16)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	da = m.G1
	Fn363(m, da+44296, 433, da+1587)
	a = m.M
	ai = 0
e:
	m.G0 = b + 96
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 18628
	et = m.G13
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ax+88888, b+48)
	a = m.M
	goto c
aa:
	ah = y + 2
	goto b
ab:
	ah = y + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
ac:
	dp = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bb == 0 {
		goto ad
	}
	dr = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dr
ae:
	aH = 435
	if h == 0 {
		f = e
		g = aH
		goto a
	}
	dt = m.G11
	if h == dt {
		goto s
	}
	du = m.G12
	if h == du {
		goto s
	}
	dv = m.G5
	if h != dv {
		goto af
	}
s:
	dw = m.G11
	be = base.B2i32(h == dw)
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if be == 0 {
		d = e
		goto j
	}
	bh = m.Env.PyObject_Size(m, e)
	a = m.M
	if bh == -1 {
		f = e
		g = aH
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, bh)
	a = m.M
	if q == 0 {
		f = e
		g = aH
		goto a
	}
	dx = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bj == 0 {
		goto ah
	}
	dz = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	r = dz
ai:
	bk = 435
	if r != 0 {
		goto aj
	}
	J = 0
	t = q
	K = e
	L = bk
g:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aQ = J
	aR = K
	aS = 0
	aT = 0
	aU = L
ak:
	aV = 0
	if aQ == aV {
		T = aV
		U = aR
		V = aS
		W = aT
		X = aU
		goto k
	}
	N = aV
	O = aQ
	P = aR
	Q = aS
	R = aT
	S = aU
v:
	cP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cP {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cQ
	if cQ != 0 {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = N
	U = P
	V = Q
	W = R
	X = S
k:
	if V == 0 {
		ad = T
		ae = U
		af = W
		ag = X
		goto l
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
w:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ad = Y
	ae = Z
	af = ab
	ag = ac
l:
	if af == 0 {
		u = ad
		v = ae
		w = ag
		goto m
	}
	aq = ad
	ar = ae
	as = af
	at = ag
al:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		u = aq
		v = ar
		w = at
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cU
	if cU != 0 {
		u = aq
		v = ar
		w = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	u = aq
	v = ar
	w = at
m:
	if u == 0 {
		f = v
		g = w
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		f = v
		g = w
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		f = v
		g = w
		goto a
	}
	cX = u
	cY = v
	cZ = w
am:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	f = cY
	g = cZ
a:
	c0 = m.G1
	Fn363(m, c0+44296, g, c0+1587)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = es
	au = 0
	aX = f
an:
	if 1073741823 < aW {
		x = au
		goto n
	}
	c1 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1
	if c1 != 0 {
		x = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	x = au
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ai = x
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c4 {
		ai = x
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5
	if c5 != 0 {
		ai = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = x
	goto e
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ao
	}
	aE = l2
	aF = b + 72 + l2<<2
	a5 = a4
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dk == 0 {
		ah = aE
		goto b
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ap
	}
	aG = a6
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = aG
	z = b + 72 + aG<<2
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if dl == 0 {
		ah = y
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dm != 0 {
		goto ar
	}
	ah = y + 1
	goto b
X:
	di = m.G1
	dj = Fn574(m, l3, aZ, b+80, b+72, l2, aj, di+44600)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto x
q:
	if l2 != 2 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto f
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	dd = m.G1
	de = Fn574(m, l3, aZ, b+80, b+72, l2, aj, dd+44600)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto r
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if do == 0 {
		goto ab
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto aq
	}
	goto f
ad:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = ds
	goto ae
af:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ag
	}
	J = bc
	t = h
	K = e
	L = 435
	goto g
h:
	cM = 0
	N = cM
	O = am
	P = an
	Q = cM
	R = ao
	S = ap
	goto v
y:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bG == 0 {
		goto A
	}
	bJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[3])))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
	dV = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aK, dV)
	a = m.M
	if G == 0 {
		goto aw
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		o = G
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bK + 1
	o = G
B:
	dZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[5])))
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bO == 0 {
		goto ax
	}
	d1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, o, bN)
	a = m.M
	k = d1
ay:
	if k != 0 {
		goto az
	}
	bP = 0
	Y = bP
	Z = d
	aa = o
	ab = bP
	ac = 439
	goto w
C:
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	dQ = m.G1
	dR = m.G13
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+52105, b)
	a = m.M
	am = n
	an = e
	ao = 0
	ap = 436
	goto h
j:
	dH = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[6])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bD == 0 {
		goto aA
	}
	dJ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	i = dJ
aB:
	if i != 0 {
		goto aC
	}
	f = d
	g = 438
	goto a
ah:
	dA = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	r = dA
	goto ai
aj:
	bl = Fn611(m, q, r)
	a = m.M
	if bl < 0 {
		J = r
		t = q
		K = e
		L = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bl == 0 {
		d = e
		goto j
	}
	dB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if br == 0 {
		goto aD
	}
	dD = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	n = dD
aE:
	if n != 0 {
		goto aF
	}
	f = e
	g = 436
	goto a
aD:
	dE = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	n = dE
	goto aE
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if aI == 0 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dF == 0 {
		goto C
	}
	bt = 436
	aJ = 0
	bu = m.G5
	F = m.Env.PySlice_New(m, bu, n, bu)
	a = m.M
	if F == aJ {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bv = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if bv == 0 {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	d = bv
	goto j
aA:
	dK = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	i = dK
	goto aB
aC:
	dL = m.G11
	if i == dL {
		goto I
	}
	dM = m.G12
	if i == dM {
		goto I
	}
	dN = m.G5
	if i != dN {
		goto aG
	}
I:
	dO = m.G11
	bG = base.B2i32(i == dO)
	goto y
aG:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE <= bF {
		bG = bF
		goto y
	}
	J = bE
	t = i
	K = d
	L = 438
	goto g
A:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if cK <= 1073741823 {
		goto aH
	}
	x = d
	goto n
aw:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto J
	}
	dW = m.G15
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bL, dX)
	a = m.M
	if dY != 0 {
		goto aI
	}
	f = d
	g = 439
	goto a
J:
	bM = Fn366(m, aK)
	a = m.M
	if bM != 0 {
		o = bM
		goto B
	}
	f = d
	g = 439
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ax:
	d2 = m.Env.PyObject_GetAttr(m, o, bN)
	a = m.M
	k = d2
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	d3 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[6])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bT == 0 {
		goto aJ
	}
	d5 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	A = d5
aK:
	if A != 0 {
		goto aL
	}
	aq = 0
	ar = d
	as = k
	at = 439
	goto al
aJ:
	d6 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	A = d6
	goto aK
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G28
	if d7 == d8 {
		goto aM
	}
	bY = b + 84
	B = 0
	H = k
	bZ = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	b0 = 0
	l = Fn352(m, H, bY, bZ, b0)
	a = m.M
	if B == b0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if l != 0 {
		goto aO
	}
	f = d
	g = 439
	goto a
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bY = b + 80
	B = aM
	H = aL
	bZ = 3
	goto aN
aO:
	d9 = m.G11
	if l == d9 {
		goto O
	}
	ea = m.G12
	if l == ea {
		goto O
	}
	eb = m.G5
	if l != eb {
		goto aR
	}
O:
	ec = m.G11
	b9 = base.B2i32(l == ec)
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if b9 != 0 {
		goto A
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[7])))
	p = Fn350(m, ee)
	a = m.M
	if p != 0 {
		goto aT
	}
	f = d
	g = 440
	goto a
aR:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b7 <= b8 {
		b9 = b8
		goto aS
	}
	J = b7
	t = l
	K = d
	L = 439
	goto g
aT:
	ef = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[8])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if cd == 0 {
		goto aU
	}
	eh = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, p, cc)
	a = m.M
	j = eh
aV:
	if j != 0 {
		goto aW
	}
	ce = 0
	Y = ce
	Z = d
	aa = p
	ab = ce
	ac = 440
	goto w
aU:
	ei = m.Env.PyObject_GetAttr(m, p, cc)
	a = m.M
	j = ei
	goto aV
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aX:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[6])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto aY
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	C = el
aZ:
	ck = 440
	if C != 0 {
		goto a0
	}
	cl = 0
	N = c
	O = j
	P = d
	Q = cl
	R = cl
	S = ck
	goto v
aY:
	em = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	C = em
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	D = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if D == 0 {
		am = j
		an = d
		ao = 0
		ap = ck
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G28
	if ep == eq {
		goto a1
	}
	cu = b + 84
	E = j
	al = 0
	cv = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	er = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[10])))
	if s == 0 {
		cD = E
		cE = D
		cF = al
		goto a3
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + 1
a4:
	I = m.Env.PyObject_Vectorcall(m, E, cu, cv, s)
	a = m.M
	Fn315(m, al)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if I != 0 {
		goto a5
	}
	aP = 0
	cD = aP
	cE = aP
	cF = aP
a3:
	aQ = cD
	aR = d
	aS = cE
	aT = cF
	aU = 440
	goto ak
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cq {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cq + 1
a6:
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cu = b + 80
	E = aN
	al = aO
	cv = 1
	goto a2
a5:
	cG = 0
	Fn404(m, I, cG, cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(cH <= 1073741823) {
		f = d
		g = 440
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	cJ = 440
	if cI != 0 {
		f = d
		g = cJ
		goto a
	}
	cX = I
	cY = d
	cZ = cJ
	goto am
aH:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	aW = cL
	au = d
	aX = d
	goto an
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 24529
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 18628
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+88888, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn363(m, dc+24496, 503, dc+1587)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 24529
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 18628
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+88888, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn574(m, l3, a0, b+56, b+72, l2, ae, dk+24529)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn574(m, l3, a0, b+56, b+72, l2, ae, df+24529)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn363(m, c2+24496, f, c2+1587)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 508
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 512
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 512
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[13])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G28
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn352(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 509
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn366(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 511
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 511
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[15])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 514
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 514
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn619(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	l = Fn350(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 512
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[16])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 512
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 512
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G28
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[17])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn315(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 512
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn404(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 512
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[17])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn611(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	n = Fn350(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 515
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 515
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[15])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 515
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G28
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[17])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 515
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn404(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 515
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn315(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 515
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 24469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 18628
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+88888, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn363(m, dc+24430, 545, dc+1587)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 24469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 18628
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+88888, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn574(m, l3, a0, b+56, b+72, l2, ae, dk+24469)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn574(m, l3, a0, b+56, b+72, l2, ae, df+24469)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn363(m, c2+24430, f, c2+1587)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 550
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 554
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 554
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G28
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn352(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 551
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn366(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 553
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 553
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[15])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 556
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 556
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn619(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	l = Fn350(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 554
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[20])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 554
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 554
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G28
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[17])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn315(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 554
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn404(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 554
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[17])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn611(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	n = Fn350(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 557
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[21])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 557
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[15])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 557
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G28
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[17])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 557
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn404(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 557
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn315(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 557
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 24408
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 18628
	dh = m.G13
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+88888, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn363(m, dc+24374, 598, dc+1587)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 24408
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 18628
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+88888, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn574(m, l3, a0, b+56, b+72, l2, ae, dk+24408)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn574(m, l3, a0, b+56, b+72, l2, ae, df+24408)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn363(m, c2+24374, f, c2+1587)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 603
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 607
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 607
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[3])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[22])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G28
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn352(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 604
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn366(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 606
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 606
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[15])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 609
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 609
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn619(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	l = Fn350(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 607
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[23])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 607
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 607
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G28
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[17])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn315(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 607
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn404(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 607
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[17])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn611(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	n = Fn350(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 610
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[24])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 610
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[15])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 610
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G28
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[17])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 610
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn404(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 610
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn315(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 610
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn2473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ce, b, at, G, au, V, av, W, aw, X, ax, cf, cg, Y, ay int32
	var Z, az, aa, aA, H, ch, ci, cj, ck, cl, aB, aC, ab, ac, cm, ad int32
	var ae, o, p, cn, co, cp, cq, aD, d, cr, aE, cs, ct, cu, aF, aG int32
	var aH, q, cv, aI, aJ, aK, I, aL, aM, aN, aO, cw, cx, cy, cz, aP int32
	var h, cA, cB, e, i, aQ, cC, cD, cE, af, cF, aR, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, t, j, aS, cS, cT, cU, aT, u int32
	var aU, aV, cV, cW, ag, ah, aW, aX, aY, aZ, v, a0, ai, a1, w, a2 int32
	var a3, a4, a5, a6, a7, a8, aj, a9, cX, cY, cZ, c0, ba, c1, ak, c2 int32
	var x, bb, bc, c3, c4, c5, bd, f, k, be, c6, c7, c8, bf, c9, da int32
	var y, bg, bh, db, dc, al, am, bi, bj, bk, bl, r, z, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, J, bw, bx, K, by, dd, de, df, dg int32
	var dh, di, dj, bz, an, dk, bA, ao, A, dl, dm, bB, bC, dn, g, bD int32
	var do, dp, dq, bE, bF, ap, dr, bG, ds, B, dt, C, bH, bI, du, dv int32
	var L, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, D, bS, bT, bU, bV, aq, N, ar, bW, bX, l, n int32
	var bY, bZ, c, b0, s, O, b1, b2, P, b3, b4, Q, b5, b6, E, R int32
	var dG, dH, dI, S, b7, b8, T, b9, ca, U, cb, cc, cd, F int32
	var dJ, dK int64
	_, _, _, _, _, _, _, _, _, _, _ = cj, cu, cy, cE, cZ, c8, df, dq, dA, dF, dI
	as = 0
	ce = m.G0
	b = ce - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	at = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	if l3 == as {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H + 59162
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H + 18628
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, H+88888, b+144)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if T == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if U == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cd = m.G1
	Fn2215(m, cd+59115, 1938, cd+741)
	a = m.M
	F = 0
e:
	m.G0 = b + 256
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if S == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = R + 59162
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R + 18628
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, R+88888, b+176)
	a = m.M
	goto c
S:
	E = p + 2
	goto b
T:
	E = p + 3
	goto b
U:
	E = l2 + ac
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cr != 0 {
		goto V
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 40665
	cs = m.G19
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, aE+48262, b)
	a = m.M
	c = 1940
a:
	b0 = m.G1
	Fn2215(m, b0+59115, c, b0+741)
	a = m.M
	s = 0
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if P == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Q == 0 {
		F = s
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		F = s
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = s
	goto e
t:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto W
	}
	ab = b + 232 + l2<<2
	ac = 0
X:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cm == 0 {
		goto U
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto X
	}
	ae = l2 + ad
W:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 232 + ae<<2
	p = ae
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if cn == 0 {
		E = p
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if co != 0 {
		goto Z
	}
	E = p + 1
	goto b
P:
	ck = m.G1
	cl = Fn2322(m, l3, au, b+208, b+232, l2, G, ck+59162)
	a = m.M
	if cl < 0 {
		goto c
	}
	goto t
p:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aa
	goto f
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	cf = m.G1
	cg = Fn2322(m, l3, au, b+208, b+232, l2, G, cf+59162)
	a = m.M
	if cg < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	goto q
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = V
	goto r
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cp == 0 {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cq == 0 {
		goto T
	}
	aD = p + 4
	if aD != 3 {
		o = o + 16
		p = aD
		goto Y
	}
	goto f
V:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = Fn2414(m, aG, aH)
	a = m.M
	if q == 0 {
		c = 1940
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = Fn2336(m, cv, q, 1)
	a = m.M
	if aI != 0 {
		goto ag
	}
	aq = 1940
	N = q
	ar = 0
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if ar == 0 {
		c = aq
		goto a
	}
	l = aq
	n = ar
g:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		c = l
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = l
	goto a
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	if I == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aN == 0 {
		aO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 40661
		cw = m.G19
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		cy = m.Env.PyErr_Format(m, cx, aO+48262, b+16)
		a = m.M
		c = 1941
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = Fn2384(m, cz, aN)
	a = m.M
	if !(0 <= aP) {
		c = 1941
		goto a
	}
	if aP == 0 {
		goto ai
	}
	h = 1942
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[27])))
	e = Fn2197(m, cB)
	a = m.M
	if e == 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ + 40661
	cC = m.G19
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, aQ+48262, b+128)
	a = m.M
ak:
	D = 0
al:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if D == 0 {
		c = h
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		c = h
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = h
	goto a
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj != 0 {
		goto am
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 40378
	cX = m.G19
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a9+48262, b+32)
	a = m.M
	c = 1943
	goto a
aj:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G10
	if af != cF {
		goto an
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		j = i
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	t = cG
m:
	if t == 0 {
		goto ak
	}
	j = t
ao:
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Fn2363(m, b+208, 3, cU+38, aT<<25>>31+int32(uint32(aT)>>2)&7)
	a = m.M
	if u == 0 {
		D = j
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G28
	if cV == cW {
		goto ap
	}
	v = e
	a0 = b + 252
	ai = 0
	a1 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	w = Fn2205(m, v, a0, a1, 0)
	a = m.M
	Fn2183(m, ai)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		c = h
		goto a
	}
	a6 = 0
	Fn2252(m, w, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = h
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = h
	goto a
an:
	cH = m.G26
	if af == cH {
		cI = m.G26
		cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
		cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cK
		goto m
	}
	cL = m.G27
	if af == cL {
		cM = m.G27
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cO
		goto m
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	cR = m.Env.PyObject_Format(m, i, cQ)
	a = m.M
	t = cR
	goto m
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX + 1
as:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	v = ag
	a0 = b + 248
	ai = ah
	a1 = 2
	goto aq
am:
	c0 = m.G5
	if aj != c0 {
		g = aj
		goto B
	}
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[32])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if x == 0 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		f = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
	f = x
C:
	k = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if k != 0 {
		goto au
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 28139
	c6 = m.G19
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, be+48262, b+48)
	a = m.M
	l = 1944
	n = f
	goto g
D:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = m.G1
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+52105, b+112)
	a = m.M
	l = 1946
	n = g
	goto g
E:
	dw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = m.G1
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+31933, b+80)
	a = m.M
	c = 1945
	goto a
B:
	if g != 0 {
		goto av
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 40378
	do = m.G19
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, bD+48262, b+96)
	a = m.M
	c = 1946
	goto a
at:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 != 0 {
		goto aw
	}
	c = 1944
	goto a
F:
	bd = Fn2218(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto C
	}
	c = 1944
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
ax:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
	y = m.Env.PyBytes_Join(m, da, k)
	a = m.M
	if y == 0 {
		aq = 1944
		N = k
		ar = f
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	db = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dc = m.G28
	if db == dc {
		goto ay
	}
	r = 0
	z = f
	bm = b + 212
	bn = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	bo = 0
	bp = Fn2205(m, z, bm, bn, bo)
	a = m.M
	if r == bo {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bp != 0 {
		goto aA
	}
	c = 1944
	goto a
ay:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	r = am
	z = al
	bm = b + 208
	bn = 2
	goto az
aA:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	if J == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if K == 0 {
		by = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = by + 28139
		dd = m.G19
		de = *(*int32)(unsafe.Add(a, uint32(dd)))
		df = m.Env.PyErr_Format(m, de, by+48262, b+64)
		a = m.M
		c = 1945
		goto a
	}
	dg = m.G5
	if K == dg {
		dh = m.G1
		di = m.G13
		dj = *(*int32)(unsafe.Add(a, uint32(di)))
		m.Env.PyErr_SetString(m, dj, dh+51748)
		a = m.M
		c = 1945
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if an == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if dk == 0 {
		goto E
	}
	bA = 1945
	ao = m.G5
	A = m.Env.PySlice_New(m, ao, ao, ao)
	a = m.M
	if A == 0 {
		c = bA
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, K, A, 0)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if dm < 0 {
		c = bA
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = dn
	goto B
av:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if ap == 0 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if dr == 0 {
		goto D
	}
	bG = 1946
	ds = m.G5
	B = m.Env.PySlice_New(m, aH, aG, ds)
	a = m.M
	if B == 0 {
		l = bG
		n = g
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	C = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aF, B)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if C == 0 {
		l = bG
		n = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	L = m.Env.PyObject_VectorcallMethod(m, dv, b+208, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if L == 0 {
		c = 1946
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		s = bP
		goto s
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	s = bR
	goto s
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G27
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G27
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G26
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G26
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G26
	if q != J {
		goto b
	}
	K = Fn2893(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G10
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G27
	if s != Q {
		goto b
	}
	R = Fn2912(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G32
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G10
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G41
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G32
	if C == X {
		Y = Fn2932(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G41
	if C != Z {
		goto b
	}
	aa = Fn2933(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G41
	if D == ac {
		ad = Fn2934(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G32
	if D != ae {
		goto b
	}
	af = Fn2935(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G11
	if b == ag {
		goto e
	}
	ah = m.G12
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G11
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cW, b, cX, az, aA, aN, cY, aO, cZ, w, V, c0, c1, c2, W int32
	var aP, aB, X, c3, c4, e, aQ, c5, aR, c6, aS, c7, Y, c8, c9, da int32
	var aT, aU, db, x, aC, dc, y, aV, dd, de, c, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, Z, df, dg, d, a7, a8, dh, a9, di, ba int32
	var dj, dk, h, aD, l, bb, dl, dm, dn, bc, do, dp, dq, dr, bd, ds int32
	var be, aE, dt, du, bf, dv, dw, dx, dy, bg, aa, bh, bi, bj, bk, bl int32
	var bm, dz, bn, dA, bo, dB, dC, f, ab, g, bp, dD, dE, dF, dG, bq int32
	var br, dH, dI, dJ, D, bs, dK, dL, dM, dN, bt, dO, bu, aF, dP, dQ int32
	var bv, dR, dS, dT, dU, bw, ac, bx, by, bz, bA, bB, bC, dV, bD, dW int32
	var bE, dX, dY, o, ad, n, dZ, d0, d1, d2, bF, d3, d4, d5, bG, d6 int32
	var d7, d8, d9, ea, ae, bH, bI, bJ, bK, bL, bM, bN, eb, bO, ec, bP int32
	var ed, ee, z, ef, af, eg, eh, ei, A, bQ, ej, ek, ag, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, ah, el, em, en, B, b0, eo, ep, ai, b1 int32
	var b2, b3, b4, b5, aG, aH, aI, aJ, aK, aj, ak, al, am, an, b6, b7 int32
	var Q, R, S, T, b8, b9, ca, cb, cc, cd, ce, cf, eq, er, C, cg int32
	var ch, ci, cj, es, et, aL, ck, cl, ao, cm, i, j, k, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p, q, r, s, t, u, cw, cx, cy, cz int32
	var cA, cB, cC, cD, E, F, G, H, I, ap, aq, ar, as, at, cE, cF int32
	var au, av, aw, ax, cG, J, K, cH, cI, cJ, cK, L, N, O, P, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, v, ay, cT, cU, cV, U int32
	var eu int64
	_, _ = c2, da
	aM = 0
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cX = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == aM {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 14669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 89434
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Y+88888, b)
	a = m.M
c:
	cV = m.G1
	Fn2755(m, cV+14662, 1020, cV+1948)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		U = v
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		U = v
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		U = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	U = v
	goto g
i:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if L == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if P == 0 {
		v = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		v = O
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		v = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	v = O
	goto e
q:
	L = cI
	N = cJ
	O = 0
	P = cK
	goto i
d:
	cH = m.G1
	Fn2755(m, cH+14662, J, cH+1948)
	a = m.M
	cI = c
	cJ = d
	cK = K
	goto q
h:
	cG = m.G1
	Fn2755(m, cG+14662, ax, cG+1948)
	a = m.M
	cI = au
	cJ = av
	cK = aw
	goto q
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	au = ap
	av = aq
	aw = as
	ax = at
	goto h
f:
	if G == 0 {
		au = E
		av = F
		aw = H
		ax = I
		goto h
	}
	ap = E
	aq = F
	ar = G
	as = H
	at = I
	goto r
s:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = cy
	F = cA
	G = cB
	H = cC
	I = cD
	goto f
b:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cy = p
	cz = q
	cA = r
	cB = s
	cC = t
	cD = u
	goto s
t:
	cu = m.G1
	Fn2755(m, cu+14662, ct, cu+1948)
	a = m.M
	cv = 0
	L = cr
	N = cs
	O = cv
	P = cv
	goto i
V:
	cq = m.G1
	Fn2755(m, cq+14662, 1021, cq+1948)
	a = m.M
	v = X
	goto e
u:
	if x != 0 {
		goto W
	}
	aC = 0
	aj = aC
	ak = aC
	al = aC
	am = e
	an = 1023
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = aj
	R = ak
	S = al
	T = an
l:
	if R == 0 {
		cr = Q
		cs = S
		ct = T
		goto t
	}
	b8 = Q
	b9 = R
	ca = S
	cb = T
Y:
	cc = 0
	p = b8
	q = b9
	r = ca
	s = cc
	t = cc
	u = cb
	goto b
Z:
	db = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	x = db
	goto u
aa:
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	X = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	e = Fn2737(m, c4, X, X)
	a = m.M
	if e == X {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
ab:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[37])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto Z
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	x = c7
	goto u
n:
	if l2 != 1 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aB = W
	goto m
o:
	cY = m.G1
	aO = 0
	cZ = Fn2840(m, l3, l1+l2<<2, b+64, b+60, l2, az, cY+14669, aO)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ < aO {
		goto aa
	}
	if l2 != 0 {
		aB = w
		goto m
	}
	if w != 0 {
		aB = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 14669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 89434
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, V+88888, b+32)
	a = m.M
	goto c
T:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto o
a:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn <= 1073741823 {
		goto ae
	}
	E = c
	F = d
	G = j
	H = 0
	I = k
	goto f
af:
	i = z
	j = d
	k = 1034
	goto a
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if C != 0 {
		goto ai
	}
	J = 1043
	K = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dc = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[38])))
	if y != 0 {
		goto aj
	}
	a3 = x
	a4 = e
ak:
	a5 = 0
	aG = a5
	aH = a3
	aI = a5
	aJ = a4
	aK = 1022
al:
	if aJ == 0 {
		Q = aG
		R = aH
		S = aI
		T = aK
		goto l
	}
	aj = aG
	ak = aH
	al = aI
	am = aJ
	an = aK
	goto X
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), Z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d != 0 {
		goto ao
	}
	J = 1024
	K = Z
	goto d
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
ap:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[39])))
	c = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), y)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if c != 0 {
		goto am
	}
	a2 = 0
	a3 = a2
	a4 = a2
	goto ak
ao:
	dh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[41])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if ba == 0 {
		goto aq
	}
	dj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	h = dj
ar:
	if h != 0 {
		goto as
	}
	J = 1025
	K = Z
	goto d
aq:
	dk = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	h = dk
	goto ar
as:
	aD = 1026
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		i = h
		j = 0
		k = aD
		goto a
	}
	bb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[42])))
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[43])))
	dn = m.Env.PyDict_SetItem(m, l, dl, dm)
	a = m.M
	if dn < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	bc = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[44])))
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[45])))
	dq = m.Env.PyDict_SetItem(m, l, do, dp)
	a = m.M
	if dq < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	dr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[47])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if be == 0 {
		goto at
	}
	aE = 1025
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+9520)
	a = m.M
	if du != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, h, bd, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf != 0 {
		aa = bf
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	dw = m.G1
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+36487)
	a = m.M
	i = h
	j = l
	k = aE
	goto a
B:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[41])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto au
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	f = dB
av:
	if f != 0 {
		goto aw
	}
	J = 1028
	K = 0
	goto d
at:
	bg = m.Env.PyObject_Call(m, h, bd, l)
	a = m.M
	if bg != 0 {
		aa = bg
		goto B
	}
	i = h
	j = l
	k = 1025
	goto a
au:
	dC = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	f = dC
	goto av
aw:
	ab = 1029
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b8 = c
		b9 = f
		ca = d
		cb = ab
		goto Y
	}
	bp = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[48])))
	dF = m.G26
	dG = m.Env.PyDict_SetItem(m, g, dE, dF)
	a = m.M
	if dG < bp {
		p = c
		q = f
		r = d
		s = g
		t = bp
		u = ab
		goto b
	}
	bq = 0
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[49])))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	dJ = m.Env.PyDict_SetItem(m, g, dH, dI)
	a = m.M
	if dJ < bq {
		p = c
		q = f
		r = d
		s = g
		t = bq
		u = ab
		goto b
	}
	D = 0
	bs = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	dM = m.Env.PyDict_SetItem(m, g, dK, dL)
	a = m.M
	if dM < D {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = ab
		goto b
	}
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[52])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if bu == 0 {
		goto ax
	}
	aF = 1028
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+9520)
	a = m.M
	if dQ != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		ac = bv
		goto F
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	dS = m.G1
	dT = m.G16
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+36487)
	a = m.M
	p = c
	q = f
	r = d
	s = g
	t = D
	u = aF
	goto b
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	dV = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[41])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bE == 0 {
		goto ay
	}
	dX = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	o = dX
az:
	if o != 0 {
		goto aA
	}
	J = 1031
	K = 0
	goto d
ax:
	bw = m.Env.PyObject_Call(m, f, bt, g)
	a = m.M
	if bw != 0 {
		ac = bw
		goto F
	}
	p = c
	q = f
	r = d
	s = g
	t = D
	u = 1028
	goto b
ay:
	dY = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	o = dY
	goto az
aA:
	ad = 1032
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		i = o
		j = 0
		k = ad
		goto a
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[48])))
	d1 = m.G27
	d2 = m.Env.PyDict_SetItem(m, n, d0, d1)
	a = m.M
	if d2 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bF = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[49])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[50])))
	d5 = m.Env.PyDict_SetItem(m, n, d3, d4)
	a = m.M
	if d5 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bG = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[53])))
	d8 = m.Env.PyDict_SetItem(m, n, d6, d7)
	a = m.M
	if d8 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[54])))
	ae = Fn2789(m, o, ea, n)
	a = m.M
	if ae == 0 {
		i = o
		j = n
		k = 1031
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aB:
	eb = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[55])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bP == 0 {
		goto aC
	}
	ed = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, e, bO)
	a = m.M
	z = ed
aD:
	if z != 0 {
		goto aE
	}
	ap = c
	aq = d
	ar = d
	as = 0
	at = 1036
	goto r
aC:
	ee = m.Env.PyObject_GetAttr(m, e, bO)
	a = m.M
	z = ee
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ef = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	af = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ei
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	if A == 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aF:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[41])))
	ag = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483646), A)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if ag == 0 {
		cr = c
		cs = d
		ct = 1034
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	B = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	if B == 0 {
		b5 = c
		goto aH
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aI:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[41])))
	ai = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), B)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if ai != 0 {
		goto ag
	}
	b5 = 0
aH:
	aG = c
	aH = 0
	aI = d
	aJ = b5
	aK = 1037
	goto al
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aJ:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if aL == 0 {
		J = 1044
		K = C
		goto d
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		p = c
		q = aL
		r = d
		s = 0
		t = C
		u = 1044
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = C
	L = c
	N = d
	O = ao
	P = C
	goto i
ae:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	cp = 0
	if co != 0 {
		E = c
		F = d
		G = j
		H = cp
		I = k
		goto f
	}
	cy = c
	cz = i
	cA = d
	cB = j
	cC = cp
	cD = k
	goto s
}
func Fn3420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cG, b, ay, aj, ak, az, al, aA, am, aB, cH, cI, aC, cJ, aD int32
	var cK, aE, N, cL, an, cM, O, aF, ao, ap, aG, aq, aH, cN, aI, cO int32
	var aJ, z, cP, aK, aL, cQ, cR, cS, n, i, aM, c, cT, cU, aN, cV int32
	var ar, cW, A, aO, aP, cX, cY, cZ, aQ, j, c0, c1, as, at, aR, aS int32
	var aT, aU, B, t, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d, c2, a4 int32
	var c3, a5, c4, c5, g, a6, c6, a7, c7, a8, c8, c9, u, au, a9, da int32
	var ba, db, bb, dc, dd, C, de, bc, df, bd, dg, dh, P, l, di, dj int32
	var Q, be, bf, bg, bh, bi, bj, bk, bl, dk, bm, dl, bn, dm, dn, bo int32
	var do, bp, dp, bq, dq, dr, br, bs, bt, bu, ds, bv, dt, du, bw, dv int32
	var bx, dw, by, dx, dy, h, bz, dz, dA, dB, dC, bA, bB, bC, bD, dD int32
	var dE, R, dF, bE, dG, dH, k, bF, dI, S, dJ, dK, dL, bG, v, bH int32
	var bI, dM, dN, D, bJ, bK, dO, dP, T, bL, bM, bN, bO, dQ, bP, dR int32
	var dS, o, dT, bQ, U, dU, dV, dW, bR, w, bS, bT, dX, dY, E, bU int32
	var bV, dZ, d0, V, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, av, ca, cb, cc, cd, ce, x, F, G, H, I, J, cf, cg int32
	var W, X, Y, Z, aa, ch, ci, p, q, r, s, cj, ck, cl, cm, cn int32
	var co, aw, ax, e, f, cp, y, K, cq, cr, ab, cs, ct, ac, cu, cv int32
	var ad, cw, cx, cy, ae, d1, d2, d3, af, cz, cA, ag, cB, cC, ah, cD int32
	var cE, cF, L int32
	var d4, d5 int64
	_, _, _ = cP, cS, d3
	ai = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == ai {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto f
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto W
	}
	aK = z + 4318
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 2 {
		goto Y
	}
	aL = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	cQ = m.G13
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, z+88888, b)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cF = m.G1
	Fn3332(m, cF+53639, 76, cF+682)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 18628
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+88888, b+32)
	a = m.M
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
aa:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+87)))
	if cU&16 == 0 {
		d = i
		goto u
	}
	aN = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[74])))
	ar = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ar, cW)
	a = m.M
	if A == 0 {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		j = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	j = A
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = m.G28
	if c0 == c1 {
		goto ac
	}
	B = j
	t = 0
	aV = b + 68
	aW = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aX = Fn3324(m, B, aV, aW)
	a = m.M
	if t == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if aX != 0 {
		goto ae
	}
	e = i
	f = 79
a:
	cp = m.G1
	Fn3332(m, cp+53639, f, cp+682)
	a = m.M
	y = 0
	K = e
x:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		L = y
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		L = y
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		L = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = y
	goto e
p:
	switch l2 + -2 {
	case 0:
		ao = ai
		goto z
	case 1:
		goto af
	default:
		goto V
	}
q:
	cH = m.G1
	cI = Fn3411(m, l3, l1+l2<<2, b+64, b+80, l2, aj, cH+53651)
	a = m.M
	if cI < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		N = aC
		goto ag
	}
	cJ = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aD {
		goto ah
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aD + 1
ah:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	N = aE
ag:
	if 1 < uint32(l2) {
		n = N
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cL == 0 {
		cy = l2
		goto t
	}
	an = l2 + 1
	if an == 2 {
		n = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+80+an<<2)))
	if cM == 0 {
		cy = an
		goto t
	}
	n = N
	goto c
r:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	goto q
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	goto r
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto s
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		n = ao
		goto c
	}
	cN = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aI {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aI + 1
an:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	n = aJ
	goto c
af:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ao = O
	goto z
W:
	aK = z + 5029
	goto X
Y:
	aL = 2
	goto Z
u:
	c2 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[67])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a5 == 0 {
		goto ap
	}
	c4 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	g = c4
aq:
	if g != 0 {
		goto ar
	}
	e = d
	f = 80
	goto a
ab:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aP, cY)
	a = m.M
	if cZ != 0 {
		goto as
	}
	e = i
	f = 79
	goto a
A:
	aQ = Fn3341(m, ar)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto v
	}
	e = i
	f = 79
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
au:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	B = as
	t = at
	aV = b + 64
	aW = 2
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	d = aX
	goto u
ap:
	c5 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	g = c5
	goto aq
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	c6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[68])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a8 == 0 {
		goto aw
	}
	c8 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	u = c8
ax:
	au = 80
	a9 = 0
	if u != 0 {
		goto ay
	}
	ce = 0
az:
	x = g
	F = g
	G = a9
	H = au
	I = ce
	J = 0
l:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if F == 0 {
		p = G
		q = H
		r = I
		s = J
		goto m
	}
	W = F
	X = G
	Y = H
	Z = I
	aa = J
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = X
	q = Y
	r = Z
	s = aa
m:
	if r == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if p == 0 {
		e = d
		f = q
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		e = d
		f = q
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		e = d
		f = q
		goto a
	}
	aw = p
	ax = q
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = d
	f = ax
	goto a
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	u = c9
	goto ax
ay:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[69])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bb == 0 {
		goto aB
	}
	dc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	C = dc
aC:
	if C != 0 {
		goto aD
	}
	ce = u
	goto az
aB:
	dd = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	C = dd
	goto aC
aD:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[70])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aE
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	P = dg
aF:
	if P != 0 {
		goto aG
	}
	x = g
	F = g
	G = a9
	H = au
	I = u
	J = C
	goto l
aE:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	P = dh
	goto aF
aG:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l == 0 {
		x = g
		F = g
		G = P
		H = au
		I = u
		J = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if Q == 0 {
		e = d
		f = 80
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	dk = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[68])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bn == 0 {
		goto aH
	}
	dm = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, n)
	a = m.M
	bo = dm
aI:
	if 0 <= bo {
		goto aJ
	}
	e = d
	f = 81
	goto a
aH:
	dn = m.Env.PyObject_SetAttr(m, c, bm, n)
	a = m.M
	bo = dn
	goto aI
aJ:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[69])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bq == 0 {
		goto aK
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, d)
	a = m.M
	br = dq
aL:
	if 0 <= br {
		goto aM
	}
	e = d
	f = 82
	goto a
aK:
	dr = m.Env.PyObject_SetAttr(m, c, bp, d)
	a = m.M
	br = dr
	goto aL
aM:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[70])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bv == 0 {
		goto aN
	}
	dt = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, bt)
	a = m.M
	bw = dt
aO:
	if 0 <= bw {
		goto aP
	}
	e = d
	f = 83
	goto a
aN:
	du = m.Env.PyObject_SetAttr(m, c, bu, bt)
	a = m.M
	bw = du
	goto aO
aP:
	dv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[73])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if by == 0 {
		goto aQ
	}
	dx = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	h = dx
aR:
	bz = 84
	if h == 0 {
		e = d
		f = bz
		goto a
	}
	dz = m.G11
	if h == dz {
		goto J
	}
	dA = m.G12
	if h == dA {
		goto J
	}
	dB = m.G5
	if h != dB {
		goto aS
	}
J:
	dC = m.G11
	bB = base.B2i32(h == dC)
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if bB == 0 {
		goto b
	}
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if n == dD {
		goto aU
	}
	dF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[68])))
	if R == 0 {
		goto aV
	}
	dG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = dG
aW:
	bF = 86
	if k == 0 {
		e = d
		f = bF
		goto a
	}
	dI = m.G1
	S = m.Env.PyObject_Str(m, k)
	a = m.M
	if S == 0 {
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[76])))
	dK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dL = m.G10
	if dK == dL {
		v = S
		goto aX
	}
	bG = Fn3421(m, S, dJ)
	a = m.M
	if bG == 0 {
		goto L
	}
	v = bG
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[77])))
	D = m.Env.PyUnicode_Concat(m, dN, v)
	a = m.M
	if D != 0 {
		goto aY
	}
	ca = v
	cb = 0
	cc = 86
aZ:
	cd = 0
	W = ca
	X = cb
	Y = cc
	Z = cd
	aa = cd
	goto aA
aQ:
	dy = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	h = dy
	goto aR
N:
	av = 0
	x = o
	F = av
	G = av
	H = 88
	I = bQ
	J = av
	goto l
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		e = d
		f = bF
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	b9 = 86
	if b8 != 0 {
		e = d
		f = b9
		goto a
	}
	aw = k
	ax = b9
	goto E
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		e = d
		f = bz
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	b6 = 84
	if b5 == 0 {
		aw = h
		ax = b6
		goto E
	}
	e = d
	f = b6
	goto a
aS:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bA < 0 {
		goto a0
	}
	bB = bA
	goto aT
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		y = b1
		K = d
		goto x
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	y = b3
	K = d
	goto x
O:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto b
aU:
	dQ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[69])))
	if R == 0 {
		goto a1
	}
	dR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	o = dR
a2:
	if o != 0 {
		goto a3
	}
	e = d
	f = 88
	goto a
aV:
	dH = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = dH
	goto aW
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	T = Fn3324(m, dP, b+68, -2147483647)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if T == 0 {
		e = d
		f = 86
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO == 0 {
		b0 = T
		goto O
	}
	goto b
a1:
	dS = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	o = dS
	goto a2
a3:
	dT = m.G1
	bQ = 0
	U = m.Env.PyObject_Str(m, o)
	a = m.M
	if U == bQ {
		goto N
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[76])))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dW = m.G10
	if dV == dW {
		w = U
		goto a4
	}
	bR = Fn3421(m, U, dU)
	a = m.M
	if bR == 0 {
		goto N
	}
	w = bR
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[79])))
	E = m.Env.PyUnicode_Concat(m, dY, w)
	a = m.M
	if E == 0 {
		ca = w
		cb = 0
		cc = 88
		goto aZ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	V = Fn3324(m, d0, b+68, -2147483647)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if V == 0 {
		e = d
		f = 88
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto b
	}
	b0 = V
	goto O
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, c1, b, c2, ar, as, a3, c3, a4, c4, x, aa, c5, c6, c7, ab int32
	var a5, at, y, c8, au, z, c9, a6, av, ac, da, db, dc, a7, a8, a9 int32
	var aw, ba, dd, A, f, g, bb, de, ax, df, H, bc, bd, dg, dh, di int32
	var be, k, dj, bf, dk, bg, dl, dm, o, ad, bh, dn, do, I, J, bi int32
	var bj, ay, az, bk, bl, r, ae, B, af, bm, p, bn, bo, bp, bq, dp int32
	var br, dq, bs, dr, ds, d, ag, bt, e, dt, aA, bu, du, K, aB, bv int32
	var aC, bw, bx, by, bz, L, bA, aD, aE, aF, dv, dw, aG, bB, dx, dy int32
	var dz, dA, aH, bC, bD, bE, bF, dB, dC, N, bG, ah, O, bH, bI, bJ int32
	var dD, bK, bL, aI, q, bM, P, s, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var aJ, Q, dE, C, t, dF, bV, dG, dH, dI, dJ, dK, aK, bW, bX, aL int32
	var dL, bY, aM, bZ, dM, dN, aN, dO, ai, b0, aj, b1, b2, dP, aO, b3 int32
	var dQ, dR, R, b4, ak, b5, b6, b7, b8, b9, ca, cb, al, cc, cd, ce int32
	var cf, cg, ch, ci, cj, c, h, ck, dS, aP, dT, S, cl, cm, dU, dV int32
	var dW, cn, l, dX, co, dY, cp, dZ, d0, D, am, cq, an, d1, d2, cr int32
	var cs, ct, cu, aQ, i, d3, aR, cv, d4, T, aS, cw, aT, cx, cy, cz int32
	var cA, U, cB, aU, aV, aW, d5, d6, aX, cC, d7, d8, d9, ea, aY, cD int32
	var cE, eb, ec, V, cF, ao, W, cG, cH, cI, ed, cJ, cK, aZ, u, cL int32
	var X, cM, cN, v, cO, cP, G, E, F, cQ, cR, cS, cT, cU, cV, w int32
	var cW, ee, a0, ap, a1, cX, n, j, aq, cY, cZ, c0, Y, Z int32
	var ef int64
	_, _ = c7, dc
	a2 = 0
	c1 = m.G0
	b = c1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	c2 = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ef
	if l3 == a2 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 40501
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 89434
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ac+88888, b)
	a = m.M
c:
	c0 = m.G1
	Fn3477(m, c0+40494, 118, c0+1979)
	a = m.M
	Y = 0
	Z = b
h:
	m.G0 = Z + 64
	return Y
G:
	bb = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[81])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[82])))
	df = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, de, ax, df)
	a = m.M
	if H == 0 {
		goto ae
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		k = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bc + 1
	k = H
H:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[83])))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bg == 0 {
		goto af
	}
	dl = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	o = dl
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		goto ah
	}
	if 1073741823 < ad {
		goto I
	}
	bh = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	do = m.G28
	if dn == do {
		goto ai
	}
	r = 0
	ae = -2147483647
	B = o
	af = b + 60
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	bm = 0
	p = Fn3502(m, B, af, ae, bm)
	a = m.M
	if r == bm {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if p == 0 {
		goto a
	}
	dp = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[84])))
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bs == 0 {
		goto aj
	}
	dr = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	d = dr
ak:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
		goto al
	}
	if 1073741823 < ag {
		goto K
	}
	bt = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	e = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if e == 0 {
		goto f
	}
	dt = m.G5
	if e == dt {
		goto L
	}
	aA = 0
	if e == d {
		O = aA
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G26
	if bu != du {
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K != aB {
		goto an
	}
	L = int32(uint32(K) >> 3)
ao:
	if L == 0 {
		O = aA
		goto i
	}
	if L == 1 {
		goto ap
	}
	bA = L<<2 + 8
	aD = e + bA
	aE = L
	aF = d + bA
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	dw = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dv - dw
	if uint32(aE) < 2 {
		N = aG
		goto M
	}
	bB = -4
	if aG == 0 {
		aD = aD + bB
		aE = aE + -1
		aF = aF + bB
		goto aq
	}
	N = aG
M:
	if N == 0 {
		O = aA
		goto i
	}
	if K&2 != 0 {
		goto ar
	}
	bG = N
as:
	ah = bG
q:
	O = base.B2i32(0 < ah)
i:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if O == 0 {
		goto at
	}
	bJ = m.Env.PyLong_FromLong(m, int32(8388608))
	a = m.M
	if bJ == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = dD
	q = bJ
au:
	if 1073741823 < aI {
		goto O
	}
	bM = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	if P == 1073741823 {
		s = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = q
j:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto s
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if g == 0 {
		c = s
		h = b
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		c = s
		h = b
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		c = s
		h = b
		goto d
	}
	cj = s
av:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = cj
	h = b
d:
	ck = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[81])))
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[85])))
	dT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aP, dT)
	a = m.M
	if S == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		l = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cl + 1
	l = S
P:
	dX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[86])))
	dY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if cp == 0 {
		goto ax
	}
	dZ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l, co)
	a = m.M
	D = dZ
ay:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if D == 0 {
		goto az
	}
	if 1073741823 < am {
		goto Q
	}
	cq = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	an = 0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[87])))
	cr = Fn3633(m, D, d2)
	a = m.M
	if an <= cr {
		goto aA
	}
	G = D
	E = an
	F = 133
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if E == 0 {
		w = F
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cS {
		w = F
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT != 0 {
		w = F
		goto b
	}
	cU = E
	cV = F
aB:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	w = cV
b:
	cW = m.G1
	Fn3477(m, cW+40494, w, cW+1979)
	a = m.M
	if c != 0 {
		goto aC
	}
	n = 0
	j = h
e:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aq == 0 {
		Y = n
		Z = j
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cY {
		Y = n
		Z = j
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cZ
	if cZ != 0 {
		Y = n
		Z = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	Y = n
	Z = j
	goto h
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a9 + 1
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba + 1
aF:
	dd = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	f = aw
	g = dd
	goto G
aG:
	if x == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
u:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = c8
aH:
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto aI
	}
	c9 = m.G5
	if z != c9 {
		goto aD
	}
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if a6 != 0 {
		au = a6
		goto aH
	}
	av = 0
	A = av
	f = av
	g = av
	goto G
E:
	if l2 != 1 {
		goto ad
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	at = ab
	goto u
F:
	c3 = m.G1
	a4 = 0
	c4 = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, ar, c3+40501, a4)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c4 < a4 {
		goto aG
	}
	if l2 != 0 {
		at = x
		goto u
	}
	if x != 0 {
		at = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 40501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 89434
	c5 = m.G13
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aa+88888, b+32)
	a = m.M
	goto c
ac:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	goto F
a:
	Q = *(*int32)(unsafe.Add(a, uint32(y)+88))
	dE = m.G54
	if Q == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dE)))
	if C != t {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = 0
	aj = Q
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	dP = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[88])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b3 {
		R = aO
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b3 + 1
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[88])))
	R = dR
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = A
	if ak == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if g == 0 {
		c = R
		h = b
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		c = R
		h = b
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		cj = R
		goto av
	}
	c = R
	h = b
	goto d
ae:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aO
	}
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bd, dh)
	a = m.M
	if di == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	be = Fn3501(m, ax)
	a = m.M
	if be == 0 {
		goto a
	}
	k = be
	goto H
af:
	dm = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	o = dm
	goto ag
y:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto a
	}
	aJ = d
	goto y
ap:
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = dB - dC
	goto M
ah:
	if 1073741823 < ad {
		goto a
	}
	bF = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto a
	}
	aJ = k
	goto y
ai:
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bi + 1
aP:
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bj + 1
aQ:
	ay = 2
	az = b + 56
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		r = J
		ae = ay
		B = I
		af = az
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = J
	ae = ay
	B = I
	af = az
	goto o
aj:
	ds = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	d = ds
	goto ak
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto f
al:
	if 1073741823 < ag {
		goto a
	}
	bC = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC == 0 {
		aJ = p
		goto y
	}
	goto a
S:
	if aH < 0 {
		goto aR
	}
	O = aH
	goto i
L:
	dz = m.Env.PyObject_RichCompare(m, e, d, int32(4))
	a = m.M
	dA = Fn3618(m, dz)
	a = m.M
	aH = dA
	goto S
am:
	dx = m.G27
	if bu != dx {
		goto L
	}
	dy = Fn3632(m, e, d)
	a = m.M
	aH = dy
	goto S
an:
	bv = 3
	aC = K & bv
	bw = aB & bv
	if !(uint32(aC) <= uint32(bw)) {
		ah = -1
		goto q
	}
	if !(uint32(bw) <= uint32(aC)) {
		ah = 1
		goto q
	}
	bx = 3
	by = int32(uint32(K) >> (uint(bx) % 32))
	bz = (by - int32(uint32(aB)>>(uint(bx)%32))) * (1 - aC)
	if bz != 0 {
		ah = bz
		goto q
	}
	L = by
	goto ao
ar:
	bG = 0 - N
	goto as
at:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bK <= 1073741823) {
		s = d
		goto j
	}
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	aI = bL
	q = d
	goto au
k:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = A
	if al == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto B
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	ci = m.G1
	Fn3477(m, ci+40494, 128, ci+1979)
	a = m.M
	n = 0
	j = b
	goto e
aL:
	dF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if bV&67108864 == 0 {
		goto aS
	}
	dG = Fn3499(m, C, t)
	a = m.M
	aN = dG
T:
	if aN == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ai = dO
U:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = b0
	if ai == b0 {
		goto v
	}
	aj = ai
	goto aM
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+84))
	if -1 < dI {
		goto l
	}
	if -1 < bV {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if dJ&1073741824 == 0 {
		goto l
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dK&64 == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aK == 0 {
		goto aT
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if bW < 1 {
		goto k
	}
	bX = bW
	aL = aK + 16
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dL == t {
		ai = Q
		goto U
	}
	bY = bX + -1
	if bY == 0 {
		goto k
	}
	bX = bY
	aL = aL + 4
	goto aU
l:
	dN = m.Env.PyErr_GivenExceptionMatches(m, C, t)
	a = m.M
	aN = dN
	goto T
aT:
	aM = C
aV:
	if aM == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if bZ != t {
		aM = bZ
		goto aV
	}
	ai = Q
	goto U
aW:
	dM = m.G18
	aN = base.B2i32(t == dM)
	goto T
V:
	if 1073741823 < a0 {
		n = ap
		j = h
		goto e
	}
	cX = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cX
	if cX != 0 {
		n = ap
		j = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	n = ap
	j = h
	goto e
aw:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto W
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, cm, dV)
	a = m.M
	if dW != 0 {
		goto aX
	}
	w = 133
	goto b
W:
	cn = Fn3501(m, aP)
	a = m.M
	if cn != 0 {
		l = cn
		goto P
	}
	w = 133
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ax:
	d0 = m.Env.PyObject_GetAttr(m, l, co)
	a = m.M
	D = d0
	goto ay
m:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if cO <= 1073741823 {
		goto aY
	}
	n = v
	j = h
	goto e
g:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	if W == 0 {
		goto aZ
	}
	cI = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if cI == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ed
	u = cI
a0:
	if 1073741823 < aZ {
		goto Y
	}
	cL = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
	if X == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		v = u
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		v = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = u
	goto m
n:
	W = int32(uint32(ao) >> 31)
	goto g
D:
	if V == 0 {
		W = aR
		goto g
	}
	if T&2 != 0 {
		goto a1
	}
	cF = V
a2:
	ao = cF
	goto n
a3:
	eb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = eb - ec
	goto D
az:
	if am <= 1073741823 {
		goto a4
	}
	w = 133
	goto b
aA:
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto Z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	if cr == 0 {
		v = c
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
a5:
	aQ = 134
	i = m.Env.PyLong_FromLong(m, int32(1073741824))
	a = m.M
	if i == 0 {
		G = c
		E = an
		F = aQ
		goto t
	}
	d3 = m.G5
	if i == d3 {
		goto aa
	}
	aR = 0
	if i == c {
		W = aR
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G26
	if cv != d4 {
		goto a6
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T != aS {
		goto a7
	}
	U = int32(uint32(T) >> 3)
a8:
	if U == 0 {
		W = aR
		goto g
	}
	if U == 1 {
		goto a3
	}
	cB = U<<2 + 8
	aU = U
	aV = i + cB
	aW = c + cB
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = d5 - d6
	if uint32(aU) < 2 {
		V = aX
		goto D
	}
	cC = -4
	if aX == 0 {
		aU = aU + -1
		aV = aV + cC
		aW = aW + cC
		goto a9
	}
	V = aX
	goto D
ab:
	if 0 <= aY {
		W = aY
		goto g
	}
	G = c
	E = i
	F = aQ
	goto t
aa:
	d9 = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	ea = Fn3618(m, d9)
	a = m.M
	aY = ea
	goto ab
a6:
	d7 = m.G27
	if cv != d7 {
		goto aa
	}
	d8 = Fn3634(m, i, c)
	a = m.M
	aY = d8
	goto ab
a7:
	cw = 3
	aT = T & cw
	cx = aS & cw
	if !(uint32(aT) <= uint32(cx)) {
		ao = -1
		goto n
	}
	if !(uint32(cx) <= uint32(aT)) {
		ao = 1
		goto n
	}
	cy = 3
	cz = int32(uint32(T) >> (uint(cy) % 32))
	cA = (cz - int32(uint32(aS)>>(uint(cy)%32))) * (1 - aT)
	if cA != 0 {
		ao = cA
		goto n
	}
	U = cz
	goto a8
a4:
	cD = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	cE = 133
	if cD != 0 {
		w = cE
		goto b
	}
	cU = l
	cV = cE
	goto aB
a1:
	cF = 0 - V
	goto a2
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cJ <= 1073741823) {
		n = c
		j = h
		goto e
	}
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	aZ = cK
	u = c
	goto a0
aY:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	a0 = cP
	ap = v
	a1 = v
	goto V
aC:
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = ee
	ap = 0
	a1 = c
	goto V
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c1, b, aK, ak, al, aL, am, aM, c2, aN, c3, aO, c4, aP, c5 int32
	var aQ, T, c6, an, c7, ao, aR, ap, aS, c8, aT, c9, aU, U, da, db int32
	var dc, G, c, aV, aq, aW, dd, ar, de, H, aX, aY, df, dg, dh, aZ int32
	var k, di, a0, dj, a1, dk, dl, i, a2, a3, a4, a5, dm, dn, h, a6 int32
	var as, a7, a8, a9, ba, do, dp, dq, dr, bb, bc, bd, be, bf, ds, at int32
	var dt, I, bg, bh, du, dv, dw, bi, bj, bk, bl, l, dx, bm, dy, bn int32
	var dz, dA, d, bo, bp, bq, br, bs, dB, au, dC, J, bt, bu, dD, dE int32
	var dF, bv, n, dG, bw, dH, bx, dI, dJ, j, by, bz, bA, bB, dK, dL int32
	var bC, K, bD, av, bE, bF, bG, dM, dN, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, g, bQ, dO, aw, dP, L, bR, bS, dQ, dR, dS, bT, o, dT int32
	var dU, ax, ay, bU, bV, bW, bX, q, E, bY, bZ, dV, r, b0, V, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, dW, az, dX, N, cd int32
	var ce, dY, dZ, d0, cf, p, d1, d2, aA, aB, cg, ch, ci, cj, F, s int32
	var ck, cl, d3, t, cm, W, cn, co, cp, cq, cr, cs, ct, cu, cv, aC int32
	var aD, aE, aF, X, Y, Z, aa, ab, cw, cx, O, P, Q, R, aG, cy int32
	var cz, cA, cB, u, v, w, x, y, cC, cD, z, A, B, C, cE, cF int32
	var cG, cH, cI, cJ, cK, e, f, cL, d4, ac, aH, aI, cM, D, ad, cN int32
	var cO, ae, cP, cQ, af, cR, cS, cT, ag, d5, d6, d7, ah, cU, cV, ai int32
	var cW, cX, aj, cY, cZ, c0, S int32
	var d8, d9 int64
	_, _ = dc, d7
	aJ = 0
	c1 = m.G0
	b = c1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	if l3 == aJ {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, U+88888, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	c0 = m.G1
	Fn3477(m, c0+644, 475, c0+1979)
	a = m.M
	S = 0
c:
	m.G0 = b + 96
	return S
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 18628
	d5 = m.G13
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ag+88888, b+32)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ar, de)
	a = m.M
	if H == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		k = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	k = H
w:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[91])))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto ac
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	i = dk
ad:
	if i != 0 {
		goto ae
	}
	a2 = 0
	u = a2
	v = k
	w = a2
	x = c
	y = 487
e:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = u
	A = w
	B = x
	C = y
i:
	if z == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if A == 0 {
		e = B
		f = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		e = B
		f = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		e = B
		f = C
		goto a
	}
	cI = A
	cJ = B
	cK = C
af:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	e = cJ
	f = cK
a:
	cL = m.G1
	Fn3477(m, cL+644, f, cL+1979)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = 0
	aH = d4
	aI = e
ag:
	if 1073741823 < aH {
		D = ac
		goto k
	}
	cM = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cM
	if cM != 0 {
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	D = ac
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		S = D
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		S = D
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		S = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	S = D
	goto c
s:
	if l2 != 2 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	c8 = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aj
	}
	c9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aj:
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	G = aU
	goto d
t:
	c2 = m.G1
	aN = 0
	c3 = Fn3620(m, l3, l1+l2<<2, b+80, b+64, l2, ak, c2+651, aN)
	a = m.M
	if c3 < aN {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		T = aO
		goto ak
	}
	c4 = m.G11
	aP = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aP {
		goto al
	}
	c5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c5))) = aP + 1
al:
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	T = aQ
ak:
	if 1 < uint32(l2) {
		G = T
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c6 == 0 {
		cT = l2
		goto v
	}
	an = l2 + 1
	if an == 2 {
		G = T
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+64+an<<2)))
	if c7 == 0 {
		cT = an
		goto v
	}
	G = T
	goto d
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto t
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto u
ab:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto x
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh != 0 {
		goto ao
	}
	e = c
	f = 487
	goto a
x:
	aZ = Fn3501(m, ar)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto w
	}
	e = c
	f = 487
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ac:
	dl = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	i = dl
	goto ad
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	h = m.Env.PyObject_VectorcallMethod(m, dn, b+80, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto n
	}
	as = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		a8 = as
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7
aq:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ba = 487
	if h == 0 {
		e = c
		f = ba
		goto a
	}
	do = m.G11
	if h == do {
		goto z
	}
	dp = m.G12
	if h == dp {
		goto z
	}
	dq = m.G5
	if h != dq {
		goto ar
	}
z:
	dr = m.G11
	bc = base.B2i32(h == dr)
as:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bc == 0 {
		g = c
		goto B
	}
	bf = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[81])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82])))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ds, at, dt)
	a = m.M
	if I == 0 {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		l = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	l = I
C:
	dx = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bn == 0 {
		goto au
	}
	dz = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	d = dz
av:
	if d != 0 {
		goto aw
	}
	bo = 0
	X = bo
	Y = bo
	Z = l
	aa = c
	ab = 488
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	O = X
	P = Y
	Q = aa
	R = ab
o:
	aG = 0
	if P == aG {
		z = O
		A = aG
		B = Q
		C = R
		goto i
	}
	u = O
	v = P
	w = aG
	x = Q
	y = R
	goto e
D:
	u = d
	v = d
	w = 0
	x = c
	y = 488
	goto e
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA <= 1073741823 {
		goto az
	}
	D = g
	goto k
B:
	bQ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[81])))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aw, dP)
	a = m.M
	if L == 0 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		o = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
	o = L
F:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dU = m.G28
	if dT == dU {
		goto aB
	}
	q = 0
	E = o
	bY = b + 80 | 4
	bZ = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dV = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[94])))
	if r == 0 {
		b8 = q
		b9 = E
		goto aD
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b0 + 1
aE:
	V = m.Env.PyObject_Vectorcall(m, E, bY, bZ, r)
	a = m.M
	if q == 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto G
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto H
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if V != 0 {
		goto aF
	}
	b7 = 0
	b8 = b7
	b9 = b7
aD:
	aC = 0
	aD = b8
	aE = b9
	aF = 489
aG:
	if aE == 0 {
		O = aC
		P = aD
		Q = g
		R = aF
		goto o
	}
	X = aC
	Y = aD
	Z = aE
	aa = g
	ab = aF
	goto ax
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		e = c
		f = ba
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 487
	if bk != 0 {
		e = c
		f = bl
		goto a
	}
	cI = h
	cJ = c
	cK = bl
	goto af
ar:
	bb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bb < 0 {
		goto aH
	}
	bc = bb
	goto as
at:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto I
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bh, dv)
	a = m.M
	if dw != 0 {
		goto aI
	}
	e = c
	f = 488
	goto a
I:
	bi = Fn3501(m, at)
	a = m.M
	if bi != 0 {
		l = bi
		goto C
	}
	e = c
	f = 488
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	dA = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	d = dA
	goto av
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aJ:
	bs = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[81])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[82])))
	dC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, au, dC)
	a = m.M
	if J == 0 {
		goto aK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		n = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	n = J
K:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[91])))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bx == 0 {
		goto aL
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, n, bw)
	a = m.M
	j = dI
aM:
	by = 488
	if j != 0 {
		goto aN
	}
	u = d
	v = d
	w = n
	x = c
	y = by
	goto e
aK:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aO
	}
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bu, dE)
	a = m.M
	if dF == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bv = Fn3501(m, au)
	a = m.M
	if bv == 0 {
		goto D
	}
	n = bv
	goto K
aL:
	dJ = m.Env.PyObject_GetAttr(m, n, bw)
	a = m.M
	j = dJ
	goto aM
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bC = 0
	K = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto q
	}
	av = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		bF = av
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
aQ:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if K == 0 {
		u = d
		v = d
		w = bC
		x = c
		y = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483645), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if bH == 0 {
		e = c
		f = 488
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	g = bH
	goto B
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto Q
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bS, dR)
	a = m.M
	if dS != 0 {
		goto aR
	}
	e = g
	f = 489
	goto a
Q:
	bT = Fn3501(m, aw)
	a = m.M
	if bT != 0 {
		o = bT
		goto F
	}
	e = g
	f = 489
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	q = ay
	E = ax
	bY = b + 80
	bZ = 3
	goto aC
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	cc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[81])))
	az = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97])))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, az, dX)
	a = m.M
	if N == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		p = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
	p = N
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = m.G28
	if d1 == d2 {
		goto aV
	}
	F = p
	s = 0
	ck = b + 80 | 4
	cl = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d3 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[94])))
	if t == 0 {
		cu = F
		cv = s
		goto aX
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cm + 1
aY:
	W = m.Env.PyObject_Vectorcall(m, F, ck, cl, t)
	a = m.M
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if W != 0 {
		goto ay
	}
	ct = 0
	cu = ct
	cv = ct
aX:
	aC = cu
	aD = 0
	aE = cv
	aF = 490
	goto aG
aU:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto W
	}
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ce, dZ)
	a = m.M
	if d0 != 0 {
		goto aZ
	}
	e = g
	f = 490
	goto a
W:
	cf = Fn3501(m, az)
	a = m.M
	if cf != 0 {
		p = cf
		goto T
	}
	e = g
	f = 490
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
a0:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	F = aA
	s = aB
	ck = b + 80
	cl = 3
	goto aW
az:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	ac = g
	aH = cB
	aI = g
	goto ag
}
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, cq, b, e, cr, cs, au, ct, cu, cv, T, av, cw, cx, aw, cy int32
	var cz, cA, d, cB, y, cC, cD, U, cE, cF, cG, cH, ax, h, cI, cJ int32
	var cK, cL, cM, V, ay, az, aA, aB, cN, z, cO, cP, W, cQ, cR, cS int32
	var aC, i, cT, cU, cV, cW, cX, X, aD, aE, aF, cY, A, aG, aH, s int32
	var aI, cZ, c0, c1, B, aJ, aK, aL, aM, aN, aO, Y, aP, aQ, aR, aS int32
	var c2, Q, aT, aU, aV, aW, aX, c3, aY, Z, c4, aZ, c5, c6, C, c7 int32
	var a0, aa, c8, a1, c9, da, R, n, db, dc, dd, de, a2, a3, ab, a4 int32
	var df, dg, a5, dh, di, dj, f, dk, D, dl, dm, ac, dn, do, dp, a6 int32
	var j, dq, dr, ds, dt, du, ad, a7, a8, dv, E, a9, ba, dw, bb, dx int32
	var ae, dy, F, bc, bd, dz, dA, dB, be, dC, af, dD, G, bf, bg, dE int32
	var dF, dG, bh, k, dH, dI, ag, ah, bi, bj, bk, bl, bm, H, bn, t int32
	var dJ, bo, bp, bq, br, bs, l, dK, dL, ai, aj, bt, bu, bv, bw, bx int32
	var I, by, u, dM, bz, bA, bB, bC, bD, bE, bF, dN, ak, dO, J, bG int32
	var bH, dP, dQ, dR, bI, g, dS, bJ, al, dT, bK, dU, dV, v, dW, dX int32
	var am, an, bL, bM, bN, bO, K, w, bP, bQ, dY, o, bR, bS, bT, bU int32
	var bV, bW, ao, dZ, d0, ap, aq, bX, bY, bZ, b0, b1, x, L, b2, d1 int32
	var N, b3, b4, b5, b6, b7, b8, b9, ar, ca, cb, cc, cd, d2, S, ce int32
	var cf, as, cg, ch, O, P, ci, cj, r, p, q, ck, cl, cm, cn, c int32
	var d3, co, d4, cp int32
	var d5, d6, d7, d8 int64
	at = 0
	cq = m.G0
	b = cq - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cr {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		cp = at
	}
ac:
	m.G0 = b + 32
	return cp
m:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = d4
	goto ac
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5731(m, l0)
	a = m.M
	goto m
a:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d3 == 0 {
		goto b
	}
	co = m.G1
	Fn5837(m)
	a = m.M
	Fn5721(m, co+79869, c, co+1313)
	a = m.M
	goto b
c:
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto u
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if q == 0 {
		c = p
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		c = p
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
n:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		c = P
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = P
	goto a
ad:
	as = 63
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		c = as
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = as
	goto a
ae:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
d:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		goto b
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = cd + 1
	goto b
e:
	c3 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[99])))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aZ == 0 {
		goto af
	}
	c5 = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, Z, aY)
	a = m.M
	C = c5
ag:
	if C != 0 {
		goto ah
	}
	c = 53
	goto a
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
v:
	r = d
	p = aV
	q = 0
	goto c
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
g:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		goto b
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aS + 1
	goto b
w:
	if aB == 0 {
		goto f
	}
	cN = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[100])))
	cO = m.G5
	if z != cO {
		goto aj
	}
	cP = m.G5
	if d != cP {
		goto h
	}
	A = 0
i:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if A == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ak:
	d5 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d5, int64(32))
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	B = m.Env.PyObject_VectorcallMethod(m, c1, b, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	aL = 49
	if B == 0 {
		c = aL
		goto a
	}
	aM = Fn5836(m, l0, B, b+28)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if aM == 1 {
		goto ai
	}
	if aM != 0 {
		c = aL
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
j:
	ax = 48
	h = m.Env.PyObject_RichCompare(m, d, y, int32(3))
	a = m.M
	if h == 0 {
		aV = ax
		goto v
	}
	cI = m.G11
	if h == cI {
		goto A
	}
	cJ = m.G12
	if h == cJ {
		goto A
	}
	cK = m.G5
	if h != cK {
		goto al
	}
A:
	cL = m.G11
	V = base.B2i32(h == cL)
am:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aA = 0
	if V < aA {
		r = d
		p = ax
		q = aA
		goto c
	}
	aB = V
	goto w
ab:
	if l2 != 0 {
		goto d
	}
	c = 63
	goto a
aa:
	if l2 != 0 {
		goto g
	}
	c = 49
	goto a
Z:
	cs = m.G5
	if l2 == cs {
		goto an
	}
	au = 47
	if l2 == 0 {
		c = au
		goto a
	}
	ct = m.G1
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+48817)
	a = m.M
	c = au
	goto a
an:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = m.G9
	cx = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[98])))
	if av == cw {
		goto ao
	}
	cy = m.G22
	if av != cy {
		goto ap
	}
ao:
	cz = Fn5835(m, T, aw)
	a = m.M
	d = cz
aq:
	if d != 0 {
		goto ar
	}
	c = 48
	goto a
ap:
	cA = m.Env.PyObject_GetItem(m, T, aw)
	a = m.M
	d = cA
	goto aq
ar:
	cB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[102])))
	cC = m.G5
	if y != cC {
		goto as
	}
	cD = m.G5
	if d != cD {
		goto j
	}
	goto f
as:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G27
	if U == cE {
		goto j
	}
	cF = m.G26
	if U != cF {
		goto at
	}
	if d == y {
		goto f
	}
	goto j
at:
	cG = m.G10
	if U != cG {
		goto j
	}
	if d == y {
		goto f
	}
	cH = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	aB = base.B2i32(cH == 0)
	goto w
al:
	cM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	V = cM
	goto am
au:
	cY = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(cY == 0)
	goto i
h:
	aC = 48
	i = m.Env.PyObject_RichCompare(m, d, z, int32(3))
	a = m.M
	if i == 0 {
		aV = aC
		goto v
	}
	cT = m.G11
	if i == cT {
		goto C
	}
	cU = m.G12
	if i == cU {
		goto C
	}
	cV = m.G5
	if i != cV {
		goto av
	}
C:
	cW = m.G11
	X = base.B2i32(i == cW)
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aF = 0
	if X < aF {
		r = d
		p = aC
		q = aF
		goto c
	}
	A = X
	goto i
aj:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G27
	if W == cQ {
		goto h
	}
	cR = m.G26
	if W != cR {
		goto ax
	}
	if d != z {
		goto h
	}
	A = 0
	goto i
ax:
	cS = m.G10
	if W != cS {
		goto h
	}
	if d != z {
		goto au
	}
	A = 0
	goto i
av:
	cX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = cX
	goto aw
af:
	c6 = m.Env.PyObject_GetAttr(m, Z, aY)
	a = m.M
	C = c6
	goto ag
ah:
	c7 = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[103])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a1 == 0 {
		goto ay
	}
	c9 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, aa, a0)
	a = m.M
	R = c9
az:
	if R != 0 {
		goto aA
	}
	r = C
	p = 54
	q = 0
	goto c
ay:
	da = m.Env.PyObject_GetAttr(m, aa, a0)
	a = m.M
	R = da
	goto az
aA:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n == 0 {
		r = C
		p = 53
		q = R
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = C
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[104])))
	de = m.Env.PyObject_SetItem(m, dc, dd, n)
	a = m.M
	if !(0 <= de) {
		O = n
		P = 52
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	df = m.G9
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[98])))
	if a4 == df {
		goto aB
	}
	dh = m.G22
	if a4 != dh {
		goto aC
	}
aB:
	di = Fn5835(m, ab, a5)
	a = m.M
	f = di
aD:
	if f != 0 {
		goto aE
	}
	c = 58
	goto a
aC:
	dj = m.Env.PyObject_GetItem(m, ab, a5)
	a = m.M
	f = dj
	goto aD
aE:
	dk = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[102])))
	dl = m.G5
	if D != dl {
		goto aF
	}
	dm = m.G5
	if f != dm {
		goto k
	}
	E = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	dw = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[105])))
	if E == 0 {
		goto aG
	}
	dx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[106])))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, bb, ae, dy)
	a = m.M
	if F == 0 {
		goto aH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		l = F
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
	l = F
G:
	dK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dL = m.G28
	if dK == dL {
		goto aI
	}
	bx = b | 4
	I = l
	by = -2147483645
	u = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	d7 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d7, int64(32))
	bz = Fn5747(m, I, bx, by)
	a = m.M
	if u == 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bB
	if bB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bz != 0 {
		bE = bz
		goto I
	}
	c = 59
	goto a
aK:
	dv = m.Env.PyUnicode_Equal(m, f, D)
	a = m.M
	E = base.B2i32(dv != 0)
	goto l
k:
	a6 = 58
	j = m.Env.PyObject_RichCompare(m, f, D, int32(2))
	a = m.M
	if j == 0 {
		O = f
		P = a6
		goto n
	}
	dq = m.G11
	if j == dq {
		goto J
	}
	dr = m.G12
	if j == dr {
		goto J
	}
	ds = m.G5
	if j != ds {
		goto aL
	}
J:
	dt = m.G11
	ad = base.B2i32(j == dt)
aM:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if ad < 0 {
		O = f
		P = a6
		goto n
	}
	E = ad
	goto l
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dn = m.G27
	if ac == dn {
		goto k
	}
	do = m.G26
	if ac != do {
		goto aN
	}
	if f != D {
		goto k
	}
	E = 1
	goto l
aN:
	dp = m.G10
	if ac != dp {
		goto k
	}
	if f != D {
		goto aK
	}
	E = 1
	goto l
aL:
	du = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ad = du
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE
	bF = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	ak = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[107])))
	dO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ak, dO)
	a = m.M
	if J == 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		g = J
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	g = J
L:
	dS = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[101])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bK == 0 {
		goto aP
	}
	dU = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, al, bJ)
	a = m.M
	v = dU
aQ:
	if v == 0 {
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = m.G28
	if dW == dX {
		goto aR
	}
	K = g
	w = 0
	bP = b + 4
	bQ = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dY
	o = Fn5747(m, K, bP, bQ)
	a = m.M
	if w == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	ao = 63
	if o == 0 {
		c = ao
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G28
	if dZ == d0 {
		goto aT
	}
	b1 = b | 4
	x = 0
	L = o
	b2 = -2147483645
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	d8 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d8, int64(32))
	N = Fn5747(m, L, b1, b2)
	a = m.M
	if x == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if N == 0 {
		c = ao
		goto a
	}
	b7 = Fn5836(m, l0, N, b+28)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if b7 == 1 {
		goto ae
	}
	if b7 != 0 {
		c = ao
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cb
	if cb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
aG:
	dC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[108])))
	dD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, bb, af, dD)
	a = m.M
	if G == 0 {
		goto aV
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		k = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	k = G
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G28
	if dH == dI {
		goto aW
	}
	bm = b | 4
	H = k
	bn = -2147483645
	t = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(d6, int64(32))
	bo = Fn5747(m, H, bm, bn)
	a = m.M
	if t == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if bo != 0 {
		bE = bo
		goto I
	}
	c = 61
	goto a
aH:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto S
	}
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bd, dA)
	a = m.M
	if dB != 0 {
		goto aY
	}
	c = 59
	goto a
S:
	be = Fn5763(m, ae)
	a = m.M
	if be != 0 {
		l = be
		goto G
	}
	c = 59
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aV:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bg, dF)
	a = m.M
	if dG != 0 {
		goto aZ
	}
	c = 61
	goto a
T:
	bh = Fn5763(m, af)
	a = m.M
	if bh != 0 {
		k = bh
		goto Q
	}
	c = 61
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aW:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
a0:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
a1:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bm = b
	H = ag
	bn = 4
	t = ah
	goto aX
aI:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
a2:
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
a3:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bx = b
	I = ai
	by = 4
	u = aj
	goto aJ
aO:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto W
	}
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bH, dQ)
	a = m.M
	if dR != 0 {
		goto a4
	}
	c = 63
	goto a
W:
	bI = Fn5763(m, ak)
	a = m.M
	if bI != 0 {
		g = bI
		goto L
	}
	c = 63
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aP:
	dV = m.Env.PyObject_GetAttr(m, al, bJ)
	a = m.M
	v = dV
	goto aQ
aR:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bL + 1
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
a6:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	K = am
	w = an
	bP = b
	bQ = 3
	goto aS
aT:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX + 1
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bY + 1
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	b1 = b
	x = aq
	L = ap
	b2 = 4
	goto aU
}
func Fn6056(m *base.Module, l0 int32) int32 {
	a := m.M
	var cB, e, cC, ar, cD, cE, cF, as, at, O, X, au, av, aw, ax, ay int32
	var az, Y, cG, cH, cI, cJ, Z, aA, aa, aB, cK, aC, ab, cL, aD, cM int32
	var aE, aF, aG, aH, ac, aI, aJ, ad, P, ae, af, aK, cN, aL, aM, Q int32
	var cO, R, cP, aN, aO, aP, aQ, aR, v, t, cQ, aS, ag, cR, cS, cT int32
	var aT, cU, aU, cV, aV, cW, aW, cX, aX, cY, cZ, aY, H, aZ, a0, a1 int32
	var a2, c0, c1, ah, c2, c3, c4, a3, a4, a5, a6, a7, a8, a9, c5, c6 int32
	var c7, c8, c9, ai, da, db, dc, dd, aj, de, df, ba, dg, dh, q, ak int32
	var di, dj, dk, dl, bb, dm, bc, dn, w, bd, do, be, z, bf, dp, dq int32
	var dr, bg, bh, bi, bj, al, ds, dt, bk, am, du, n, bl, bm, S, bn int32
	var A, bo, dv, dw, dx, bp, bq, B, br, dy, dz, dA, bs, bt, bu, bv int32
	var T, dB, dC, dD, j, U, bw, bx, by, u, bz, C, bA, dE, dF, dG int32
	var bB, bC, D, bD, dH, dI, dJ, bE, bF, E, bG, dK, dL, dM, bH, bI int32
	var F, bJ, dN, dO, dP, bK, bL, bM, bN, bO, dQ, dR, d, I, l, bP int32
	var bQ, dS, dT, dU, bR, bS, dV, dW, dX, an, J, dY, dZ, d0, d1, r int32
	var d2, K, d3, d4, d5, bT, d6, d7, bU, bV, bW, bX, x, k, bY, bZ int32
	var d8, d9, ea, b0, b1, eb, ec, ed, b2, b3, ee, ef, eg, ao, b4, eh int32
	var ei, ej, L, ek, el, em, en, s, eo, N, ep, eq, er, b5, es, et int32
	var b6, b7, b8, b9, ca, cb, eu, ev, y, ew, cc, cd, ex, ey, ez, ce int32
	var cf, cg, ch, G, ci, cj, eA, eB, eC, ck, cl, o, p, cm, cn, co int32
	var f, g, i, h, cp, cq, cr, cs, V, ct, cu, cv, b, c, eD, cw int32
	var eE, eF, ap, cx, W, eG, cy, cz, eH, eI, eJ, eK, eL, eM, cA, aq int32
	var eN int64
	_, _, _, _ = cK, d2, eo, ew
	cB = m.G0
	e = cB - 256
	m.G0 = e
	cC = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[109])))
	if ar == 0 {
		goto B
	}
	if ar != l0 {
		goto C
	}
	aq = 0
i:
	m.G0 = e + 256
	return aq
B:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = as + 1
D:
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[109]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[110]))) = O
	X = 0
	if O != 0 {
		goto E
	}
	b = X
	c = 1
a:
	eD = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[109])))
	if cw == 0 {
		goto F
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[110])))
	if b^1|base.B2i32(eF == 0) != 0 {
		W = cw
		goto G
	}
	ap = m.G1
	Fn6067(m, ap+9068, c, ap+854)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	if cx == 0 {
		goto e
	}
	W = cx
G:
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[109]))) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[109])))
	if eM != 0 {
		goto H
	}
	cA = -1
I:
	aq = cA
	goto i
C:
	cD = m.G1
	cE = m.G6
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+84343)
	a = m.M
	aq = -1
	goto i
E:
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
J:
	av = m.G1
	aw = m.Env.PyImport_AddModuleRef(m, av+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111]))) = aw
	if aw == 0 {
		b = X
		c = 1
		goto a
	}
	ax = m.G1
	ay = m.Env.PyImport_AddModuleRef(m, ax+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[112]))) = ay
	if ay == 0 {
		b = X
		c = 1
		goto a
	}
	az = 0
	Y = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	cI = m.Env.PyObject_SetAttrString(m, cG, Y+71284, cH)
	a = m.M
	if !(az <= cI) {
		b = az
		c = 1
		goto a
	}
	cJ = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if Z&-65536 == 51314688 {
		goto K
	}
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(Z)>>(uint(aA)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa + 9073
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aa + 38923
	aB = e + 48
	cK = m.Env.PyOS_snprintf(m, aB, int32(200), aa+58098, e+aA)
	a = m.M
	aC = 1
	ab = 0
	cL = m.Env.PyErr_WarnEx(m, ab, aB, aC)
	a = m.M
	if cL < ab {
		b = ab
		c = aC
		goto a
	}
K:
	aD = 0
	cM = m.G1
	aE = m.Env.PyTuple_New(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[113]))) = aE
	if aE == 0 {
		b = aD
		c = 1
		goto a
	}
	aF = 0
	aG = m.G1
	aH = m.Env.PyBytes_FromStringAndSize(m, aG+89434, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114]))) = aH
	if aH == 0 {
		b = aF
		c = 1
		goto a
	}
	ac = 0
	aI = m.G1
	aJ = m.Env.PyUnicode_FromStringAndSize(m, aI+89434, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[115]))) = aJ
	if aJ == ac {
		b = ac
		c = 1
		goto a
	}
	ad = 0
	P = ad
	ae = ad
	af = ad
L:
	aK = m.G1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aK+391744+P))))
	aL = cN & 63
	aM = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aK+392032+ae, aL, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	if Q == aM {
		R = Q
		goto j
	}
	if uint32(af) < 8 {
		R = Q
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	R = cO
j:
	if R != 0 {
		goto M
	}
	b = 0
	c = 1
	goto a
N:
	aP = m.G1
	aQ = aP + 392032 + aN
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[116]))) = aR
	v = 1
	t = 0
	if aR == t {
		b = t
		c = v
		goto a
	}
	cQ = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aQ+14, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[117]))) = aS
	if aS == 0 {
		b = t
		c = v
		goto a
	}
	ag = 112
O:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR+805076+ag)))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = t
		c = v
		goto a
	}
	aT = ag + 4
	if aT != 396 {
		ag = aT
		goto O
	}
	cU = m.G1
	aU = m.Env.PyLong_FromLong(m, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118]))) = aU
	if aU == 0 {
		b = t
		c = v
		goto a
	}
	cV = m.G1
	aV = m.Env.PyLong_FromLong(m, int32(307))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[119]))) = aV
	if aV == 0 {
		b = t
		c = v
		goto a
	}
	cW = m.G1
	aW = m.Env.PyLong_FromLong(m, int32(400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[120]))) = aW
	if aW == 0 {
		b = t
		c = v
		goto a
	}
	cX = m.G1
	aX = m.Env.PyLong_FromLong(m, int32(443))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[121]))) = aX
	if aX == 0 {
		b = t
		c = v
		goto a
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto c
	}
	cZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	aY = 1
	H = m.Env.PyTuple_Pack(m, aY, e)
	a = m.M
	if H == 0 {
		goto P
	}
	aZ = m.G1
	a0 = Fn6057(m, 0, aZ+684576, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[122]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		ah = a0
		goto Q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[122])))
	ah = c1
Q:
	if ah != 0 {
		a3 = ah
		goto k
	}
P:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto S
	}
	b = aY
	c = 1
	goto a
M:
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(cP+805076+P+112))) = R
	aN = ae + aL
	aO = af + 1
	if aO != 69 {
		P = P + 4
		ae = aN
		af = aO
		goto L
	}
	goto N
c:
	cv = 1
	b = cv
	c = cv
	goto a
k:
	a4 = m.G1
	a5 = 0
	a6 = Fn6057(m, a3, a4+684664, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[123]))) = a6
	if a6 == a5 {
		goto T
	}
	a7 = m.G1
	a8 = 0
	a9 = Fn6057(m, a8, a7+684684, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[124]))) = a9
	if a9 != 0 {
		goto U
	}
T:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto c
	}
U:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto c
	}
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 != 0 {
		goto c
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[125])))
	if c9 == 0 {
		goto V
	}
	ai = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	dc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	dd = m.Env.PyObject_SetAttr(m, da, db, dc)
	a = m.M
	if dd < 0 {
		goto c
	}
V:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto c
	}
	de = m.G1
	df = m.Env.PyDict_GetItemString(m, aj, de+9073)
	a = m.M
	if df != 0 {
		goto W
	}
	ba = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[109])))
	dh = m.Env.PyDict_SetItemString(m, aj, ba+9073, dg)
	a = m.M
	if dh < 0 {
		goto c
	}
W:
	q = m.G1
	ak = m.G9
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130]))) = ak
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131]))) = q + 805448
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = q + 805364
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133]))) = q + 805352
	di = Fn6058(m)
	a = m.M
	if di < 0 {
		goto c
	}
	dj = Fn6059(m)
	a = m.M
	if dj < 0 {
		goto c
	}
	dk = Fn6060(m)
	a = m.M
	if dk < 0 {
		goto c
	}
	dl = Fn6061(m)
	a = m.M
	if dl < 0 {
		goto c
	}
	bb = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dm
	bc = 1
	dn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[135])))
	w = Fn6062(m, dn, e+48, bc)
	a = m.M
	if w != 0 {
		goto X
	}
	b = bc
	c = 1
	goto a
S:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[122])))
	a3 = c4
	goto k
X:
	bd = 1
	do = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[134])))
	z = Fn6063(m, w, be)
	a = m.M
	if z == 0 {
		o = bd
		p = w
		goto d
	}
	bf = 0
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[110])))
	dr = m.Env.PyDict_SetItem(m, dq, be, z)
	a = m.M
	if dr < bf {
		f = z
		g = bd
		i = w
		h = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	al = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dt
	bk = 2
	am = 1
	du = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[138])))
	n = Fn6062(m, du, e+48, bk)
	a = m.M
	if n == 0 {
		b = am
		c = bk
		goto a
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[137])))
	S = 2
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[136])))
	A = Fn6063(m, n, bn)
	a = m.M
	if A == 0 {
		o = S
		p = n
		goto d
	}
	bo = 0
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[110])))
	dx = m.Env.PyDict_SetItem(m, dw, bn, A)
	a = m.M
	if dx < bo {
		f = A
		g = S
		i = n
		h = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = Fn6063(m, n, bm)
	a = m.M
	if B == 0 {
		o = S
		p = n
		goto d
	}
	br = 0
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[110])))
	dA = m.Env.PyDict_SetItem(m, dz, bm, B)
	a = m.M
	if dA < br {
		f = B
		g = S
		i = n
		h = br
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	T = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dC
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = eN
	dD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	j = Fn6062(m, dD, e+48, 4)
	a = m.M
	if j != 0 {
		goto Y
	}
	b = am
	c = 3
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if f == 0 {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	V = 1
	if h == 0 {
		b = V
		c = g
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ct {
		b = V
		c = g
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cu
	if cu != 0 {
		b = V
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = V
	c = g
	goto a
r:
	f = 0
	g = cm
	i = cn
	h = co
	goto b
d:
	cm = o
	cn = p
	co = 0
	goto r
Y:
	U = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	bx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[141])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	u = 3
	bz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	C = Fn6063(m, j, bz)
	a = m.M
	if C == 0 {
		o = u
		p = j
		goto d
	}
	bA = 0
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[110])))
	dG = m.Env.PyDict_SetItem(m, dF, bz, C)
	a = m.M
	if dG < bA {
		f = C
		g = u
		i = j
		h = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = Fn6063(m, j, by)
	a = m.M
	if D == 0 {
		o = u
		p = j
		goto d
	}
	bD = 0
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[110])))
	dJ = m.Env.PyDict_SetItem(m, dI, by, D)
	a = m.M
	if dJ < bD {
		f = D
		g = u
		i = j
		h = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	E = Fn6063(m, j, bx)
	a = m.M
	if E == 0 {
		o = u
		p = j
		goto d
	}
	bG = 0
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[110])))
	dM = m.Env.PyDict_SetItem(m, dL, bx, E)
	a = m.M
	if dM < bG {
		f = E
		g = u
		i = j
		h = bG
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	F = Fn6063(m, j, bw)
	a = m.M
	if F == 0 {
		o = u
		p = j
		goto d
	}
	bJ = 0
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[110])))
	dP = m.Env.PyDict_SetItem(m, dO, bw, F)
	a = m.M
	if dP < bJ {
		f = F
		g = u
		i = j
		h = bJ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bO = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[144])))
	dR = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[145])))
	d = Fn6064(m, dQ, dR)
	a = m.M
	if d == 0 {
		b = am
		c = 6
		goto a
	}
	I = 7
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		o = I
		p = d
		goto d
	}
	bP = 0
	bQ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[146])))
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
	dU = m.Env.PyDict_SetItem(m, l, dS, dT)
	a = m.M
	if dU < bP {
		f = l
		g = I
		i = d
		h = bP
		goto b
	}
	bR = 0
	bS = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[147])))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[148])))
	dX = m.Env.PyDict_SetItem(m, l, dV, dW)
	a = m.M
	if dX < bR {
		f = l
		g = I
		i = d
		h = bR
		goto b
	}
	an = 0
	J = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	r = Fn6065(m, J+684544, an, dY, dZ, d0, d1)
	a = m.M
	if r == an {
		f = l
		g = I
		i = d
		h = an
		goto b
	}
	d2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
	if K == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G9
	d5 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[151])))
	if d3 != d4 {
		goto Z
	}
	d6 = m.Env.PyDict_SetItem(m, d, bT, r)
	a = m.M
	bU = d6
aa:
	bV = 0
	if bV <= bU {
		goto ab
	}
	f = bV
	g = I
	i = d
	h = r
	goto b
Z:
	d7 = m.Env.PyObject_SetItem(m, d, bT, r)
	a = m.M
	bU = d7
	goto aa
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	x = 10
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		o = x
		p = d
		goto d
	}
	bY = 0
	bZ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[152])))
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[141])))
	ea = m.Env.PyDict_SetItem(m, k, d8, d9)
	a = m.M
	if ea < bY {
		f = bY
		g = x
		i = d
		h = k
		goto b
	}
	b0 = 0
	b1 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[153])))
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	ed = m.Env.PyDict_SetItem(m, k, eb, ec)
	a = m.M
	if ed < b0 {
		f = b0
		g = x
		i = d
		h = k
		goto b
	}
	b2 = 0
	b3 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[154])))
	ef = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[143])))
	eg = m.Env.PyDict_SetItem(m, k, ee, ef)
	a = m.M
	if eg < b2 {
		f = b2
		g = x
		i = d
		h = k
		goto b
	}
	ao = 0
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[147])))
	ei = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[148])))
	ej = m.Env.PyDict_SetItem(m, k, eh, ei)
	a = m.M
	if ej < ao {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	L = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	el = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	en = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
	s = Fn6065(m, L+684560, 8, ek, el, em, en)
	a = m.M
	if s == 0 {
		f = ao
		g = x
		i = d
		h = k
		goto b
	}
	eo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = k
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	if N == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G9
	er = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[157])))
	if ep != eq {
		goto ac
	}
	es = m.Env.PyDict_SetItem(m, d, b5, s)
	a = m.M
	b6 = es
ad:
	b7 = 0
	if b7 <= b6 {
		goto ae
	}
	f = s
	g = x
	i = d
	h = b7
	goto b
ac:
	et = m.Env.PyObject_SetItem(m, d, b5, s)
	a = m.M
	b6 = et
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	ca = 6
	cb = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[144])))
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[113])))
	y = Fn6066(m, eu, ev, d)
	a = m.M
	if y == 0 {
		o = ca
		p = d
		goto d
	}
	ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cc = 0
	cd = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[110])))
	ey = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[144])))
	ez = m.Env.PyDict_SetItem(m, ex, ey, y)
	a = m.M
	if ez < cc {
		f = y
		g = ca
		i = d
		h = cc
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto A
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		goto c
	}
	ci = 0
	cj = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[110])))
	eB = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[158])))
	eC = m.Env.PyDict_SetItem(m, eA, eB, G)
	a = m.M
	if !(ci <= eC) {
		cm = 1
		cn = G
		co = ci
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
F:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH != 0 {
		goto e
	}
	eI = m.G1
	eJ = m.G3
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.Env.PyErr_SetString(m, eK, eI+9068)
	a = m.M
	goto e
H:
	cA = 0
	goto I
}
func Fn6568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, cP, b, d, cQ, cR, aA, cS, cT, cU, x, aB, cV, cW, cX, e int32
	var aC, aD, aE, cY, cZ, aF, aG, V, aH, c0, aI, aa, aJ, aK, B, c1 int32
	var c2, c3, c4, ab, aL, aM, aN, c5, c6, c7, W, aO, ac, aP, ad, aQ int32
	var aR, C, D, aS, aT, f, aU, aV, c8, ae, i, E, c9, da, aW, aX int32
	var aY, aZ, a0, F, G, a1, db, af, dc, H, a2, a3, dd, de, df, a4 int32
	var g, dg, a5, dh, a6, di, dj, y, a7, a8, dk, a9, ba, h, bb, dl int32
	var dm, bc, dn, do, dp, o, bd, dq, dr, be, bf, bg, bh, ds, dt, j int32
	var du, dv, ag, ah, bi, bj, bk, bl, I, p, bm, bn, ai, dw, dx, q int32
	var bo, J, bp, bq, br, bs, bt, dy, k, dz, dA, aj, ak, bu, bv, bw int32
	var bx, K, by, bz, al, dB, dC, dD, L, bA, bB, bC, bD, bE, bF, am int32
	var bG, bH, an, bI, dE, dF, bJ, dG, dH, dI, r, bK, dJ, dK, bL, bM int32
	var bN, bO, dL, dM, l, dN, dO, ao, ap, bP, bQ, bR, bS, N, bT, aq int32
	var bU, bV, O, bW, bX, bY, dP, n, dQ, dR, ar, as, bZ, b0, b1, b2 int32
	var at, P, b3, b4, dS, dT, dU, Q, b5, b6, b7, b8, b9, ca, au, cb int32
	var cc, cd, dV, dW, dX, X, ce, cf, cg, ch, Y, ci, dY, dZ, d0, d1 int32
	var d2, cj, R, ck, cl, cm, cn, av, co, cp, cq, cr, d3, cs, s, t int32
	var u, ct, cu, cv, cw, cx, d4, cy, cz, cA, cB, d5, cC, cD, d6, d7 int32
	var d8, z, A, cE, cF, cG, aw, ax, Z, ay, cH, cI, S, T, U, cJ int32
	var cK, v, w, cL, cM, c, d9, cN, ea, cO int32
	_, _, _ = c4, c7, d8
	az = 0
	cP = m.G0
	b = cP - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cQ {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		cO = az
	}
V:
	m.G0 = b + 80
	return cO
f:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cO = ea
	goto V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6341(m, l0)
	a = m.M
	goto f
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto c
	}
	cN = m.G1
	Fn6537(m)
	a = m.M
	Fn6328(m, cN+79869, c, cN+2057)
	a = m.M
	goto c
g:
	if w == 0 {
		c = v
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		c = v
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cJ {
		v = T
		w = U
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cK
	if cK != 0 {
		v = T
		w = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = T
	w = U
	goto g
l:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if aw == 0 {
		v = ax
		w = ay
		goto g
	}
	S = aw
	T = ax
	U = ay
	goto j
n:
	cG = 0
	aw = cG
	ax = cE
	Z = cF
	ay = cG
	goto l
d:
	if A == 0 {
		c = z
		goto a
	}
	cE = z
	cF = A
	goto n
o:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	cB = 206
	d5 = Fn6559(m)
	a = m.M
	if d5 != 0 {
		z = cB
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	cC = m.G1
	if i != 0 {
		goto W
	}
	cD = 18628
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC + cD
	d6 = m.G38
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cC+37992, b+32)
	a = m.M
	z = cB
	A = i
	goto d
b:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		goto c
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = cx + 1
	goto c
q:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto b
e:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		z = t
		A = u
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		z = t
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = t
	A = u
	goto d
Y:
	cs = 209
	if I == 0 {
		cE = cs
		cF = p
		goto n
	}
	s = I
	t = cs
	u = p
	goto e
Z:
	Fn6351(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
h:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		goto c
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = cr + 1
	goto c
k:
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[162])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a6 == 0 {
		goto aa
	}
	di = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, a5)
	a = m.M
	y = di
ab:
	if y != 0 {
		goto ac
	}
	s = g
	t = 207
	u = 0
	goto e
U:
	if l2 != 0 {
		goto h
	}
	c = 217
	goto a
T:
	if l2 != 0 {
		goto b
	}
	c = 213
	goto a
S:
	if l2 != 0 {
		goto b
	}
	c = 210
	goto a
R:
	cR = m.G5
	if l2 == cR {
		goto ad
	}
	aA = 200
	if l2 == 0 {
		c = aA
		goto a
	}
	cS = m.G1
	cT = m.G13
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+48817)
	a = m.M
	c = aA
	goto a
ad:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	e = m.Env.PyObject_VectorcallMethod(m, cX, b+48, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if e == 0 {
		c = 206
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = m.G21
	if aE == cY {
		goto af
	}
	cZ = m.G20
	if aE != cZ {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 2 {
		B = aF
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		aI = aG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = c0
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aJ <= 1073741823 {
		ad = aa
		aQ = aJ
		aR = V
		goto t
	}
	C = aa
	D = V
u:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		F = C
		G = D
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT == 0 {
		aY = C
		aZ = e
		a0 = D
		goto v
	}
	F = C
	G = D
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	a1 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[161])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, db, af, dc)
	a = m.M
	if H == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		g = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
	g = H
	goto k
v:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	F = aY
	G = a0
	goto i
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	i = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if i != 0 {
		goto ak
	}
	cy = 0
	goto o
x:
	s = e
	t = 206
	u = 0
	goto e
ag:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aj
	}
	goto x
t:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	C = ad
	D = aR
	goto u
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
am:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aP {
		C = ac
		D = W
		goto u
	}
	ad = ac
	aQ = aP
	aR = W
	goto t
s:
	if B < 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c1 = m.G1
	c2 = m.G38
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+88972, b)
	a = m.M
	goto x
af:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK == 2 {
		goto al
	}
	B = aK
	goto s
an:
	ab = 0
	aL = 206
	if B < ab {
		s = e
		t = aL
		u = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	aM = m.G1
	if B == 1 {
		goto ao
	}
	aN = 18628
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM + aN
	c5 = m.G38
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aM+37992, b+16)
	a = m.M
	s = e
	t = aL
	u = ab
	goto e
ao:
	aN = 89434
	goto ap
ak:
	E = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		cy = 1
		goto o
	}
	c9 = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	da = Fn6558(m, c9, 2)
	a = m.M
	if !(0 <= da) {
		aw = E
		ax = 206
		Z = i
		ay = f
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		F = E
		G = i
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		F = E
		G = i
		goto i
	}
	aY = E
	aZ = f
	a0 = i
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto y
	}
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, a3, de)
	a = m.M
	if df != 0 {
		goto aq
	}
	c = 207
	goto a
y:
	a4 = Fn6335(m, af)
	a = m.M
	if a4 != 0 {
		g = a4
		goto k
	}
	c = 207
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	dj = m.Env.PyObject_GetAttr(m, g, a5)
	a = m.M
	y = dj
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dk != y {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G9
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[165])))
	if bb == dl {
		goto as
	}
	dn = m.G22
	if bb != dn {
		goto at
	}
as:
	do = Fn6569(m, h, bc)
	a = m.M
	o = do
au:
	if o != 0 {
		goto av
	}
	c = 208
	goto a
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cd + 1
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	X = m.Env.PyObject_VectorcallMethod(m, dX, b+48, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if X != 0 {
		goto ax
	}
	c = 216
	goto a
at:
	dp = m.Env.PyObject_GetItem(m, h, bc)
	a = m.M
	o = dp
	goto au
av:
	bd = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[166])))
	be = Fn6561(m, o, dr)
	a = m.M
	if !(bd <= be) {
		S = o
		T = 208
		U = bd
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if be == 0 {
		goto ay
	}
	bh = 209
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[167])))
	j = Fn6325(m, dt)
	a = m.M
	if j == 0 {
		c = bh
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G28
	if du == dv {
		goto az
	}
	I = 0
	p = j
	bm = b + 52
	bn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	ai = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[170])))
	if q == 0 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bo + 1
aB:
	J = m.Env.PyObject_Vectorcall(m, p, bm, bn, q)
	a = m.M
	Fn6289(m, I)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if J == 0 {
		c = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		k = J
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = dy
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G28
	if dz == dA {
		goto aD
	}
	K = k
	by = b + 48 | 4
	bz = -2147483645
	al = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	L = Fn6326(m, K, by, bz, 0)
	a = m.M
	Fn6289(m, al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	bC = 210
	if L == 0 {
		c = bC
		goto a
	}
	bD = Fn6536(m, l0, L, b+76)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if bD == 1 {
		goto aF
	}
	if bD != 0 {
		c = bC
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bH
	if bH != 0 {
		goto b
	}
	cv = am
	goto q
ay:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dE = m.G9
	dF = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[165])))
	if bI == dE {
		goto aG
	}
	dG = m.G22
	if bI != dG {
		goto aH
	}
aG:
	dH = Fn6569(m, an, bJ)
	a = m.M
	r = dH
aI:
	if r != 0 {
		goto aJ
	}
	c = 211
	goto a
az:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	I = ah
	p = ag
	bm = b + 48
	bn = 2
	goto aA
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	K = aj
	by = b + 48
	bz = 4
	al = ak
	goto aE
aF:
	Fn6351(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
aH:
	dI = m.Env.PyObject_GetItem(m, an, bJ)
	a = m.M
	r = dI
	goto aI
aJ:
	bK = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[171])))
	bL = Fn6561(m, r, dK)
	a = m.M
	if !(bK <= bL) {
		S = r
		T = 211
		U = bK
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if bL == 0 {
		goto b
	}
	bO = 212
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[172])))
	l = Fn6325(m, dM)
	a = m.M
	if l == 0 {
		c = bO
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dO = m.G28
	if dN == dO {
		goto aO
	}
	N = l
	bT = b + 52
	aq = 0
	bU = -2147483648
aP:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	O = Fn6326(m, N, bT, bU, bV)
	a = m.M
	Fn6289(m, aq)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	if O == 0 {
		c = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = O
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n = dP
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G28
	if dQ == dR {
		goto aR
	}
	at = 0
	P = n
	b3 = -2147483645
	b4 = b + 48 | 4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	Q = Fn6326(m, P, b4, b3, 0)
	a = m.M
	Fn6289(m, at)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	b7 = 213
	if Q == 0 {
		c = b7
		goto a
	}
	b8 = Fn6536(m, l0, Q, b+76)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if b8 == 1 {
		goto aT
	}
	if b8 != 0 {
		c = b7
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cc
	if cc == 0 {
		cv = au
		goto q
	}
	goto b
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	N = ao
	bT = b + 48
	aq = ap
	bU = 1
	goto aP
aR:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	at = as
	P = ar
	b3 = 4
	b4 = b + 48
	goto aS
aT:
	Fn6351(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto P
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	dY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[164])))
	cj = 0
	R = m.Env.PyObject_VectorcallMethod(m, d2, b+48, int32(-2147483644), cj)
	a = m.M
	Fn6289(m, Y)
	a = m.M
	ck = 217
	if R == cj {
		c = ck
		goto a
	}
	cl = Fn6536(m, l0, R, b+76)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	if cl == 1 {
		goto Z
	}
	if cl != 0 {
		c = ck
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
W:
	cD = 89434
	goto X
}
func Fn8110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, ap, cy, Z, aa, aq, ab, ar, ac, cz, cA, as, cB, at, cC int32
	var au, ad, cD, F, cE, cF, cG, G, av, aw, H, ax, ae, af, ay, cH int32
	var az, cI, aA, I, k, ag, cJ, aB, cK, aC, cL, s, cM, aD, aE, aF int32
	var cN, cO, cP, J, aG, aH, aI, cQ, i, cR, aJ, aK, n, cS, aL, aM int32
	var aN, c, cT, aO, aP, o, aQ, aR, aS, K, cU, p, aT, cV, L, ah int32
	var aU, aV, aW, aX, B, t, aY, aZ, a0, C, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, D, cW, ai, q, cX, ba, aj, bb, ak, bc, cY, N, e int32
	var f, cZ, bd, c0, be, c1, c2, d, c3, c4, c5, c6, bf, c7, c8, al int32
	var bg, bh, c9, da, bi, db, bj, dc, bk, dd, de, g, bl, bm, df, dg int32
	var bn, bo, am, bp, bq, br, bs, bt, bu, j, bv, bw, O, bx, by, bz int32
	var bA, bB, bC, dh, bD, di, bE, dj, dk, dl, bF, dm, dn, do, dp, u int32
	var bG, bH, bI, bJ, P, bK, v, w, x, y, dq, bL, dr, ds, dt, bM int32
	var du, dv, dw, dx, h, bN, bO, bP, bQ, dy, dz, dA, dB, dC, an, bR int32
	var bS, dD, ao, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, R, cd, ce, cf, cg, ch, ci, l int32
	var S, cj, ck, cl, T, cm, cn, U, co, cp, cq, V, W, z, A, cr int32
	var cs, r, X, ct, cu, Y, cv, cw, E int32
	var dE int64
	_, _, _ = cG, cM, cP
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	dE = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	if l3 == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 8255
	cM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aD = s + 4318
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto ae
	}
	aE = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto ag
	}
	aF = s + 18628
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, s+88888, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	aI = m.G1
	Fn7925(m, aI+8191, 646, aI+2114)
	a = m.M
	E = 0
c:
	m.G0 = b + 96
	return E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if i != 0 {
		goto ai
	}
	cl = 0
aj:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	cq = m.G1
	Fn7925(m, cq+8191, 662, cq+2114)
	a = m.M
	V = 0
	W = cl
G:
	if W == 0 {
		r = V
		goto i
	}
	z = V
	A = W
j:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		r = z
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		r = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		E = r
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		E = r
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		E = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = r
	goto c
ak:
	cQ = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	i = cQ
	goto F
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	cJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[175])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aC == ag {
		goto ak
	}
	cL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	i = cL
	goto F
C:
	switch l2 + -1 {
	case 0:
		ae = 0
		goto H
	case 1:
		goto al
	default:
		goto ab
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
D:
	ac = 0
	cz = m.G1
	cA = Fn8017(m, l3, l1+l2<<2, b+72, ac, b+64, l2, Z, cz+8255, ac)
	a = m.M
	if cA < ac {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as != 0 {
		ad = as
		goto am
	}
	cB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < at {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = at + 1
an:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	ad = au
am:
	if l2 != 0 {
		I = ad
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD != 0 {
		I = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 89434
	cE = m.G13
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, F+88888, b+32)
	a = m.M
	goto e
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto D
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto E
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if ae != 0 {
		I = ae
		goto d
	}
	cH = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < az {
		goto ar
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = az + 1
ar:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	I = aA
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ae = H
	goto H
ac:
	aD = s + 5029
	goto ad
ae:
	aE = 1
	goto af
ag:
	aF = s + 89434
	goto ah
ai:
	cR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[176])))
	n = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if n == 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cS)+136))
	if aL != 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
	c = n
I:
	cT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[177])))
	o = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if o == 0 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto aw
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	p = o
	aT = aQ
ay:
	cV = m.G28
	if aT == cV {
		goto az
	}
	B = p
	t = 0
	aY = b + 76
	aZ = -2147483648
aA:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = Fn7937(m, B, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	if t == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if C == a5 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ai = cW
aB:
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
		goto aC
	}
	cX = m.G5
	if q != cX {
		goto aD
	}
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ba != 0 {
		ai = ba
		goto aB
	}
	aj = 0
	N = aj
	e = aj
	f = aj
aE:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[178])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto aF
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	d = c1
aG:
	if d != 0 {
		goto aH
	}
	P = 663
n:
	bK = m.G1
	Fn7925(m, bK+8191, P, bK+2114)
	a = m.M
	Fn7926(m, D, b+92, b+84, b+88)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if bL != 0 {
		goto aI
	}
	dr = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dr
M:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if h == 0 {
		goto o
	}
	dy = m.G11
	if h == dy {
		goto P
	}
	dz = m.G12
	if h == dz {
		goto P
	}
	dA = m.G5
	if h != dA {
		goto aJ
	}
P:
	dB = m.G11
	an = base.B2i32(h == dB)
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if an < 0 {
		goto o
	}
	if an != 0 {
		goto aL
	}
	dD = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, dD, v, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
o:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = N
	if R == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		l = d
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cl = l
	goto aj
R:
	if bi == 0 {
		goto aM
	}
	j = d
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = N
	if O == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	dh = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[179])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bE != 0 {
		goto aP
	}
	dj = m.Env.PyObject_Call(m, c, bD, int32(0))
	a = m.M
	u = dj
S:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if u != 0 {
		goto aQ
	}
	l = j
	goto a
U:
	l = 0
	goto a
at:
	c9 = m.G4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetObject(m, da, aK)
	a = m.M
	goto U
au:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, n, i, aJ)
	a = m.M
	if aN == 0 {
		goto U
	}
	c = aN
	goto I
m:
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		l = al
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		l = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = al
	goto a
av:
	c7 = m.G4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetObject(m, c8, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto m
aw:
	K = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, o, i, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = K
	aT = cU
	goto ay
az:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto V
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	B = L
	t = ah
	aY = b + 72
	aZ = 1
	goto aA
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
aT:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bc {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
aU:
	cY = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	N = q
	e = ak
	f = cY
	goto aE
aF:
	c2 = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	d = c2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c3 = m.G11
	if d == c3 {
		goto W
	}
	c4 = m.G12
	if d == c4 {
		goto W
	}
	c5 = m.G5
	if d != c5 {
		goto aV
	}
W:
	c6 = m.G11
	bi = base.B2i32(d == c6)
	goto R
aV:
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bf {
		bi = bf
		goto R
	}
	P = 664
	goto n
aM:
	db = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[175])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bk == 0 {
		goto aW
	}
	dd = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	g = dd
aX:
	bl = 665
	if g == 0 {
		P = bl
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bn = m.Env.PyObject_VectorcallMethod(m, dg, b+72, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bn == bs {
		P = bl
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto X
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	j = bn
	goto aN
aW:
	de = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	g = de
	goto aX
aZ:
	am = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = am
a1:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto v
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp
	goto a1
aP:
	dk = m.G1
	dl = m.Env.Py_EnterRecursiveCall(m, dk+9520)
	a = m.M
	if dl != 0 {
		goto Y
	}
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bF != 0 {
		u = bF
		goto S
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm != 0 {
		goto Y
	}
	dn = m.G1
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, dp, dn+36487)
	a = m.M
Y:
	u = 0
	goto S
aQ:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(bI <= 1073741823) {
		z = j
		A = j
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		z = j
		A = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = j
	A = j
	goto j
aI:
	ds = m.G1
	dt = m.Env.Py_EnterRecursiveCall(m, ds+9520)
	a = m.M
	if dt != 0 {
		goto Z
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du != 0 {
		goto Z
	}
	dv = m.G1
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	m.Env.PyErr_SetString(m, dx, dv+36487)
	a = m.M
Z:
	h = 0
	goto M
aJ:
	dC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	an = dC
	goto aK
aL:
	if v == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if w == bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if x == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if Q == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if !(ca <= 1073741823) {
		V = b9
		W = d
		goto G
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	V = cb
	W = d
	goto G
}
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dl, b, c, aq, ar, as, a4, at, a5, a6, dm, dn, a7, do, a8, dp int32
	var Q, a9, au, av, ba, dq, bb, dr, t, ds, bc, bd, be, dt, du, dv int32
	var R, bf, bg, S, bh, bi, bj, bk, bl, bm, e, h, bn, bo, dw, bp int32
	var dx, bq, dy, dz, l, br, bs, T, dA, dB, dC, U, dD, aw, ax, bt int32
	var bu, bv, dE, bw, dF, dG, dH, dI, d, bx, dJ, dK, by, dL, dM, bz int32
	var bA, ay, o, bB, bC, dN, dO, az, aA, bD, bE, dP, n, u, bF, bG int32
	var aB, p, bH, v, i, j, dQ, dR, V, bI, bJ, aC, bK, bL, aD, bM int32
	var dS, aE, dT, G, bN, bO, dU, dV, dW, bP, f, dX, bQ, dY, bR, dZ int32
	var d0, w, bS, d1, d2, W, aF, bT, bU, bV, bW, bX, x, H, bY, bZ int32
	var y, b0, b1, b2, b3, b4, b5, b6, d3, b7, b8, b9, ca, I, J, K int32
	var cb, cc, cd, d4, z, A, d5, aG, ce, d6, k, aH, cf, d7, q, cg int32
	var ch, ci, cj, ck, cl, cm, d8, aI, d9, L, cn, co, ea, eb, ec, cp int32
	var g, ed, cq, ee, cr, ef, eg, X, aJ, eh, ei, Y, aK, cs, ct, cu int32
	var cv, N, cw, cx, cy, cz, B, Z, cA, cB, aL, cC, cD, cE, cF, cG int32
	var ej, cH, cI, ek, el, cJ, cK, em, en, eo, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, aa, ab, ac, ad, ae, aM, aN, aO, O, aP, aQ, aR, aS, aT int32
	var aU, cT, cU, cV, cW, cX, aV, aW, aX, aY, aZ, a0, a1, af, cY, cZ int32
	var ag, C, ah, ai, a2, D, aj, c0, c1, c2, c3, c4, c5, c6, a3, ak int32
	var al, am, an, c7, c8, r, E, F, s, c9, da, db, dc, dd, de, ao int32
	var df, dg, ap, dh, di, dj, dk, P int32
	_, _, _ = ds, dv, dH
	dl = m.G0
	b = dl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto aa
	}
	P = 0
c:
	m.G0 = b + 96
	return P
aa:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	if l3 == aq {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar <= -1 {
		goto a
	}
	if ar == 0 {
		goto z
	}
	switch l2 + -1 {
	case 0:
		goto A
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44151
	ds = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ad
	}
	bc = t + 4318
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	if l2 < 1 {
		goto af
	}
	bd = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	if l2 < 1 {
		goto ah
	}
	be = t + 18628
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	dt = m.G13
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, t+88888, b)
	a = m.M
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bl = m.G1
	Fn9206(m, bl+44034, 235, bl+2134)
	a = m.M
	P = 0
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bo + 1
aj:
	dw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[181])))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bq == 0 {
		goto ak
	}
	dy = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	l = dy
al:
	if l != 0 {
		goto am
	}
	cV = e
	cW = 236
	cX = 0
an:
	aV = 0
	aW = aV
	aX = aV
	aY = cV
	aZ = aV
	a0 = cW
	a1 = cX
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
h:
	ag = aZ
	C = aX
	ah = aY
	ai = aW
	a2 = a0
	D = a1
D:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto i
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	c6 = m.G1
	Fn9206(m, c6+44034, a2, c6+2134)
	a = m.M
	a3 = 0
	if l == a3 {
		r = ag
		E = a3
		F = ah
		s = ai
		goto l
	}
	ak = ag
	al = a3
	am = ah
	an = ai
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		r = ak
		E = al
		F = am
		s = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = ak
	E = al
	F = am
	s = an
l:
	if s == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto E
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ap == 0 {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dj {
		P = E
		goto c
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		P = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = E
	goto c
d:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	e = bm
	goto g
ap:
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bf {
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bg
	if bg != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
z:
	switch l2 + -1 {
	case 0:
		au = aq
		goto F
	case 1:
		goto aq
	default:
		goto ac
	}
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	a6 = 0
	dm = m.G1
	dn = Fn9333(m, l3, l1+l2<<2, b+48, c, b+40, a6, ar, dm+44151, 1)
	a = m.M
	if dn < a6 {
		goto ap
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a7 != 0 {
		e = a7
		goto g
	}
	do = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a8 {
		goto d
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8 + 1
	goto d
ab:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	goto A
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	if au != 0 {
		e = au
		goto g
	}
	dq = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bb {
		goto d
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = bb + 1
	goto d
aq:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	au = Q
	goto F
ad:
	bc = t + 5029
	goto ae
af:
	bd = 1
	goto ag
ah:
	be = t + 89434
	goto ai
ak:
	dz = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	l = dz
	goto al
am:
	br = 0
	bs = m.G5
	if e == bs {
		I = br
		J = br
		K = bs
		goto e
	}
	T = 0
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[182])))
	dC = m.Env.PyObject_HasAttrWithError(m, e, dB)
	a = m.M
	switch dC + 1 {
	case 0:
		aW = T
		aX = T
		aY = e
		aZ = T
		a0 = 238
		a1 = T
		goto C
	case 1:
		goto av
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = e
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G9
	dK = m.G1
	if bx == dJ {
		goto ax
	}
	by = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[182])))
	dL = m.G22
	if bx != dL {
		goto ay
	}
ax:
	dM = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		n = d
		u = 1
		goto b
	}
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + bA
	n = d
	u = bA
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		p = n
		bH = u
		goto G
	}
	bF = 240
	bG = 0
az:
	aB = 0
	ag = aB
	C = aB
	ah = d
	ai = aB
	a2 = bF
	D = bG
	goto D
q:
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	aW = aP
	aX = aQ
	aY = aU
	aZ = aR
	a0 = aS
	a1 = aT
	goto C
r:
	O = p
	aP = V
	aQ = aM
	aR = aC
	aS = aN
	aT = aO
	aU = d
	goto q
I:
	aM = v
	aN = 241
	aO = 0
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cb = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aA:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	d4 = m.Env.PyDict_Size(m, c)
	a = m.M
	if cb != d4 {
		cJ = I
		cK = J
		goto J
	}
	z = I
	A = J
aB:
	d5 = m.Env.PyDict_Next(m, c, b+80, b+48, b+92)
	a = m.M
	if d5 == 0 {
		goto aC
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		k = aG
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ce + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k = d6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		q = aH
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = d7
aE:
	if z == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if A == ci {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	cm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[183])))
	aI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[184])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aI, d9)
	a = m.M
	if L == cl {
		goto aF
	}
	cn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cn {
		g = L
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cn + 1
	g = L
K:
	ed = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[185])))
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cr == 0 {
		goto aG
	}
	ef = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, h, cq)
	a = m.M
	X = ef
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	aJ = 243
	if X != 0 {
		goto aI
	}
	aa = k
	ab = g
	ac = q
	ad = aJ
	ae = 0
u:
	O = c
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = K
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	dD = m.G9
	aw = Fn9204(m, dD, b+52, -2147483647, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	if aw == 0 {
		ax = 0
		ag = ax
		C = ax
		ah = e
		ai = ax
		a2 = 239
		D = U
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	dE = m.G5
	if aw != dE {
		d = aw
		goto aw
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 13808
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, bw+89139, b+32)
	a = m.M
	dI = m.G5
	cV = dI
	cW = 240
	cX = bv
	goto an
G:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	i = v
	j = v
aJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dR = Fn9372(m, p, dQ, b+84, b+88, b+76, bH)
	a = m.M
	switch dR + 1 {
	case 0:
		O = p
		aP = i
		aQ = v
		aR = j
		aS = 240
		aT = 0
		aU = d
		goto q
	case 1:
		goto aK
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	bM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[183])))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[184])))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aE, dT)
	a = m.M
	if G == aD {
		goto aL
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		f = G
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
	f = G
M:
	dX = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[185])))
	dY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bR == 0 {
		goto aM
	}
	dZ = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, h, bQ)
	a = m.M
	w = dZ
aN:
	bS = 241
	if w == 0 {
		aM = v
		aN = bS
		aO = f
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = m.G28
	if d1 == d2 {
		goto aO
	}
	bX = -2147483645
	x = 0
	H = f
	bY = b + 48 | 4
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	bZ = 0
	y = Fn9204(m, H, bY, bX, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if x == bZ {
		goto x
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto O
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b6 = 0
	if y == b6 {
		goto aQ
	}
	d3 = m.Env.PyObject_SetItem(m, l, V, y)
	a = m.M
	if 0 <= d3 {
		goto aR
	}
aQ:
	aM = 0
	aN = bS
	aO = b6
	goto r
P:
	p = o
	bH = 0
	goto G
ay:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	if by == ay {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	o = m.Env.PyObject_VectorcallMethod(m, by, b+48, int32(-2147483647), int32(0))
	a = m.M
	if o != 0 {
		goto aT
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bF = 240
	bG = bB
	goto az
aS:
	dP = m.Env.PyObject_GetIter(m, d)
	a = m.M
	n = dP
	u = ay
	goto b
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = m.G21
	if bC == dN {
		goto P
	}
	dO = m.G20
	if bC == dO {
		goto P
	}
	az = m.Env.PyObject_GetIter(m, o)
	a = m.M
	aA = 0
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		n = az
		u = aA
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		n = az
		u = aA
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = az
	u = aA
	goto b
aK:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b9 {
		I = i
		J = j
		K = d
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ca
	if ca != 0 {
		I = i
		J = j
		K = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = i
	J = j
	K = d
	goto e
aL:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aU
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bO, dV)
	a = m.M
	if dW == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bP = Fn9209(m, aE)
	a = m.M
	if bP == 0 {
		goto I
	}
	f = bP
	goto M
aM:
	d0 = m.Env.PyObject_GetAttr(m, h, bQ)
	a = m.M
	w = d0
	goto aN
aO:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + 1
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aW:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bX = 4
	x = W
	H = aF
	bY = b + 48
	goto aP
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i = V
	j = aC
	goto aJ
S:
	cS = 0
	aa = k
	ab = cS
	ac = q
	ad = cR
	ae = cS
	goto u
T:
	cR = 243
	goto S
aC:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto U
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		cQ = cN
		goto aX
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	cQ = cP
aX:
	ak = A
	al = cQ
	am = K
	an = z
	goto ao
J:
	em = m.G1
	en = m.G6
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+33398)
	a = m.M
	aa = cJ
	ab = 0
	ac = cK
	ad = 242
	ae = cd
	goto u
V:
	cJ = k
	cK = q
	goto J
aF:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto aY
	}
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, co, eb)
	a = m.M
	if ec == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cp = Fn9209(m, aI)
	a = m.M
	if cp == 0 {
		goto T
	}
	g = cp
	goto K
aG:
	eg = m.Env.PyObject_GetAttr(m, h, cq)
	a = m.M
	X = eg
	goto aH
aI:
	eh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ei = m.G28
	if eh == ei {
		goto aZ
	}
	N = g
	cw = -2147483645
	cx = 0
	cy = b + 48 | 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	cz = 0
	B = Fn9204(m, N, cy, cw, cz)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == cz {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if B == 0 {
		cR = aJ
		goto S
	}
	cG = 0
	ej = m.Env.PyObject_SetItem(m, l, k, B)
	a = m.M
	if cG <= ej {
		goto a1
	}
	aa = k
	ab = cG
	ac = q
	ad = aJ
	ae = B
	goto u
aZ:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ct {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ct + 1
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	N = aK
	cw = 4
	cx = Y
	cy = b + 48
	goto a0
a1:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+84))
	el = m.Env.PyDict_Size(m, c)
	a = m.M
	if ek == el {
		z = k
		A = q
		goto aB
	}
	goto V
	goto V
}
func Fn10201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aL, cK, V, aM, aj, aN, ak, aO, cL, cM, al, aP, am, aQ int32
	var W, cN, cO, cP, cQ, cR, aR, an, ao, aS, cS, aT, aU, ap, x, y int32
	var cT, cU, cV, cW, aV, f, aW, aq, aX, cX, cY, c, aY, aZ, cZ, c0 int32
	var c1, c2, a0, a1, u, a2, a3, c3, ar, c4, E, a4, a5, c5, c6, c7 int32
	var a6, l, c8, a7, c9, a8, da, db, j, a9, ba, bb, bc, dc, dd, F int32
	var bd, be, de, df, as, at, bf, bg, bh, bi, bj, z, G, bk, p, bl int32
	var bm, bn, bo, bp, bq, dg, br, dh, bs, di, dj, g, bt, bu, dk, bv int32
	var dl, bw, au, dm, dn, bx, do, dp, dq, dr, by, d, bz, bA, bB, bC int32
	var ds, av, dt, H, bD, bE, du, dv, dw, bF, n, dx, bG, dy, bH, dz int32
	var dA, q, bI, bJ, dB, bK, dC, bL, dD, dE, v, bM, e, bN, bO, bP int32
	var bQ, aw, dF, bR, bS, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var X, dR, Y, ax, bT, k, bU, dS, dT, dU, bV, I, bW, bX, bY, dV int32
	var dW, r, bZ, b0, b1, b2, b3, b4, dX, b5, dY, b6, dZ, d0, h, b7 int32
	var b8, d1, b9, d2, ca, ay, d3, d4, az, cb, d5, d6, d7, d8, cc, cd int32
	var A, ce, cf, J, K, L, N, cg, ch, ci, cj, ck, B, C, D, cl int32
	var aA, aB, aC, aD, aE, aF, cm, aG, aH, aI, aJ, aK, cn, co, O, P int32
	var Q, w, cp, cq, Z, aa, ab, cr, cs, R, S, s, t, ct, cu, ac int32
	var ad, cv, cw, cx, cy, i, cz, o, ae, cA, cB, af, cC, cD, T, ag int32
	var d9, ea, eb, ah, cE, cF, ai, cG, cH, cI, U int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	if l3 == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto s
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 54069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 18628
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, W+88888, b)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto k
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cI = m.G1
	Fn10105(m, cI+54002, 66, cI+2256)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 54069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 18628
	d9 = m.G13
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ag+88888, b+32)
	a = m.M
	goto e
ad:
	T = x + 2
	goto b
ae:
	T = x + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c != 0 {
		goto ag
	}
	i = 70
a:
	cz = m.G1
	Fn10105(m, cz+54002, i, cz+2256)
	a = m.M
	o = 0
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		U = o
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		U = o
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		U = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	U = o
	goto g
v:
	aR = (2 - l2) & 3
	if aR == 0 {
		ap = l2
		goto ah
	}
	an = l2
	ao = b + 56 + l2<<2
	aS = aR
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		T = an
		goto b
	}
	aT = an + 1
	aU = aS + -1
	if aU != 0 {
		an = aT
		ao = ao + 4
		aS = aU
		goto ai
	}
	ap = aT
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ap
	y = b + 56 + ap<<2
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if cT == 0 {
		T = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cU != 0 {
		goto ak
	}
	T = x + 1
	goto b
aa:
	cQ = m.G1
	cR = Fn10190(m, l3, aM, b+80, b+56, l2, V, cQ+54069)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
s:
	if l2 != 2 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto h
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	cL = m.G1
	cM = Fn10190(m, l3, aM, b+80, b+56, l2, V, cL+54069)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto t
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cV == 0 {
		goto ad
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cW == 0 {
		goto ae
	}
	aV = x + 4
	if aV != 2 {
		x = aV
		y = y + 16
		goto aj
	}
	goto h
ag:
	cZ = m.G11
	if c == cZ {
		goto w
	}
	c0 = m.G12
	if c == c0 {
		goto w
	}
	c1 = m.G5
	if c != c1 {
		goto ap
	}
w:
	c2 = m.G11
	a1 = base.B2i32(c == c2)
aq:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 != 0 {
		goto ar
	}
	if 1073741823 < u {
		goto x
	}
	a2 = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[190])))
	ar = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[191])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if E == 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		l = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	l = E
y:
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[192])))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto at
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	j = da
au:
	if j != 0 {
		goto av
	}
	Z = 71
	aa = 0
	ab = l
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		R = Z
		S = aa
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		R = Z
		S = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = Z
	S = aa
m:
	if S == 0 {
		i = R
		goto a
	}
	s = R
	t = S
d:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		i = s
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu == 0 {
		cx = s
		cy = t
		goto z
	}
	i = s
	goto a
z:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	i = cx
	goto a
A:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		i = ac
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		i = ac
		goto a
	}
	cx = ac
	cy = ad
	goto z
ap:
	a0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto aq
	}
	ac = 70
	ad = c
	goto A
ar:
	if 1073741823 < u {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		o = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = c
	goto c
as:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a5, c6)
	a = m.M
	if c7 != 0 {
		goto ax
	}
	i = 71
	goto a
B:
	a6 = Fn10108(m, ar)
	a = m.M
	if a6 != 0 {
		l = a6
		goto y
	}
	i = 71
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
at:
	db = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	j = db
	goto au
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
ay:
	bc = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	F = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if F == 0 {
		s = 71
		t = j
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G28
	if de == df {
		goto az
	}
	bj = b + 84
	z = 0
	G = j
	bk = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	p = Fn10130(m, G, bj, bk)
	a = m.M
	if z == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if p != 0 {
		goto aB
	}
	i = 71
	goto a
az:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bj = b + 80
	z = at
	G = as
	bk = 2
	goto aA
aB:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[194])))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bs == 0 {
		goto aE
	}
	di = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	g = di
aF:
	if g != 0 {
		goto aG
	}
	K = p
	L = 72
	N = 0
i:
	cg = 0
	aB = K
	aC = L
	aD = N
	aE = cg
	aF = cg
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cm {
		O = aC
		P = aD
		Q = aE
		w = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	cn = cm
aI:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = co
	if co != 0 {
		O = aH
		P = aI
		Q = aJ
		w = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	O = aH
	P = aI
	Q = aJ
	w = aK
o:
	if w == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if Q == 0 {
		R = O
		S = P
		goto m
	}
	Z = O
	aa = P
	ab = Q
	goto aw
aE:
	dj = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	g = dj
	goto aF
j:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		O = 73
		P = B
		Q = C
		w = D
		goto o
	}
	aA = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		aG = d
		aH = 73
		aI = B
		aJ = C
		aK = D
		cn = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = d
	aC = 73
	aD = B
	aE = C
	aF = D
	goto aH
H:
	ck = 0
	B = ck
	C = ck
	D = cj
	goto j
I:
	cj = 0
	goto H
J:
	ci = 0
	B = ch
	C = ci
	D = ci
	goto j
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[195])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bw == 0 {
		goto aJ
	}
	au = 72
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+9520)
	a = m.M
	if dn != 0 {
		s = au
		t = g
		goto d
	}
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, g, bv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bx != 0 {
		d = bx
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		s = au
		t = g
		goto d
	}
	dp = m.G1
	dq = m.G16
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+36487)
	a = m.M
	s = au
	t = g
	goto d
L:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aK:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[190])))
	av = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[191])))
	dt = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ds, av, dt)
	a = m.M
	if H == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		n = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	n = H
N:
	dx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[192])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bH == 0 {
		goto aM
	}
	dz = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	q = dz
aN:
	if q == 0 {
		ch = n
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[196])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bL == 0 {
		goto aO
	}
	dD = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aq, bK)
	a = m.M
	v = dD
aP:
	if v != 0 {
		goto aQ
	}
	bM = 0
	B = bM
	C = q
	D = bM
	goto j
aJ:
	by = m.Env.PyObject_Call(m, g, bv, int32(0))
	a = m.M
	if by != 0 {
		d = by
		goto L
	}
	s = 72
	t = g
	goto d
aL:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aR
	}
	du = m.G15
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn10108(m, av)
	a = m.M
	if bF == 0 {
		goto I
	}
	n = bF
	goto N
aM:
	dA = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	q = dA
	goto aN
aO:
	dE = m.Env.PyObject_GetAttr(m, aq, bK)
	a = m.M
	v = dE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	e = Fn10130(m, q, b+84, -2147483647)
	a = m.M
	if e == 0 {
		B = v
		C = q
		D = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G10
	if aw != dF {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR <= 1073741823 {
		goto aT
	}
	k = e
q:
	bU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = Fn10198(m, b+80, dU+4, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if I == 0 {
		ch = k
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	bY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	r = m.Env.PyObject_VectorcallMethod(m, dW, b+68, int32(-2147483645), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if r != 0 {
		goto aU
	}
	i = 73
	goto a
V:
	if 1073741823 < ax {
		k = Y
		goto q
	}
	bT = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto q
aS:
	dG = m.G26
	if aw != dG {
		goto aV
	}
	dH = m.G26
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = dJ
W:
	if X == 0 {
		cj = e
		goto H
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	ax = dR
	goto V
aT:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	Y = e
	ax = bS
	goto V
aV:
	dK = m.G27
	if aw == dK {
		dL = m.G27
		dM = *(*int32)(unsafe.Add(a, uint32(dL)+44))
		dN = m.T0[dM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = dN
		goto W
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[200])))
	dQ = m.Env.PyObject_Format(m, e, dP)
	a = m.M
	X = dQ
	goto W
aU:
	dX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[194])))
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b6 == 0 {
		goto aW
	}
	dZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, r, b5)
	a = m.M
	h = dZ
aX:
	if h != 0 {
		goto aY
	}
	ac = 74
	ad = r
	goto A
aW:
	d0 = m.Env.PyObject_GetAttr(m, r, b5)
	a = m.M
	h = d0
	goto aX
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	d1 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[201])))
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d2)+64))
	if ca == 0 {
		goto aZ
	}
	ay = 74
	d3 = m.G1
	d4 = m.Env.Py_EnterRecursiveCall(m, d3+9520)
	a = m.M
	if d4 == 0 {
		goto a0
	}
	K = h
	L = ay
	N = 0
	goto i
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	if J == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	if J != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	o = A
	goto c
aZ:
	cc = 0
	cd = m.Env.PyObject_Call(m, h, b9, cc)
	a = m.M
	if cd != 0 {
		A = cd
		goto Y
	}
	K = h
	L = 74
	N = cc
	goto i
a0:
	az = 0
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, h, b9, az)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		A = cb
		goto Y
	}
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		K = h
		L = ay
		N = az
		goto i
	}
	d6 = m.G1
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+36487)
	a = m.M
	K = h
	L = ay
	N = az
	goto i
}
