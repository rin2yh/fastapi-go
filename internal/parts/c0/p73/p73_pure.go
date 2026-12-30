//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p72"
	"unsafe"
)

func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, b, aL, dq, X, aM, ar, aN, as, aO, at, dr, ds, au, aP, av int32
	var aQ, Y, dt, du, dv, aw, dw, dx, aR, ax, ay, aS, dy, aT, aU, az int32
	var C, D, dz, dA, dB, dC, aV, dD, u, c, dE, dF, dG, aW, L, aX int32
	var dH, dI, aY, aZ, aA, a0, dJ, a1, dK, a2, dL, dM, E, aB, a3, a4 int32
	var a5, dN, dO, a6, dP, a7, dQ, dR, v, N, a8, a9, ba, dS, dT, bb int32
	var bc, bd, be, dU, bf, dV, bg, dW, dX, j, bh, bi, w, dY, dZ, k int32
	var bj, aC, bk, bl, bm, d0, d1, d2, d3, bn, bo, bp, bq, br, bs, d4 int32
	var aD, d5, O, bt, bu, d6, d7, d8, bv, o, d9, bw, ea, bx, eb, ec int32
	var p, by, bz, ed, ee, aE, aF, bA, bB, bC, bD, F, P, bE, bF, ef int32
	var eg, Z, bG, bH, bI, bJ, bK, bL, eh, bM, ei, bN, ej, ek, bO, el int32
	var bP, em, bQ, en, eo, q, ep, bR, eq, bS, er, es, G, bT, bU, bV int32
	var bW, bX, et, eu, bY, ev, bZ, ew, ex, r, ey, b0, ez, b1, eA, eB int32
	var b2, b3, b4, b5, eC, b6, eD, b7, eE, eF, s, b8, eG, b9, eH, ca int32
	var eI, eJ, H, cb, cc, eK, eL, aa, cd, ce, cf, cg, ch, ci, cj, ab int32
	var eM, eN, ac, ck, cl, cm, cn, eO, co, eP, cp, eQ, eR, h, cq, eS int32
	var eT, cr, cs, ct, ad, eU, cu, eV, ae, aG, af, ag, cv, g, ah, Q int32
	var i, l, eW, eX, cw, eY, aH, cx, aI, cy, aJ, cz, aK, cA, cB, eZ int32
	var e0, e1, cC, cD, e2, cE, e3, cF, e4, e5, e6, e7, cG, cH, cI, cJ int32
	var f, R, cK, cL, cM, cN, e8, e9, n, cO, cP, cQ, cR, fa, fb, fc int32
	var fd, cS, cT, cU, cV, cW, fe, ff, ai, cX, cY, cZ, c0, I, x, y int32
	var c1, c2, c3, c4, c5, c6, c7, c8, z, t, A, B, c9, da, S, T int32
	var U, db, dc, aj, ak, al, d, e, dd, J, K, de, df, am, dg, dh int32
	var an, di, dj, V, ao, fg, fh, fi, ap, dk, dl, aq, dm, dn, do, W int32
	var fj int64
	_, _ = dv, fi
	dp = m.G0
	b = dp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dq
	fj = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fj
	if l3 == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto d
	}
	if X == 0 {
		goto v
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto w
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 72344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24710
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, Y+98279, b)
	a = m.M
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	do = m.G1
	Fn2586(m, do+72296, 241, do+1061)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 72344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 24710
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ao+98279, b+32)
	a = m.M
	goto d
af:
	V = C + 2
	goto c
ag:
	V = C + 3
	goto c
g:
	dD = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	if dE == 0 {
		goto x
	}
	dF = m.G5
	if u != dF {
		goto ah
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
	aW = 242
	L = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if L != 0 {
		goto ai
	}
	d = 0
	e = aW
a:
	dd = m.G1
	Fn2586(m, dd+72296, e, dd+1061)
	a = m.M
	J = d
	K = 0
y:
	if J == 0 {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto p
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto p
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == 0 {
		W = K
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		W = K
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		W = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = K
	goto f
z:
	aR = (2 - l2) & 3
	if aR == 0 {
		az = l2
		goto aj
	}
	ax = l2
	ay = b + 56 + l2<<2
	aS = aR
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dy == 0 {
		V = ax
		goto c
	}
	aT = ax + 1
	aU = aS + -1
	if aU != 0 {
		ax = aT
		ay = ay + 4
		aS = aU
		goto ak
	}
	az = aT
aj:
	if uint32(l2+1) < 3 {
		goto g
	}
	C = az
	D = b + 56 + az<<2
al:
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if dz == 0 {
		V = C
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if dA != 0 {
		goto am
	}
	V = C + 1
	goto c
ac:
	aw = 0
	dw = m.G1
	dx = Fn2696(m, l3, aM, b+64, aw, b+56, l2, X, dw+72344, aw)
	a = m.M
	if dx < aw {
		goto d
	}
	goto z
v:
	if l2 != 2 {
		goto ae
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aP + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	goto g
w:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = 0
	dr = m.G1
	ds = Fn2696(m, l3, aM, b+64, at, b+56, l2, X, dr+72344, at)
	a = m.M
	if ds < at {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto w
am:
	dB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dB == 0 {
		goto af
	}
	dC = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dC == 0 {
		goto ag
	}
	aV = C + 4
	if aV != 2 {
		C = aV
		D = D + 16
		goto al
	}
	goto g
h:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = aj
	e = ak
	goto a
q:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		d = S
		e = T
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		d = S
		e = T
		goto a
	}
	aj = S
	ak = T
	al = U
	goto h
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if B == 0 {
		d = z
		e = A
		goto a
	}
	S = z
	T = A
	U = B
	goto q
B:
	c8 = 0
	z = c8
	t = c6
	A = c7
	B = c8
	goto b
x:
	dU = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[3])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bg == 0 {
		goto ar
	}
	dW = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	j = dW
as:
	bh = 244
	if j != 0 {
		goto at
	}
	d = 0
	e = bh
	goto a
ah:
	dJ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[4])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if a2 == 0 {
		goto au
	}
	dL = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	E = dL
av:
	aB = 0
	a3 = 243
	if E == aB {
		d = aB
		e = a3
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	dN = m.G5
	if E == dN {
		goto x
	}
	dO = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[4])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if a7 == 0 {
		goto aw
	}
	dQ = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	v = dQ
ax:
	if v == 0 {
		d = aB
		e = a3
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	N = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if N != 0 {
		goto ay
	}
	c6 = v
	c7 = 243
	goto B
ai:
	aX = 0
	dH = m.G23
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Fn2620(m, dI, L, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aY {
		d = aX
		e = aW
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ
	aA = 0
	a0 = 242
	if aZ == aA {
		aj = aA
		ak = a0
		al = L
		goto h
	}
	d = aA
	e = a0
	goto a
au:
	dM = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	E = dM
	goto av
aw:
	dR = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	v = dR
	goto ax
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	ba = 0
	dS = m.G23
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	Fn2620(m, dT, N, ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(bb <= 1073741823) {
		d = ba
		e = 243
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	bd = 0
	be = 243
	if bc != 0 {
		d = bd
		e = be
		goto a
	}
	aj = bd
	ak = be
	al = N
	goto h
ar:
	dX = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	j = dX
	goto as
at:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bi + 1
az:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483647), w)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto r
	}
	aC = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bl = aC
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk
aA:
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		d = w
		e = bh
		goto a
	}
	d0 = m.G31
	if k == d0 {
		goto E
	}
	d1 = m.G30
	if k == d1 {
		goto E
	}
	d2 = m.G5
	if k != d2 {
		goto aB
	}
E:
	d3 = m.G31
	bp = base.B2i32(k == d3)
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if bp == 0 {
		goto i
	}
	bs = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aD, d5)
	a = m.M
	if O == 0 {
		goto aD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		o = O
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bt + 1
	o = O
G:
	d9 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[8])))
	ea = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bx == 0 {
		goto aE
	}
	eb = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	p = eb
aF:
	if p != 0 {
		goto aG
	}
	c6 = o
	c7 = 245
	goto B
j:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if y == 0 {
		d = w
		e = x
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		d = w
		e = x
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	c5 = 0
	if c4 != 0 {
		d = c5
		e = x
		goto a
	}
	aj = c5
	ak = x
	al = y
	goto h
aB:
	bn = 0
	bo = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bn <= bo {
		bp = bo
		goto aC
	}
	I = k
	x = 244
	y = bn
	goto j
i:
	eh = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[4])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bN == 0 {
		goto aH
	}
	ej = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, u)
	a = m.M
	bO = ej
aI:
	if 0 <= bO {
		goto aJ
	}
	d = 0
	e = 246
	goto a
aD:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto I
	}
	d6 = m.G11
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bu, d7)
	a = m.M
	if d8 != 0 {
		goto aK
	}
	d = w
	e = 245
	goto a
I:
	bv = Fn2589(m, aD)
	a = m.M
	if bv != 0 {
		o = bv
		goto G
	}
	d = w
	e = 245
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	ec = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	p = ec
	goto aF
aG:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ee = m.G43
	if ed == ee {
		goto aL
	}
	F = 0
	P = p
	bE = b + 64 | 4
	bF = -2147483645
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	Z = Fn2590(m, P, bE, bF)
	a = m.M
	if F == 0 {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if Z != 0 {
		goto aN
	}
	d = 0
	e = 245
	goto a
aL:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bB + 1
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	F = aF
	P = aE
	bE = b + 64
	bF = 4
	goto aM
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto i
aH:
	ek = m.Env.PyObject_SetAttr(m, c, bM, u)
	a = m.M
	bO = ek
	goto aI
aJ:
	el = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[10])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bQ == 0 {
		goto aQ
	}
	en = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	q = en
aR:
	if q != 0 {
		goto aS
	}
	d = 0
	e = 248
	goto a
aQ:
	eo = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	q = eo
	goto aR
aS:
	ep = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[11])))
	eq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bS == 0 {
		goto aT
	}
	er = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, q, bR)
	a = m.M
	G = er
aU:
	bT = 0
	if G != 0 {
		goto aV
	}
	I = q
	x = 248
	y = bT
	goto j
aT:
	es = m.Env.PyObject_GetAttr(m, q, bR)
	a = m.M
	G = es
	goto aU
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	et = m.G5
	if G != et {
		goto k
	}
	eu = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[10])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bZ == 0 {
		goto aW
	}
	ew = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	r = ew
aX:
	if r != 0 {
		goto aY
	}
	d = 0
	e = 251
	goto a
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aZ:
	eC = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[12])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if b7 == 0 {
		goto a0
	}
	eE = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	s = eE
a1:
	b8 = 252
	if s != 0 {
		goto a2
	}
	I = c
	x = b8
	y = bT
	goto j
aW:
	ex = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	r = ex
	goto aX
aY:
	ey = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11])))
	ez = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if b1 == 0 {
		goto a3
	}
	eA = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, r, b0, u)
	a = m.M
	b2 = eA
a4:
	if 0 <= b2 {
		goto a5
	}
	S = 0
	T = 251
	U = r
	goto q
a3:
	eB = m.Env.PyObject_SetAttr(m, r, b0, u)
	a = m.M
	b2 = eB
	goto a4
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto k
a0:
	eF = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	s = eF
	goto a1
a2:
	eG = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[13])))
	eH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ca == 0 {
		goto a6
	}
	eI = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, s, b9)
	a = m.M
	H = eI
a7:
	if H != 0 {
		goto a8
	}
	I = c
	x = b8
	y = s
	goto j
a6:
	eJ = m.Env.PyObject_GetAttr(m, s, b9)
	a = m.M
	H = eJ
	goto a7
a8:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if aa == 0 {
		d = 0
		e = 252
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a9:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483647), ab)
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
	if ac == 0 {
		d = ab
		e = 254
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	eO = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[16])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cp == 0 {
		goto ba
	}
	eQ = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	h = eQ
bb:
	if h != 0 {
		goto bc
	}
	d = ab
	e = 258
	goto a
ba:
	eR = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	h = eR
	goto bb
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eS = m.G20
	if cq == eS {
		goto bd
	}
	eT = m.G21
	if cq != eT {
		goto be
	}
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if cr <= 1073741823 {
		goto bf
	}
	g = h
	ah = 0
	Q = 0
t:
	i = 0
	l = ah
l:
	if Q != 0 {
		goto bg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eX = m.G20
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eW != eX {
		goto bh
	}
	if cw <= l {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(eY+l<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cx < 1073741824 {
		aJ = aH
		cz = cx
		goto U
	}
	aK = aH
V:
	f = aK
	R = l + 1
bi:
	if i == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
bj:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	n = m.Env.PyObject_VectorcallMethod(m, e9, b+64, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto W
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cQ = 259
	cR = 0
	if n != 0 {
		goto bk
	}
	z = f
	t = g
	A = cQ
	B = cR
	goto b
X:
	if 1073741823 < aG {
		g = ae
		ah = af
		Q = ag
		goto t
	}
	cv = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		g = ae
		ah = af
		Q = ag
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = ae
	ah = af
	Q = ag
	goto t
be:
	ad = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if ad != 0 {
		goto bl
	}
	S = 0
	T = 258
	U = h
	goto q
bf:
	cs = cr + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cs
	ct = 0
	ae = h
	aG = cs
	af = ct
	ag = ct
	goto X
bl:
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eU)+112))
	if cu == 0 {
		z = 0
		t = ad
		A = 258
		B = h
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = ad
	aG = eV
	af = -1
	ag = cu
	goto X
m:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	e2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[16])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(e3)+76))
	if cF == 0 {
		goto bm
	}
	e4 = m.G5
	e5 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, e4)
	a = m.M
	cG = e5
bn:
	if 0 <= cG {
		goto bo
	}
	d = i
	e = 261
	goto a
bg:
	cA = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cA != 0 {
		f = cA
		R = l
		goto bi
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto m
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn2621(m, cB, e0)
	a = m.M
	if e1 != 0 {
		goto bp
	}
	z = i
	t = g
	A = 258
	B = 0
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cz + 1
	aK = aJ
	goto V
bh:
	if cw <= l {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+16+l<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cy {
		aK = aI
		goto V
	}
	aJ = aI
	cz = cy
	goto U
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bm:
	e6 = m.G5
	e7 = m.Env.PyObject_SetAttr(m, c, cE, e6)
	a = m.M
	cG = e7
	goto bn
bo:
	cH = m.G5
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		J = i
		K = cH
		goto y
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI + 1
	J = i
	K = cJ
	goto y
bk:
	fa = m.G31
	if n == fa {
		goto Z
	}
	fb = m.G30
	if n == fb {
		goto Z
	}
	fc = m.G5
	if n != fc {
		goto bq
	}
Z:
	fd = m.G31
	cT = base.B2i32(n == fd)
br:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cT != 0 {
		i = f
		l = R
		goto l
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cW + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ai = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ab
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	if ai != 0 {
		goto bt
	}
	z = f
	t = g
	A = 260
	B = cR
	goto b
bq:
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto br
	}
	z = f
	t = g
	A = cQ
	B = n
	goto b
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		i = f
		l = R
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		i = f
		l = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	i = f
	l = R
	goto l
}
func Fn2857(m *base.Module, l0 int32) int32 {
	a := m.M
	var c1, d, c2, aG, c3, c4, c5, aH, aI, V, ah, aJ, aK, aL, aM, aN int32
	var aO, ai, c6, c7, c8, c9, aj, aP, ak, aQ, da, aR, al, db, aS, dc int32
	var aT, aU, aV, aW, aX, aY, aZ, am, f, I, a0, a1, an, dd, de, y int32
	var W, q, df, dg, a2, a3, dh, a4, a5, ao, J, di, dj, ap, X, aq int32
	var ar, Y, Z, as, aa, at, au, dk, dl, a6, a7, ab, dm, ac, a8, a9 int32
	var dn, ba, bb, do, r, bc, dp, bd, dq, be, dr, bf, ds, bg, dt, bh int32
	var du, bi, bj, bk, av, ad, dv, dw, dx, bl, K, dy, bm, dz, bn, dA int32
	var bo, bp, dB, L, N, bq, br, bs, bt, bu, dC, bv, dD, dE, dF, bw int32
	var O, bx, by, bz, bA, dG, dH, bB, dI, dJ, dK, dL, aw, dM, dN, dO int32
	var dP, ax, dQ, dR, bC, dS, dT, dU, dV, dW, dX, ay, dY, dZ, d0, d1 int32
	var e, d2, d3, z, bD, bE, d4, d5, d6, bF, bG, d7, d8, A, bH, bI int32
	var d9, ea, eb, bJ, bK, ec, ed, B, bL, bM, ee, ef, eg, bN, bO, eh int32
	var ei, C, bP, bQ, ej, ek, el, bR, bS, em, en, D, bT, bU, eo, ep int32
	var eq, bV, bW, P, er, es, et, eu, s, ev, bX, bY, ew, ex, ey, bZ int32
	var b0, ez, eA, E, b1, b2, eB, eC, eD, b3, b4, Q, eE, eF, eG, eH int32
	var t, eI, b5, b6, eJ, eK, eL, b7, b8, R, eM, eN, eO, eP, u, eQ int32
	var az, b9, eR, eS, eT, ca, cb, eU, eV, l, eW, cc, eX, cd, eY, eZ int32
	var j, ce, cf, e0, e1, n, e2, cg, e3, ch, e4, e5, k, ci, cj, e6 int32
	var ck, e7, cl, e8, e9, v, cm, cn, F, co, cp, cq, cr, cs, fa, fb int32
	var fc, ct, cu, G, cv, fd, fe, ff, cw, cx, S, fg, fh, fi, fj, w int32
	var fk, cy, fl, fm, fn, cz, cA, T, fo, fp, fq, fr, x, fs, cB, ft int32
	var fu, fv, cC, cD, H, cE, fw, fx, fy, cF, cG, cH, h, g, i, cI int32
	var cJ, ae, af, U, cK, cL, o, p, cM, cN, cO, aA, aB, cP, cQ, fz int32
	var fA, fB, aC, aD, cR, cS, cT, cU, cV, b, c, fC, cW, fD, fE, aE int32
	var cX, ag, fF, cY, cZ, fG, fH, fI, fJ, fK, fL, c0, aF int32
	_, _, _, _, _, _ = da, ev, eI, eQ, fk, fs
	c1 = m.G0
	d = c1 - 256
	m.G0 = d
	c2 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[19])))
	if aG == 0 {
		goto M
	}
	if aG != l0 {
		goto N
	}
	aF = 0
h:
	m.G0 = d + 256
	return aF
M:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
O:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[19]))) = l0
	V = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[20]))) = V
	ah = 0
	if V != 0 {
		goto P
	}
	b = ah
	c = 1
a:
	fC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[19])))
	if cW == 0 {
		goto Q
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[20])))
	if b^1|base.B2i32(fE == 0) != 0 {
		ag = cW
		goto R
	}
	aE = m.G1
	Fn2867(m, aE+23603, c, aE+1585)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[19])))
	if cX == 0 {
		goto d
	}
	ag = cX
R:
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[19]))) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cZ
	if cZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
d:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[19])))
	if fL != 0 {
		goto S
	}
	c0 = -1
T:
	aF = c0
	goto h
N:
	c3 = m.G1
	c4 = m.G6
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+95762)
	a = m.M
	aF = -1
	goto h
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
U:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[21]))) = aL
	if aL == 0 {
		b = ah
		c = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[22]))) = aN
	if aN == 0 {
		b = ah
		c = 1
		goto a
	}
	aO = 0
	ai = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	c8 = m.Env.PyObject_SetAttrString(m, c6, ai+83040, c7)
	a = m.M
	if !(aO <= c8) {
		b = aO
		c = 1
		goto a
	}
	c9 = m.G7
	aj = *(*int32)(unsafe.Add(a, uint32(c9)))
	if aj&-65536 == 51314688 {
		goto V
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aj) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aj)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak + 23608
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak + 50801
	aQ = d + 48
	da = m.Env.PyOS_snprintf(m, aQ, int32(200), ak+74492, d+aP)
	a = m.M
	aR = 1
	al = 0
	db = m.Env.PyErr_WarnEx(m, al, aQ, aR)
	a = m.M
	if db < al {
		b = al
		c = aR
		goto a
	}
V:
	aS = 0
	dc = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[23]))) = aT
	if aT == 0 {
		b = aS
		c = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+98896, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24]))) = aW
	if aW == 0 {
		b = aU
		c = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+98896, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25]))) = aZ
	if aZ == 0 {
		b = aX
		c = 1
		goto a
	}
	am = 0
	f = m.Env.PyBytes_FromStringAndSize(m, am, int32(1411))
	a = m.M
	if f == am {
		b = am
		c = 1
		goto a
	}
	I = f + 16
	a0 = 0
	a1 = a0
	an = a0
W:
	dd = m.G1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd+299488+an))))
	y = a1
	W = de | 65280
	q = an + 1
X:
	if W&1 == 0 {
		goto Y
	}
	df = m.G1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df+299488+q))))
	*(*uint8)(unsafe.Add(a, uint32(I+y))) = uint8(dg)
	a2 = 1
	Y = y + a2
	Z = q + a2
Z:
	if 1411 <= uint32(Y) {
		goto aa
	}
	if W&512 == 0 {
		a1 = Y
		an = Z
		goto W
	}
	y = Y
	W = int32(uint32(W) >> 1)
	q = Z
	goto X
aa:
	if Z != 1100 {
		goto ab
	}
	as = 0
	aa = as
	at = as
	au = as
ac:
	dk = m.G1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk+299168+aa))))
	a6 = dl & 63
	a7 = 0
	ab = m.Env.PyUnicode_DecodeUTF8(m, I+at, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ab
	if ab == a7 {
		ac = ab
		goto i
	}
	if uint32(au) < 12 {
		ac = ab
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ac = dm
i:
	if ac != 0 {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cV = 1
ae:
	b = 0
	c = cV
	goto a
Y:
	a3 = q + 2
	dh = m.G1
	a4 = dh + 299488 + q
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	ao = a5 & 255
	J = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto af
	}
	ap = a3
	X = J
	aq = ao
k:
	ar = X + 3
	if ar == 0 {
		goto ag
	}
	base.MemoryCopy(m, I+y, I+(y-(aq+X))+-3, ar)
ag:
	Y = ar + y
	Z = ap
	goto Z
af:
	if !(base.I32_extend8_s(J) < 0) {
		ap = a3
		X = J & 31
		aq = J<<2&384 + ao
		goto k
	}
	di = m.G1
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+299488+q+2))))
	ap = q + 3
	X = dj
	aq = J<<7&16256 + ao
	goto k
l:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = cT
	c = cU
	goto a
ab:
	fz = m.G1
	fA = m.G6
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+73750)
	a = m.M
	aC = 1
	aD = 0
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		b = aD
		c = aC
		goto a
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		b = aD
		c = aC
		goto a
	}
	cT = aD
	cU = aC
	goto l
ah:
	do = m.G1
	r = I + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, r, int32(246))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[26]))) = bc
	if bc == 0 {
		goto e
	}
	dp = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, r+246, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[27]))) = bd
	if bd == 0 {
		goto e
	}
	dq = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, r+278, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[28]))) = be
	if be == 0 {
		goto e
	}
	dr = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, r+348, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[29]))) = bf
	if bf == 0 {
		goto e
	}
	ds = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, r+387, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30]))) = bg
	if bg == 0 {
		goto e
	}
	dt = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, r+427, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[31]))) = bh
	if bh == 0 {
		goto e
	}
	du = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, r+460, int32(77))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[32]))) = bi
	if bi == 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	av = 124
ai:
	ad = 1
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv+796564+av)))
	dx = m.Env.PyObject_Hash(m, dw)
	a = m.M
	if dx == -1 {
		cV = ad
		goto ae
	}
	bl = av + 4
	if bl != 464 {
		av = bl
		goto ai
	}
	K = 0
	dy = m.G1
	bm = m.Env.PyLong_FromLong(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[33]))) = bm
	if bm == K {
		b = K
		c = ad
		goto a
	}
	dz = m.G1
	bn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34]))) = bn
	if bn == 0 {
		b = K
		c = ad
		goto a
	}
	dA = m.G1
	bo = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[35]))) = bo
	if bo == 0 {
		b = K
		c = ad
		goto a
	}
	bp = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bp == 0 {
		goto g
	}
	dB = m.G1
	L = m.Env.PyUnicode_FromStringAndSize(m, dB+89535, int32(9))
	a = m.M
	if L == 0 {
		goto g
	}
	N = m.Env.PyObject_GetItem(m, bp, L)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if N == 0 {
		goto g
	}
	bs = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if bs == -1 {
		goto g
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[36]))) = bs
aj:
	dF = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	bw = 1
	O = m.Env.PyTuple_Pack(m, bw, d)
	a = m.M
	if O == 0 {
		goto ak
	}
	bx = m.G1
	by = Fn2858(m, 0, bx+657408, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[37]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		bB = by
		goto al
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[37])))
	bB = dH
al:
	if bB != 0 {
		goto p
	}
ak:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto p
	}
	b = bw
	c = 1
	goto a
ad:
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(dn+796564+aa+124))) = ac
	ba = at + a6
	bb = au + 1
	if bb != 78 {
		aa = aa + 4
		at = ba
		au = bb
		goto ac
	}
	goto ah
e:
	aA = 1
	aB = 0
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		b = aB
		c = aA
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ == 0 {
		cT = aB
		cU = aA
		goto l
	}
	b = aB
	c = aA
	goto a
g:
	bv = 1
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[36]))) = bv
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto aj
	}
	b = bv
	c = 1
	goto a
p:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ != 0 {
		goto b
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[38])))
	if dL == 0 {
		goto an
	}
	aw = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	dN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	dO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	dP = m.Env.PyObject_SetAttr(m, dM, dN, dO)
	a = m.M
	if dP < 0 {
		goto b
	}
an:
	ax = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ax == 0 {
		goto b
	}
	dQ = m.G1
	dR = m.Env.PyDict_GetItemString(m, ax, dQ+23608)
	a = m.M
	if dR != 0 {
		goto ao
	}
	bC = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[19])))
	dT = m.Env.PyDict_SetItemString(m, ax, bC+23608, dS)
	a = m.M
	if dT < 0 {
		goto b
	}
ao:
	dU = Fn2859(m)
	a = m.M
	if dU < 0 {
		goto b
	}
	dV = Fn2860(m)
	a = m.M
	if dV < 0 {
		goto b
	}
	dW = Fn2861(m)
	a = m.M
	if dW < 0 {
		goto b
	}
	dX = Fn2862(m)
	a = m.M
	if dX < 0 {
		goto b
	}
	ay = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[41])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[42])))
	d1 = m.Env.PyDict_SetItem(m, dY, dZ, d0)
	a = m.M
	if d1 < 0 {
		goto b
	}
	e = 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43])))
	z = Fn2863(m, d3)
	a = m.M
	if z != 0 {
		goto ap
	}
	b = e
	c = 3
	goto a
b:
	cO = 1
	b = cO
	c = cO
	goto a
ap:
	bD = 0
	bE = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
	d6 = m.Env.PyDict_SetItem(m, d4, d5, z)
	a = m.M
	if bD <= d6 {
		goto aq
	}
	h = 3
	g = z
	i = bD
c:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if i == 0 {
		b = e
		c = h
		goto a
	}
	ae = h
	af = 0
	U = i
r:
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cK {
		goto s
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cL
	if cL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if af == 0 {
		b = e
		c = ae
		goto a
	}
	o = ae
	p = af
f:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		b = e
		c = o
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		b = e
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = e
	c = o
	goto a
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		goto t
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[45])))
	A = Fn2863(m, d8)
	a = m.M
	if A == 0 {
		b = e
		c = 4
		goto a
	}
	bH = 0
	bI = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[20])))
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[45])))
	eb = m.Env.PyDict_SetItem(m, d9, ea, A)
	a = m.M
	if !(bH <= eb) {
		h = 4
		g = A
		i = bH
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[46])))
	B = Fn2863(m, ed)
	a = m.M
	if B == 0 {
		b = e
		c = 5
		goto a
	}
	bL = 0
	bM = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[20])))
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[46])))
	eg = m.Env.PyDict_SetItem(m, ee, ef, B)
	a = m.M
	if !(bL <= eg) {
		h = 5
		g = B
		i = bL
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[47])))
	C = Fn2863(m, ei)
	a = m.M
	if C == 0 {
		b = e
		c = 6
		goto a
	}
	bP = 0
	bQ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[20])))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[47])))
	el = m.Env.PyDict_SetItem(m, ej, ek, C)
	a = m.M
	if !(bP <= el) {
		h = 6
		g = C
		i = bP
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[48])))
	D = Fn2863(m, en)
	a = m.M
	if D == 0 {
		b = e
		c = 7
		goto a
	}
	bT = 0
	bU = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[20])))
	ep = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[48])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, D)
	a = m.M
	if !(bT <= eq) {
		h = 7
		g = D
		i = bT
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	P = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	es = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	et = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	s = Fn2864(m, P+657328, er, es, et, eu)
	a = m.M
	if s == 0 {
		b = e
		c = 10
		goto a
	}
	ev = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	bX = 0
	bY = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[20])))
	ex = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, s)
	a = m.M
	if !(bX <= ey) {
		h = 10
		g = s
		i = bX
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[52])))
	E = Fn2865(m, eA, d+52, -2147483648)
	a = m.M
	if E == 0 {
		b = e
		c = 17
		goto a
	}
	b1 = 0
	b2 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	eC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[53])))
	eD = m.Env.PyDict_SetItem(m, eB, eC, E)
	a = m.M
	if !(b1 <= eD) {
		h = 17
		g = E
		i = b1
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	Q = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	eG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	t = Fn2864(m, Q+657344, eE, eF, eG, eH)
	a = m.M
	if t == 0 {
		b = e
		c = 20
		goto a
	}
	eI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b5 = 0
	b6 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[20])))
	eK = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[54])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, t)
	a = m.M
	if !(b5 <= eL) {
		h = 20
		g = t
		i = b5
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	R = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	eN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	eO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57])))
	u = Fn2864(m, R+657360, eM, eN, eO, eP)
	a = m.M
	if u == 0 {
		b = e
		c = 30
		goto a
	}
	eQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	az = 0
	b9 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[20])))
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[56])))
	eT = m.Env.PyDict_SetItem(m, eR, eS, u)
	a = m.M
	if !(az <= eT) {
		h = 30
		g = u
		i = az
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[48])))
	l = Fn2866(m, eV)
	a = m.M
	if l == 0 {
		b = e
		c = 37
		goto a
	}
	eW = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cd == 0 {
		goto ar
	}
	eY = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	j = eY
as:
	if j != 0 {
		goto at
	}
	h = 37
	g = l
	i = az
	goto c
ar:
	eZ = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	j = eZ
	goto as
at:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto C
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[44])))
	n = Fn2866(m, e1)
	a = m.M
	if n == 0 {
		ae = 37
		af = 0
		U = j
		goto r
	}
	e2 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[59])))
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ch == 0 {
		goto au
	}
	e4 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, n, cg)
	a = m.M
	k = e4
av:
	if k == 0 {
		cH = n
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	e6 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[60])))
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cl == 0 {
		goto aw
	}
	e8 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, k, ck)
	a = m.M
	v = e8
ax:
	if v != 0 {
		goto ay
	}
	ae = 37
	af = k
	U = j
	goto r
au:
	e5 = m.Env.PyObject_GetAttr(m, n, cg)
	a = m.M
	k = e5
	goto av
D:
	h = 37
	g = cH
	i = j
	goto c
aw:
	e9 = m.Env.PyObject_GetAttr(m, k, ck)
	a = m.M
	v = e9
	goto ax
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto F
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	F = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if F == 0 {
		cH = v
		goto D
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto G
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	cs = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[20])))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[61])))
	fc = m.Env.PyDict_SetItem(m, fa, fb, F)
	a = m.M
	if !(0 <= fc) {
		o = 37
		p = F
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto I
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	G = m.Env.PySet_New(m, int32(0))
	a = m.M
	if G == 0 {
		b = e
		c = 38
		goto a
	}
	cv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	fe = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[62])))
	ff = m.Env.PyDict_SetItem(m, fd, fe, G)
	a = m.M
	if !(0 <= ff) {
		o = 38
		p = G
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto J
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	S = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64])))
	w = Fn2864(m, S+657376, fg, fh, fi, fj)
	a = m.M
	if w == 0 {
		b = e
		c = 41
		goto a
	}
	fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cy = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	fm = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[63])))
	fn = m.Env.PyDict_SetItem(m, fl, fm, w)
	a = m.M
	if !(0 <= fn) {
		o = 41
		p = w
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	T = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	fp = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	fq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	fr = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	x = Fn2864(m, T+657392, fo, fp, fq, fr)
	a = m.M
	if x == 0 {
		b = e
		c = 57
		goto a
	}
	fs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cB = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[20])))
	fu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[65])))
	fv = m.Env.PyDict_SetItem(m, ft, fu, x)
	a = m.M
	if !(0 <= fv) {
		o = 57
		p = x
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cC {
		goto L
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cD
	if cD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		goto b
	}
	cE = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[20])))
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[67])))
	fy = m.Env.PyDict_SetItem(m, fw, fx, H)
	a = m.M
	if !(0 <= fy) {
		o = 1
		p = H
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto d
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
Q:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto d
	}
	fH = m.G1
	fI = m.G3
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+23603)
	a = m.M
	goto d
S:
	c0 = 0
	goto T
}
func Fn3620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, b, am, cZ, ab, ac, an, ad, ao, c0, c1, ap, c2, aq, c3, ar int32
	var ae, c4, L, c5, c6, c7, N, as, at, O, au, af, ag, av, c8, aw int32
	var c9, ax, w, da, ay, c, db, az, dc, dd, D, de, aA, aB, aC, df int32
	var dg, dh, P, aD, aE, aF, di, dj, aG, aH, aI, dk, dl, dm, dn, aJ int32
	var aK, aL, aM, aN, do, dp, t, aO, aP, B, dq, dr, ds, dt, aQ, aR int32
	var aS, aT, aU, aV, du, dv, Q, aW, aX, aY, aZ, dw, a0, dx, a1, dy int32
	var dz, C, dA, dB, a2, a3, a4, dC, a5, dD, a6, dE, dF, j, a7, dG int32
	var dH, a8, ah, dI, a9, ba, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, bb int32
	var dS, bc, dT, dU, n, dV, bd, be, dW, dX, dY, bf, dZ, bg, bh, bi int32
	var d0, R, bj, bk, d1, bl, d2, bm, d3, d4, o, bn, bo, ai, d5, d6 int32
	var S, bp, aj, bq, br, bs, bt, bu, bv, l, bw, bx, d7, by, d8, bz int32
	var d9, ea, bA, bB, bC, bD, d, eb, bE, ec, bF, ed, ee, p, H, ef int32
	var eg, eh, ei, bG, bH, bI, bJ, k, ej, bK, ek, bL, el, em, q, en int32
	var eo, ep, eq, bM, bN, bO, bP, er, bQ, es, bR, et, eu, r, bS, bT int32
	var bU, ev, ew, h, bV, ak, bW, bX, bY, bZ, b0, b1, b2, ex, ey, u int32
	var b3, b4, ez, eA, eB, eC, b5, b6, b7, b8, b9, ca, cb, cc, eD, eE int32
	var eF, T, cd, ce, cf, cg, eG, ch, eH, ci, eI, eJ, s, cj, ck, cl int32
	var eK, eL, i, cm, al, cn, co, cp, cq, cr, cs, ct, eM, eN, v, cu int32
	var cv, eO, eP, eQ, eR, cw, cx, cy, cz, cA, eS, eT, eU, U, cB, cC int32
	var cD, cE, x, y, z, A, cF, cG, I, J, cH, cI, V, cJ, cK, cL int32
	var cM, W, X, Y, e, f, g, cN, E, F, G, cO, cP, cQ, cR, Z int32
	var cS, cT, aa, cU, cV, K int32
	var eV, eW, eX, cW, cX int64
	var eY, eZ float64
	_, _, _ = c7, de, dh
	cY = m.G0
	b = cY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eV
	if l3 == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto m
	}
	if ab == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 40289
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aA = D + 5792
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 1 {
		goto ae
	}
	aB = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	if l2 < 1 {
		goto ag
	}
	aC = D + 24710
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, D+98279, b)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	if aE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aF = m.G1
	Fn3470(m, aF+40268, 252, aF+1529)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
A:
	aH = 0
	if aH <= aG {
		goto ai
	}
	aI = 0
	e = aI
	f = aI
	g = 264
a:
	cN = m.G1
	Fn3470(m, cN+40268, g, cN+1529)
	a = m.M
	E = e
	F = f
	G = aH
B:
	if E == 0 {
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cO {
		goto o
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cP
	if cP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto q
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		K = G
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		K = G
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cV
	if cV != 0 {
		K = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = G
	goto f
aj:
	di = m.G31
	dj = m.Env.PyObject_SetAttr(m, c, ay, di)
	a = m.M
	aG = dj
	goto A
g:
	da = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[70])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if az == 0 {
		goto aj
	}
	dc = m.G31
	dd = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, dc)
	a = m.M
	aG = dd
	goto A
x:
	switch l2 + -1 {
	case 0:
		af = 0
		goto C
	case 1:
		goto ak
	default:
		goto ab
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
y:
	c0 = m.G1
	c1 = Fn3576(m, l3, l1+l2<<2, b+56, b+72, l2, ab, c0+40289)
	a = m.M
	if c1 < 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap != 0 {
		ae = ap
		goto al
	}
	c2 = m.G30
	aq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aq {
		goto am
	}
	c3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c3))) = aq + 1
am:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	ae = ar
al:
	if l2 != 0 {
		w = ae
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c4 != 0 {
		w = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 40289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 98896
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, L+98279, b+32)
	a = m.M
	goto m
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto y
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < an {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = an + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto z
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if af != 0 {
		w = af
		goto g
	}
	c8 = m.G30
	aw = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aw {
		goto aq
	}
	c9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(c9))) = aw + 1
aq:
	ax = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	w = ax
	goto g
ak:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = au + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	af = O
	goto C
ac:
	aA = D + 6863
	goto ad
ae:
	aB = 1
	goto af
ag:
	aC = D + 98896
	goto ah
ai:
	dk = m.G31
	if w == dk {
		goto D
	}
	dl = m.G30
	if w == dl {
		goto D
	}
	dm = m.G5
	if w != dm {
		goto as
	}
D:
	dn = m.G31
	aL = base.B2i32(w == dn)
at:
	if aL == 0 {
		goto d
	}
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
au:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483647), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	B = 0
	if t != 0 {
		goto av
	}
	e = 0
	f = B
	g = 266
	goto a
as:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto at
	}
	e = 0
	f = aJ
	g = 265
	goto a
i:
	e = W
	f = X
	g = Y
	goto a
F:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	W = cJ
	X = cL
	Y = cM
	goto i
r:
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if cH <= 1073741823 {
		goto aw
	}
	e = 0
	f = B
	g = J
	goto a
b:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		W = x
		X = z
		Y = A
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG == 0 {
		cJ = x
		cK = y
		cL = z
		cM = A
		goto F
	}
	e = x
	f = z
	g = A
	goto a
d:
	d = 0
j:
	eb = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[72])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bF == 0 {
		goto ax
	}
	ed = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	p = ed
ay:
	H = 0
	if p != 0 {
		goto az
	}
	e = d
	f = H
	g = 273
	goto a
av:
	dq = m.G31
	if t == dq {
		goto G
	}
	dr = m.G30
	if t == dr {
		goto G
	}
	ds = m.G5
	if t != ds {
		goto aA
	}
G:
	dt = m.G31
	aR = base.B2i32(t == dt)
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto H
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	if aR != 0 {
		goto aC
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
aD:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dv, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	if Q != 0 {
		goto aE
	}
	e = 0
	f = B
	g = 267
	goto a
aA:
	aQ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto aB
	}
	I = t
	J = 266
	goto r
c:
	if l != 0 {
		goto aF
	}
	I = j
	J = 269
	goto r
k:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if R == 0 {
		goto d
	}
	d1 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[74])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bm == 0 {
		goto aG
	}
	d3 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	o = d3
aH:
	bn = 271
	if o != 0 {
		goto aI
	}
	e = 0
	f = B
	g = bn
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a9 != 0 {
		goto aK
	}
	bi = bh
aL:
	d0 = m.Env.PyLong_FromLong(m, bi+-1)
	a = m.M
	l = d0
	goto c
aC:
	dR = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[75])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bc == 0 {
		goto aM
	}
	dT = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	n = dT
aN:
	if n != 0 {
		goto aO
	}
	e = 0
	f = B
	g = 270
	goto a
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto K
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	dw = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[75])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a1 == 0 {
		goto aP
	}
	dy = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	C = dy
aQ:
	if C != 0 {
		goto aR
	}
	e = 0
	f = B
	g = 268
	goto a
aP:
	dz = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	C = dz
	goto aQ
aR:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[76])))
	a2 = Fn3619(m, C, dB)
	a = m.M
	if !(0 <= a2) {
		I = C
		J = 268
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	if a2 == 0 {
		goto h
	}
	dC = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[75])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if a6 == 0 {
		goto aS
	}
	dE = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = dE
aT:
	if j != 0 {
		goto aU
	}
	e = 0
	f = B
	g = 269
	goto a
aS:
	dF = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = dF
	goto aT
aU:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G36
	dH = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[77])))
	if a7 != dG {
		goto aV
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ah&1 == 0 {
		goto aW
	}
	dI = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = dI
	goto c
aV:
	dO = m.G35
	if a7 != dO {
		goto aX
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(-1)))
	a = m.M
	l = dP
	goto c
aW:
	a9 = ah & 2
	ba = int32(uint32(ah) >> 3)
	if ba == 1 {
		goto aJ
	}
	if ba != 2 {
		goto aY
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cW = eW<<30 | eX
	if a9 != 0 {
		goto aZ
	}
	cX = cW
a0:
	dJ = m.Env.PyLong_FromLongLong(m, cX+-1)
	a = m.M
	l = dJ
	goto c
aY:
	dK = m.G36
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	l = dN
	goto c
aZ:
	cX = 0 - cW
	goto a0
aX:
	dQ = m.Env.PyNumber_InPlaceSubtract(m, j, a8)
	a = m.M
	l = dQ
	goto c
aM:
	dU = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	n = dU
	goto aN
aO:
	dV = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[76])))
	if n == bd {
		R = 1
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dW = m.G36
	if be == dW {
		dX = *(*int32)(unsafe.Add(a, uint32(n)+8))
		R = dX & 1
		goto k
	}
	dY = m.G35
	if be == dY {
		eZ = *(*float64)(unsafe.Add(a, uint32(n)+8))
		R = base.F64_eq(eZ, float64(0))
		goto k
	}
	bf = 0
	dZ = m.Env.PyObject_RichCompare(m, n, bd, int32(2))
	a = m.M
	bg = Fn3600(m, dZ)
	a = m.M
	if bf <= bg {
		R = bg
		goto k
	}
	x = bf
	y = n
	z = 0
	A = 270
	goto b
aK:
	bi = 0 - bh
	goto aL
aG:
	d4 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	o = d4
	goto aH
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
a1:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = m.Env.PyObject_VectorcallMethod(m, d6, b+56, int32(-2147483647), ai)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto s
	}
	aj = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		br = aj
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto s
	}
	br = bq
a2:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bt = 0
	if S == bt {
		e = bt
		f = ai
		g = bn
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
aF:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	d7 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[75])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+76))
	if bz == 0 {
		goto a3
	}
	d9 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, l)
	a = m.M
	bA = d9
a4:
	bB = 0
	if bB <= bA {
		goto a5
	}
	x = bB
	y = l
	z = 0
	A = 269
	goto b
a3:
	ea = m.Env.PyObject_SetAttr(m, c, by, l)
	a = m.M
	bA = ea
	goto a4
a5:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
ax:
	ee = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	p = ee
	goto ay
az:
	ef = m.G31
	if p == ef {
		goto N
	}
	eg = m.G30
	if p == eg {
		goto N
	}
	eh = m.G5
	if p != eh {
		goto a6
	}
N:
	ei = m.G31
	bH = base.B2i32(p == ei)
a7:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if bH != 0 {
		goto a8
	}
	k = 0
l:
	ej = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[79])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bL == 0 {
		goto a9
	}
	el = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, bK)
	a = m.M
	q = el
ba:
	if q != 0 {
		goto bb
	}
	e = d
	f = k
	g = 277
	goto a
a6:
	bG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bG {
		bH = bG
		goto a7
	}
	x = d
	y = p
	z = 0
	A = 273
	goto b
a8:
	eG = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[72])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if ci == 0 {
		goto bc
	}
	eI = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	s = eI
bd:
	cj = 274
	if s == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ck + 1
be:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	i = m.Env.PyObject_VectorcallMethod(m, eL, b+56, int32(-2147483647), cl)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto t
	}
	al = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		co = al
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto t
	}
	co = cn
bf:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if i == 0 {
		e = d
		f = H
		g = cj
		goto a
	}
	if d == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
bg:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	v = m.Env.PyObject_VectorcallMethod(m, eN, b+56, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto P
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if v != 0 {
		goto bh
	}
	W = i
	X = H
	Y = 275
	goto i
a9:
	em = m.Env.PyObject_GetAttr(m, c, bK)
	a = m.M
	q = em
	goto ba
bb:
	en = m.G31
	if q == en {
		goto Q
	}
	eo = m.G30
	if q == eo {
		goto Q
	}
	ep = m.G5
	if q != ep {
		goto bi
	}
Q:
	eq = m.G31
	bN = base.B2i32(q == eq)
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if bN == 0 {
		goto bk
	}
	er = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[79])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bR == 0 {
		goto bl
	}
	et = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	r = et
bm:
	bS = 278
	if r == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bT + 1
bn:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	h = m.Env.PyObject_VectorcallMethod(m, ew, b+56, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto v
	}
	ak = bV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		bX = ak
		goto bo
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW
bo:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bY
	if bY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if h == 0 {
		e = d
		f = k
		g = bS
		goto a
	}
	if k == 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bZ {
		goto w
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b0
	if b0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
bp:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = m.Env.PyObject_VectorcallMethod(m, ey, b+56, int32(-2147483647), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto S
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if u != 0 {
		goto bq
	}
	e = d
	f = h
	g = 279
	goto a
bi:
	bM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto bj
	}
	x = d
	y = q
	z = k
	A = 277
	goto b
T:
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if b9 != 0 {
		k = h
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cc + 1
br:
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eD
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	T = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if T != 0 {
		goto bs
	}
	e = d
	f = h
	g = 280
	goto a
bk:
	b6 = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		E = d
		F = k
		G = b6
		goto B
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 + 1
	E = d
	F = k
	G = b8
	goto B
bl:
	eu = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	r = eu
	goto bm
bq:
	ez = m.G31
	if u == ez {
		goto W
	}
	eA = m.G30
	if u == eA {
		goto W
	}
	eB = m.G5
	if u != eB {
		goto bt
	}
W:
	eC = m.G31
	b9 = base.B2i32(u == eC)
	goto T
bt:
	b5 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= b5 {
		b9 = b5
		goto T
	}
	x = d
	y = u
	z = h
	A = 279
	goto b
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		k = h
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		k = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = h
	goto l
bc:
	eJ = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	s = eJ
	goto bd
bh:
	eO = m.G31
	if v == eO {
		goto X
	}
	eP = m.G30
	if v == eP {
		goto X
	}
	eQ = m.G5
	if v != eQ {
		goto bu
	}
X:
	eR = m.G31
	cx = base.B2i32(v == eR)
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	if cx != 0 {
		d = i
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bw:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eS
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	U = m.Env.PyObject_VectorcallMethod(m, eU, b+56, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if U != 0 {
		goto bx
	}
	W = i
	X = H
	Y = 276
	goto i
bu:
	cw = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cw {
		cx = cw
		goto bv
	}
	x = i
	y = v
	z = 0
	A = 275
	goto b
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		d = i
		goto j
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		d = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = i
	goto j
aw:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	V = 0
	if cI != 0 {
		e = V
		f = V
		g = J
		goto a
	}
	cJ = V
	cK = I
	cL = V
	cM = J
	goto F
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bg, d6, b, f, d7, d8, bh, d9, ea, eb, bi, ec, aF, ed, X, bj int32
	var bk, ee, ef, eg, bl, bm, r, eh, bn, ei, bo, ej, ek, s, aG, bp int32
	var bq, el, em, aH, aI, br, bs, bt, bu, Y, N, bv, bw, en, ai, bx int32
	var by, bz, bA, bB, bC, eo, bD, aJ, ep, bE, eq, er, l, bF, es, et int32
	var eu, ev, bG, bH, bI, bJ, O, bK, bL, ew, ex, o, bM, bN, ey, bO int32
	var bP, ez, eA, eB, eC, bQ, aj, bR, bS, bT, eD, eE, ak, eF, eG, Z int32
	var aK, bU, bV, eH, aL, A, eI, bW, aM, bX, aN, bY, eJ, B, h, i int32
	var P, bZ, eK, eL, eM, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, eN int32
	var g, eO, C, eP, n, eQ, eR, eS, aa, aO, aP, ca, cb, aQ, aR, cc int32
	var aS, eT, aT, cd, eU, ce, aU, cf, aV, aW, cg, ch, aX, ci, eV, j int32
	var al, eW, eX, cj, am, ck, cl, cm, eY, aY, cn, eZ, e0, co, an, cp int32
	var cq, cr, ao, cs, ct, cu, cv, cw, cx, cy, ap, cz, cA, cB, cC, aq int32
	var cD, cE, cF, e1, cG, k, e2, u, e3, cH, e4, e5, e6, ar, aZ, cI int32
	var cJ, cK, cL, cM, ab, cN, a0, a1, a2, e7, e8, a3, cO, e9, fa, a4 int32
	var fb, fc, a5, D, cP, cQ, as, cR, cS, fd, cT, cU, Q, cV, cW, fe int32
	var ff, cX, cY, cZ, R, c0, c1, fg, fh, a6, c2, c3, at, c4, fi, c5 int32
	var fj, fk, au, c6, c7, v, c8, fl, av, fm, c9, fn, da, fo, fp, w int32
	var db, dc, dd, fq, S, de, T, a7, df, fr, dg, fs, ft, fu, fv, fw int32
	var fx, dh, di, dj, dk, dl, dm, dn, p, do, fy, fz, x, fA, dp, fB int32
	var dq, fC, fD, q, dr, ds, fE, dt, a8, fF, du, fG, fH, y, dv, fI int32
	var fJ, a9, ba, dw, dx, dy, dz, E, ac, dA, dB, fK, fL, fM, F, dC int32
	var ad, dD, dE, dF, dG, dH, dI, fN, fO, aw, dJ, dK, dL, dM, fP, dN int32
	var dO, dP, ax, ay, az, aA, aB, ae, dQ, dR, bb, aC, bc, bd, be, dS int32
	var dT, G, H, I, J, dU, dV, af, ag, ah, U, V, W, dW, dX, K int32
	var L, dY, dZ, d0, aD, aE, d1, d2, c, d, e, fQ, d3, t, z, bf int32
	var fR, d4, d5 int32
	var fS float64
	bg = 0
	d6 = m.G0
	b = d6 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bg
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d7 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		d4 = b
		d5 = bg
	}
ah:
	m.G0 = d4 + 32
	return d5
x:
	fR = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	d4 = bf
	d5 = fR
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = -1
	Fn3821(m, t)
	a = m.M
	bf = z
	goto x
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fQ == 0 {
		t = c
		z = d
		goto c
	}
	d3 = m.G1
	Fn3993(m)
	a = m.M
	Fn3792(m, d3+46480, e, d3+969)
	a = m.M
	t = c
	z = d
	goto c
g:
	eh = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[83])))
	ei = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bo == 0 {
		goto ai
	}
	ej = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, r, bn)
	a = m.M
	s = ej
aj:
	if s != 0 {
		goto ak
	}
	aG = 0
	bb = aG
	aC = r
	bc = 543
	bd = aG
	be = aG
al:
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if bb == 0 {
		af = bc
		ag = bd
		ah = be
		goto h
	}
	G = bb
	H = bc
	I = bd
	J = be
f:
	dU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dU {
		af = H
		ag = I
		ah = J
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dV
	if dV != 0 {
		af = H
		ag = I
		ah = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	af = H
	ag = I
	ah = J
h:
	if ag == 0 {
		K = af
		L = ah
		goto i
	}
	U = af
	V = ag
	W = ah
j:
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		K = U
		L = W
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		K = U
		L = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	K = U
	L = W
i:
	if L == 0 {
		c = l0
		d = b
		e = K
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dY {
		c = l0
		d = b
		e = K
		goto a
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dZ
	if dZ != 0 {
		c = l0
		d = b
		e = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = l0
	d = b
	e = K
	goto a
ag:
	if l2 != 0 {
		goto am
	}
	c = l0
	d = b
	e = 563
	goto a
af:
	d8 = m.G5
	if l2 == d8 {
		goto an
	}
	bh = 533
	if l2 == 0 {
		c = l0
		d = b
		e = bh
		goto a
	}
	d9 = m.G1
	ea = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	m.Env.PyErr_SetString(m, eb, d9+64609)
	a = m.M
	c = l0
	d = b
	e = bh
	goto a
an:
	bi = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[84])))
	aF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[85])))
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aF, ed)
	a = m.M
	if X == 0 {
		goto ao
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bj {
		r = X
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	r = X
	goto g
ao:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto z
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bk, ef)
	a = m.M
	if eg != 0 {
		goto ap
	}
	c = l0
	d = b
	e = 543
	goto a
z:
	bl = Fn3813(m, aF)
	a = m.M
	if bl != 0 {
		r = bl
		goto g
	}
	c = l0
	d = b
	e = 543
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
am:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	t = l0
	z = b
	goto c
ai:
	ek = m.Env.PyObject_GetAttr(m, r, bn)
	a = m.M
	s = ek
	goto aj
A:
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d1 {
		c = l0
		d = b
		e = aE
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	if d2 != 0 {
		c = l0
		d = b
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = l0
	d = b
	e = aE
	goto a
B:
	aD = d0
	aE = 544
	goto A
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto C
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	el = *(*int32)(unsafe.Add(a, uint32(s)+4))
	em = m.G43
	if el == em {
		goto ar
	}
	Y = s
	N = 0
	bv = b + 4
	bw = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	en = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	ai = Fn3797(m, Y, bv, bw)
	a = m.M
	if N == 0 {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto k
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	bz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if ai != 0 {
		goto at
	}
	c = l0
	d = b
	e = 543
	goto a
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
au:
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
av:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	Y = aH
	N = aI
	bv = b
	bw = 2
	goto as
at:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[86])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bE == 0 {
		goto aw
	}
	eq = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aJ, bD)
	a = m.M
	l = eq
ax:
	bF = 544
	if l == 0 {
		c = l0
		d = b
		e = bF
		goto a
	}
	es = m.G31
	if l == es {
		goto G
	}
	et = m.G30
	if l == et {
		goto G
	}
	eu = m.G5
	if l != eu {
		goto ay
	}
G:
	ev = m.G31
	bH = base.B2i32(l == ev)
az:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto H
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bK + 1
aA:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	o = m.Env.PyObject_VectorcallMethod(m, ex, b, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if o == 0 {
		c = l0
		d = b
		e = bF
		goto a
	}
	ey = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[88])))
	if o != bO {
		goto aB
	}
	aj = 0
l:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if aj == 0 {
		goto I
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eE
	ak = 545
	eF = m.G25
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	Z = Fn3797(m, eG, b+4, -2147483647)
	a = m.M
	if Z == bT {
		c = l0
		d = b
		e = ak
		goto a
	}
	aK = 0
	Fn3842(m, Z, aK, aK, aK)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		c = l0
		d = b
		e = ak
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		c = l0
		d = b
		e = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = l0
	d = b
	e = ak
	goto a
aw:
	er = m.Env.PyObject_GetAttr(m, aJ, bD)
	a = m.M
	l = er
	goto ax
ay:
	bG = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bG < 0 {
		d0 = l
		goto B
	}
	bH = bG
	goto az
I:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aL = eH
aC:
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	if A == 0 {
		goto aD
	}
	eI = m.G5
	if A != eI {
		goto aE
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if bW != 0 {
		aL = bW
		goto aC
	}
	aM = 0
	B = aM
	h = aM
	i = aM
aF:
	P = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ + 1
aG:
	eK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eK
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	b0 = m.Env.PyObject_VectorcallMethod(m, eM, b, int32(-2147483646), int32(0))
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if b0 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b0
	if h == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if i == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto d
	}
aI:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	cF = 551
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cG = m.Env.PyObject_Size(m, e1)
	a = m.M
	if cG == -1 {
		c = l0
		d = b
		e = cF
		goto a
	}
	k = m.Env.PyLong_FromSsize_t(m, cG)
	a = m.M
	if k == 0 {
		c = l0
		d = b
		e = cF
		goto a
	}
	e2 = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k != e2 {
		goto aJ
	}
	e3 = m.G5
	if u != e3 {
		goto M
	}
	D = 1
e:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if D == 0 {
		goto aK
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < cS {
		goto aL
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = cS + 1
aL:
	if as == 0 {
		t = l0
		z = b
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		t = l0
		z = b
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cU
	if cU != 0 {
		t = l0
		z = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	t = l0
	z = b
	goto c
aB:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = m.G36
	if bP == ez {
		eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aj = (eA ^ -1) & 1
		goto l
	}
	eB = m.G35
	if bP == eB {
		fS = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aj = base.F64_ne(fS, float64(0))
		goto l
	}
	eC = m.Env.PyObject_RichCompare(m, o, bO, int32(3))
	a = m.M
	bQ = Fn3988(m, eC)
	a = m.M
	if bQ < 0 {
		d0 = o
		goto B
	}
	aj = bQ
	goto l
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bX + 1
aM:
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bY + 1
aN:
	eJ = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	h = aN
	i = eJ
	goto aF
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 != 0 {
		goto aO
	}
	g = 0
aP:
	eO = m.G77
	C = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = m.G76
	if g == C {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(eP)))
	if g == n {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+84))
	if -1 < eR {
		goto O
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eS&64 == 0 {
		goto O
	}
	if C == 0 {
		goto aQ
	}
	aa = 1
	if g == C {
		j = aa
		goto b
	}
	if g == n {
		j = aa
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aO != 0 {
		goto aR
	}
	aP = g
aS:
	if aP == 0 {
		goto aT
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if ca != C {
		aP = ca
		goto aS
	}
	j = aa
b:
	al = j
p:
	cj = al
aU:
	if cj == 0 {
		goto aV
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = ck
	if am == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	eY = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[88])))
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cn {
		co = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cn + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[88])))
	co = e0
aW:
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = co
	if an == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = B
	if ao == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx == 0 {
		goto aI
	}
	goto d
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	g = eN
	goto aP
aV:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = B
	if ap == 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aq = 547
	if i == 0 {
		c = l0
		d = b
		e = aq
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		c = l0
		d = b
		e = aq
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		c = l0
		d = b
		e = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l0
	d = b
	e = aq
	goto a
O:
	eW = m.Env.PyErr_GivenExceptionMatches(m, g, C)
	a = m.M
	if eW != 0 {
		goto o
	}
	eX = m.Env.PyErr_GivenExceptionMatches(m, g, n)
	a = m.M
	cj = eX
	goto aU
aQ:
	ce = 1
	if g == n {
		j = ce
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aU == 0 {
		goto aX
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= cf {
		goto aY
	}
	al = 0
	goto p
aT:
	eT = m.G14
	if C == eT {
		j = aa
		goto b
	}
	aT = g
aZ:
	if aT == 0 {
		goto a0
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cd != n {
		aT = cd
		goto aZ
	}
	j = aa
	goto b
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if !(1 <= cb) {
		al = 0
		goto p
	}
	aQ = aO + 16
	aR = cb + -1
a1:
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = base.B2i32(cc == C) | base.B2i32(cc == n)
	if aS != 0 {
		j = aS
		goto b
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto a1
	}
	j = aS
	goto b
a0:
	eU = m.G14
	al = base.B2i32(n == eU)
	goto p
aX:
	aX = g
a2:
	if aX == 0 {
		goto a3
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if ci != n {
		aX = ci
		goto a2
	}
	j = ce
	goto b
aY:
	aV = aU + 16
	aW = cf + -1
a4:
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = base.B2i32(cg == n)
	if cg == n {
		j = ch
		goto b
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto a4
	}
	j = ch
	goto b
a3:
	eV = m.G14
	j = base.B2i32(n == eV)
	goto b
w:
	D = base.B2i32(a5 == 0)
	goto e
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a5 = fb - fc
	goto w
P:
	if 0 <= a4 {
		D = a4
		goto e
	}
	aD = k
	aE = 551
	goto A
M:
	e9 = m.Env.PyObject_RichCompare(m, u, k, int32(2))
	a = m.M
	fa = Fn3988(m, e9)
	a = m.M
	a4 = fa
	goto P
aJ:
	if u == k {
		D = 1
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e4 = m.G35
	if cH == e4 {
		e5 = Fn3982(m, u, k)
		a = m.M
		a4 = e5
		goto P
	}
	e6 = m.G36
	if cH != e6 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ar != aZ {
		goto a6
	}
	ab = int32(uint32(ar) >> 3)
a7:
	if ab == 0 {
		D = 1
		goto e
	}
	if ab == 1 {
		goto a5
	}
	cN = ab<<2 + 8
	a0 = ab
	a1 = u + cN
	a2 = k + cN
a8:
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	e8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = e7 - e8
	if uint32(a0) < 2 {
		a5 = a3
		goto w
	}
	cO = -4
	if a3 == 0 {
		a0 = a0 + -1
		a1 = a1 + cO
		a2 = a2 + cO
		goto a8
	}
	a5 = a3
	goto w
a6:
	cI = 3
	cJ = ar & cI
	if cJ != aZ&cI {
		D = 0
		goto e
	}
	cK = 0
	cL = 3
	cM = int32(uint32(ar) >> (uint(cL) % 32))
	if base.B2i32(cM-int32(uint32(aZ)>>(uint(cL)%32)) != cK)&base.B2i32(cJ != 1) != 0 {
		D = cK
		goto e
	}
	ab = cM
	goto a7
aK:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV + 1
a9:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	cX = m.Env.PyObject_VectorcallMethod(m, ff, b, int32(-2147483647), cW)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cY {
		goto Q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cZ
	if cZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if cX == 0 {
		c = l0
		d = b
		e = 555
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cX
	R = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c0 + 1
ba:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	a6 = m.Env.PyObject_VectorcallMethod(m, fh, b, int32(-2147483647), c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto R
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c3
	if c3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if a6 == 0 {
		c = l0
		d = b
		e = 556
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		c5 = a6
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c4 + 1
	fi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = fi
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[93])))
	au = m.Env.PyObject_VectorcallMethod(m, fk, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, at)
	a = m.M
	if au == 0 {
		c = l0
		d = b
		e = 557
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto S
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c8 {
		av = v
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c8 + 1
	fl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = fl
bc:
	fm = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[94])))
	fn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if da == 0 {
		goto bd
	}
	fo = m.T0[da].(func(*base.Module, int32, int32) int32)(m, av, c9)
	a = m.M
	w = fo
be:
	if w != 0 {
		goto bf
	}
	db = 0
	G = v
	H = 559
	I = db
	J = db
	goto f
bd:
	fp = m.Env.PyObject_GetAttr(m, av, c9)
	a = m.M
	w = fp
	goto be
bf:
	dc = 560
	dd = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = m.Env.PyMemoryView_FromObject(m, fq)
	a = m.M
	if S != 0 {
		goto bg
	}
	de = 0
	ax = v
	ay = de
	az = dc
	aA = dd
	aB = de
	ae = w
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto U
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	if ay == 0 {
		G = ax
		H = az
		I = aA
		J = aB
		goto f
	}
	bb = ax
	aC = ay
	bc = az
	bd = aA
	be = aB
	goto al
bg:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T == 0 {
		ax = v
		ay = S
		az = dc
		aA = dd
		aB = 0
		ae = w
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	df = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < df {
		dg = a7
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = df + 1
	fr = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dg = fr
bh:
	fs = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(fs))) = dg
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ft = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	dh = m.Env.PyObject_VectorcallMethod(m, fx, b, int32(-2147483641), int32(0))
	a = m.M
	Fn3770(m, v)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
X:
	if dh == 0 {
		c = l0
		d = b
		e = 559
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = dh
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < do {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = do + 1
bi:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[96])))
	x = Fn3796(m, fz)
	a = m.M
	if x == 0 {
		U = 562
		V = p
		W = 0
		goto j
	}
	fA = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[97])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if dq == 0 {
		goto bj
	}
	fC = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, x, dp)
	a = m.M
	q = fC
bk:
	if q != 0 {
		goto bl
	}
	G = x
	H = 562
	I = p
	J = 0
	goto f
bj:
	fD = m.Env.PyObject_GetAttr(m, x, dp)
	a = m.M
	q = fD
	goto bk
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	fE = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[98])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if du == 0 {
		goto bm
	}
	fG = m.T0[du].(func(*base.Module, int32, int32) int32)(m, a8, dt)
	a = m.M
	y = fG
bn:
	dv = 562
	if y == 0 {
		U = dv
		V = p
		W = q
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G43
	if fI == fJ {
		goto bo
	}
	E = q
	ac = 0
	dA = b | 4
	dB = -2147483646
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	fK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	fM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[99])))
	if F == 0 {
		goto bq
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dC + 1
br:
	ad = m.Env.PyObject_Vectorcall(m, E, dA, dB, F)
	a = m.M
	Fn3770(m, ac)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	if ad != 0 {
		goto bs
	}
	U = dv
	V = p
	W = 0
	goto j
bm:
	fH = m.Env.PyObject_GetAttr(m, a8, dt)
	a = m.M
	y = fH
	goto bn
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dw + 1
bt:
	dx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dx + 1
bu:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	E = a9
	ac = ba
	dA = b
	dB = 3
	goto bp
bq:
	dO = 0
	dP = 562
	if ac == dO {
		G = y
		H = dP
		I = p
		J = E
		goto f
	}
	ax = y
	ay = dO
	az = dP
	aA = p
	aB = E
	ae = ac
	goto T
bs:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	aw = m.Env.PyObject_VectorcallMethod(m, fO, b, int32(-2147483646), int32(0))
	a = m.M
	Fn3770(m, p)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		goto ad
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if aw == 0 {
		c = l0
		d = b
		e = 561
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dL {
		goto ae
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dM
	if dM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dN = Fn3992(m, l0, fP, b+28)
	a = m.M
	if dN == 1 {
		goto bv
	}
	if dN == 0 {
		t = l0
		z = b
		goto c
	}
	c = l0
	d = b
	e = 563
	goto a
bv:
	Fn3831(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bf = b
	goto x
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dL, b, dM, az, aA, a8, dN, dO, x, ad, dP, dQ, dR, ae, a9 int32
	var c, r, dS, ba, dT, bb, dU, af, dV, dW, dX, bc, bd, dY, h, aB int32
	var be, bf, aC, dZ, d0, o, bg, aD, bh, bi, bj, bk, d1, d2, d3, d4 int32
	var aE, bl, bm, bn, bo, bp, bq, br, d5, aF, d6, K, bs, bt, d7, d8 int32
	var d9, bu, s, ea, bv, eb, bw, ec, ed, p, bx, by, bz, ee, ef, ag int32
	var ah, bA, bB, bC, bD, D, L, bE, bF, eg, eh, N, bG, bH, bI, bJ int32
	var bK, aG, bL, bM, y, ei, aH, z, ej, bN, aI, bO, aJ, bP, ek, A int32
	var e, f, el, bQ, em, bR, en, eo, k, bS, bT, ep, eq, u, bU, aK int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, er, es, et, eu, O int32
	var b6, ev, d, ew, B, ex, l, ey, ez, eA, P, aL, aM, b7, b8, aN int32
	var aO, b9, aP, eB, aQ, ca, eC, cb, aR, cc, aS, aT, cd, ce, aU, cf int32
	var eD, i, ai, eE, eF, cg, ch, ci, E, aj, ak, eG, eH, al, cj, ck int32
	var cl, cm, am, an, ao, ap, cn, co, cp, eI, aq, C, v, eJ, cq, eK int32
	var eL, eM, eN, eO, aV, cr, aW, cs, eP, ct, aX, cu, eQ, eR, aY, cv int32
	var j, cw, cx, cy, eS, eT, ar, cz, cA, cB, cC, eU, cD, eV, aZ, cE int32
	var cF, cG, cH, a0, cI, cJ, cK, cL, cM, as, cN, cO, cP, cQ, eW, cR int32
	var eX, cS, cT, at, cU, cV, eY, eZ, e0, e1, e2, e3, a1, Q, R, S int32
	var T, a2, w, cW, au, cX, cY, cZ, c0, U, c1, c2, F, G, c3, c4 int32
	var c5, e4, c6, e5, c7, e6, e7, g, a3, a4, c8, e8, c9, e9, da, fa int32
	var fb, H, fc, fd, V, db, dc, dd, de, df, dg, a5, dh, di, dj, a6 int32
	var fe, ff, W, dk, dl, dm, dn, do, dp, dq, dr, ds, X, Y, dt, t int32
	var I, J, av, du, dv, dw, dx, aw, dy, dz, ax, dA, dB, dC, Z, aa int32
	var dD, dE, dF, dG, dH, q, n, ay, dI, dJ, dK, ab, ac int32
	var fg int64
	_, _, _ = dR, dX, eH
	a7 = 0
	dL = m.G0
	b = dL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dM = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fg
	if l3 == a7 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 54813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 98896
	dV = m.G10
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, af+98279, b)
	a = m.M
b:
	dK = m.G1
	Fn3792(m, dK+54764, 1039, dK+969)
	a = m.M
	ab = 0
	ac = b
g:
	m.G0 = ac + 112
	return ab
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	aB = 1040
	if h != 0 {
		goto aj
	}
	be = 0
	t = be
	I = be
	J = aB
e:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == 0 {
		goto l
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto l
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dC = m.G1
	Fn3792(m, dC+54764, J, dC+969)
	a = m.M
	Z = 0
	aa = I
ak:
	if aa == 0 {
		q = Z
		n = b
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		q = Z
		n = b
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dE
	if dE != 0 {
		q = Z
		n = b
		goto c
	}
	dF = Z
	dG = aa
	dH = b
al:
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	q = dF
	n = dH
c:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if ay == 0 {
		ab = q
		ac = n
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		ab = q
		ac = n
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ
	if dJ != 0 {
		ab = q
		ac = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ab = q
	ac = n
	goto g
am:
	dY = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = dY
	goto H
an:
	if x == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	dS = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[102])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bb == r {
		goto am
	}
	dU = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dU
	goto H
F:
	if l2 != 1 {
		goto ai
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a9 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	c = ae
	goto p
G:
	dN = m.G1
	dO = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, az, dN+54813)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dO < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 54813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 98896
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ad+98279, b+32)
	a = m.M
	goto b
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a8 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a8 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto G
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
aq:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	o = m.Env.PyObject_VectorcallMethod(m, d0, b+64, int32(-2147483647), aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		goto q
	}
	aD = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		bi = aD
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh
ar:
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	if o == bk {
		F = aC
		G = aB
		goto d
	}
	d1 = m.G31
	if o == d1 {
		goto I
	}
	d2 = m.G30
	if o == d2 {
		goto I
	}
	d3 = m.G5
	if o != d3 {
		goto as
	}
I:
	d4 = m.G31
	bm = base.B2i32(o == d4)
at:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bm == bp {
		goto au
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	aF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[104])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aF, d6)
	a = m.M
	if K == bq {
		goto av
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bs {
		s = K
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bs + 1
	s = K
K:
	ea = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[105])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bw == 0 {
		goto aw
	}
	ec = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, s, bv)
	a = m.M
	p = ec
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bx = 1041
	if p == 0 {
		F = s
		G = bx
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = m.G43
	if ee == ef {
		goto ay
	}
	D = 0
	L = p
	bE = b + 68
	bF = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	N = Fn3797(m, L, bE, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	if D == 0 {
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto r
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	if N == aG {
		t = bI
		I = aG
		J = bx
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
au:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = ei
aA:
	z = *(*int32)(unsafe.Add(a, uint32(aH)))
	if z == 0 {
		goto aB
	}
	ej = m.G5
	if z != ej {
		goto aC
	}
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bN != 0 {
		aH = bN
		goto aA
	}
	aI = 0
	A = aI
	e = aI
	f = aI
aD:
	el = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[107])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bR == 0 {
		goto aE
	}
	en = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	k = en
aF:
	if k == 0 {
		goto O
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
aG:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483647), bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU < 1073741824 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
s:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if u == bY {
		goto O
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	if f == bZ {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	er = m.G31
	if u == er {
		goto P
	}
	es = m.G30
	if u == es {
		goto P
	}
	et = m.G5
	if u != et {
		goto aI
	}
P:
	eu = m.G31
	c5 = base.B2i32(u == eu)
aJ:
	if c5 == 0 {
		goto aK
	}
	e4 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[102])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if c7 == 0 {
		goto aL
	}
	e6 = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	g = e6
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	a3 = 0
	a4 = 1056
	if g == a3 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c8 + 1
aN:
	e8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[109])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if da == 0 {
		goto aO
	}
	fa = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	H = fa
aP:
	if H == 0 {
		X = a3
		Y = a4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto S
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	if V == a5 {
		X = a5
		Y = a4
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di == 0 {
		do = V
		goto T
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		ds = dp
		goto aQ
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	ds = dr
aQ:
	Z = ds
	aa = u
	goto ak
U:
	dt = 0
	t = dt
	I = dt
	J = 1041
	goto e
f:
	t = X
	I = u
	J = Y
	goto e
aI:
	c3 = 0
	c4 = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if c3 <= c4 {
		c5 = c4
		goto aJ
	}
	X = c3
	Y = 1052
	goto f
d:
	t = F
	I = 0
	J = G
	goto e
as:
	aE = 0
	bl = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bl < aE {
		t = aE
		I = aE
		J = aB
		goto e
	}
	bm = bl
	goto at
av:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aR
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bu = Fn3813(m, aF)
	a = m.M
	if bu == 0 {
		goto U
	}
	s = bu
	goto K
aw:
	ed = m.Env.PyObject_GetAttr(m, s, bv)
	a = m.M
	p = ed
	goto ax
ay:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	D = ag
	L = ah
	bE = b + 64
	bF = 3
	goto az
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bO + 1
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bP {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bP + 1
aV:
	ek = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	e = ek
	f = aJ
	goto aD
aE:
	eo = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	k = eo
	goto aF
O:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b6 == O {
		d = O
		goto aW
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	d = ev
aW:
	ew = m.G64
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = m.G65
	if d == B {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(ex)))
	if d == l {
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto W
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eA&64 == 0 {
		goto W
	}
	if B == 0 {
		goto aX
	}
	P = 1
	if d == B {
		i = P
		goto a
	}
	if d == l {
		i = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aL != 0 {
		goto aY
	}
	aM = d
aZ:
	if aM == 0 {
		goto a0
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b7 != B {
		aM = b7
		goto aZ
	}
	i = P
a:
	ai = i
x:
	cg = ai
a1:
	if cg == 0 {
		goto a2
	}
w:
	ch = m.G1
	Fn3792(m, ch+54764, 1044, ch+969)
	a = m.M
	Fn3793(m, y, b+108, b+104, b+100)
	a = m.M
	ci = m.Env.PyThreadState_Get(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if eG == E {
		goto X
	}
	eH = m.Env.PyException_SetTraceback(m, ak, E)
	a = m.M
X:
	al = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = ak
	if al == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cj {
		goto y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ck
	if ck != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	if aj == 0 {
		goto z
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
z:
	am = 1046
	an = b + 100
	ao = b + 104
	ap = b + 108
	if E == 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		Q = an
		R = am
		S = ao
		T = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Q = an
	R = am
	S = ao
	T = ap
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	*(*int32)(unsafe.Add(a, uint32(Q))) = a2
	w = R
j:
	cW = *(*int32)(unsafe.Add(a, uint32(y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = A
	if au == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	U = 0
	if e == U {
		F = U
		G = w
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		F = U
		G = w
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		F = U
		G = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = U
	G = w
	goto d
aH:
	aK = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bW = aK
a4:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto s
a3:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV
	goto a4
a2:
	cp = *(*int32)(unsafe.Add(a, uint32(y)+88))
	eI = m.G71
	aq = 1044
	if cp == 0 {
		w = aq
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	v = *(*int32)(unsafe.Add(a, uint32(eI)))
	if C == v {
		goto C
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if cq&67108864 == 0 {
		goto a5
	}
	eK = Fn3811(m, C, v)
	a = m.M
	aY = eK
Y:
	if aY == 0 {
		w = aq
		goto j
	}
C:
	cv = m.G1
	Fn3792(m, cv+54764, 1044, cv+969)
	a = m.M
	Fn3793(m, y, b+100, b+104, b+108)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if ar == 0 {
		goto a8
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eU = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < cD {
		goto a9
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = cD + 1
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cI {
		goto ad
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ
	if cJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	cM = *(*int32)(unsafe.Add(a, uint32(y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = A
	if as == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	eW = m.G5
	if e == 0 {
		q = eW
		n = b
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = m.G5
	if 1073741823 < cR {
		q = eX
		n = b
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	cT = m.G5
	if cS == 0 {
		dF = cT
		dG = e
		dH = b
		goto al
	}
	q = cT
	n = b
	goto c
W:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, B)
	a = m.M
	if eE != 0 {
		goto w
	}
	eF = m.Env.PyErr_GivenExceptionMatches(m, d, l)
	a = m.M
	cg = eF
	goto a1
aX:
	cb = 1
	if d == l {
		i = cb
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aR == 0 {
		goto ba
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if 1 <= cc {
		goto bb
	}
	ai = 0
	goto x
a0:
	eB = m.G14
	if B == eB {
		i = P
		goto a
	}
	aQ = d
bc:
	if aQ == 0 {
		goto bd
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+128))
	if ca != l {
		aQ = ca
		goto bc
	}
	i = P
	goto a
aY:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if !(1 <= b8) {
		ai = 0
		goto x
	}
	aN = aL + 16
	aO = b8 + -1
be:
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = base.B2i32(b9 == B) | base.B2i32(b9 == l)
	if aP != 0 {
		i = aP
		goto a
	}
	if aO != 0 {
		aN = aN + 4
		aO = aO + -1
		goto be
	}
	i = aP
	goto a
bd:
	eC = m.G14
	ai = base.B2i32(l == eC)
	goto x
ba:
	aU = d
bf:
	if aU == 0 {
		goto bg
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if cf != l {
		aU = cf
		goto bf
	}
	i = cb
	goto a
bb:
	aS = aR + 16
	aT = cc + -1
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(aS)))
	ce = base.B2i32(cd == l)
	if cd == l {
		i = ce
		goto a
	}
	if aT != 0 {
		aS = aS + 4
		aT = aT + -1
		goto bh
	}
	i = ce
	goto a
bg:
	eD = m.G14
	i = base.B2i32(l == eD)
	goto a
a5:
	eL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+84))
	if -1 < eM {
		goto k
	}
	if -1 < cq {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if eN&1073741824 == 0 {
		goto k
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if eO&64 == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if aV == 0 {
		goto bi
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if cr < 1 {
		w = aq
		goto j
	}
	aW = aV + 16
	cs = cr
bj:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eP == v {
		goto C
	}
	ct = cs + -1
	if ct == 0 {
		w = aq
		goto j
	}
	aW = aW + 4
	cs = ct
	goto bj
k:
	eR = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	aY = eR
	goto Y
bi:
	aX = C
bk:
	if aX == 0 {
		goto bl
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if cu != v {
		aX = cu
		goto bk
	}
	goto C
bl:
	eQ = m.G14
	aY = base.B2i32(v == eQ)
	goto Y
a8:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn3987(m, at, b+84, b+80, b+76)
	a = m.M
	Fn3793(m, at, b+96, b+92, b+88)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3794(m, at, eY, eZ, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3838(m, at, e1, e2, e3)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	Q = b + 76
	R = 1048
	S = b + 80
	T = b + 84
	goto i
T:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto h
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
bm:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if W != 0 {
		goto bn
	}
	X = a6
	Y = 1058
	goto f
aL:
	e7 = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	g = e7
	goto aM
aO:
	fb = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	H = fb
	goto aP
bn:
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto h
	}
	do = W
	goto T
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, dO, b, dP, at, au, a2, dQ, dR, x, V, dS, dT, dU, W, a3 int32
	var c, p, h, dV, av, y, dW, a4, aw, X, dX, dY, dZ, a5, a6, a7 int32
	var ax, a8, d0, z, i, k, d1, a9, d2, ba, d3, d4, j, Y, d5, d6 int32
	var d7, d8, bb, bc, bd, be, d9, bf, ea, bg, eb, ec, o, bh, bi, bj int32
	var ed, ee, I, bk, ay, bl, bm, bn, bo, bp, bq, az, ef, eg, J, br int32
	var bs, bt, bu, bv, aA, eh, ei, K, bw, bx, by, bz, bA, ej, ek, el int32
	var bB, L, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, u, v int32
	var aB, bO, A, bP, B, bQ, q, d, bR, em, aC, en, N, bS, bT, eo int32
	var ep, eq, bU, f, er, es, et, eu, bV, ev, bW, aD, bX, aE, aF, bY int32
	var bZ, aG, b0, ew, O, b1, aH, aI, b2, ex, b3, aJ, C, ey, ez, eA int32
	var Z, aK, b4, aL, b5, eB, b6, aM, b7, eC, b8, P, aN, eD, aa, b9 int32
	var ca, eE, eF, ab, cb, cc, cd, ce, cf, cg, ch, ci, cj, aO, eG, eH int32
	var ac, ck, cl, cm, cn, ad, co, cp, ae, cq, cr, af, cs, ct, w, cu int32
	var cv, D, cw, E, cx, r, e, cy, eI, aP, eJ, Q, cz, cA, eK, eL int32
	var eM, cB, s, eN, cC, eO, cD, eP, eQ, g, cE, cF, eR, eS, eT, eU int32
	var cG, eV, cH, aQ, cI, aR, aS, cJ, cK, aT, cL, eW, R, cM, aU, aV int32
	var cN, eX, cO, aW, F, eY, eZ, e0, ag, aX, cP, aY, cQ, e1, cR, aZ int32
	var cS, e2, cT, S, a0, e3, ah, cU, cV, e4, e5, ai, cW, cX, cY, cZ int32
	var c0, c1, T, c2, l, c3, c4, e6, e7, aj, c5, c6, c7, c8, c9, da int32
	var ak, db, dc, dd, de, al, df, dg, dh, am, di, dj, e8, e9, fa, fb int32
	var fc, fd, G, dk, dl, an, dm, dn, do, dp, dq, dr, n, t, ds, ao int32
	var dt, du, dv, dw, dx, dy, ap, dz, dA, aq, dB, dC, ar, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, H, as, dL, dM, dN, U int32
	var fe int64
	_, _, _, _ = dU, dZ, eF, e5
	a1 = 0
	dO = m.G0
	b = dO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	dP = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(dP)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	if l3 == a1 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto d
	}
	if at == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 40172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 98896
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, X+98279, b)
	a = m.M
d:
	dN = m.G1
	Fn4117(m, dN+40143, 648, dN+1880)
	a = m.M
	U = 0
l:
	m.G0 = b + 112
	return U
R:
	d1 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[115])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if ba == 0 {
		goto az
	}
	d3 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	j = d3
aA:
	Y = 650
	if j == 0 {
		u = Y
		goto e
	}
	d5 = m.G31
	if j == d5 {
		goto S
	}
	d6 = m.G30
	if j == d6 {
		goto S
	}
	d7 = m.G5
	if j != d7 {
		goto aB
	}
S:
	d8 = m.G31
	bc = base.B2i32(j == d8)
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto T
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if bc != 0 {
		goto m
	}
	d9 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[116])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bg == 0 {
		goto aD
	}
	eb = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	o = eb
aE:
	bh = 651
	if o == 0 {
		u = bh
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bi + 1
aF:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	I = m.Env.PyObject_VectorcallMethod(m, ee, b+64, int32(-2147483647), bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if bk < 1073741824 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
n:
	if I == 0 {
		u = bh
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aH:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, eg, b+64, int32(-2147483647), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if J != 0 {
		goto aI
	}
	n = az
	t = 657
a:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = z
	if ao == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto o
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	if i == 0 {
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto p
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if k == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap == 0 {
		goto r
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dz {
		goto r
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dA
	if dA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	dH = m.G1
	Fn4117(m, dH+40143, t, dH+1880)
	a = m.M
	H = 0
V:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		U = H
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dL {
		U = H
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dM
	if dM != 0 {
		U = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	U = H
	goto l
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
aK:
	ax = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aL:
	d0 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	i = ax
	k = d0
	goto R
aM:
	if x == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
v:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(h)+92))
	av = dV
aN:
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	if y == 0 {
		goto aO
	}
	dW = m.G5
	if y != dW {
		goto aJ
	}
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if a4 != 0 {
		av = a4
		goto aN
	}
	aw = 0
	z = aw
	i = aw
	k = aw
	goto R
P:
	if l2 != 1 {
		goto ay
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	c = W
	goto v
Q:
	dQ = m.G1
	dR = Fn4188(m, l3, l1+l2<<2, b+64, b+60, l2, at, dQ+40172)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dR < 0 {
		goto aM
	}
	if l2 != 0 {
		c = x
		goto v
	}
	if x != 0 {
		c = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 40172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, V+98279, b+32)
	a = m.M
	goto d
ax:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	goto Q
az:
	d4 = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	j = d4
	goto aA
b:
	dI = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		H = dI
		goto V
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	H = dK
	goto V
W:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	if v != 0 {
		goto aR
	}
	bO = 0
	q = bO
	d = bO
w:
	bR = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	aC = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[120])))
	en = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, em, aC, en)
	a = m.M
	if N == 0 {
		goto aS
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		f = N
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bS + 1
	f = N
X:
	if d == f {
		aa = 1
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto y
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if et&64 == 0 {
		goto y
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eu)+84))
	if -1 < bV {
		goto Y
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ev&64 == 0 {
		goto Y
	}
	bW = 1
	if d == f {
		O = bW
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aD == 0 {
		goto aT
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= bX {
		goto aU
	}
	b1 = 0
aV:
	aa = b1
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	if v == 0 {
		goto aa
	}
	eE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if eE == q {
		goto aa
	}
	eF = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = v
	if ab == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	if aa == ch {
		goto aW
	}
	ci = m.G1
	Fn4117(m, ci+40143, u, ci+1880)
	a = m.M
	Fn4118(m, h, b+104, b+100, b+108)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aX:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, eH, b+64, int32(-2147483647), aO)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if ac != 0 {
		goto aY
	}
	n = aO
	t = 653
	goto a
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		u = Y
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		u = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = Y
	goto e
aB:
	bb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bb < 0 {
		goto aZ
	}
	bc = bb
	goto aC
aD:
	ec = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	o = ec
	goto aE
aG:
	ay = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bm = ay
a1:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto n
a0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl
	goto a1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto ac
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
a2:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483647), aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ad
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if K == 0 {
		n = aA
		t = 658
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto ae
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
a3:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bB = 0
	L = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto af
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if L == 0 {
		n = bB
		t = 659
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto ag
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	if i == 0 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if z == 0 {
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if k == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto b
	}
	goto W
aR:
	A = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bP + 1
a4:
	B = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if B == 0 {
		q = 0
		d = A
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		q = B
		d = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ + 1
	q = B
	d = A
	goto w
ah:
	n = 0
	t = 652
	goto a
aS:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a5
	}
	eo = m.G11
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bT, ep)
	a = m.M
	if eq == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bU = Fn4133(m, aC)
	a = m.M
	if bU == 0 {
		goto ah
	}
	f = bU
	goto X
y:
	eD = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	aa = eD
	goto x
Y:
	if bV&67108864 == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aH {
		goto a6
	}
	aN = 0
ai:
	aa = aN
	goto x
f:
	b1 = O
	goto aV
aT:
	aG = d
a7:
	if aG == 0 {
		goto a8
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if b0 != f {
		aG = b0
		goto a7
	}
	O = bW
	goto f
aU:
	aE = aD + 16
	aF = bX + -1
a9:
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	bZ = base.B2i32(bY == f)
	if bY == f {
		O = bZ
		goto f
	}
	if aF != 0 {
		aE = aE + 4
		aF = aF + -1
		goto a9
	}
	O = bZ
	goto f
a8:
	ew = m.G14
	O = base.B2i32(f == ew)
	goto f
a6:
	aI = f + 16
	b2 = aH
ba:
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == ex {
		goto bb
	}
	b3 = b2 + -1
	if b3 != 0 {
		aI = aI + 4
		b2 = b3
		goto ba
	}
	aJ = 0
bc:
	C = *(*int32)(unsafe.Add(a, uint32(f+16+aJ<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+84))
	if -1 < ez {
		goto g
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eA&64 == 0 {
		goto g
	}
	Z = 1
	if d == C {
		P = Z
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aK == 0 {
		goto bd
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if b4 < 1 {
		goto g
	}
	aL = aK + 16
	b5 = b4
be:
	eB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eB == C {
		P = Z
		goto h
	}
	b6 = b5 + -1
	if b6 == 0 {
		goto g
	}
	aL = aL + 4
	b5 = b6
	goto be
bb:
	aN = 1
	goto ai
h:
	aN = P
	goto ai
bf:
	P = 0
	goto h
g:
	b8 = aJ + 1
	if b8 != aH {
		aJ = b8
		goto bc
	}
	goto bf
bd:
	aM = d
bg:
	if aM == 0 {
		goto bh
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)+128))
	if b7 != C {
		aM = b7
		goto bg
	}
	P = Z
	goto h
bh:
	eC = m.G14
	if C == eC {
		P = Z
		goto h
	}
	goto g
c:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = z
	if an == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto F
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dp
	if dp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if k == 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto b
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr == 0 {
		goto W
	}
	goto b
aj:
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	goto c
aW:
	w = *(*int32)(unsafe.Add(a, uint32(h)+88))
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	if w != 0 {
		goto bi
	}
	cv = 0
	r = cv
	e = cv
G:
	cy = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[119])))
	aP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[123])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aP, eJ)
	a = m.M
	if Q == 0 {
		goto bj
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		s = Q
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz + 1
	s = Q
ak:
	eN = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[124])))
	eO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cD == 0 {
		goto bk
	}
	eP = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, s, cC)
	a = m.M
	g = eP
bl:
	if g != 0 {
		goto bm
	}
	n = s
	t = 654
	goto a
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto al
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto H
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto I
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto c
	}
	dk = af
	goto aj
bi:
	D = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cw + 1
bn:
	E = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E == 0 {
		r = 0
		e = D
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		r = E
		e = D
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cx + 1
	r = E
	e = D
	goto G
am:
	n = 0
	t = 654
	goto a
bj:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bo
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cA, eL)
	a = m.M
	if eM == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cB = Fn4133(m, aP)
	a = m.M
	if cB == 0 {
		goto am
	}
	s = cB
	goto ak
bk:
	eQ = m.Env.PyObject_GetAttr(m, s, cC)
	a = m.M
	g = eQ
	goto bl
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto an
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if e == g {
		ah = 1
		goto J
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+84))
	if -1 < eS {
		goto K
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eT&64 == 0 {
		goto K
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < cG {
		goto ao
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if eV&64 == 0 {
		goto ao
	}
	cH = 1
	if e == g {
		R = cH
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aQ == 0 {
		goto bp
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= cI {
		goto bq
	}
	cM = 0
br:
	ah = cM
J:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	if w == 0 {
		goto aq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if e4 == r {
		goto aq
	}
	e5 = m.Env.PyException_SetTraceback(m, w, r)
	a = m.M
aq:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = w
	if ai == 0 {
		goto L
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto L
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto M
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto N
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if ah == T {
		n = T
		t = u
		goto a
	}
	c2 = m.G1
	Fn4117(m, c2+40143, u, c2+1880)
	a = m.M
	Fn4118(m, h, b+104, b+100, b+108)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
bs:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ar
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	if aj == 0 {
		goto bu
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto as
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto at
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto O
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto au
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = de
	if de != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto c
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg == 0 {
		dk = al
		goto aj
	}
	goto c
K:
	e3 = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ah = e3
	goto J
ao:
	if cG&67108864 == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aU {
		goto bv
	}
	a0 = 0
av:
	ah = a0
	goto J
i:
	cM = R
	goto br
bp:
	aT = e
bw:
	if aT == 0 {
		goto bx
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cL != g {
		aT = cL
		goto bw
	}
	R = cH
	goto i
bq:
	aR = aQ + 16
	aS = cI + -1
by:
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	cK = base.B2i32(cJ == g)
	if cJ == g {
		R = cK
		goto i
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto by
	}
	R = cK
	goto i
bx:
	eW = m.G14
	R = base.B2i32(g == eW)
	goto i
bv:
	aV = g + 16
	cN = aU
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if e == eX {
		goto bA
	}
	cO = cN + -1
	if cO != 0 {
		aV = aV + 4
		cN = cO
		goto bz
	}
	aW = 0
bB:
	F = *(*int32)(unsafe.Add(a, uint32(g+16+aW<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+84))
	if -1 < eZ {
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if e0&64 == 0 {
		goto j
	}
	ag = 1
	if e == F {
		S = ag
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto bC
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if cP < 1 {
		goto j
	}
	aY = aX + 16
	cQ = cP
bD:
	e1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if e1 == F {
		S = ag
		goto k
	}
	cR = cQ + -1
	if cR == 0 {
		goto j
	}
	aY = aY + 4
	cQ = cR
	goto bD
bA:
	a0 = 1
	goto av
k:
	a0 = S
	goto av
bE:
	S = 0
	goto k
j:
	cT = aW + 1
	if cT != aU {
		aW = cT
		goto bB
	}
	goto bE
bC:
	aZ = e
bF:
	if aZ == 0 {
		goto bG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cS != F {
		aZ = cS
		goto bF
	}
	S = ag
	goto k
bG:
	e2 = m.G14
	if F == e2 {
		S = ag
		goto k
	}
	goto j
bu:
	dh = 0
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	Fn4270(m, am, b+84, b+80, b+76)
	a = m.M
	Fn4118(m, am, b+96, b+92, b+88)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto aw
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4119(m, am, e8, e9, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4186(m, am, fb, fc, fd)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	n = dh
	t = 655
	goto a
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, an, b, ao, x, y, H, z, ap, aq, g, l, ar, as, at, n int32
	var I, h, au, J, A, av, K, aw, o, ax, ay, az, L, N, aA, c int32
	var i, B, aB, O, P, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var p, Q, aN, q, C, R, e, aO, S, aP, T, aQ, aR, d, D, aS int32
	var U, V, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r, a4, s int32
	var E, W, f, X, a5, a6, Y, a7, a8, F, Z, aa, ab, ac, ad, ae int32
	var t, u, v, af, ag, ah, ai, aj, j, w, ak, al, am, k int32
	var a9 int64
	_, _ = at, az
	G = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	ao = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == G {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 98896
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+98279, b)
	a = m.M
a:
	am = m.G1
	Fn6457(m, am+84693, 145, am+2252)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G17
	if B != aB {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto s
	}
	e = c
d:
	aO = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[128])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if T == 0 {
		goto t
	}
	aQ = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	d = aQ
u:
	if d != 0 {
		goto v
	}
	ae = 0
w:
	t = ae
	u = e
	v = 0
c:
	Fn6436(m, v)
	a = m.M
	Fn6436(m, u)
	a = m.M
	Fn6436(m, t)
	a = m.M
	af = m.G1
	Fn6457(m, af+84693, 146, af+2252)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		k = j
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	aA = m.Env.PyObject_GetAttr(m, A, J)
	a = m.M
	c = aA
	goto i
z:
	if g == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	au = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	K = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if K == 0 {
		goto y
	}
	aw = m.T0[K].(func(*base.Module, int32, int32) int32)(m, A, J)
	a = m.M
	c = aw
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	h = n
	goto e
h:
	z = 0
	ap = m.G1
	aq = Fn6503(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ap+85637, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq < z {
		goto z
	}
	if l2 != 0 {
		h = g
		goto e
	}
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 98896
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+98279, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = ad
	goto x
l:
	if 1073741823 < C {
		e = q
		goto d
	}
	R = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	aC = m.G36
	if B != aC {
		goto D
	}
	aD = m.G36
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aF
m:
	if p != 0 {
		goto E
	}
	Q = 0
	t = Q
	u = Q
	v = c
	goto c
s:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	q = c
	C = P
	goto l
D:
	aG = m.G35
	if B == aG {
		aH = m.G35
		aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
		aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aJ
		goto m
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[127])))
	aM = m.Env.PyObject_Format(m, c, aL)
	a = m.M
	p = aM
	goto m
E:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	C = aN
	goto l
t:
	aR = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	d = aR
	goto u
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G17
	if D != aS {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto G
	}
	f = d
f:
	X = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = 2
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = 25
	ab = 31
	ac = 7
	ad = Fn6504(m, b+64, 4, a7+a8+F, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(F)%32))&ac|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(F)%32))&ac))
	a = m.M
	if ad != 0 {
		goto C
	}
	ae = f
	goto w
n:
	if 1073741823 < E {
		f = s
		goto f
	}
	W = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aT = m.G36
	if D != aT {
		goto H
	}
	aU = m.G36
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aW
o:
	if r != 0 {
		goto I
	}
	t = 0
	u = e
	v = d
	goto c
G:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	s = d
	E = V
	goto n
H:
	aX = m.G35
	if D == aX {
		aY = m.G35
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
		a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = a0
		goto o
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[127])))
	a3 = m.Env.PyObject_Format(m, d, a2)
	a = m.M
	r = a3
	goto o
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	s = r
	E = a4
	goto n
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, d7, b, d8, ba, bb, bD, bc, d9, ea, y, au, eb, ec, ed, av int32
	var bE, d, bd, bF, ee, i, bG, ef, be, eg, R, bH, aw, eh, ei, ej int32
	var bI, bJ, bK, ek, el, em, bL, z, bM, bN, bO, bP, bQ, bR, bS, en int32
	var bf, eo, S, bT, bU, ep, eq, er, bV, A, bW, bX, bY, bZ, b0, es int32
	var et, bg, b1, b2, b3, b4, O, eu, ev, b5, b6, ew, ex, ey, ez, b7 int32
	var eA, k, eB, b8, eC, eD, T, U, b9, ca, bh, bi, cb, cc, t, B int32
	var ax, ay, cd, ce, cf, cg, ch, ci, bj, cj, eE, bk, eF, V, ck, cl int32
	var eG, eH, eI, eJ, eK, cm, o, eL, cn, eM, co, eN, eO, p, eP, az int32
	var cp, cq, eQ, eR, bl, bm, cr, cs, ct, cu, W, P, cv, cw, cx, l int32
	var cy, cz, cA, cB, eS, X, eT, cC, eU, eV, Y, Z, cD, cE, bn, bo int32
	var cF, cG, C, aa, aA, aB, cH, cI, cJ, eW, eX, eY, cK, n, eZ, cL int32
	var e0, cM, e1, e2, cN, e3, e4, ab, ac, cO, cP, bp, bq, cQ, cR, D int32
	var ad, aC, aD, e5, e6, cS, cT, cU, e7, e8, e9, cV, c, fa, cW, fb int32
	var cX, fc, fd, fe, ff, fg, cY, fh, cZ, c0, fi, fj, ae, af, c1, c2 int32
	var br, bs, c3, c4, E, ag, aE, aF, c5, c6, c7, c8, fk, fl, fm, fn int32
	var q, fo, fp, fq, ah, fr, fs, ai, aj, c9, da, bt, bu, db, dc, F int32
	var ak, aG, aH, al, dd, de, df, dg, ft, bv, dh, di, fu, dj, dk, dl int32
	var dm, r, j, fv, fw, dn, fx, fy, fz, fA, G, fB, bw, do, s, dp int32
	var fC, dq, fD, fE, fF, fG, dr, fH, ds, H, fI, Q, dt, du, dv, dw int32
	var fJ, dx, aI, dy, dz, dA, fK, dB, fL, dC, fM, bx, by, bz, bA, bB int32
	var aJ, dD, dE, dF, dG, am, an, aK, aL, aM, aN, aO, aP, aQ, dH, dI int32
	var aR, aS, aT, aU, aV, aW, aX, dJ, dK, ao, ap, aq, ar, as, I, dL int32
	var dM, aY, aZ, a0, a1, a2, dN, dO, dP, dQ, dR, dS, dT, a3, a4, dU int32
	var e, f, g, h, dV, u, v, w, x, a5, a6, a7, a8, dW, dX, J int32
	var K, L, N, dY, dZ, d0, d1, d2, d3, a9, d4, d5, d6, at int32
	var fN int64
	_, _ = ed, ej
	bC = 0
	d7 = m.G0
	b = d7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	d8 = m.G1
	fN = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fN
	if l3 == bC {
		goto y
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto c
	}
	if ba == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 98896
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aw+98279, b)
	a = m.M
c:
	d6 = m.G1
	Fn7225(m, d6+672, 62, d6+772)
	a = m.M
	at = 0
d:
	m.G0 = b + 64
	return at
e:
	if K == 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dZ
	if dZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	if L == 0 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto h
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	if N == 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 == 0 {
		at = J
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d4 {
		at = J
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d5
	if d5 != 0 {
		at = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	at = J
	goto d
A:
	dW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dW {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dX
	if dX != 0 {
		J = a5
		K = a6
		L = a7
		N = a8
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	J = a5
	K = a6
	L = a7
	N = a8
	goto e
b:
	if i == 0 {
		J = u
		K = v
		L = w
		N = x
		goto e
	}
	a5 = u
	a6 = v
	a7 = w
	a8 = x
	goto A
a:
	dV = m.G1
	Fn7225(m, dV+672, h, dV+772)
	a = m.M
	u = 0
	v = e
	w = f
	x = g
	goto b
f:
	dU = 0
	e = dU
	f = dU
	g = a3
	h = a4
	goto a
B:
	a3 = 0
	a4 = 70
	goto f
j:
	bM = 0
	bN = m.Env.PySequence_Contains(m, z, i)
	a = m.M
	if bM <= bN {
		goto ad
	}
	dE = z
	dF = bM
	dG = 70
ae:
	am = 0
	an = dE
	aK = am
	aL = am
	aM = am
	aN = dF
	aO = dG
	aP = am
	aQ = am
C:
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	if aP == 0 {
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		as = aO
		I = aQ
		goto k
	}
	aR = aK
	aS = aL
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = aQ
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dJ {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dK
	if dK != 0 {
		ao = aR
		ap = aS
		aq = aT
		ar = aU
		as = aV
		I = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ao = aR
	ap = aS
	aq = aT
	ar = aU
	as = aV
	I = aX
k:
	if I == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if ar == 0 {
		e = ao
		f = ap
		g = aq
		h = as
		goto a
	}
	aY = ao
	aZ = ap
	a0 = aq
	a1 = ar
	a2 = as
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dN {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO
	if dO != 0 {
		e = aY
		f = aZ
		g = a0
		h = a2
		goto a
	}
	dP = aY
	dQ = aZ
	dR = a0
	dS = a1
	dT = a2
ah:
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	e = dP
	f = dQ
	g = dR
	h = dT
	goto a
ai:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aj
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bK, el)
	a = m.M
	if em == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bL = Fn7228(m, be)
	a = m.M
	if bL == 0 {
		goto B
	}
	z = bL
	goto j
ak:
	if y == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
m:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bF {
		i = bd
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bF + 1
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ee
al:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132])))
	be = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[133])))
	eg = *(*int32)(unsafe.Add(a, uint32(be)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ef, be, eg)
	a = m.M
	if R == 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		z = R
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bH + 1
	z = R
	goto j
y:
	if l2 != 1 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	d = av
	goto m
z:
	bc = 0
	d9 = m.G1
	ea = Fn7273(m, l3, l1+l2<<2, b+56, bc, b+52, l2, ba, d9+736, bc)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ea < bc {
		goto ak
	}
	if l2 != 0 {
		d = y
		goto m
	}
	if y != 0 {
		d = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 98896
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, au+98279, b+32)
	a = m.M
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	goto z
ad:
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if bN != 1 {
		goto ao
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		aJ = bQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
	aJ = bQ
n:
	dD = 0
	u = d
	v = dD
	w = dD
	x = aJ
	goto b
F:
	a3 = 0
	a4 = 72
	goto f
ao:
	bS = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[132])))
	bf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	eo = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, en, bf, eo)
	a = m.M
	if S == 0 {
		goto ap
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		A = S
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
	A = S
G:
	bW = 0
	bX = m.Env.PySequence_Contains(m, A, i)
	a = m.M
	if bW <= bX {
		goto aq
	}
	dE = A
	dF = bW
	dG = 72
	goto ae
ap:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto ar
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bU, eq)
	a = m.M
	if er == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bV = Fn7228(m, bf)
	a = m.M
	if bV == 0 {
		goto F
	}
	A = bV
	goto G
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if bX != 1 {
		goto as
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bg = 0
	b1 = m.Env.PyObject_VectorcallMethod(m, et, b+56, int32(-2147483646), bg)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if b1 == 0 {
		goto au
	}
	b4 = 0
	a5 = b1
	a6 = b4
	a7 = b4
	a8 = bg
	goto A
as:
	O = 0
	eu = m.G8
	ev = m.Env.PyObject_IsSubclass(m, i, eu)
	a = m.M
	switch ev + 1 {
	case 0:
		e = O
		f = O
		g = O
		h = 76
		goto a
	case 1:
		goto av
	default:
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		aJ = b5
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
	aJ = b5
	goto n
au:
	a3 = bg
	a4 = 73
	goto f
av:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[136])))
	ey = m.Env.PyObject_GetOptionalAttr(m, i, ex, b+56)
	a = m.M
	if ey != 0 {
		goto aw
	}
	ez = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b7 {
		goto J
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = b7 + 1
J:
	cj = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132])))
	bk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[137])))
	eF = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eE, bk, eF)
	a = m.M
	if V == 0 {
		goto ax
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		o = V
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ck + 1
	o = V
K:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[138])))
	eM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto ay
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	p = eN
az:
	eP = m.G5
	if p != 0 {
		goto aA
	}
	az = 0
	aR = eP
	aS = az
	aT = az
	aU = az
	aV = 84
	aW = o
	aX = az
	goto af
aw:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		a3 = O
		a4 = 80
		goto f
	}
	eB = m.G5
	if k == eB {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b8 + 1
aB:
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eD = m.G43
	if eC == eD {
		goto aC
	}
	t = 0
	B = k
	ax = b + 60
	ay = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cd = 0
	ce = Fn7227(m, B, ax, ay, cd)
	a = m.M
	if t == cd {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bj = 0
	if ce == bj {
		goto aD
	}
	u = ce
	v = k
	w = 0
	x = bj
	goto b
aC:
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b9 + 1
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
aF:
	bh = 2
	bi = b + 56
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		t = U
		B = T
		ax = bi
		ay = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = U
	B = T
	ax = bi
	ay = bh
	goto o
aD:
	e = k
	f = 0
	g = bj
	h = 82
	goto a
q:
	e = bA
	f = 0
	g = bB
	h = 84
	goto a
ax:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto aG
	}
	eG = m.G11
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G5
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cl, eH)
	a = m.M
	if eJ == 0 {
		bA = eI
		bB = O
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	eK = m.G5
	cm = Fn7228(m, bk)
	a = m.M
	if cm == 0 {
		bA = eK
		bB = O
		goto q
	}
	o = cm
	goto K
ay:
	eO = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	p = eO
	goto az
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto M
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eR = m.G43
	if eQ == eR {
		goto aH
	}
	W = p
	P = 0
	cv = b + 60
	cw = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	cx = 0
	l = Fn7227(m, W, cv, cw, cx)
	a = m.M
	if P == cx {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	eS = m.G5
	X = 0
	if l == X {
		bA = eS
		bB = X
		goto q
	}
	eT = m.G5
	if l == eT {
		goto aJ
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cC + 1
aK:
	eU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eV = m.G43
	if eU == eV {
		goto aL
	}
	C = l
	aa = 0
	aA = b + 60
	aB = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cH = Fn7227(m, C, aA, aB, 0)
	a = m.M
	Fn7203(m, aa)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto O
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	eW = m.G5
	if cH != 0 {
		r = l
		j = cH
		goto t
	}
	e = eW
	f = l
	g = 0
	h = 86
	goto a
aH:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cr {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cr + 1
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
aN:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	W = bl
	P = bm
	cv = b + 56
	cw = 2
	goto aI
t:
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+87)))
	if fw&16 == 0 {
		goto aO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	fx = m.G5
	if 1073741823 < dn {
		u = d
		v = fx
		w = r
		x = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dn + 1
	dC = d
aP:
	fM = m.G5
	u = dC
	v = fM
	w = r
	x = j
	goto b
aJ:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[139])))
	cK = m.G5
	n = Fn7274(m, d, eY)
	a = m.M
	if n != 0 {
		goto aQ
	}
	e = cK
	f = cK
	g = X
	h = 88
	goto a
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
aS:
	bn = 2
	bo = b + 56
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		C = Y
		aa = Z
		aA = bo
		aB = bn
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	C = Y
	aa = Z
	aA = bo
	aB = bn
	goto s
aQ:
	eZ = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < cL {
		goto Q
	}
	e0 = m.G5
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = cM
	if cM != 0 {
		goto Q
	}
	e1 = m.G5
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
Q:
	e2 = m.G5
	if n == e2 {
		goto aT
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cN + 1
aU:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G43
	if e3 == e4 {
		goto aV
	}
	D = n
	ad = 0
	aC = b + 60
	aD = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e6
	cS = Fn7227(m, D, aC, aD, 0)
	a = m.M
	Fn7203(m, ad)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	e7 = m.G5
	if cS == 0 {
		goto aW
	}
	r = n
	j = cS
	goto t
aT:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[141])))
	cV = m.G5
	c = Fn7274(m, d, e9)
	a = m.M
	if c != 0 {
		goto aX
	}
	e = cV
	f = cV
	g = X
	h = 92
	goto a
aV:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP + 1
aZ:
	bp = 2
	bq = b + 56
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		D = ab
		ad = ac
		aC = bq
		aD = bp
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = ab
	ad = ac
	aC = bq
	aD = bp
	goto u
aW:
	e = e7
	f = n
	g = 0
	h = 90
	goto a
aX:
	fa = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < cW {
		goto S
	}
	fb = m.G5
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = cX
	if cX != 0 {
		goto S
	}
	fc = m.G5
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
S:
	fd = m.G31
	if c == fd {
		goto T
	}
	fe = m.G30
	if c == fe {
		goto T
	}
	ff = m.G5
	if c != ff {
		goto a0
	}
T:
	fg = m.G31
	cZ = base.B2i32(c == fg)
a1:
	if cZ == 0 {
		goto a2
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
a3:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G43
	if fi == fj {
		goto a4
	}
	E = c
	ag = 0
	aE = b + 60
	aF = -2147483648
v:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	c6 = Fn7227(m, E, aE, aF, c5)
	a = m.M
	Fn7203(m, ag)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	fk = m.G5
	if c6 != 0 {
		r = c
		j = c6
		goto t
	}
	e = fk
	f = c
	g = 0
	h = 94
	goto a
a0:
	cY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	fh = m.G5
	if 0 <= cY {
		cZ = cY
		goto a1
	}
	e = fh
	f = c
	g = 0
	h = 93
	goto a
a2:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[142])))
	fn = m.G5
	q = Fn7217(m, fm)
	a = m.M
	if q != 0 {
		goto a5
	}
	e = fn
	f = c
	g = X
	h = 96
	goto a
a4:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c1 + 1
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2 + 1
a7:
	br = 1
	bs = b + 56
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		E = ae
		ag = af
		aE = bs
		aF = br
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = ae
	ag = af
	aE = bs
	aF = br
	goto v
a5:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[143])))
	fq = m.G5
	ah = m.Env.PyUnicode_Format(m, fp, i)
	a = m.M
	if ah == 0 {
		aY = fq
		aZ = c
		a0 = 0
		a1 = q
		a2 = 96
		goto ag
	}
	fr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fs = m.G43
	if fr == fs {
		goto a8
	}
	F = q
	ak = 0
	aG = b + 60
	aH = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	al = Fn7227(m, F, aG, aH, 0)
	a = m.M
	Fn7203(m, ak)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	df = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < df {
		goto W
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dg
	if dg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	ft = m.G5
	bv = 0
	dh = 96
	if al == bv {
		e = ft
		f = c
		g = bv
		h = dh
		goto a
	}
	Fn7275(m, al)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	fu = m.G5
	if 1073741823 < di {
		e = fu
		f = c
		g = bv
		h = dh
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	dk = m.G5
	dl = 0
	dm = 96
	if dj != 0 {
		e = dk
		f = c
		g = dl
		h = dm
		goto a
	}
	dP = dk
	dQ = c
	dR = dl
	dS = al
	dT = dm
	goto ah
a8:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9 + 1
a9:
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
ba:
	bt = 2
	bu = b + 56
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		F = ai
		ak = aj
		aG = bu
		aH = bt
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	F = ai
	ak = aj
	aG = bu
	aH = bt
	goto w
x:
	an = G
	aK = bx
	aL = r
	aM = j
	aN = by
	aO = do
	aP = 0
	aQ = bz
	goto C
aO:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[144])))
	fA = m.G5
	G = Fn7217(m, fz)
	a = m.M
	if G == 0 {
		e = fA
		f = r
		g = j
		h = 100
		goto a
	}
	fB = m.G5
	bw = 0
	do = 100
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s == 0 {
		bx = fB
		by = 0
		bz = bw
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	fC = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < dq {
		goto bc
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = dq + 1
bc:
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fG = m.G21
	if fF != fG {
		goto bd
	}
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		H = j
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dr + 1
	H = j
X:
	fI = m.G5
	Q = m.Env.PyNumber_Add(m, s, H)
	a = m.M
	if Q == 0 {
		an = G
		aK = fI
		aL = r
		aM = j
		aN = s
		aO = do
		aP = H
		aQ = bw
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto Y
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = du
	if du != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	fJ = m.G5
	dx = 0
	aI = Fn7253(m, G, Q, dx)
	a = m.M
	if aI != 0 {
		goto be
	}
	bx = fJ
	by = dx
	bz = Q
	goto x
bd:
	fH = m.G5
	ds = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if ds == 0 {
		bx = fH
		by = s
		bz = bw
		goto x
	}
	H = ds
	goto X
be:
	dy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dy {
		goto aa
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dz
	if dz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	fK = m.G5
	if 1073741823 < dA {
		u = aI
		v = fK
		w = r
		x = j
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	fL = m.G5
	if dB != 0 {
		u = aI
		v = fL
		w = r
		x = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	dC = aI
	goto aP
}
func Fn7663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, b, bu, dW, az, bv, aT, bw, aU, bx, aV, dX, dY, aW, by, aX int32
	var bz, aA, dZ, d0, d1, aY, d2, d3, bA, aZ, a0, bB, d4, bC, bD, a1 int32
	var J, K, d5, d6, d7, d8, bE, d9, bF, u, a2, ea, bG, eb, ec, F int32
	var ed, ee, ef, eg, bH, bI, bJ, aa, a3, bK, eh, H, bL, ei, ej, aB int32
	var bM, bN, bO, bP, bQ, ek, el, bR, bS, aC, em, bT, L, g, bU, a4 int32
	var ab, r, j, k, n, o, x, en, eo, bV, ep, a5, bW, a6, bX, a7 int32
	var bY, a8, bZ, b0, eq, er, es, b1, b2, c, aD, b3, b4, et, b5, eu int32
	var b6, ev, ew, s, b7, p, ex, ey, ez, eA, b8, b9, ca, cb, cc, cd int32
	var a9, ce, cf, ba, cg, ch, ci, cj, eB, h, ck, cl, eC, cm, eD, cn int32
	var eE, eF, d, bb, bc, bd, be, co, cp, eG, cq, eH, cr, eI, eJ, e int32
	var cs, ct, eK, cu, eL, cv, eM, eN, f, cw, cx, bf, eO, cy, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, aE, l, bg, e0, cz, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, aF, ac, q, bh, fc, cA, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aG, aH, t, fo, cB, fp int32
	var cC, fq, fr, i, ad, bi, bj, fs, cD, cE, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, aI, cF, fE, aJ, bk, cG, v, fF, fG, fH, w int32
	var cH, ae, fI, fJ, fK, fL, fM, cI, fN, fO, fP, fQ, fR, cJ, af, ag int32
	var ah, ai, cK, cL, cM, N, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, fS, I, cY, fT, fU, aK, cZ, c0, c1, c2, c3, c4, aj, ak, al int32
	var am, an, c5, c6, c7, c8, c9, da, db, dc, ao, ap, aq, ar, as, at int32
	var au, av, bl, bm, bn, bo, bp, bq, br, bs, bt, aw, y, O, P, Q int32
	var R, z, A, G, S, B, C, T, D, E, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aL, aM, aN, dt, du, dv int32
	var dw, dx, dy, dz, U, V, W, X, Y, Z, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, aO, dM, dN, aP, dO, dP, ax, aQ, fV, fW int32
	var fX, aR, dQ, dR, aS, dS, dT, dU, ay int32
	var fY int64
	_, _ = d1, fX
	dV = m.G0
	b = dV - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bu = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	fY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto d
	}
	if az == 0 {
		goto H
	}
	bv = l1 + l2<<2
	switch l2 {
	case 0:
		goto al
	case 1:
		goto I
	case 2:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 24710
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aA+98279, b)
	a = m.M
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dS {
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dT
	if dT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	dU = m.G1
	Fn7465(m, dU+67208, 544, dU+1473)
	a = m.M
	ay = 0
f:
	m.G0 = b + 128
	return ay
d:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dQ {
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dR
	if dR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 24710
	fV = m.G10
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aQ+98279, b+32)
	a = m.M
	goto d
ao:
	ax = J + 2
	goto b
ap:
	ax = J + 3
	goto b
g:
	d9 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[147])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ea = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bG == 0 {
		goto aq
	}
	eb = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, a2, bF)
	a = m.M
	F = eb
ar:
	if F != 0 {
		goto as
	}
	aL = 0
	aM = 545
j:
	aN = 0
	dt = aN
	du = aL
	dv = aN
	dw = aM
	dx = aN
	dy = aN
at:
	dz = m.G1
	Fn7465(m, dz+67208, dw, dz+1473)
	a = m.M
	U = dt
	V = du
	W = dv
	X = 0
	Y = dx
	Z = dy
J:
	if F == 0 {
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		goto k
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dC {
		goto l
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if W == 0 {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto m
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		ay = X
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dO {
		ay = X
		goto f
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dP
	if dP != 0 {
		ay = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ay = X
	goto f
K:
	bA = (2 - l2) & 3
	if bA == 0 {
		a1 = l2
		goto au
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bB = bA
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if d4 == 0 {
		ax = aZ
		goto b
	}
	bC = aZ + 1
	bD = bB + -1
	if bD != 0 {
		aZ = bC
		a0 = a0 + 4
		bB = bD
		goto av
	}
	a1 = bC
au:
	if uint32(l2+1) < 3 {
		goto g
	}
	J = a1
	K = b + 56 + a1<<2
aw:
	d5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d5 == 0 {
		ax = J
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if d6 != 0 {
		goto ax
	}
	ax = J + 1
	goto b
al:
	aY = 0
	d2 = m.G1
	d3 = Fn7598(m, l3, bv, b+80, aY, b+56, l2, az, d2+67222, aY)
	a = m.M
	if d3 < aY {
		goto d
	}
	goto K
H:
	if l2 != 2 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto g
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = 0
	dX = m.G1
	dY = Fn7598(m, l3, bv, b+80, aV, b+56, l2, az, dX+67222, aV)
	a = m.M
	if dY < aV {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto K
am:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bw + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto I
ax:
	d7 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if d7 == 0 {
		goto ao
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if d8 == 0 {
		goto ap
	}
	bE = J + 4
	if bE != 2 {
		J = bE
		K = K + 16
		goto aw
	}
	goto g
aq:
	ec = m.Env.PyObject_GetAttr(m, a2, bF)
	a = m.M
	F = ec
	goto ar
as:
	ed = m.G31
	if u == ed {
		goto L
	}
	ee = m.G30
	if u == ee {
		goto L
	}
	ef = m.G5
	if u != ef {
		goto aC
	}
L:
	eg = m.G31
	bJ = base.B2i32(u == eg)
aD:
	if bJ != 0 {
		goto aE
	}
	aa = 0
	aj = aa
	ak = aa
	al = aa
	am = aa
	an = aa
r:
	c5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < c6 {
		U = aj
		V = ak
		W = al
		X = c5
		Y = am
		Z = an
		goto J
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = c6 + 1
	U = aj
	V = ak
	W = al
	X = c7
	Y = am
	Z = an
	goto J
aC:
	bH = 0
	bI = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bH <= bI {
		bJ = bI
		goto aD
	}
	aL = bH
	aM = 546
	goto j
a:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto M
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if D == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto t
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto w
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto x
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if E == 0 {
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dt = P
	du = R
	dv = T
	dw = S
	dx = O
	dy = Q
	goto at
z:
	aw = 0
	y = aw
	O = bl
	P = bm
	Q = bn
	R = bo
	z = aw
	A = aw
	G = bp
	S = bq
	B = aw
	C = aw
	T = br
	D = bs
	E = bt
	goto a
c:
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
	bt = 0
	goto z
N:
	ao = n
	ap = c8
	aq = c9
	ar = j
	as = g
	at = da
	au = db
	av = dc
	goto c
aE:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bK = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[149])))
	if H == a3 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bL + 1
aG:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[150])))
	aB = m.Env.PyObject_Vectorcall(m, ej, b+84, int32(-2147483647), H)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if aB != 0 {
		goto aH
	}
aF:
	aL = a3
	aM = 547
	goto j
aH:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ek = m.G20
	if bQ == ek {
		goto aI
	}
	el = m.G21
	if bQ != el {
		goto aJ
	}
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		bS = 0
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bR + 1
	bS = 0
aK:
	g = u
	bU = bS
	a4 = 0
aL:
	ab = 0
	r = ab
	j = ab
	k = ab
	n = ab
	o = ab
	x = bU
A:
	if a4 != 0 {
		goto aM
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if en != eo {
		goto aN
	}
	if bV <= x {
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ep+x<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bW < 1073741824 {
		a7 = a5
		bY = bW
		goto Q
	}
	a8 = a5
R:
	c = a8
	aD = x + 1
aO:
	if r == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	et = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[151])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b6 == 0 {
		goto aP
	}
	ev = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	s = ev
aQ:
	b7 = 549
	p = 0
	if s != 0 {
		goto aR
	}
	bb = c
	bc = b7
	bd = k
	be = p
S:
	c8 = bb
	c9 = o
	da = bc
	db = bd
	dc = be
	goto N
aJ:
	aC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aC == 0 {
		aL = 0
		aM = 548
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+112))
	if bT != 0 {
		g = aC
		bU = -1
		a4 = bT
		goto aL
	}
	L = 0
	ao = L
	ap = L
	aq = L
	ar = L
	as = aC
	at = 548
	au = L
	av = L
	goto c
aS:
	if o == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto C
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	eG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[152])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cr == 0 {
		goto aT
	}
	eI = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	e = eI
aU:
	if e != 0 {
		goto aV
	}
	c8 = c
	c9 = d
	da = 551
	db = h
	dc = p
	goto N
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		aj = r
		ak = j
		al = k
		am = n
		an = o
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		aj = r
		ak = j
		al = k
		am = n
		an = o
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aj = r
	ak = j
	al = k
	am = n
	an = o
	goto r
aM:
	bZ = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bZ != 0 {
		c = bZ
		aD = x
		goto aO
	}
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto h
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn7464(m, b0, er)
	a = m.M
	if es != 0 {
		goto aW
	}
	bb = r
	bc = 548
	bd = k
	be = 0
	goto S
Q:
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
	a8 = a7
	goto R
aN:
	if bV <= x {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+16+x<<2)))
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bX {
		a8 = a6
		goto R
	}
	a7 = a6
	bY = bX
	goto Q
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aP:
	ew = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	s = ew
	goto aQ
aR:
	ex = m.G31
	if s == ex {
		goto T
	}
	ey = m.G30
	if s == ey {
		goto T
	}
	ez = m.G5
	if s != ez {
		goto aX
	}
T:
	eA = m.G31
	ca = base.B2i32(s == eA)
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if ca == 0 {
		goto aZ
	}
	cd = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[153])))
	ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= ce {
		h = a9
		goto V
	}
	ch = ce
	ci = cd + 831764
	cj = a9
a0:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ch + 1
	eB = *(*int32)(unsafe.Add(a, uint32(ci)))
	h = eB
V:
	if k == 0 {
		goto D
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	eC = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[154])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cn == 0 {
		goto a1
	}
	eE = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	d = eE
a2:
	if d != 0 {
		goto aS
	}
	bb = c
	bc = 550
	bd = h
	be = p
	goto S
aX:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if b8 <= b9 {
		ca = b9
		goto aY
	}
	bl = n
	bm = c
	bn = o
	bo = j
	bp = g
	bq = b7
	br = k
	bs = s
	bt = b8
	goto z
aZ:
	cf = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[155])))
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		h = ba
		goto V
	}
	ch = cg
	ci = cf + 831708
	cj = ba
	goto a0
a1:
	eF = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	d = eF
	goto a2
aT:
	eJ = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	e = eJ
	goto aU
aV:
	if n == 0 {
		goto E
	}
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	eK = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[156])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cv == 0 {
		goto a3
	}
	eM = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	f = eM
a4:
	if f != 0 {
		goto a5
	}
	ao = e
	ap = c
	aq = d
	ar = j
	as = g
	at = 552
	au = h
	av = p
	goto c
a3:
	eN = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	f = eN
	goto a4
a5:
	if j == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G17
	if bf != eO {
		goto a6
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		l = d
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cy + 1
	l = d
W:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G17
	if bg != e0 {
		goto a7
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		q = e
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
	q = e
X:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G17
	if bh != fc {
		goto a8
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		t = f
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	t = f
Y:
	fo = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[157])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cC == 0 {
		goto a9
	}
	fq = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, c, cB)
	a = m.M
	i = fq
ba:
	ad = 553
	if i != 0 {
		goto bb
	}
	bi = 0
	y = bi
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = bi
	C = t
	T = h
	D = p
	E = bi
	goto a
a6:
	eP = m.G36
	if bf != eP {
		goto bc
	}
	eQ = m.G36
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
	eS = m.T0[eR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aE = eS
Z:
	if aE != 0 {
		l = aE
		goto W
	}
	ao = e
	ap = c
	aq = d
	ar = f
	as = g
	at = 553
	au = h
	av = p
	goto c
bc:
	eT = m.G35
	if bf == eT {
		eU = m.G35
		eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
		eW = m.T0[eV].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aE = eW
		goto Z
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[158])))
	eZ = m.Env.PyObject_Format(m, d, eY)
	a = m.M
	aE = eZ
	goto Z
a7:
	e1 = m.G36
	if bg != e1 {
		goto bd
	}
	e2 = m.G36
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+44))
	e4 = m.T0[e3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aF = e4
aa:
	if aF != 0 {
		q = aF
		goto X
	}
	ac = 0
	y = ac
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = ac
	G = g
	S = 553
	B = ac
	C = ac
	T = h
	D = p
	E = ac
	goto a
bd:
	e5 = m.G35
	if bg == e5 {
		e6 = m.G35
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
		e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aF = e8
		goto aa
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[158])))
	fb = m.Env.PyObject_Format(m, e, fa)
	a = m.M
	aF = fb
	goto aa
a8:
	fd = m.G36
	if bh != fd {
		goto be
	}
	fe = m.G36
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+44))
	fg = m.T0[ff].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aG = fg
ab:
	if aG != 0 {
		t = aG
		goto Y
	}
	aH = 0
	y = aH
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = 553
	B = aH
	C = aH
	T = h
	D = p
	E = aH
	goto a
be:
	fh = m.G35
	if bh == fh {
		fi = m.G35
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aG = fk
		goto ab
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[158])))
	fn = m.Env.PyObject_Format(m, f, fm)
	a = m.M
	aG = fn
	goto ab
a9:
	fr = m.Env.PyObject_GetAttr(m, c, cB)
	a = m.M
	i = fr
	goto ba
bb:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fs = m.G17
	if bj != fs {
		goto bf
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if cD <= 1073741823 {
		goto bg
	}
	v = i
G:
	fF = m.G5
	if h != fF {
		w = h
		goto bh
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[159])))
	w = fH
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
bi:
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	cK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = Fn7649(m, b+80, 10, fN+fO+fP+fQ+fR+16, cJ<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cJ)>>(uint(ah)%32))&ai|(cI<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cI)>>(uint(ah)%32))&ai)|(cK<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cK)>>(uint(ah)%32))&ai)|(cL<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cL)>>(uint(ah)%32))&ai)|(cM<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cM)>>(uint(ah)%32))&ai))
	a = m.M
	if N != 0 {
		goto bj
	}
	y = w
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = v
	C = t
	T = h
	D = p
	E = 0
	goto a
ac:
	if 1073741823 < bk {
		v = aJ
		goto G
	}
	cG = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		v = aJ
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	v = aJ
	goto G
bf:
	ft = m.G36
	if bj != ft {
		goto bk
	}
	fu = m.G36
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aI = fw
ad:
	if aI != 0 {
		goto bl
	}
	cF = 0
	y = i
	O = e
	P = c
	Q = d
	R = f
	z = l
	A = q
	G = g
	S = ad
	B = cF
	C = t
	T = h
	D = p
	E = cF
	goto a
bg:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	aJ = i
	bk = cE
	goto ac
bk:
	fx = m.G35
	if bj == fx {
		fy = m.G35
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aI = fA
		goto ad
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[158])))
	fD = m.Env.PyObject_Format(m, i, fC)
	a = m.M
	aI = fD
	goto ad
bl:
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = aI
	bk = fE
	goto ac
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto af
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto ag
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cT {
		goto ah
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cU
	if cU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	fS = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[149])))
	if I == cX {
		bl = e
		bm = c
		bn = d
		bo = f
		bp = g
		bq = ad
		br = h
		bs = p
		bt = N
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cY + 1
bm:
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[150])))
	aK = m.Env.PyObject_Vectorcall(m, fU, b+72, int32(-2147483647), I)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if aK == 0 {
		ao = e
		ap = c
		aq = d
		ar = f
		as = g
		at = ad
		au = h
		av = p
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c3 {
		r = c
		j = f
		k = h
		n = e
		o = d
		x = aD
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c4
	if c4 != 0 {
		r = c
		j = f
		k = h
		n = e
		o = d
		x = aD
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	r = c
	j = f
	k = h
	n = e
	o = d
	x = aD
	goto A
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var em, b, aI, en, aJ, aK, bl, aL, bm, aM, bn, aN, bo, aO, eo, ep int32
	var bp, eq, ao, bq, S, er, aP, es, aQ, et, ap, br, aR, aS, bs, aT int32
	var bt, aU, bu, eu, aq, bv, T, ev, bw, bx, ew, ex, ey, u, l, ez int32
	var U, by, eA, eB, bz, bA, ar, bB, eC, bC, bD, f, aV, bE, bF, bG int32
	var q, n, c, eD, eE, bH, eF, aW, bI, aX, bJ, bK, aY, aZ, bL, bM int32
	var eG, eH, eI, bN, bO, bP, eJ, eK, as, bQ, bR, bS, bT, bU, bV, bW int32
	var d, at, bX, bY, eL, bZ, eM, b0, eN, eO, g, b1, au, e, eP, eQ int32
	var eR, eS, eT, b2, b3, eU, b4, eV, b5, eW, eX, h, o, b6, eY, a0 int32
	var eZ, V, b7, b8, e0, e1, e2, b9, j, ca, e3, a1, e4, W, cb, cc int32
	var e5, e6, e7, cd, k, ce, e8, a2, e9, X, cf, cg, fa, fb, fc, ch int32
	var p, fd, ci, fe, cj, ff, fg, H, fh, fi, a3, a4, ck, cl, cm, cn int32
	var Y, I, co, cp, cq, s, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, fj, fk, fl, fm, v, cC, cD, cE, cF, fn, fo, a5, a6, cG, cH int32
	var cI, cJ, cK, Z, J, cL, cM, i, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var fp, fq, cV, a7, cW, cX, cY, cZ, fr, fs, ft, fu, fv, fw, fx, fy int32
	var aa, fz, av, a8, c0, t, c1, K, c2, c3, c4, c5, c6, aw, a9, c7 int32
	var c8, r, c9, da, db, dc, dd, fA, fB, ax, de, df, dg, dh, di, dj int32
	var dk, dl, ba, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, ab, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var dF, w, x, y, z, A, B, C, D, E, F, G, ac, ad, ae, af int32
	var ag, ay, ah, ai, aj, ak, al, am, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, L, N, O, dY, P, Q int32
	var R, dZ, d0, d1, d2, az, d3, d4, aA, d5, d6, aB, d7, d8, aC, d9 int32
	var ea, bk, aD, fC, fD, fE, aE, eb, ec, aF, ed, ee, aG, ef, eg, aH int32
	var eh, ei, ej, an int32
	var ek, fF, fG int64
	var el float64
	_, _, _ = ev, ey, fE
	em = m.G0
	b = em - 112
	m.G0 = b
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	aI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = en
	fF = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto i
	}
	if aJ == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 20264
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24710
	ev = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bw = T + 5792
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto ax
	}
	bx = 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, T+98279, b)
	a = m.M
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	ej = m.G1
	Fn7465(m, ej+20260, 925, ej+1473)
	a = m.M
	an = 0
e:
	m.G0 = b + 112
	return an
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE == 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eb {
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec
	if ec != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 20264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 24710
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aD+98279, b+32)
	a = m.M
	goto i
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eA = m.G20
	if by == eA {
		goto az
	}
	eB = m.G21
	if by != eB {
		goto aA
	}
az:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bz {
		bA = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bz + 1
	bA = 0
aB:
	f = U
	aV = bA
	bE = 0
aC:
	bF = b + 68
	bG = 0
	q = bE
	n = bG
	c = bG
n:
	if aV != 0 {
		goto aD
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eD != eE {
		goto aE
	}
	if bH <= q {
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eF+q<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bI < 1073741824 {
		bK = bI
		aY = aW
		goto K
	}
	aZ = aW
L:
	d = aZ
	at = q + 1
aF:
	if n == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	eL = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[168])))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b0 == 0 {
		goto aG
	}
	eN = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	g = eN
aH:
	b1 = 928
	au = 0
	if g != 0 {
		goto aI
	}
	dn = b1
	do = c
aJ:
	dp = 0
	dq = dn
	dr = do
aK:
	ds = 0
	dt = dp
	du = dq
	dv = dr
aL:
	dw = ds
	dx = dt
	dy = du
	dz = dv
	dA = 0
aM:
	bb = dw
	bc = dx
	bd = 0
	be = f
	bf = dy
	bg = d
	bh = dz
	bi = au
	bj = dA
M:
	dF = 0
	w = bb
	x = dF
	y = bc
	z = bd
	A = be
	B = bf
	C = bg
	D = bh
	E = bi
	F = bj
	G = dF
b:
	ac = w
	ad = 0
	ae = x
	af = y
	ag = z
	ay = A
	ah = B
	ai = C
	aj = D
	ak = E
	al = F
	am = G
aN:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		goto N
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	if af == 0 {
		goto p
	}
	dI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dI {
		goto p
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dJ
	if dJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if ac == 0 {
		goto q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto q
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	if ad == 0 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dO {
		goto s
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dP
	if dP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if ae == 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto t
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dS {
		goto u
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dT
	if dT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if ak == 0 {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto v
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	if ag == 0 {
		L = ah
		N = ai
		O = aj
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dW {
		L = ah
		N = ai
		O = aj
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dX
	if dX != 0 {
		L = ah
		N = ai
		O = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	L = ah
	N = ai
	O = aj
c:
	dY = m.G1
	Fn7465(m, dY+20260, L, dY+1473)
	a = m.M
	P = 0
	Q = N
	R = O
O:
	if Q == 0 {
		goto w
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto w
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto x
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d2
	if d2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto z
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto A
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		an = P
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		an = P
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		an = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	an = P
	goto e
F:
	switch l2 + -3 {
	case 0:
		aR = 0
		goto P
	case 1:
		goto aO
	default:
		goto au
	}
G:
	aO = 0
	eo = m.G1
	ep = Fn7598(m, l3, l1+l2<<2, b+64, aO, b+96, l2, aJ, eo+20264, aO)
	a = m.M
	if ep < aO {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bp != 0 {
		S = bp
		goto aP
	}
	eq = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[169])))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bq + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	S = ao
aP:
	if 2 < uint32(l2) {
		u = S
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if er != 0 {
		goto aR
	}
	bk = l2
	goto m
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto G
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto H
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto I
at:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	goto J
aR:
	aP = l2 + 1
	if aP == 3 {
		u = S
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+96+aP<<2)))
	if es == 0 {
		bk = aP
		goto m
	}
	aQ = l2 + 2
	if aQ == 3 {
		u = S
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+96+aQ<<2)))
	if et == 0 {
		bk = aQ
		goto m
	}
	u = S
	goto a
P:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bs + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bt + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bu {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bu + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	if aR != 0 {
		u = aR
		goto a
	}
	eu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[169])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bv + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	u = aq
	goto a
aO:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < br {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = br + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	aR = ap
	goto P
av:
	bw = T + 6863
	goto aw
ax:
	bx = 3
	goto ay
Q:
	ab = 0
	bb = ab
	bc = ab
	bd = ab
	be = dB
	bf = dC
	bg = dD
	bh = dE
	bi = ab
	bj = ab
	goto M
aA:
	ar = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if ar == 0 {
		bB = 0
		L = 926
		N = bB
		O = bB
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	if bC != 0 {
		f = ar
		aV = bC
		bE = -1
		goto aC
	}
	bD = 0
	dB = ar
	dC = 926
	dD = bD
	dE = bD
	goto Q
R:
	dw = e
	dx = g
	dy = o
	dz = c
	dA = h
	goto aM
S:
	dm = 0
	w = e
	x = j
	y = g
	z = dm
	A = f
	B = o
	C = d
	D = c
	E = au
	F = h
	G = dm
	goto b
T:
	w = e
	x = j
	y = g
	z = 0
	A = f
	B = o
	C = d
	D = c
	E = au
	F = h
	G = k
	goto b
a1:
	ba = 0
	ac = di
	ad = dj
	ae = ba
	af = g
	ag = dk
	ay = f
	ah = o
	ai = d
	aj = c
	ak = ba
	al = dl
	am = ba
	goto aN
f:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bP + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	as = m.Env.PyObject_VectorcallMethod(m, eK, b+64, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if as != 0 {
		goto a3
	}
	L = 932
	N = n
	O = c
	goto c
aD:
	bL = m.T0[aV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bL != 0 {
		d = bL
		at = q
		goto aF
	}
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto f
	}
	eG = m.G22
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn7464(m, bM, eH)
	a = m.M
	if eI != 0 {
		goto a4
	}
	dB = f
	dC = 926
	dD = n
	dE = c
	goto Q
K:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bK + 1
	aZ = aY
	goto L
aE:
	if bH <= q {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+16+q<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bJ {
		aZ = aX
		goto L
	}
	bK = bJ
	aY = aX
	goto K
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		P = bU
		Q = n
		R = c
		goto O
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	P = bW
	Q = n
	R = c
	goto O
aG:
	eO = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	g = eO
	goto aH
aI:
	e = Fn7696(m, g, u)
	a = m.M
	if e == 0 {
		dp = g
		dq = b1
		dr = c
		goto aK
	}
	eP = m.G31
	if e == eP {
		goto X
	}
	eQ = m.G30
	if e == eQ {
		goto X
	}
	eR = m.G5
	if e != eR {
		goto a5
	}
X:
	eS = m.G31
	if e == eS {
		goto Y
	}
	r = e
g:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		goto Z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = da
	if da != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	if c == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ax = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483645), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if ax != 0 {
		goto a7
	}
	dn = 930
	do = r
	goto aJ
ab:
	goto a1
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto ac
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	eU = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[168])))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if b5 == 0 {
		goto a8
	}
	eW = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	h = eW
a9:
	o = 929
	if h != 0 {
		goto ba
	}
	ds = e
	dt = g
	du = o
	dv = c
	goto aL
a5:
	eT = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eT == 0 {
		r = e
		goto g
	}
	goto Y
a8:
	eX = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	h = eX
	goto a9
ba:
	b6 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[172])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[173])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a0, eZ)
	a = m.M
	if V == 0 {
		goto bb
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		j = V
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	j = V
ad:
	ca = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[172])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[174])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a1, e4)
	a = m.M
	if W == 0 {
		goto bc
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		k = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cb + 1
	k = W
ae:
	ce = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[172])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[175])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e8, a2, e9)
	a = m.M
	if X == 0 {
		goto bd
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		p = X
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cf + 1
	p = X
af:
	fd = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[176])))
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cj == 0 {
		goto be
	}
	ff = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, ci)
	a = m.M
	H = ff
bf:
	if H != 0 {
		goto bg
	}
	w = e
	x = j
	y = g
	z = p
	A = f
	B = o
	C = d
	D = c
	E = au
	F = h
	G = k
	goto b
bb:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bh
	}
	e0 = m.G11
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b8, e1)
	a = m.M
	if e2 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b9 = Fn7466(m, a0)
	a = m.M
	if b9 == 0 {
		goto R
	}
	j = b9
	goto ad
bc:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bi
	}
	e5 = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cc, e6)
	a = m.M
	if e7 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cd = Fn7466(m, a1)
	a = m.M
	if cd == 0 {
		goto S
	}
	k = cd
	goto ae
bd:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bj
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cg, fb)
	a = m.M
	if fc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	ch = Fn7466(m, a2)
	a = m.M
	if ch == 0 {
		goto T
	}
	p = ch
	goto af
be:
	fg = m.Env.PyObject_GetAttr(m, d, ci)
	a = m.M
	H = fg
	goto bf
bg:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fi = m.G43
	if fh == fi {
		goto bk
	}
	Y = p
	I = 0
	co = -2147483647
	cp = bF
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cq = 0
	s = Fn7449(m, Y, cp, co, cq)
	a = m.M
	if I == cq {
		goto C
	}
	cr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cs
	if cs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto ag
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	cx = 0
	if s != 0 {
		goto bm
	}
	w = e
	x = j
	y = g
	z = cx
	A = f
	B = o
	C = d
	D = c
	E = 0
	F = h
	G = k
	goto b
bk:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ck {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ck + 1
bn:
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cl + 1
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto ai
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	Y = a3
	I = a4
	co = 2
	cp = b + 64
	goto bl
bm:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(cy)+56))
	if cA == 0 {
		goto aj
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto aj
	}
	fj = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, k, s)
	a = m.M
	v = fj
ak:
	if v != 0 {
		goto bp
	}
	w = e
	x = j
	y = g
	z = cx
	A = f
	B = o
	C = d
	D = c
	E = s
	F = h
	G = k
	goto b
aj:
	if cz == 0 {
		goto bq
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if fk != 0 {
		fl = Fn7617(m, k, s)
		a = m.M
		v = fl
		goto ak
	}
bq:
	fm = Fn7618(m, k, s)
	a = m.M
	v = fm
	goto ak
bp:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = m.G43
	if fn == fo {
		goto br
	}
	cK = -2147483647
	Z = j
	J = 0
	cL = bF
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	cM = 0
	i = Fn7449(m, Z, cL, cK, cM)
	a = m.M
	if J == cM {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto an
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	cT = 0
	if i != 0 {
		goto bt
	}
	bb = e
	bc = g
	bd = cT
	be = f
	bf = o
	bg = d
	bh = c
	bi = 0
	bj = h
	goto M
br:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cG {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cG + 1
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cH {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cH + 1
bv:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ap
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	cK = 2
	Z = a5
	J = a6
	cL = b + 64
	goto bs
bt:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G36
	fq = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[177])))
	if cU != fp {
		goto bw
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a7&1 == 0 {
		goto bx
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if cW <= 1073741823 {
		goto by
	}
	t = i
E:
	c1 = 0
	K = Fn7637(m, h, t, c1)
	a = m.M
	if K != 0 {
		goto bz
	}
	c2 = 0
	w = e
	x = t
	y = g
	z = c1
	A = f
	B = o
	C = d
	D = c
	E = c2
	F = h
	G = c2
	goto b
aq:
	if 1073741823 < a8 {
		t = av
		goto E
	}
	c0 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c0
	if c0 != 0 {
		t = av
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = av
	goto E
h:
	if aa != 0 {
		goto bA
	}
	di = e
	dj = i
	dk = cT
	dl = h
	goto ab
bw:
	fw = m.G35
	if cU != fw {
		goto bB
	}
	el = *(*float64)(unsafe.Add(a, uint32(i)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(el, el))
	a = m.M
	aa = fx
	goto h
bx:
	if a7&-8 != 8 {
		goto bC
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a7&2 != 0 {
		goto bD
	}
	cZ = cY
bE:
	fr = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cZ)<<1)
	a = m.M
	aa = fr
	goto h
by:
	cX = cW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	av = i
	a8 = cX
	goto aq
bC:
	fs = m.G36
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, cV, i)
	a = m.M
	aa = fv
	goto h
bD:
	cZ = 0 - cY
	goto bE
bB:
	fy = m.Env.PyNumber_Multiply(m, cV, i)
	a = m.M
	aa = fy
	goto h
bA:
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	av = aa
	a8 = fz
	goto aq
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto ar
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c5 {
		goto as
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c6
	if c6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	aw = Fn7696(m, u, K)
	a = m.M
	if aw == 0 {
		a9 = 0
		di = a9
		dj = K
		dk = a9
		dl = a9
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c7 {
		r = aw
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c8
	if c8 != 0 {
		r = aw
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	r = aw
	goto g
a7:
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		q = at
		n = d
		c = r
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dh
	if dh != 0 {
		q = at
		n = d
		c = r
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	q = at
	n = d
	c = r
	goto n
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, c8, c, c9, ao, ap, ax, da, db, G, ac, dc, dd, de, ad, ay int32
	var b, h, ae, df, dg, dh, az, aA, di, aB, dj, aC, dk, dl, p, dm int32
	var aD, dn, aE, do, dp, H, af, ag, aF, aG, aH, L, aI, aJ, aK, aL int32
	var aM, aN, dq, aO, dr, aP, ds, dt, i, du, aQ, dv, aR, dw, dx, u int32
	var aS, aT, aU, aV, dy, dz, dA, dB, q, aW, aX, aY, aZ, dC, a0, dD int32
	var a1, dE, dF, I, dG, dH, N, a2, a3, a4, a5, a6, a7, a8, dI, ah int32
	var dJ, ai, dK, dL, j, dM, a9, dN, ba, dO, dP, v, bb, bc, bd, be int32
	var bf, bg, dQ, dR, dS, dT, w, bh, bi, bj, bk, dU, bl, bm, bn, bo int32
	var bp, bq, dV, br, dW, bs, dX, dY, k, dZ, bt, d0, bu, d1, d2, x int32
	var bv, bw, bx, by, bz, d3, d4, d5, d6, l, bA, bB, bC, bD, bE, aj int32
	var bF, d7, d8, d9, ea, n, eb, bG, ec, bH, ed, ee, y, bI, bJ, bK int32
	var bL, ef, eg, eh, ei, d, bM, bN, bO, bP, bQ, ej, bR, ek, el, em int32
	var en, U, aq, bS, bT, eo, bU, ep, eq, er, es, et, bV, eu, bW, ev int32
	var V, bX, ew, bY, ak, bZ, b0, ex, b1, ey, b2, ez, eA, e, b3, b4 int32
	var eB, eC, o, b5, b6, ar, b7, b8, eD, eE, b9, al, ca, eF, cb, eG int32
	var eH, eI, cc, am, cd, ce, cf, cg, ch, ci, cj, eJ, as, eK, W, ck int32
	var cl, eL, eM, eN, cm, O, P, Q, z, C, D, E, cn, co, A, eO int32
	var cp, eP, cq, eQ, eR, B, cr, cs, eS, eT, at, au, ct, cu, cv, cw int32
	var R, X, cx, cy, cz, cA, cB, cC, cD, cE, cF, eU, cG, eV, cH, eW int32
	var eX, g, cI, eY, eZ, S, av, cJ, cK, cL, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, cM, cN, e8, T, r, s, t, cO, cP, Y, Z, F, cQ, cR int32
	var e9, cS, fa, cT, fb, fc, cU, cV, cW, cX, J, K, cY, cZ, f, c0 int32
	var aa, c1, c2, an, c3, c4, c5, ab int32
	var fd, fe, ff, c6, c7 int64
	var fg float64
	_, _ = de, dh
	aw = 0
	c8 = m.G0
	c = c8 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	c9 = m.G1
	fd = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fd
	if l3 == aw {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto d
	}
	if ao == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 5171
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 98896
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+98279, c)
	a = m.M
d:
	c5 = m.G1
	Fn8378(m, c5+5140, 246, c5+1789)
	a = m.M
	ab = 0
i:
	m.G0 = c + 64
	return ab
v:
	if h == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if an == 0 {
		ab = aa
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		ab = aa
		goto i
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		ab = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ab = aa
	goto i
a:
	c0 = m.G1
	Fn8378(m, c0+5140, f, c0+1789)
	a = m.M
	aa = 0
	goto v
e:
	di = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[179])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aC == 0 {
		goto al
	}
	dk = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, aB)
	a = m.M
	p = dk
am:
	if p != 0 {
		goto an
	}
	f = 249
	goto a
ao:
	if G == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
p:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h != 0 {
		goto e
	}
	f = 248
	goto a
t:
	if l2 != 1 {
		goto ak
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	b = ad
	goto p
u:
	da = m.G1
	db = Fn8419(m, l3, l1+l2<<2, c+56, c+52, l2, ao, da+5171)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if db < 0 {
		goto ao
	}
	if l2 != 0 {
		b = G
		goto p
	}
	if G != 0 {
		b = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 5171
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 98896
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ac+98279, c+32)
	a = m.M
	goto d
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ax {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ax + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	goto u
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		f = K
		goto a
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	if cZ != 0 {
		f = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
al:
	dl = m.Env.PyObject_GetAttr(m, b, aB)
	a = m.M
	p = dl
	goto am
an:
	dm = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[180])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aE == 0 {
		goto as
	}
	do = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, b, aD)
	a = m.M
	H = do
at:
	af = 0
	ag = 249
	if H == af {
		O = p
		P = af
		Q = ag
		goto f
	}
	aF = m.Env.PyObject_Size(m, H)
	a = m.M
	if aF == -1 {
		z = p
		C = H
		D = af
		E = ag
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	L = m.Env.PyLong_FromSsize_t(m, aF)
	a = m.M
	if L == 0 {
		O = p
		P = af
		Q = ag
		goto f
	}
	aI = 0
	aJ = Fn8448(m, p, L)
	a = m.M
	if aJ < aI {
		z = p
		C = L
		D = aI
		E = ag
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	dq = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[180])))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if aP == 0 {
		goto au
	}
	ds = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	i = ds
av:
	if i != 0 {
		goto aw
	}
	f = 250
	goto a
as:
	dp = m.Env.PyObject_GetAttr(m, b, aD)
	a = m.M
	H = dp
	goto at
g:
	goto ar
A:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto e
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	e9 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[179])))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cT == 0 {
		goto ax
	}
	fb = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, b, cS, F)
	a = m.M
	cU = fb
ay:
	if 0 <= cU {
		goto az
	}
	J = F
	K = 253
	goto g
j:
	if Y == 0 {
		f = Z
		goto a
	}
	J = Y
	K = Z
	goto g
b:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		Y = s
		Z = t
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		Y = s
		Z = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	Y = s
	Z = t
	goto j
k:
	eU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[179])))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cH == 0 {
		goto aA
	}
	eW = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, b, cG)
	a = m.M
	g = eW
aB:
	if g != 0 {
		goto aC
	}
	f = 253
	goto a
C:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto k
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto k
r:
	eO = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[181])))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cq == 0 {
		goto aD
	}
	eQ = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, A, cp)
	a = m.M
	B = eQ
aE:
	if B != 0 {
		goto aF
	}
	J = A
	K = 258
	goto g
c:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if C == 0 {
		Y = D
		Z = E
		goto j
	}
	r = C
	s = D
	t = E
	goto b
f:
	z = O
	C = 0
	D = P
	E = Q
	goto c
z:
	cj = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[182])))
	as = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[183])))
	eK = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, as, eK)
	a = m.M
	if W == 0 {
		goto aG
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		A = W
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	A = W
	goto r
au:
	dt = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	i = dt
	goto av
aw:
	du = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[179])))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if aR == 0 {
		goto aH
	}
	dw = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	u = dw
aI:
	if u != 0 {
		goto aJ
	}
	r = i
	s = 0
	t = 250
	goto b
aH:
	dx = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	u = dx
	goto aI
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aU == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto E
	}
	dy = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, i, u)
	a = m.M
	q = dy
F:
	if q != 0 {
		goto aK
	}
	z = u
	C = i
	D = 0
	E = 250
	goto c
E:
	if aT == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if dz != 0 {
		dA = Fn8460(m, i, u)
		a = m.M
		q = dA
		goto F
	}
aL:
	dB = Fn8461(m, i, u)
	a = m.M
	q = dB
	goto F
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	dC = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[184])))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if a1 == 0 {
		goto aM
	}
	dE = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	I = dE
aN:
	if I != 0 {
		goto aO
	}
	J = q
	K = 250
	goto g
aM:
	dF = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	I = dF
	goto aN
aO:
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[185])))
	N = m.Env.PyNumber_Add(m, I, dH)
	a = m.M
	if N == 0 {
		z = I
		C = 0
		D = q
		E = 250
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	a4 = m.Env.PySequence_Contains(m, N, q)
	a = m.M
	if !(0 <= a4) {
		r = N
		s = q
		t = 250
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	dI = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[180])))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if a4 != 1 {
		goto aP
	}
	if ai == 0 {
		goto aQ
	}
	dK = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	j = dK
aR:
	if j != 0 {
		goto aS
	}
	f = 251
	goto a
aT:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eE = m.G20
	if eD != eE {
		goto aU
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 <= al {
		goto L
	}
	if al <= b9>>1 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ca + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 1
	eF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eF+al<<2))) = o
l:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto e
	}
	cX = o
	goto A
N:
	O = b7
	P = 0
	Q = b8
	goto f
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if ak == 0 {
		goto z
	}
	ex = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[186])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b2 == 0 {
		goto aW
	}
	ez = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	e = ez
aX:
	if e != 0 {
		goto aY
	}
	f = 255
	goto a
aZ:
	O = w
	P = bm
	Q = 251
	goto f
aP:
	if ai == 0 {
		goto a0
	}
	d9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, b, ah)
	a = m.M
	n = d9
a1:
	if n != 0 {
		goto a2
	}
	f = 254
	goto a
aQ:
	dL = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	j = dL
	goto aR
aS:
	dM = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[179])))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if ba == 0 {
		goto a3
	}
	dO = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, b, a9)
	a = m.M
	v = dO
a4:
	bb = 251
	bc = 0
	if v == bc {
		r = j
		s = bc
		t = bb
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+52))
	bf = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if bf == 0 {
		goto P
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		goto P
	}
	dQ = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	w = dQ
Q:
	if w != 0 {
		goto a5
	}
	r = j
	s = v
	t = bb
	goto b
a3:
	dP = m.Env.PyObject_GetAttr(m, b, a9)
	a = m.M
	v = dP
	goto a4
P:
	if be == 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if dR != 0 {
		dS = Fn8460(m, j, v)
		a = m.M
		w = dS
		goto Q
	}
a6:
	dT = Fn8461(m, j, v)
	a = m.M
	w = dT
	goto Q
a5:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto S
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	dU = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[185])))
	if w != bl {
		goto a7
	}
	bo = 1
a8:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	if bo != 0 {
		goto k
	}
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[180])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bs == 0 {
		goto a9
	}
	dX = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	k = dX
ba:
	if k != 0 {
		goto bb
	}
	f = 252
	goto a
a7:
	bm = 0
	bn = m.Env.PyUnicode_Contains(m, bl, w)
	a = m.M
	if bn < bm {
		goto aZ
	}
	bo = base.B2i32(bn != 0)
	goto a8
a9:
	dY = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	k = dY
	goto ba
bb:
	dZ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[179])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bu == 0 {
		goto bc
	}
	d1 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, b, bt)
	a = m.M
	x = d1
bd:
	bv = 252
	if x == 0 {
		b7 = k
		b8 = bv
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+52))
	by = *(*int32)(unsafe.Add(a, uint32(bw)+56))
	if by == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz == 0 {
		goto U
	}
	d3 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, k, x)
	a = m.M
	l = d3
V:
	if l == 0 {
		O = k
		P = x
		Q = bv
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bE <= aj {
		goto Y
	}
	if aj <= bE>>1 {
		goto Y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bF + 1
be:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(d7+aj<<2))) = l
	goto C
bc:
	d2 = m.Env.PyObject_GetAttr(m, b, bt)
	a = m.M
	x = d2
	goto bd
U:
	if bx == 0 {
		goto bf
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if d4 != 0 {
		d5 = Fn8460(m, k, x)
		a = m.M
		l = d5
		goto V
	}
bf:
	d6 = Fn8461(m, k, x)
	a = m.M
	l = d6
	goto V
Y:
	d8 = m.Env.PyList_Append(m, h, l)
	a = m.M
	if d8 != -1 {
		goto C
	}
	r = l
	s = 0
	t = 252
	goto b
a0:
	ea = m.Env.PyObject_GetAttr(m, b, ah)
	a = m.M
	n = ea
	goto a1
a2:
	eb = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[179])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bH == 0 {
		goto bg
	}
	ed = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, b, bG)
	a = m.M
	y = ed
bh:
	if y != 0 {
		goto bi
	}
	J = n
	K = 254
	goto g
bg:
	ee = m.Env.PyObject_GetAttr(m, b, bG)
	a = m.M
	y = ee
	goto bh
bi:
	bI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bK == 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto Z
	}
	ef = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, n, y)
	a = m.M
	d = ef
aa:
	if d != 0 {
		goto bj
	}
	r = y
	s = n
	t = 254
	goto b
Z:
	if bJ == 0 {
		goto bk
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if eg != 0 {
		eh = Fn8460(m, n, y)
		a = m.M
		d = eh
		goto aa
	}
bk:
	ei = Fn8461(m, n, y)
	a = m.M
	d = ei
	goto aa
bj:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto ab
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto ac
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	bQ = 1
	ej = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[187])))
	if d == bR {
		ak = bQ
		goto m
	}
	ek = m.G5
	if d == ek {
		goto ad
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G17
	if el != em {
		goto bl
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if en != 1 {
		goto ad
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = U & 32
	bS = int32(uint32(U)>>2) & 7
	if bS == 1 {
		goto bm
	}
	if bS != 2 {
		goto bn
	}
	if aq == 0 {
		goto bo
	}
	if U&64 != 0 {
		goto bp
	}
	bT = 28
bq:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(d+bT))))
	V = eo
n:
	if V == 40 {
		ak = bQ
		goto m
	}
ad:
	ak = 0
	goto m
bl:
	bX = 0
	ew = m.Env.PyObject_RichCompare(m, d, bR, int32(2))
	a = m.M
	bY = Fn8437(m, ew)
	a = m.M
	if bX <= bY {
		ak = bY
		goto m
	}
	O = d
	P = bX
	Q = 254
	goto f
bn:
	if aq == 0 {
		goto br
	}
	if U&64 != 0 {
		goto bs
	}
	bV = 28
bt:
	bW = d + bV
bu:
	ev = *(*int32)(unsafe.Add(a, uint32(bW)))
	V = ev
	goto n
bo:
	es = *(*int32)(unsafe.Add(a, uint32(d)+28))
	et = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	V = et
	goto n
bm:
	if aq == 0 {
		goto bv
	}
	if U&64 != 0 {
		goto bw
	}
	bU = 28
bx:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d+bU))))
	V = ep
	goto n
bp:
	bT = 20
	goto bq
bv:
	eq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	V = er
	goto n
bw:
	bU = 20
	goto bx
br:
	eu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = eu
	goto bu
bs:
	bV = 20
	goto bt
aW:
	eA = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	e = eA
	goto aX
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 1
by:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b4
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	o = m.Env.PyObject_VectorcallMethod(m, eC, c+56, int32(-2147483647), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b5 {
		goto ae
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	if b6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ae:
	ar = 255
	if o != 0 {
		goto aT
	}
	b7 = e
	b8 = ar
	goto N
aU:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	cc = 0
	am = m.Env.PyObject_VectorcallMethod(m, eI, c+56, int32(-2147483646), cc)
	a = m.M
	if am != 0 {
		goto bz
	}
	z = e
	C = o
	D = cc
	E = ar
	goto c
L:
	cb = 0
	eG = m.Env.PyList_Append(m, e, o)
	a = m.M
	if cb <= eG {
		goto l
	}
	z = e
	C = o
	D = cb
	E = ar
	goto c
bz:
	cd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto l
aG:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto af
	}
	eL = m.G11
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cl, eM)
	a = m.M
	if eN != 0 {
		goto bA
	}
	f = 258
	goto a
af:
	cm = Fn8384(m, as)
	a = m.M
	if cm != 0 {
		A = cm
		goto r
	}
	f = 258
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aD:
	eR = m.Env.PyObject_GetAttr(m, A, cp)
	a = m.M
	B = eR
	goto aE
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	eS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eT = m.G43
	if eS == eT {
		goto bB
	}
	R = 0
	X = B
	cx = -2147483647
	cy = c + 60
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = R
	cz = Fn8385(m, X, cy, cx)
	a = m.M
	if R == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	if cz != 0 {
		aa = cz
		goto v
	}
	f = 258
	goto a
bB:
	at = *(*int32)(unsafe.Add(a, uint32(B)+8))
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ct {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct + 1
bD:
	cu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cu + 1
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	R = au
	X = at
	cx = 2
	cy = c + 56
	goto bC
aA:
	eX = m.Env.PyObject_GetAttr(m, b, cG)
	a = m.M
	g = eX
	goto aB
aC:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eY = m.G36
	eZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[190])))
	if cI != eY {
		goto bF
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av&1 == 0 {
		goto bG
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cJ {
		F = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ + 1
	F = S
	goto q
h:
	if T != 0 {
		F = T
		goto q
	}
	r = g
	s = 0
	t = 253
	goto b
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cK != 0 {
		goto bI
	}
	cN = cM
bJ:
	e8 = m.Env.PyLong_FromLong(m, cN+1)
	a = m.M
	T = e8
	goto h
bF:
	e5 = m.G35
	if cI != e5 {
		goto bK
	}
	fg = *(*float64)(unsafe.Add(a, uint32(g)+8))
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_add(fg, float64(1)))
	a = m.M
	T = e6
	goto h
bG:
	cK = av & 2
	cL = int32(uint32(av) >> 3)
	if cL == 1 {
		goto bH
	}
	if cL != 2 {
		goto bL
	}
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	c6 = fe<<30 | ff
	if cK != 0 {
		goto bM
	}
	c7 = c6
bN:
	e0 = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	T = e0
	goto h
bL:
	e1 = m.G36
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+48))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	T = e4
	goto h
bM:
	c7 = 0 - c6
	goto bN
bK:
	e7 = m.Env.PyNumber_InPlaceAdd(m, g, S)
	a = m.M
	T = e7
	goto h
bI:
	cN = 0 - cM
	goto bJ
ax:
	fc = m.Env.PyObject_SetAttr(m, b, cS, F)
	a = m.M
	cU = fc
	goto ay
az:
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cW
	if cW != 0 {
		goto e
	}
	cX = F
	goto A
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, dm, b, a0, a1, ar, as, a2, at, a3, au, a4, dn, do, a5, dp int32
	var T, a6, av, a7, U, a8, aw, dq, V, dr, ds, dt, W, a9, ba, X int32
	var bb, bc, Y, bd, ax, ay, az, be, du, Z, bf, aA, aa, bg, E, d int32
	var dv, n, dw, dx, dy, z, dz, bh, bi, bj, dA, dB, dC, ab, bk, bl int32
	var ac, bm, bn, bo, bp, bq, dD, aB, br, dE, dF, dG, dH, dI, dJ, bs int32
	var bt, bu, dK, ad, dL, h, bv, bw, dM, dN, dO, bx, by, bz, dP, dQ int32
	var dR, bA, i, dS, dT, ae, F, bB, bC, bD, bE, dU, bF, aC, dV, bG int32
	var G, bH, v, H, bI, bJ, j, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var dW, dX, f, bT, aD, bU, bV, bW, bX, dY, aE, dZ, I, bY, bZ, d0 int32
	var d1, d2, b0, c, J, d3, b1, d4, d5, aF, b2, d6, aG, b3, aH, o int32
	var d7, d8, d9, ea, eb, af, b4, b5, ec, b6, ed, ag, aI, b7, b8, b9 int32
	var ca, cb, K, cc, aJ, aK, aL, ee, ef, aM, cd, eg, aN, ce, eh, aO int32
	var cf, aP, p, ei, ej, ek, el, em, ah, cg, ch, en, eo, ep, eq, er int32
	var ci, es, et, eu, ev, ew, cj, ex, ey, ez, eA, q, eB, eC, eD, eE int32
	var eF, ai, ck, cl, aQ, aR, s, cm, cn, co, eG, eH, aS, e, cp, cq int32
	var cr, cs, eI, aT, eJ, L, ct, cu, eK, eL, eM, cv, A, eN, eO, aj int32
	var cw, cx, cy, cz, cA, cB, t, cC, cD, cE, cF, cG, cH, cI, u, cJ int32
	var eP, aU, aV, ak, cK, k, eQ, eR, B, w, cL, cM, cN, cO, eS, eT int32
	var cP, eU, aW, eV, cQ, cR, cS, N, x, O, cT, l, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, eW, eX, c3, c4, aX, c5, c6, c7, r, c8, aY int32
	var aZ, c9, da, C, y, D, db, dc, al, am, dd, de, an, df, g, ao int32
	var dg, dh, ap, di, dj, aq, dk, dl, P int32
	var eY, eZ int64
	var e0, e1, Q, R float64
	_, _, _ = dt, dz, dC
	S = 0
	dm = m.G0
	b = dm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a0 = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto n
	}
	if ar == 0 {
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
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68399
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bh = z + 5792
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto ak
	}
	bi = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto am
	}
	bj = z + 24710
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dA = m.G10
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, z+98279, b)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	bo = m.G1
	Fn8647(m, bo+68382, 73, bo+2104)
	a = m.M
	P = 0
j:
	m.G0 = b + 96
	return P
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		goto r
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj
	if dj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq == 0 {
		P = g
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dk {
		P = g
		goto j
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dl
	if dl != 0 {
		P = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	P = g
	goto j
k:
	df = m.G1
	Fn8647(m, df+68382, an, df+2104)
	a = m.M
	g = 0
	goto b
E:
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		an = am
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	if de != 0 {
		an = am
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = am
	goto k
h:
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if C == 0 {
		an = D
		goto k
	}
	al = C
	am = D
	goto E
ao:
	C = 0
	y = k
	D = 87
	goto h
ap:
	aY = 87
	aZ = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c9 <= 1073741823 {
		goto aq
	}
	C = aZ
	y = B
	D = aY
	goto h
c:
	c8 = m.G1
	Fn8647(m, c8+68382, r, c8+2104)
	a = m.M
	g = 0
	goto b
G:
	if bq != 0 {
		goto ar
	}
	dD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[193])))
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < br {
		g = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = br + 1
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[193])))
	g = dF
	goto b
as:
	bp = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto G
	}
	r = 83
	goto c
l:
	dv = m.G31
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dv == n {
		goto H
	}
	dw = m.G30
	if n == dw {
		goto H
	}
	dx = m.G5
	if n != dx {
		goto as
	}
H:
	dy = m.G31
	bq = base.B2i32(n == dy)
	goto G
A:
	switch l2 + -1 {
	case 0:
		ax = 0
		ay = S
		goto I
	case 1:
		bc = S
		goto J
	case 2:
		goto at
	default:
		goto ah
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto i
B:
	dn = m.G1
	do = Fn8694(m, l3, l1+l2<<2, b+64, b+80, l2, ar, dn+68399)
	a = m.M
	if do < 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != 0 {
		av = a5
		goto au
	}
	dp = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[194])))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a6 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	av = T
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 != 0 {
		aw = a7
		goto aw
	}
	U = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aw = U
aw:
	if l2 != 0 {
		E = av
		d = aw
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dq != 0 {
		E = av
		d = aw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 68399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 98896
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, V+98279, b+32)
	a = m.M
	goto n
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	goto B
D:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	goto C
ag:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a2 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	goto D
I:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	if ax != 0 {
		aA = ax
		goto aC
	}
	du = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[194])))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aA = Z
aC:
	if ay != 0 {
		E = aA
		d = ay
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	E = aA
	d = aa
	goto l
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ax = Y
	ay = bc
	goto I
at:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bb + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	bc = X
	goto J
ai:
	bh = z + 6863
	goto aj
ak:
	bi = 1
	goto al
am:
	bj = z + 98896
	goto an
ar:
	dG = m.G31
	if d == dG {
		goto K
	}
	dH = m.G30
	if d == dH {
		goto K
	}
	dI = m.G5
	if d != dI {
		goto aH
	}
K:
	dJ = m.G31
	bt = base.B2i32(d == dJ)
aI:
	bu = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[195])))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[196])))
	dL = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ad, dL)
	a = m.M
	if bt != 0 {
		goto aJ
	}
	if h == 0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		k = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
	k = h
L:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eR = m.G43
	if eQ != eR {
		goto aL
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cL + 1
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cM + 1
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	eS = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	eT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[197])))
	if cP == 0 {
		goto ap
	}
	cR = 2
	cS = b + 64
	N = B
	x = cP
	O = w
aO:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cT + 1
aP:
	l = m.Env.PyObject_Vectorcall(m, N, cS, cR, x)
	a = m.M
	if O == 0 {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	cW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cW {
		goto N
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	c0 = 87
	if l == 0 {
		r = c0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c1 + 1
aQ:
	c2 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c3 = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto t
	}
	aX = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		c6 = aX
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto t
	}
	c6 = c5
aR:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if c3 != 0 {
		g = c3
		goto b
	}
	r = c0
	goto c
aH:
	bs = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto aI
	}
	r = 86
	goto c
aJ:
	if h == 0 {
		goto aS
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		i = h
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
	i = h
P:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dT = m.G43
	if dS != dT {
		goto aT
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bB + 1
aU:
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[200])))
	if bF == 0 {
		goto aW
	}
	G = ae
	bH = b + 64
	v = bF
	H = F
	bI = 2
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ + 1
aY:
	j = m.Env.PyObject_Vectorcall(m, G, bH, bI, v)
	a = m.M
	if H == 0 {
		goto u
	}
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	if j != 0 {
		goto aZ
	}
	bQ = m.G1
	Fn8647(m, bQ+68382, 91, bQ+2104)
	a = m.M
	g = 0
	goto b
aK:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto T
	}
	dM = m.G11
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bw, dN)
	a = m.M
	if dO != 0 {
		goto a0
	}
	r = 87
	goto c
T:
	bx = Fn8653(m, ad)
	a = m.M
	if bx != 0 {
		k = bx
		goto L
	}
	r = 87
	goto c
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aS:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto U
	}
	dP = m.G11
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bz, dQ)
	a = m.M
	if dR != 0 {
		goto a1
	}
	r = 91
	goto c
U:
	bA = Fn8653(m, ad)
	a = m.M
	if bA != 0 {
		i = bA
		goto P
	}
	r = 91
	goto c
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
V:
	if 1073741823 < aU {
		g = ak
		goto b
	}
	cK = aU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cK
	if cK != 0 {
		g = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	g = ak
	goto b
d:
	cJ = m.G1
	Fn8647(m, cJ+68382, u, cJ+2104)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = eP
	aV = f
	ak = 0
	goto V
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = m.G35
	if J != d3 {
		goto a2
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G35
	if b1 != d4 {
		goto a3
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(e0, e1) != 0 {
		goto e
	}
	e = 1
a:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto a4
	}
	t = f
w:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		g = t
		goto b
	}
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	aU = cD
	aV = t
	ak = t
	goto V
a5:
	al = i
	am = 91
	goto E
aW:
	C = ae
	y = F
	D = 91
	goto h
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dV = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[200])))
	if bG == aC {
		goto a5
	}
	G = i
	bH = b + 68
	v = bG
	H = aC
	bI = -2147483647
	goto aX
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bR + 1
a6:
	bS = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto x
	}
	aD = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		bV = aD
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU
a7:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if f == 0 {
		r = 91
		goto c
	}
	bX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[195])))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[201])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aE, dZ)
	a = m.M
	if I == 0 {
		goto a8
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		c = I
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	c = I
	goto v
a8:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto X
	}
	d0 = m.G11
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d1)
	a = m.M
	if d2 != 0 {
		goto a9
	}
	u = 92
	goto d
X:
	b0 = Fn8653(m, aE)
	a = m.M
	if b0 != 0 {
		c = b0
		goto v
	}
	u = 92
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Y:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	u = cI
	goto d
y:
	e = base.B2i32(aS != 0)
	goto a
e:
	e = 0
	goto a
ba:
	eG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = eG - eH
	goto y
m:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm <= 1073741823 {
		goto bb
	}
	u = 92
	goto d
f:
	if 0 <= s {
		e = s
		goto a
	}
	goto m
z:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	s = aQ
	goto f
g:
	q = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if q == 0 {
		goto m
	}
	eB = m.G31
	if q == eB {
		goto Z
	}
	eC = m.G30
	if q == eC {
		goto Z
	}
	eD = m.G5
	if q != eD {
		goto bc
	}
Z:
	eE = m.G31
	ai = base.B2i32(q == eE)
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		s = ai
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		s = ai
		goto f
	}
	aQ = ai
	aR = q
	goto z
a2:
	ec = m.G36
	if J != ec {
		goto be
	}
	if d == c {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G36
	if b6 != ed {
		goto bf
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag != aI {
		goto bg
	}
	K = int32(uint32(ag) >> 3)
bh:
	if K != 0 {
		goto bi
	}
	e = 0
	goto a
a3:
	d5 = m.G36
	if b1 != d5 {
		goto g
	}
	Q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aF) {
		goto bj
	}
	b2 = 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(Q, base.F64_convert_i32_s(d6*(b2-aF&3))) != 0 {
		goto e
	}
	e = b2
	goto a
bj:
	aG = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(Q)<<1) {
		e = aG
		goto a
	}
	b3 = aF & 3
	if base.F64_ge(Q, float64(0)) == 0 {
		goto bk
	}
	aH = 1
	if uint32(aH) < uint32(b3) {
		e = aH
		goto a
	}
	if base.F64_lt(Q, float64(1.073741824e+09)) != 0 {
		e = aH
		goto a
	}
bl:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if o == 0 {
		goto m
	}
	d7 = m.G31
	if o == d7 {
		goto aa
	}
	d8 = m.G30
	if o == d8 {
		goto aa
	}
	d9 = m.G5
	if o != d9 {
		goto bm
	}
aa:
	ea = m.G31
	af = base.B2i32(o == ea)
bn:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		s = af
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 == 0 {
		aQ = af
		aR = o
		goto z
	}
	s = af
	goto f
bk:
	if b3 == 0 {
		e = aG
		goto a
	}
	if base.F64_gt(Q, float64(-1.073741824e+09)) != 0 {
		e = aG
		goto a
	}
	goto bl
bm:
	eb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	af = eb
	goto bn
be:
	en = m.G17
	if J != en {
		goto bo
	}
	if d == c {
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G17
	if eo != ep {
		goto g
	}
	eq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(eq == 0)
	goto a
bf:
	eg = m.G35
	if b6 != eg {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aN) {
		goto bp
	}
	ce = 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(R, base.F64_convert_i32_s(eh*(ce-aN&3))) != 0 {
		e = ce
		goto a
	}
	goto e
bg:
	b7 = 3
	b8 = ag & b7
	if b8 != aI&b7 {
		e = 1
		goto a
	}
	b9 = 1
	ca = 3
	cb = int32(uint32(ag) >> (uint(ca) % 32))
	if base.B2i32(cb-int32(uint32(aI)>>(uint(ca)%32)) != 0)&base.B2i32(b8 != b9) != 0 {
		e = b9
		goto a
	}
	K = cb
	goto bh
bi:
	if K == 1 {
		goto ba
	}
	cc = K<<2 + 8
	aJ = d + cc
	aK = K
	aL = c + cc
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = ee - ef
	if uint32(aK) < 2 {
		aS = aM
		goto y
	}
	cd = -4
	if aM == 0 {
		aJ = aJ + cd
		aK = aK + -1
		aL = aL + cd
		goto bq
	}
	aS = aM
	goto y
bp:
	aO = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(R)<<1) {
		e = aO
		goto a
	}
	cf = aN & 3
	if base.F64_ge(R, float64(0)) == 0 {
		goto br
	}
	aP = 1
	if uint32(aP) < uint32(cf) {
		e = aP
		goto a
	}
	if base.F64_lt(R, float64(1.073741824e+09)) != 0 {
		e = aP
		goto a
	}
bs:
	p = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if p == 0 {
		goto m
	}
	ei = m.G31
	if p == ei {
		goto ab
	}
	ej = m.G30
	if p == ej {
		goto ab
	}
	ek = m.G5
	if p != ek {
		goto bt
	}
ab:
	el = m.G31
	ah = base.B2i32(p == el)
bu:
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		s = ah
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch == 0 {
		aQ = ah
		aR = p
		goto z
	}
	s = ah
	goto f
br:
	if cf == 0 {
		e = aO
		goto a
	}
	if base.F64_gt(R, float64(-1.073741824e+09)) != 0 {
		e = aO
		goto a
	}
	goto bs
bt:
	em = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	ah = em
	goto bu
bo:
	er = m.G37
	if J != er {
		goto bv
	}
	if d == c {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G37
	if ci != es {
		goto bw
	}
	et = Fn8703(m, d, c)
	a = m.M
	e = et
	goto a
bv:
	ew = m.G38
	if J != ew {
		goto g
	}
	if d == c {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G38
	if cj != ex {
		goto bx
	}
	ey = Fn8705(m, d, c)
	a = m.M
	e = ey
	goto a
bw:
	eu = m.G38
	if ci != eu {
		goto g
	}
	ev = Fn8704(m, d, c)
	a = m.M
	e = ev
	goto a
bx:
	ez = m.G37
	if cj != ez {
		goto g
	}
	eA = Fn8706(m, d, c)
	a = m.M
	e = eA
	goto a
bc:
	eF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	ai = eF
	goto bd
bb:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	co = 92
	if cn != 0 {
		u = co
		goto d
	}
	cH = c
	cI = co
	goto Y
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE <= 1073741823 {
		goto by
	}
	u = 93
	goto d
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cr + 1
bz:
	cs = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[195])))
	aT = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[201])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aT, eJ)
	a = m.M
	if L == 0 {
		goto bA
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		A = L
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ct + 1
	A = L
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aj = m.Env.PyObject_VectorcallMethod(m, eO, b+64, int32(-2147483645), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if aj != 0 {
		goto bB
	}
	u = 93
	goto d
bA:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bC
	}
	eK = m.G11
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cu, eL)
	a = m.M
	if eM == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cv = Fn8653(m, aT)
	a = m.M
	if cv == 0 {
		goto ac
	}
	A = cv
	goto ad
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		t = aj
		goto w
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		t = aj
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = aj
	goto w
by:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	cG = 93
	if cF != 0 {
		u = cG
		goto d
	}
	cH = f
	cI = cG
	goto Y
aL:
	eU = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eV = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[197])))
	if cQ == aW {
		goto ao
	}
	cR = -2147483647
	cS = b + 68
	N = k
	x = cQ
	O = aW
	goto aO
aq:
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		C = aZ
		y = B
		D = aY
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	C = aZ
	y = B
	D = aY
	goto h
}
func Fn9963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, a7, eq, a8, a9, bE, ba, bF, bb, bG, bc, bH, bd, er, es int32
	var bI, et, au, bJ, av, bK, eu, bL, ev, bM, aw, ew, be, ex, bf, ax int32
	var bN, bO, ay, bP, bg, bh, bi, bQ, bj, bR, ey, az, bS, bk, ez, bT int32
	var eA, bU, Y, eB, bV, bW, eC, eD, eE, f, K, u, bX, c, bY, eF int32
	var eG, o, bZ, b0, eH, b1, b2, eI, eJ, eK, b3, eL, b4, eM, Z, b5 int32
	var b6, eN, eO, b7, b8, b9, eP, eQ, k, ca, cb, eR, aa, eS, eT, bl int32
	var eU, eV, eW, cc, q, cd, eX, eY, eZ, e0, e1, bm, ce, cf, cg, e2 int32
	var ab, ch, ci, e3, e4, e5, cj, e6, e7, e8, ck, e9, cl, cm, cn, co int32
	var fa, B, cp, fb, fc, g, cq, cr, cs, ct, cu, aA, cv, fd, fe, cw int32
	var cx, cy, ff, fg, fh, fi, fj, fk, fl, l, cz, fm, fn, cA, cB, cC int32
	var cD, cE, aB, aC, aD, aE, aF, cF, fo, cG, fp, bn, aG, aH, aI, cH int32
	var aJ, d, ac, cI, r, h, i, fq, fr, cJ, fs, bo, cK, bp, cL, bq int32
	var cM, br, cN, cO, ft, fu, fv, cP, cQ, cR, cS, cT, cU, e, aK, cV int32
	var fw, fx, cW, cX, aL, cY, fy, cZ, bs, c0, c1, ad, fz, fA, fB, fC int32
	var c2, c3, c4, fD, fE, fF, aM, c5, bt, c6, c7, bu, c8, ae, af, c9 int32
	var da, n, db, dc, fG, bv, C, ag, fH, fI, dd, de, df, dg, dh, s int32
	var t, di, dj, dk, dl, dm, fJ, fK, aN, dn, do, dp, dq, dr, ds, dt int32
	var du, fL, dv, dw, fM, fN, fO, v, w, x, y, z, A, dx, dy, aO int32
	var bw, dz, dA, bx, by, bz, bA, bB, bC, ah, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, L, N, O, P, Q, R, S, ai, aj, ak, al, am, an int32
	var ao, dS, dT, D, E, ap, aq, aX, ar, dU, dV, dW, dX, dY, bD, T int32
	var U, V, W, X, dZ, d0, F, G, H, I, d1, d2, d3, d4, J, d5 int32
	var p, j, aY, d6, d7, aZ, d8, d9, a0, ea, eb, a1, ec, ed, ee, a2 int32
	var fP, fQ, fR, a3, ef, eg, a4, eh, ei, a5, ej, ek, a6, el, em, en int32
	var as, at int32
	var eo, fS, fT int64
	var fU float64
	_, _, _, _, _, _, _ = eB, eE, fj, fC, fF, fO, fR
	ep = m.G0
	b = ep - 176
	m.G0 = b
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eo
	a7 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	if l3 == 0 {
		goto G
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto r
	}
	if a8 == 0 {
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
		goto K
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 62985
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24710
	eB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aq
	}
	bV = Y + 5792
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	if l2 < 2 {
		goto as
	}
	bW = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	eC = m.G10
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, Y+98279, b)
	a = m.M
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a4 == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 == 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < el {
		goto u
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = em
	if em != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	en = m.G1
	Fn9771(m, en+62963, 818, en+2156)
	a = m.M
	as = 0
	at = b
g:
	m.G0 = at + 176
	return as
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a3 == 0 {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ef {
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eg
	if eg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 62985
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 24710
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, a2+98279, b+96)
	a = m.M
	goto r
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bX + 1
au:
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bY = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	o = m.Env.PyObject_VectorcallMethod(m, eG, b+144, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if o != 0 {
		goto av
	}
	J = 834
a:
	d5 = m.G1
	Fn9771(m, d5+62963, J, d5+2156)
	a = m.M
	p = 0
	j = b
b:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if aY == 0 {
		goto v
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto v
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if aZ == 0 {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+136))
	if a0 == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if a1 == 0 {
		as = p
		at = j
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		as = p
		at = j
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ed
	if ed != 0 {
		as = p
		at = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	as = p
	at = j
	goto g
G:
	bf = 0
	switch l2 + -2 {
	case 0:
		bg = bf
		bh = bf
		goto N
	case 1:
		bO = bf
		goto O
	case 2:
		goto aw
	default:
		goto ap
	}
H:
	bd = 0
	er = m.G1
	es = Fn9873(m, l3, l1+l2<<2, b+144, bd, b+128, l2, a8, er+62985, bd)
	a = m.M
	if es < bd {
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bI != 0 {
		av = bI
		goto ax
	}
	et = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[208])))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = au
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK != 0 {
		aw = bK
		goto az
	}
	eu = m.G31
	bL = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < bL {
		goto aA
	}
	ev = m.G31
	*(*int32)(unsafe.Add(a, uint32(ev))) = bL + 1
aA:
	bM = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	aw = bM
az:
	if 1 < uint32(l2) {
		f = av
		K = aw
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ew == 0 {
		ee = l2
		goto L
	}
	be = l2 + 1
	if be == 2 {
		f = av
		K = aw
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b+128+be<<2)))
	if ex == 0 {
		ee = be
		goto L
	}
	f = av
	K = aw
	goto d
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bH {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bH + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	goto H
J:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	goto I
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bF + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto J
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a9
	goto K
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bR + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	if bg != 0 {
		bk = bg
		goto aH
	}
	ey = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[208])))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bS + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	bk = az
aH:
	if bh != 0 {
		f = bk
		K = bh
		goto d
	}
	ez = m.G31
	bT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bT {
		goto aJ
	}
	eA = m.G31
	*(*int32)(unsafe.Add(a, uint32(eA))) = bT + 1
aJ:
	bU = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	f = bk
	K = bU
	goto d
O:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	bg = ay
	bh = bO
	goto N
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bN {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bN + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	bO = ax
	goto O
aq:
	bV = Y + 6863
	goto ar
as:
	bW = 2
	goto at
av:
	eH = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[209])))
	if o != b1 {
		goto aM
	}
	Z = 1
h:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if Z != 0 {
		goto aN
	}
	eN = m.G25
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b7 = 0
	Fn9806(m, eO, b7, b7)
	a = m.M
	J = 835
	goto a
i:
	if H == 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto y
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if I == 0 {
		p = F
		j = G
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		p = F
		j = G
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		p = F
		j = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = F
	j = G
	goto b
j:
	dZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dZ {
		F = T
		G = U
		H = V
		I = X
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	if d0 != 0 {
		F = T
		G = U
		H = V
		I = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = T
	G = U
	H = V
	I = X
	goto i
k:
	if E == 0 {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	dY = m.G1
	Fn9771(m, dY+62963, aX, dY+2156)
	a = m.M
	bD = 0
	if aq == bD {
		F = bD
		G = b
		H = ap
		I = ar
		goto i
	}
	T = bD
	U = b
	V = ap
	W = aq
	X = ar
	goto j
B:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		D = ai
		E = aj
		ap = ak
		aq = al
		aX = am
		ar = an
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		D = ai
		E = aj
		ap = ak
		aq = al
		aX = am
		ar = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	D = ai
	E = aj
	ap = ak
	aq = al
	aX = am
	ar = an
	goto k
e:
	if S == 0 {
		D = L
		E = N
		ap = O
		aq = P
		aX = Q
		ar = R
		goto k
	}
	ai = L
	aj = N
	ak = O
	al = P
	am = Q
	an = R
	ao = S
	goto B
Q:
	L = dR
	N = dL
	O = dM
	P = dN
	Q = dO
	R = dP
	S = dQ
	goto e
R:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	dL = dE
	dM = dF
	dN = dG
	dO = dH
	dP = dI
	dQ = dJ
	dR = dK
	goto Q
S:
	dB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dB {
		dL = aQ
		dM = aR
		dN = aS
		dO = aT
		dP = aU
		dQ = aV
		dR = aW
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dC
	if dC != 0 {
		L = aW
		N = aQ
		O = aR
		P = aS
		Q = aT
		R = aU
		S = aV
		goto e
	}
	dD = aP
	dE = aQ
	dF = aR
	dG = aS
	dH = aT
	dI = aU
	dJ = aV
	dK = aW
	goto R
T:
	ah = 0
	if bx == ah {
		L = ah
		N = ah
		O = by
		P = bz
		Q = bA
		R = bB
		S = bC
		goto e
	}
	aP = bx
	aQ = ah
	aR = by
	aS = bz
	aT = bA
	aU = bB
	aV = bC
	aW = ah
	goto S
C:
	dz = m.G1
	Fn9771(m, dz+62963, bw, dz+2156)
	a = m.M
	dA = 0
	T = dA
	U = b
	V = cv
	W = g
	X = dA
	goto j
U:
	bw = 847
	goto C
c:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if dx <= 1073741823 {
		goto aO
	}
	L = 0
	N = 0
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto e
l:
	cI = 0
	r = aJ
	h = cI
	i = cI
D:
	if ac != 0 {
		goto aP
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fr = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fq != fr {
		goto aQ
	}
	if cJ <= r {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fs+r<<2)))
	cK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cK < 1073741824 {
		bq = bo
		cM = cK
		goto V
	}
	br = bo
W:
	e = br
	aK = r + 1
aR:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fw = m.G21
	if cV == fw {
		goto aS
	}
	fx = m.G20
	if cV != fx {
		goto aT
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cW != 2 {
		ad = cW
		goto X
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cY {
		cZ = cX
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cY + 1
	fy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cZ = fy
aU:
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if c0 <= 1073741823 {
		c7 = aL
		bu = bs
		c8 = c0
		goto Y
	}
	ae = aL
	af = bs
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c9 {
		s = ae
		t = af
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = da
	if da == 0 {
		df = e
		dg = ae
		dh = af
		goto aa
	}
	s = ae
	t = af
n:
	if h == 0 {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dm + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, fK, b+144, int32(-2147483643), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto ab
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if aN != 0 {
		goto aW
	}
	dp = 0
	ai = dp
	aj = dp
	ak = s
	al = g
	am = 848
	an = t
	ao = d
	goto B
ac:
	if 1073741823 < bn {
		aJ = aG
		d = aH
		ac = aI
		goto l
	}
	cH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cH
	if cH != 0 {
		aJ = aG
		d = aH
		ac = aI
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = aG
	d = aH
	ac = aI
	goto l
aX:
	fo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fo)+112))
	if cG != 0 {
		goto aY
	}
	v = l
	w = cE
	x = g
	y = cD
	z = 0
	A = aB
	goto c
o:
	cF = 0
	v = aC
	w = aD
	x = aE
	y = aF
	z = cF
	A = cF
	goto c
aM:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eI = m.G36
	if b2 != eI {
		goto aZ
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eJ&-6 != 8 {
		Z = 0
		goto h
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Z = base.B2i32(eM == 1)
	goto h
aZ:
	eK = m.G35
	if b2 == eK {
		fU = *(*float64)(unsafe.Add(a, uint32(o)+8))
		Z = base.F64_eq(fU, float64(1))
		goto h
	}
	b3 = 0
	eL = m.Env.PyObject_RichCompare(m, o, b1, int32(2))
	a = m.M
	b4 = Fn9896(m, eL)
	a = m.M
	if b3 <= b4 {
		Z = b4
		goto h
	}
	aC = o
	aD = 0
	aE = b3
	aF = 834
	goto o
aN:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
a0:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	k = m.Env.PyObject_VectorcallMethod(m, eQ, b+144, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if k == 0 {
		J = 837
		goto a
	}
	eR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[212])))
	eS = m.G5
	if aa != eS {
		goto a1
	}
	eT = m.G5
	if k != eT {
		goto p
	}
	ab = 1
q:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto ae
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	if ab == 0 {
		goto af
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[213])))
	e5 = m.Env.PyObject_DelItem(m, c, e4)
	a = m.M
	if 0 <= e5 {
		goto a2
	}
	J = 838
	goto a
a3:
	e2 = m.Env.PyUnicode_Equal(m, k, aa)
	a = m.M
	ab = base.B2i32(e2 != 0)
	goto q
p:
	cc = 837
	q = m.Env.PyObject_RichCompare(m, k, aa, int32(2))
	a = m.M
	if q != 0 {
		goto a4
	}
	cd = 0
	aC = k
	aD = cd
	aE = cd
	aF = cc
	goto o
a1:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = m.G35
	if bl == eU {
		goto p
	}
	eV = m.G36
	if bl != eV {
		goto a5
	}
	if k != aa {
		goto p
	}
	ab = 1
	goto q
a5:
	eW = m.G17
	if bl != eW {
		goto p
	}
	if k != aa {
		goto a3
	}
	ab = 1
	goto q
a4:
	eX = m.G31
	if q == eX {
		goto ag
	}
	eY = m.G30
	if q == eY {
		goto ag
	}
	eZ = m.G5
	if q != eZ {
		goto a6
	}
ag:
	e0 = m.G31
	bm = base.B2i32(q == e0)
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto ah
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cg = 0
	if cg <= bm {
		ab = bm
		goto q
	}
	aC = k
	aD = cg
	aE = 0
	aF = cc
	goto o
a6:
	e1 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bm = e1
	goto a7
af:
	ck = m.Env.PySequence_Contains(m, c, f)
	a = m.M
	if 0 <= ck {
		goto a8
	}
	J = 840
	goto a
a2:
	cj = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[214])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[215])))
	e8 = m.Env.PyObject_SetItem(m, c, e6, e7)
	a = m.M
	if 0 <= e8 {
		goto af
	}
	J = 839
	goto a
a8:
	if ck != 0 {
		goto a9
	}
	e9 = m.Env.PyObject_SetItem(m, c, f, u)
	a = m.M
	if 0 <= e9 {
		goto ba
	}
	J = 841
	goto a
a9:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	fa = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[216])))
	if B != 0 {
		goto bc
	}
	cu = c
bd:
	aA = 0
	bx = cu
	by = aA
	bz = aA
	bA = 843
	bB = aA
	bC = aA
	goto T
ba:
	cl = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < cm {
		p = cl
		j = b
		goto b
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = cm + 1
	p = cn
	j = b
	goto b
be:
	cv = 0
	fd = m.Env.PyObject_DelItem(m, c, f)
	a = m.M
	if cv <= fd {
		goto bf
	}
	bw = 844
	goto C
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cp + 1
bg:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[217])))
	g = m.Env.PyObject_VectorcallMethod(m, fc, b+144, int32(-2147483647), B)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if g != 0 {
		goto be
	}
	cu = 0
	goto bd
bf:
	fe = m.Env.PyObject_SetItem(m, c, f, u)
	a = m.M
	if !(0 <= fe) {
		bw = 845
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+56))
	if cx == 0 {
		goto bh
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy != 0 {
		goto bi
	}
bh:
	ff = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ff
	fg = m.G1
	fh = m.G10
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, fg+67404, b+32)
	a = m.M
	goto U
bi:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[218])))
	l = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, g, fl)
	a = m.M
	if l == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fm = m.G20
	if cz == fm {
		goto bj
	}
	fn = m.G21
	if cz != fn {
		goto bk
	}
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if cA <= 1073741823 {
		goto bl
	}
	aJ = 0
	d = l
	ac = 0
	goto l
bk:
	cD = 847
	cE = 0
	aB = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aB != 0 {
		goto aX
	}
	aC = l
	aD = cE
	aE = g
	aF = cD
	goto o
bl:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	cC = 0
	bn = cB
	aG = cC
	aH = l
	aI = cC
	goto ac
aY:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	bn = fp
	aG = -1
	aH = aB
	aI = cG
	goto ac
bm:
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	fL = Fn9908(m)
	a = m.M
	if fL != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	dv = m.G1
	if C != 0 {
		goto bo
	}
	dw = 24710
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv + dw
	fM = m.G25
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, dv+49421, b+80)
	a = m.M
bn:
	bx = C
	by = h
	bz = g
	bA = 847
	bB = i
	bC = d
	goto T
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		T = cS
		U = b
		V = h
		W = g
		X = i
		goto j
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	T = cU
	U = b
	V = h
	W = g
	X = i
	goto j
aP:
	cN = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cN != 0 {
		e = cN
		aK = r
		goto aR
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto m
	}
	ft = m.G22
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = Fn9795(m, cO, fu)
	a = m.M
	if fv != 0 {
		goto bq
	}
	cP = 0
	ai = cP
	aj = cP
	ak = h
	al = g
	am = 847
	an = i
	ao = d
	goto B
V:
	*(*int32)(unsafe.Add(a, uint32(bq))) = cM + 1
	br = bq
	goto W
aQ:
	if cJ <= r {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	cL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cL {
		br = bp
		goto W
	}
	bq = bp
	cM = cL
	goto V
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
am:
	goto bm
aa:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	s = dg
	t = dh
	goto n
aT:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto br
	}
	v = e
	w = h
	x = g
	y = 847
	z = i
	A = d
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(bu))) = c8 + 1
	ae = c7
	af = bu
	goto Z
bs:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c5 + 1
bt:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741824 <= c6 {
		ae = aM
		af = bt
		goto Z
	}
	c7 = aM
	bu = bt
	c8 = c6
	goto Y
X:
	if ad < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fz = m.G1
	fA = m.G25
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+98363, b+48)
	a = m.M
	v = e
	w = h
	x = g
	y = 847
	z = i
	A = d
	goto c
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1 == 2 {
		goto bs
	}
	ad = c1
	goto X
bu:
	c2 = 847
	if ad < 0 {
		v = e
		w = h
		x = g
		y = c2
		z = i
		A = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	c3 = m.G1
	if ad == 1 {
		goto bv
	}
	c4 = 24710
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3 + c4
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, c3+49421, b+64)
	a = m.M
	v = e
	w = h
	x = g
	y = c2
	z = i
	A = d
	goto c
bv:
	c4 = 98896
	goto bw
br:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fG)+112))
	C = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if C == 0 {
		ds = 0
		goto am
	}
	ag = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ag == 0 {
		ds = 1
		goto am
	}
	fH = m.T0[bv].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fI = Fn9907(m, fH, 2)
	a = m.M
	if !(0 <= fI) {
		aP = C
		aQ = ag
		aR = h
		aS = g
		aT = 847
		aU = i
		aV = d
		aW = n
		goto S
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		s = C
		t = ag
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		s = C
		t = ag
		goto n
	}
	df = n
	dg = C
	dh = ag
	goto aa
aW:
	dq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dq {
		r = aK
		h = s
		i = t
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dr
	if dr != 0 {
		r = aK
		h = s
		i = t
		goto D
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	r = aK
	h = s
	i = t
	goto D
bo:
	dw = 98896
	goto bp
aO:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	aO = 0
	if dy != 0 {
		L = aO
		N = aO
		O = w
		P = x
		Q = y
		R = z
		S = A
		goto e
	}
	dD = v
	dE = aO
	dF = w
	dG = x
	dH = y
	dI = z
	dJ = A
	dK = aO
	goto R
}
