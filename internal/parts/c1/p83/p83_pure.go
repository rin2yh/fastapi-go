//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p82"
	"unsafe"
)

func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, dW, b, a8, ad, a9, ay, ba, az, bb, aA, bc, aB, dX, dY, aC int32
	var bd, aD, be, aE, bf, ae, dZ, d0, d1, aF, d2, d3, bg, bh, aG, aH int32
	var d4, aI, aJ, E, F, d5, d6, d7, d8, bi, c, bj, q, d9, bk, ea int32
	var aK, eb, N, bl, bm, ec, ed, ee, bn, o, ef, eg, aL, aM, bo, bp int32
	var bq, br, O, bs, G, bt, bu, f, bv, bw, bx, by, bz, eh, aN, ei int32
	var P, bA, bB, ej, ek, el, bC, g, bD, em, aO, en, Q, bE, bF, eo int32
	var ep, eq, bG, h, bH, bI, bJ, bK, er, es, et, eu, s, bL, bM, ev int32
	var ew, aP, aQ, bN, bO, bP, bQ, R, H, bR, bS, bT, d, bU, bV, bW int32
	var bX, bY, bZ, af, b0, ex, aR, ey, S, b1, b2, ez, eA, eB, b3, b4 int32
	var t, b5, b6, b7, b8, eC, b9, eD, aS, eE, T, ca, cb, eF, eG, eH int32
	var cc, p, eI, eJ, aT, aU, cd, ce, cf, cg, ch, U, I, ci, cj, i int32
	var ck, cl, cm, cn, aV, eK, eL, eM, eN, co, cp, eO, aW, eP, V, cq int32
	var cr, eQ, eR, eS, cs, u, ct, cu, cv, cw, eT, eU, cx, aX, cy, cz int32
	var cA, cB, eV, eW, eX, eY, eZ, e0, e1, e2, J, e3, aY, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, ag, cK, cL, e, cM, e4, e5, K, aZ, cN, cO int32
	var cP, e6, e7, e8, e9, fa, fb, fc, fd, cQ, cR, fe, L, v, cS, ff int32
	var fg, cT, a0, cU, cV, cW, fh, fi, fj, fk, fl, fm, fn, fo, W, w int32
	var cX, x, cY, cZ, c0, c1, c2, fp, fq, c3, a1, c4, c5, c6, c7, fr int32
	var fs, ft, fu, fv, fw, fx, fy, X, y, a2, c8, c9, da, db, fz, ah int32
	var Y, a3, Z, ai, aj, ak, dc, dd, al, am, an, de, df, ao, ap, dg int32
	var dh, di, dj, dk, aq, dl, aa, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var j, k, l, n, dv, a4, a5, a6, z, A, B, C, dw, dx, dy, dz int32
	var dA, dB, D, r, dC, dD, ar, dE, dF, as, dG, dH, at, dI, dJ, ab int32
	var au, fA, fB, fC, av, dK, dL, aw, dM, dN, ax, dO, dP, dQ, ac int32
	var fD, fE, fF, fG, dR, dS int64
	var dT, fH, dU, dV float64
	_, _ = d1, fC
	a7 = 0
	dW = m.G0
	b = dW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a8 = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
	if l3 == a7 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto d
	}
	if ad == 0 {
		goto A
	}
	a9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 13324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 29282
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ae+106922, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	dQ = m.G1
	Fn277(m, dQ+13320, 343, dQ+2009)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 13324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 29282
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, au+106922, b+32)
	a = m.M
	goto d
aw:
	ab = F + 2
	goto b
ax:
	ab = F + 3
	goto b
ay:
	ab = l2 + aH
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
az:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bk = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[2])))
	aK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3])))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aK, eb)
	a = m.M
	if N == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		o = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bl + 1
	o = N
D:
	ef = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eg = m.G32
	if ef == eg {
		goto aB
	}
	O = o
	bs = b + 68
	G = 0
	bt = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	bu = 0
	f = Fn261(m, O, bs, bt, bu)
	a = m.M
	if G == bu {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if f == 0 {
		goto o
	}
	bz = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	ei = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aN, ei)
	a = m.M
	if P == 0 {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		g = P
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bA + 1
	g = P
F:
	bD = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2])))
	aO = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	en = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, em, aO, en)
	a = m.M
	if Q == 0 {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		h = Q
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE + 1
	h = Q
G:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+52))
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)+56))
	if bJ == 0 {
		goto H
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto H
	}
	er = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, h, f)
	a = m.M
	s = er
I:
	if s != 0 {
		goto aF
	}
	di = h
	dj = 0
	dk = 349
aG:
	aq = g
	dl = c
	aa = di
	dm = 0
	dn = dj
	do = dk
aH:
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	if aa == 0 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto p
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	dt = m.G1
	Fn277(m, dt+13320, do, dt+2009)
	a = m.M
	a4 = dl
	a5 = dm
	a6 = dn
K:
	z = a4
	A = 0
	B = a5
	C = a6
q:
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dw {
		goto L
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	if B == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if C == 0 {
		D = z
		r = A
		goto h
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		D = z
		r = A
		goto h
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		D = z
		r = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	D = z
	r = A
h:
	dC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dC {
		goto M
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dD
	if dD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == 0 {
		ac = r
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dI {
		ac = r
		goto f
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dJ
	if dJ != 0 {
		ac = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = r
	goto f
N:
	bg = 3
	bh = l2 & bg
	if bh == bg {
		aJ = l2
		goto aI
	}
	aG = b + 80 + l2<<2
	aH = 0
aJ:
	d4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if d4 == 0 {
		goto ay
	}
	aI = aH + 1
	if bh^aI != 3 {
		aG = aG + 4
		aH = aI
		goto aJ
	}
	aJ = l2 + aI
aI:
	if uint32(l2) < 3 {
		goto g
	}
	E = b + 80 + aJ<<2
	F = aJ
aK:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d5 == 0 {
		ab = F
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d6 != 0 {
		goto aL
	}
	ab = F + 1
	goto b
at:
	aF = 0
	d2 = m.G1
	d3 = Fn411(m, l3, a9, b+64, aF, b+80, l2, ad, d2+13324, aF)
	a = m.M
	if d3 < aF {
		goto d
	}
	goto N
A:
	if l2 != 3 {
		goto av
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	goto g
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = 0
	dX = m.G1
	dY = Fn411(m, l3, a9, b+64, aB, b+80, l2, ad, dX+13324, aB)
	a = m.M
	if dY < aB {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto N
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bb {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bb + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	goto B
au:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	goto C
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d7 == 0 {
		goto aw
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if d8 == 0 {
		goto ax
	}
	bi = F + 4
	if bi != 3 {
		E = E + 16
		F = bi
		goto aK
	}
	goto g
a:
	dv = m.G1
	Fn277(m, dv+13320, j, dv+2009)
	a = m.M
	a4 = k
	a5 = l
	a6 = n
	goto K
O:
	j = 349
	k = c
	l = 0
	n = du
	goto a
P:
	du = 0
	goto O
Q:
	dh = 0
	di = dh
	dj = dh
	dk = 349
	goto aG
u:
	b5 = 0
	b6 = m.Env.PySequence_Contains(m, t, f)
	a = m.M
	if b5 <= b6 {
		goto aS
	}
	Z = t
	ai = c
	aj = b5
	ak = 350
R:
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto S
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dd
	if dd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if aj == 0 {
		ao = ai
		ap = ak
		goto v
	}
	al = ai
	am = aj
	an = ak
aT:
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < de {
		ao = al
		ap = an
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = df
	if df != 0 {
		ao = al
		ap = an
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ao = al
	ap = an
v:
	dg = m.G1
	Fn277(m, dg+13320, ap, dg+2009)
	a = m.M
	a4 = ao
	a5 = d
	a6 = 0
	goto K
o:
	b4 = m.G1
	Fn277(m, b4+13320, 348, b4+2009)
	a = m.M
	D = c
	r = 0
	goto h
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aU
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bm, ed)
	a = m.M
	if ee == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bn = Fn278(m, aK)
	a = m.M
	if bn == 0 {
		goto o
	}
	o = bn
	goto D
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo + 1
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
aW:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto T
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	O = aL
	bs = b + 64
	G = aM
	bt = 2
	goto aC
aD:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto aX
	}
	ej = m.G20
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bB, ek)
	a = m.M
	if el == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bC = Fn278(m, aN)
	a = m.M
	if bC == 0 {
		goto P
	}
	g = bC
	goto F
aE:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aY
	}
	eo = m.G20
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bF, ep)
	a = m.M
	if eq == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bG = Fn278(m, aO)
	a = m.M
	if bG == 0 {
		goto Q
	}
	h = bG
	goto G
H:
	if bI == 0 {
		goto aZ
	}
	es = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if es != 0 {
		et = Fn430(m, h, f)
		a = m.M
		s = et
		goto I
	}
aZ:
	eu = Fn431(m, h, f)
	a = m.M
	s = eu
	goto I
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = m.G32
	if ev == ew {
		goto a0
	}
	R = g
	H = 0
	bR = b + 68
	bS = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bT = 0
	d = Fn261(m, R, bR, bS, bT)
	a = m.M
	if H == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto W
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	af = 0
	if d == af {
		du = af
		goto O
	}
	b0 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[6])))
	ey = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aR, ey)
	a = m.M
	if S == 0 {
		goto a2
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		t = S
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b1 + 1
	t = S
	goto u
a0:
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bN + 1
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bO {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bO + 1
a4:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	R = aP
	H = aQ
	bR = b + 64
	bS = 2
	goto a1
a2:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto Y
	}
	ez = m.G20
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b2, eA)
	a = m.M
	if eB != 0 {
		goto a5
	}
	j = 350
	k = c
	l = d
	n = af
	goto a
Y:
	b3 = Fn278(m, aR)
	a = m.M
	if b3 != 0 {
		t = b3
		goto u
	}
	j = 350
	k = c
	l = d
	n = af
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aS:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	eC = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[2])))
	if b6 != 1 {
		goto a6
	}
	eD = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[7])))
	eE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, b9, aS, eE)
	a = m.M
	if T == 0 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		p = T
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
	p = T
aa:
	eI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eJ = m.G32
	if eI == eJ {
		goto a8
	}
	ch = b + 68
	U = p
	I = 0
	ci = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cj = 0
	i = Fn261(m, U, ch, ci, cj)
	a = m.M
	if I == cj {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		goto x
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	if cl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	aV = 0
	if i != 0 {
		goto ba
	}
	j = 351
	k = c
	l = d
	n = aV
	goto a
ac:
	j = 351
	k = c
	l = d
	n = 0
	goto a
y:
	if 1073741823 < ah {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ah + 1
bb:
	z = a3
	A = Y
	B = d
	C = Y
	goto q
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if cH != 0 {
		goto bc
	}
	e = c
z:
	cM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e4 = m.G27
	e5 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[8])))
	if cM != e4 {
		goto bd
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aZ&1 == 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cN {
		v = K
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cN + 1
	v = K
af:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ff = m.G27
	fg = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[8])))
	if cS != ff {
		goto bf
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a0&1 == 0 {
		goto bg
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		w = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
	w = e
ag:
	cX = 0
	x = Fn450(m, v, w, cX)
	a = m.M
	if x == cX {
		c5 = w
		goto ah
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fp = m.G27
	fq = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[8])))
	if c2 != fp {
		goto bh
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1&1 == 0 {
		goto bi
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		y = d
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
	y = d
ak:
	a2 = Fn450(m, x, y, 1)
	a = m.M
	if a2 != 0 {
		goto bj
	}
	aq = y
	dl = e
	aa = 0
	dm = d
	dn = x
	do = 354
	goto aH
a6:
	eO = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[9])))
	eP = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, b9, aW, eP)
	a = m.M
	if V == 0 {
		goto bk
	}
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		u = V
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	u = V
al:
	ct = m.Env.PySequence_Contains(m, u, f)
	a = m.M
	if 0 <= ct {
		goto bl
	}
	al = c
	am = u
	an = 355
	goto aT
a7:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto bm
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cb, eG)
	a = m.M
	if eH == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cc = Fn278(m, aS)
	a = m.M
	if cc == 0 {
		goto ac
	}
	p = cc
	goto aa
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cd + 1
bn:
	ce = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ce {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ce + 1
bo:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto am
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	ch = b + 64
	U = aT
	I = aU
	ci = 2
	goto a9
ba:
	eK = m.G26
	if i == eK {
		goto an
	}
	eL = m.G14
	if i == eL {
		goto an
	}
	eM = m.G5
	if i != eM {
		goto bp
	}
an:
	eN = m.G26
	cH = base.B2i32(i == eN)
	goto ad
bp:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if co <= cp {
		cH = cp
		goto ad
	}
	Z = i
	ai = c
	aj = co
	ak = 351
	goto R
ao:
	j = 355
	k = c
	l = d
	n = 0
	goto a
bk:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bq
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cr, eR)
	a = m.M
	if eS == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cs = Fn278(m, aW)
	a = m.M
	if cs == 0 {
		goto ao
	}
	u = cs
	goto al
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto ap
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	if ct != 1 {
		goto br
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G27
	eU = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[8])))
	if cw != eT {
		goto bs
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aX&1 == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if cy <= 1073741823 {
		goto bu
	}
	z = c
	A = c
	B = d
	C = c
	goto q
bv:
	j = 356
	k = c
	l = d
	n = 0
	goto a
aq:
	ah = cF
	Y = cG
	a3 = c
	goto y
br:
	aY = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cC <= 1073741823 {
		goto bw
	}
	z = c
	A = aY
	B = d
	C = aY
	goto q
i:
	if J == 0 {
		goto bv
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	ah = e3
	Y = J
	a3 = c
	goto y
bs:
	e0 = m.G25
	if cw != e0 {
		goto bx
	}
	dT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e1 = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, dT))
	a = m.M
	J = e1
	goto i
bt:
	if aX&-8 != 8 {
		goto by
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aX&2 != 0 {
		goto bz
	}
	cB = cA
bA:
	eV = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cB)<<1)
	a = m.M
	J = eV
	goto i
bu:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	cF = cz
	cG = c
	goto aq
by:
	eW = m.G27
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	eZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	J = eZ
	goto i
bz:
	cB = 0 - cA
	goto bA
bx:
	e2 = m.Env.PyNumber_Multiply(m, c, cx)
	a = m.M
	J = e2
	goto i
bw:
	cD = m.G5
	cE = cC + 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = cE
	cG = cD
	goto aq
bc:
	ag = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if ag == 0 {
		j = 352
		k = c
		l = d
		n = aV
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		e = ag
		goto z
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		e = ag
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = ag
	goto z
c:
	if L != 0 {
		v = L
		goto af
	}
	j = 353
	k = e
	l = d
	n = aV
	goto a
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cO != 0 {
		goto bC
	}
	cR = cQ
bD:
	fe = m.Env.PyLong_FromLong(m, cR+2)
	a = m.M
	L = fe
	goto c
bd:
	fb = m.G25
	if cM != fb {
		goto bE
	}
	fH = *(*float64)(unsafe.Add(a, uint32(q)+8))
	fc = m.Env.PyFloat_FromDouble(m, base.F64_add(fH, float64(2)))
	a = m.M
	L = fc
	goto c
be:
	cO = aZ & 2
	cP = int32(uint32(aZ) >> 3)
	if cP == 1 {
		goto bB
	}
	if cP != 2 {
		goto bF
	}
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	dR = fF<<30 | fG
	if cO != 0 {
		goto bG
	}
	dS = dR
bH:
	e6 = m.Env.PyLong_FromLongLong(m, dS+2)
	a = m.M
	L = e6
	goto c
bF:
	e7 = m.G27
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+48))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, q, K)
	a = m.M
	L = fa
	goto c
bG:
	dS = 0 - dR
	goto bH
bE:
	fd = m.Env.PyNumber_Add(m, q, K)
	a = m.M
	L = fd
	goto c
bC:
	cR = 0 - cQ
	goto bD
j:
	if X != 0 {
		y = X
		goto ak
	}
	j = 354
	k = e
	l = d
	n = x
	goto a
bh:
	fw = m.G25
	if c2 != fw {
		goto bI
	}
	dV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(dV, dV))
	a = m.M
	X = fx
	goto j
bi:
	if a1&-8 != 8 {
		goto bJ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1&2 != 0 {
		goto bK
	}
	c7 = c6
bL:
	fr = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c7)<<1)
	a = m.M
	X = fr
	goto j
ah:
	Z = v
	ai = e
	aj = c5
	ak = 353
	goto R
k:
	if W != 0 {
		w = W
		goto ag
	}
	c5 = 0
	goto ah
bf:
	fm = m.G25
	if cS != fm {
		goto bM
	}
	dU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	fn = m.Env.PyFloat_FromDouble(m, base.F64_add(dU, dU))
	a = m.M
	W = fn
	goto k
bg:
	if a0&-8 != 8 {
		goto bN
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a0&2 != 0 {
		goto bO
	}
	cW = cV
bP:
	fh = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cW)<<1)
	a = m.M
	W = fh
	goto k
bN:
	fi = m.G27
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+48))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, e, cT)
	a = m.M
	W = fl
	goto k
bO:
	cW = 0 - cV
	goto bP
bM:
	fo = m.Env.PyNumber_Multiply(m, e, cT)
	a = m.M
	W = fo
	goto k
bJ:
	fs = m.G27
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c3, d)
	a = m.M
	X = fv
	goto j
bK:
	c7 = 0 - c6
	goto bL
bI:
	fy = m.Env.PyNumber_Multiply(m, c3, d)
	a = m.M
	X = fy
	goto j
bj:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto ar
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	fz = *(*int32)(unsafe.Add(a, uint32(a2)))
	ah = fz
	Y = a2
	a3 = e
	goto y
}
func Fn530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dw, b, v, dx, ao, ap, aJ, aq, aK, ar, dy, dz, aL, dA, aM, dB int32
	var aN, N, aO, dC, aP, dD, aQ, O, aR, dE, aS, dF, aT, P, aU, dG int32
	var aV, dH, aW, Q, aX, dI, aY, dJ, aZ, R, a0, dK, a1, dL, a2, S int32
	var dM, as, dN, at, a3, au, a4, dO, T, dP, a5, dQ, dR, dS, s, dT int32
	var a6, a7, dU, a8, dV, dW, a9, av, dX, dY, w, ba, U, dZ, d0, d1 int32
	var x, k, y, z, A, B, bb, aw, c, d2, ax, d3, C, bc, bd, d4 int32
	var d5, d6, be, f, d7, d8, ay, az, bf, bg, bh, bi, bj, t, D, bk int32
	var bl, d, bm, bn, bo, bp, d9, bq, ea, br, eb, ec, bs, E, ed, ee int32
	var bt, ef, bu, eg, eh, h, ei, bv, ej, bw, ek, el, bx, by, bz, bA int32
	var bB, bC, em, bD, en, eo, bE, ep, bF, eq, bG, er, es, bH, et, bI int32
	var eu, bJ, ev, ew, l, n, bK, bL, ex, bM, ey, bN, ez, eA, bO, bP int32
	var bQ, bR, eB, aA, eC, F, bS, bT, eD, eE, eF, bU, bV, g, eG, eH int32
	var aB, aC, bW, bX, bY, bZ, u, G, b0, b1, b2, H, b3, b4, b5, b6 int32
	var b7, b8, eI, o, b9, ca, eJ, cb, eK, cc, eL, eM, cd, ce, cf, eN int32
	var cg, eO, ch, eP, eQ, ci, eR, cj, eS, ck, eT, eU, cl, cm, eV, eW int32
	var i, eX, eY, aD, aE, cn, co, cp, cq, cr, I, cs, aF, p, ct, cu int32
	var eZ, cv, e0, cw, e1, e2, cx, cy, cz, e3, cA, e4, cB, e5, e6, cC int32
	var e7, cD, e8, cE, e9, fa, cF, fb, cG, fc, cH, fd, fe, cI, ff, cJ int32
	var fg, cK, fh, fi, cL, cM, cN, cO, J, aG, cP, cQ, cR, e, cS, V int32
	var aH, K, cT, cU, cV, aI, q, r, cW, cX, j, W, cY, cZ, X, c0 int32
	var c1, Y, c2, c3, Z, c4, c5, aa, c6, c7, ab, c8, c9, ac, da, db int32
	var ad, dc, dd, de, ae, fj, fk, fl, af, df, dg, ag, dh, di, ah, dj int32
	var dk, ai, dl, dm, aj, dn, do, ak, dp, dq, al, dr, ds, am, dt, du int32
	var dv, L int32
	var an, fm, fn, fo, fp int64
	_, _ = d1, fl
	dw = m.G0
	b = dw - 144
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = an
	v = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	fm = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fp
	if l3 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto h
	}
	if ao == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 29282
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, U+106922, b)
	a = m.M
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == 0 {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		goto i
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = di
	if di != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aj == 0 {
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if al == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if am == 0 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto o
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	dv = m.G1
	Fn277(m, dv+86997, 1057, dv+2009)
	a = m.M
	L = 0
c:
	m.G0 = b + 144
	return L
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = de
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29282
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, ae+106922, b+32)
	a = m.M
	goto h
d:
	bb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[15])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, d2, ax, d3)
	a = m.M
	if C == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		f = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
	f = C
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d8 = m.G32
	if d7 == d8 {
		goto ab
	}
	bj = b + 68
	t = 0
	D = f
	bk = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bl = 0
	d = Fn261(m, D, bj, bk, bl)
	a = m.M
	if t == bl {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if d == 0 {
		goto q
	}
	d9 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[16])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if br == 0 {
		goto ad
	}
	eb = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, c, bq, d)
	a = m.M
	bs = eb
ae:
	if 0 <= bs {
		goto af
	}
	V = 0
	aH = 1058
	K = d
I:
	cT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	cV = m.G1
	Fn277(m, cV+86997, aH, cV+2009)
	a = m.M
	aI = 0
	if V == aI {
		j = aI
		goto e
	}
	q = V
	r = aI
f:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		j = r
		goto e
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		j = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aa == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ab == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ac == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ad == 0 {
		L = j
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		L = j
		goto c
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		L = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = j
	goto c
C:
	if l2 != 2 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a3 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a3 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	dO = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(dO)))
	if T < 1073741824 {
		goto ai
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dP
K:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	dS = m.G14
	s = *(*int32)(unsafe.Add(a, uint32(dS)))
	if s < 1073741824 {
		goto aj
	}
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
ak:
	a7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	dU = *(*int32)(unsafe.Add(a, uint32(a7)))
	av = dU
al:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	if 1073741823 < av {
		goto L
	}
	dY = m.G14
	*(*int32)(unsafe.Add(a, uint32(dY))) = av + 1
L:
	w = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	ba = m.G5
	x = w
	k = ba
	y = ba
	z = w
	A = w
	B = w
	goto d
D:
	ar = 0
	dy = m.G1
	dz = Fn411(m, l3, l1+l2<<2, b+64, ar, b+112, l2, ao, dy+87399, ar)
	a = m.M
	if dz < ar {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL != 0 {
		N = aL
		goto am
	}
	dA = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < aM {
		goto an
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = aM + 1
an:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	N = aN
am:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO != 0 {
		O = aO
		goto ao
	}
	dC = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aP {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	O = aQ
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR != 0 {
		P = aR
		goto aq
	}
	dE = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aS {
		goto ar
	}
	dF = m.G14
	*(*int32)(unsafe.Add(a, uint32(dF))) = aS + 1
ar:
	aT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	P = aT
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aU != 0 {
		Q = aU
		goto as
	}
	dG = m.G14
	aV = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aV {
		goto at
	}
	dH = m.G14
	*(*int32)(unsafe.Add(a, uint32(dH))) = aV + 1
at:
	aW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	Q = aW
as:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aX != 0 {
		R = aX
		goto au
	}
	dI = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < aY {
		goto av
	}
	dJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(dJ))) = aY + 1
av:
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	R = aZ
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		S = a0
		goto aw
	}
	dK = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < a1 {
		goto ax
	}
	dL = m.G14
	*(*int32)(unsafe.Add(a, uint32(dL))) = a1 + 1
ax:
	a2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
	S = a2
aw:
	if 1 < uint32(l2) {
		x = S
		k = N
		y = O
		z = P
		A = Q
		B = R
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dM == 0 {
		de = l2
		goto F
	}
	as = l2 + 1
	if as == 2 {
		x = S
		k = N
		y = O
		z = P
		A = Q
		B = R
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+112+as<<2)))
	if dN == 0 {
		de = as
		goto F
	}
	x = S
	k = N
	y = O
	z = P
	A = Q
	B = R
	goto d
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	goto D
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	goto E
ai:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if T == 1073741823 {
		goto K
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = T + 2
	goto K
aA:
	a8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a8))) = s + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if s < 1073741822 {
		goto aB
	}
	dV = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	goto L
aj:
	a6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(a6))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	if s != 1073741823 {
		goto aA
	}
	goto ak
aB:
	dW = m.G14
	a9 = s + 3
	*(*int32)(unsafe.Add(a, uint32(dW))) = a9
	av = a9
	goto al
a:
	cS = m.G1
	Fn277(m, cS+86997, e, cS+2009)
	a = m.M
	q = d
	r = 0
	goto f
y:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto M
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	cR = m.G1
	Fn277(m, cR+86997, aG, cR+2009)
	a = m.M
	q = d
	r = 0
	goto f
z:
	eG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = m.G32
	if eG == eH {
		goto aC
	}
	u = 0
	G = g
	b0 = -2147483647
	b1 = b + 68
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	b2 = 0
	H = Fn261(m, G, b1, b0, b2)
	a = m.M
	if u == b2 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	b7 = 1065
	if H == 0 {
		e = b7
		goto a
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	eI = m.G9
	o = Fn261(m, eI, b+68, -2147483647, b8)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if o == 0 {
		e = b7
		goto a
	}
	eJ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[17])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if cc == 0 {
		goto aE
	}
	eL = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, o)
	a = m.M
	cd = eL
aF:
	if 0 <= cd {
		goto aG
	}
	J = o
	aG = 1065
	goto y
q:
	bV = m.G1
	Fn277(m, bV+86997, 1058, bV+2009)
	a = m.M
	j = 0
	goto e
aa:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aH
	}
	d4 = m.G20
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bd, d5)
	a = m.M
	if d6 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	be = Fn278(m, ax)
	a = m.M
	if be == 0 {
		goto q
	}
	f = be
	goto G
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto P
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bj = b + 64
	t = az
	D = ay
	bk = 2
	goto ac
ad:
	ec = m.Env.PyObject_SetAttr(m, c, bq, d)
	a = m.M
	bs = ec
	goto ae
af:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	if E == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	ed = m.G5
	if k != ed {
		goto aK
	}
	ee = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[18])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bu == 0 {
		goto aL
	}
	eg = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	h = eg
aM:
	if h != 0 {
		goto aN
	}
	e = 1060
	goto a
g:
	bR = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19])))
	eC = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aA, eC)
	a = m.M
	if F == 0 {
		goto aO
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		g = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bS + 1
	g = F
	goto z
aK:
	ep = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[20])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if bG == 0 {
		goto aP
	}
	er = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, k)
	a = m.M
	bH = er
aQ:
	if 0 <= bH {
		goto aR
	}
	e = 1063
	goto a
aL:
	eh = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	h = eh
	goto aM
aN:
	ei = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[20])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if bw == 0 {
		goto aS
	}
	ek = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, h)
	a = m.M
	bx = ek
aT:
	if 0 <= bx {
		goto aU
	}
	V = d
	aH = 1060
	K = h
	goto I
aS:
	el = m.Env.PyObject_SetAttr(m, c, bv, h)
	a = m.M
	bx = el
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[21])))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[22])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if bD == 0 {
		goto aV
	}
	en = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, c, bC, bB)
	a = m.M
	bE = en
aW:
	if 0 <= bE {
		goto g
	}
	e = 1061
	goto a
aV:
	eo = m.Env.PyObject_SetAttr(m, c, bC, bB)
	a = m.M
	bE = eo
	goto aW
aP:
	es = m.Env.PyObject_SetAttr(m, c, bF, k)
	a = m.M
	bH = es
	goto aQ
aR:
	et = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[18])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bJ == 0 {
		goto aX
	}
	ev = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	l = ev
aY:
	if l != 0 {
		goto aZ
	}
	e = 1064
	goto a
aX:
	ew = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	l = ew
	goto aY
aZ:
	n = Fn472(m, k, l, 0)
	a = m.M
	if n == 0 {
		V = d
		aH = 1064
		K = l
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	ex = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[22])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if bN == 0 {
		goto a0
	}
	ez = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, c, bM, n)
	a = m.M
	bO = ez
a1:
	if 0 <= bO {
		goto a2
	}
	J = n
	aG = 1064
	goto y
a0:
	eA = m.Env.PyObject_SetAttr(m, c, bM, n)
	a = m.M
	bO = eA
	goto a1
a2:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
aO:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bT, eE)
	a = m.M
	if eF != 0 {
		goto a3
	}
	e = 1065
	goto a
S:
	bU = Fn278(m, aA)
	a = m.M
	if bU != 0 {
		g = bU
		goto z
	}
	e = 1065
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	u = aC
	G = aB
	b0 = 2
	b1 = b + 64
	goto aD
aE:
	eM = m.Env.PyObject_SetAttr(m, c, cb, o)
	a = m.M
	cd = eM
	goto aF
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	eN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[23])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eO)+76))
	if ch == 0 {
		goto a6
	}
	eP = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, aw)
	a = m.M
	ci = eP
a7:
	if 0 <= ci {
		goto a8
	}
	e = 1066
	goto a
a6:
	eQ = m.Env.PyObject_SetAttr(m, c, cg, aw)
	a = m.M
	ci = eQ
	goto a7
a8:
	eR = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[24])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eS)+76))
	if ck == 0 {
		goto a9
	}
	eT = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, c, cj, y)
	a = m.M
	cl = eT
ba:
	if 0 <= cl {
		goto bb
	}
	e = 1067
	goto a
a9:
	eU = m.Env.PyObject_SetAttr(m, c, cj, y)
	a = m.M
	cl = eU
	goto ba
bb:
	cm = 1068
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[25])))
	i = Fn259(m, eW)
	a = m.M
	if i == 0 {
		e = cm
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G32
	if eX == eY {
		goto bc
	}
	cr = b + 68
	I = i
	cs = -2147483647
	aF = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	p = Fn261(m, I, cr, cs, 0)
	a = m.M
	Fn236(m, aF)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if p == 0 {
		e = cm
		goto a
	}
	eZ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[26])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cw == 0 {
		goto be
	}
	e1 = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, p)
	a = m.M
	cx = e1
bf:
	if 0 <= cx {
		goto bg
	}
	J = p
	aG = 1068
	goto y
bc:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cn + 1
bh:
	co = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = co + 1
bi:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	cr = b + 64
	I = aD
	cs = 2
	aF = aE
	goto bd
be:
	e2 = m.Env.PyObject_SetAttr(m, c, cv, p)
	a = m.M
	cx = e2
	goto bf
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	e3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[27])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cB == 0 {
		goto bj
	}
	e5 = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, z)
	a = m.M
	cC = e5
bk:
	if 0 <= cC {
		goto bl
	}
	e = 1069
	goto a
bj:
	e6 = m.Env.PyObject_SetAttr(m, c, cA, z)
	a = m.M
	cC = e6
	goto bk
bl:
	e7 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[28])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cE == 0 {
		goto bm
	}
	e9 = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, A)
	a = m.M
	cF = e9
bn:
	if 0 <= cF {
		goto bo
	}
	e = 1070
	goto a
bm:
	fa = m.Env.PyObject_SetAttr(m, c, cD, A)
	a = m.M
	cF = fa
	goto bn
bo:
	fb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[29])))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fc)+76))
	if cH == 0 {
		goto bp
	}
	fd = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, B)
	a = m.M
	cI = fd
bq:
	if 0 <= cI {
		goto br
	}
	e = 1071
	goto a
bp:
	fe = m.Env.PyObject_SetAttr(m, c, cG, B)
	a = m.M
	cI = fe
	goto bq
br:
	ff = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[30])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cK == 0 {
		goto bs
	}
	fh = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, x)
	a = m.M
	cL = fh
bt:
	if 0 <= cL {
		goto bu
	}
	e = 1072
	goto a
bs:
	fi = m.Env.PyObject_SetAttr(m, c, cJ, x)
	a = m.M
	cL = fi
	goto bt
bu:
	cM = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		q = d
		r = cM
		goto f
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN + 1
	q = d
	r = cO
	goto f
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ek, c, el, ba, bb, bF, em, en, S, aG, eo, ep, eq, aH, bG int32
	var u, bH, er, es, bI, ai, aI, et, eu, ev, bJ, bK, bL, ew, bc, bM int32
	var ex, ey, T, ez, bN, eA, eB, bd, j, bO, bP, eC, be, eD, aj, bQ int32
	var bR, eE, eF, eG, eH, eI, bS, z, eJ, eK, bf, bg, bT, bU, bV, bW int32
	var ac, ak, bX, bY, v, bZ, b0, b1, b2, eL, b3, b4, eM, eN, b5, b6 int32
	var b7, eO, b8, b9, aJ, ca, eP, cb, eQ, eR, bh, aK, aL, aM, cc, aN int32
	var i, al, eS, cd, d, g, h, l, b, eT, eU, ce, eV, bi, cf, bj int32
	var cg, ch, bk, bl, ci, cj, eW, eX, eY, ck, cl, cm, cn, t, eZ, bm int32
	var co, e0, bn, cp, e1, cq, cr, cs, A, e2, e3, e4, e5, e6, aO, ct int32
	var cu, e7, am, bo, cv, bp, cw, cx, cy, cz, an, cA, bq, br, bs, e8 int32
	var e9, bt, cB, fa, fb, ao, fc, fd, ap, cC, aP, x, cD, cE, cF, bu int32
	var fe, cG, cH, aq, ff, B, cI, cJ, cK, aQ, cL, fg, fh, fi, fj, fk int32
	var fl, fm, cM, cN, fn, fo, cO, k, y, cP, fp, fq, cQ, cR, aR, cS int32
	var fr, cT, bv, cU, cV, ar, fs, ft, fu, fv, cW, cX, cY, fw, fx, fy int32
	var aS, cZ, bw, c0, c1, bx, c2, as, at, c3, c4, w, c5, c6, fz, by int32
	var C, au, fA, fB, c7, c8, c9, da, db, e, f, dc, dd, de, df, fC int32
	var dg, fD, fE, fF, fG, av, bz, dh, di, fH, dj, fI, fJ, fK, fL, fM int32
	var dk, fN, dl, fO, aw, fP, dm, fQ, dn, fR, do, fS, dp, dq, dr, bA int32
	var fT, ds, fU, ax, fV, D, dt, du, dv, aT, dw, fW, fX, fY, fZ, f0 int32
	var f1, f2, dx, dy, dz, f3, f4, ad, bB, dA, dB, dC, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, dD, dE, gd, ae, ay, dF, dG, ge, dH, gf, dI, gg int32
	var dJ, dK, dL, dM, dN, dO, dP, gh, dQ, dR, gi, gj, gk, bC, aU, aV int32
	var bD, dS, dT, E, F, G, H, I, J, K, dU, dV, aW, aX, aY, aZ int32
	var a0, a1, L, N, O, P, Q, R, a2, a3, a4, a5, a6, a7, a8, U int32
	var V, W, X, Y, Z, af, aa, dW, dX, dY, dZ, d0, d1, d2, n, o int32
	var p, q, r, s, d3, az, aA, d4, aB, aC, aD, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ab, ag, a9, ef, eg, eh, aE, aF int32
	var gl, gm, gn, ei, ej int64
	var ah, gp float64
	_, _, _, _, _, _, _ = eq, ev, fm, fv, fy, f2, gk
	bE = 0
	ek = m.G0
	c = ek - 144
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bE
	el = m.G1
	gl = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = gl
	if l3 == bE {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 1
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aI + 26227
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aI + 107542
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aI+106922, c+80)
	a = m.M
f:
	eh = m.G1
	Fn3061(m, eh+26215, 122, eh+1860)
	a = m.M
	aE = c
	aF = 0
h:
	m.G0 = aE + 144
	return aF
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+132))
	if a9 == 0 {
		aE = ab
		aF = ag
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ef {
		aE = ab
		aF = ag
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eg
	if eg != 0 {
		aE = ab
		aF = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aE = ab
	aF = ag
	goto h
I:
	if aD == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	if aC == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aB == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if aA == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	ab = c
	ag = d4
	goto q
a:
	d3 = m.G1
	Fn3061(m, d3+26215, p, d3+1860)
	a = m.M
	az = n
	aA = o
	d4 = bH
	aB = q
	aC = r
	aD = s
	goto I
ap:
	if bI != 0 {
		goto aq
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		ab = c
		ag = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bL + 1
	ab = c
	ag = u
	goto q
ar:
	if S == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
w:
	bH = 0
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[32])))
	bI = m.Env.PySequence_Contains(m, u, es)
	a = m.M
	if bH <= bI {
		goto ap
	}
	ai = 0
	n = ai
	o = ai
	p = 124
	q = ai
	r = ai
	s = ai
	goto a
G:
	if l2 != 1 {
		goto ao
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aH
	u = aH
	goto w
H:
	em = m.G1
	en = Fn3150(m, l3, l1+l2<<2, c+136, c+132, l2, ba, em+26227)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if en < 0 {
		goto ar
	}
	if l2 != 0 {
		u = S
		goto w
	}
	if S != 0 {
		u = S
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aG + 26227
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aG + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aG + 107542
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aG+106922, c+112)
	a = m.M
	goto f
an:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bb
	goto H
aq:
	ew = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[33])))
	bM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bM {
		T = bc
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bM + 1
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	T = ey
au:
	ez = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bN {
		goto av
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bN + 1
av:
	eB = m.G5
	bd = 0
	j = m.Env.PyList_New(m, bd)
	a = m.M
	if j == 0 {
		bO = 0
		n = bd
		o = bO
		p = 130
		q = bO
		r = eB
		s = T
		goto a
	}
	bP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[34])))
	be = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	eD = *(*int32)(unsafe.Add(a, uint32(be)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eC, be, eD)
	a = m.M
	if aj == 0 {
		goto aw
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		z = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ + 1
	z = aj
J:
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eK = m.G32
	if eJ == eK {
		goto ax
	}
	ac = 0
	ak = z
	bX = c + 140
	bY = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ac
	v = Fn3059(m, ak, bX, bY)
	a = m.M
	if ac == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	eL = m.G5
	if v != 0 {
		goto az
	}
	b3 = 0
	n = b3
	o = b3
	p = 131
	q = j
	r = eL
	s = T
	goto a
L:
	n = bd
	o = 0
	p = 131
	q = j
	r = d2
	s = T
	goto a
aw:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aA
	}
	eE = m.G20
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.G5
	eH = m.Env.PyErr_GivenExceptionMatches(m, bR, eF)
	a = m.M
	if eH == 0 {
		d2 = eG
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	eI = m.G5
	bS = Fn3064(m, be)
	a = m.M
	if bS == 0 {
		d2 = eI
		goto L
	}
	z = bS
	goto J
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bT + 1
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bU + 1
aC:
	bV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	ac = bg
	ak = bf
	bX = c + 136
	bY = 2
	goto ay
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = m.G11
	if b4 == eM {
		goto aD
	}
	eN = m.G13
	if b4 != eN {
		goto aE
	}
aD:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5 <= 1073741823 {
		goto aF
	}
	aN = 0
	i = v
	al = 0
y:
	eS = m.G5
	cd = 0
	d = eS
	g = cd
	h = cd
	l = aN
	b = T
b:
	if al != 0 {
		goto aG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = m.G11
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eT != eU {
		goto aH
	}
	if ce <= l {
		goto i
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(eV+l<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cf < 1073741824 {
		ch = cf
		bk = bi
		goto N
	}
	bl = bi
O:
	k = bl
	y = l + 1
aI:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G13
	if cP == fp {
		goto aJ
	}
	fq = m.G11
	if cP != fq {
		goto aK
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cQ != 2 {
		ar = cQ
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cS {
		cT = cR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cS + 1
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = fr
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cU <= 1073741823 {
		c1 = aR
		bx = bv
		c2 = cU
		goto Q
	}
	as = aR
	at = bv
R:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		e = as
		f = at
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 == 0 {
		c9 = as
		da = at
		db = k
		goto S
	}
	e = as
	f = at
j:
	if g == 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dd
	if dd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto A
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	fC = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[32])))
	if f == dg {
		goto T
	}
	fD = m.G5
	if f == fD {
		g = e
		h = f
		l = y
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fF = m.G33
	if fE != fF {
		goto aM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fG != 1 {
		g = e
		h = f
		l = y
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = av & 32
	dh = int32(uint32(av)>>2) & 7
	if dh == 1 {
		goto aN
	}
	if dh != 2 {
		goto aO
	}
	if bz == 0 {
		goto aP
	}
	if av&64 != 0 {
		goto aQ
	}
	di = 28
aR:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(f+di))))
	aw = fH
k:
	if aw != 34 {
		g = e
		h = f
		l = y
		goto b
	}
T:
	fQ = m.G5
	if d != fQ {
		goto aS
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
aT:
	fR = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < do {
		d = e
		g = e
		h = f
		l = y
		goto b
	}
	fS = m.G5
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = dp
	if dp != 0 {
		d = e
		g = e
		h = f
		l = y
		goto b
	}
	dL = e
	dM = b
aU:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = dL
	g = e
	h = f
	l = y
	b = dM
	goto b
l:
	dW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	if U == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	if aa == 0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1
	if d1 != 0 {
		n = V
		o = W
		p = X
		q = j
		r = Y
		s = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	n = V
	o = W
	p = X
	q = j
	r = Y
	s = Z
	goto a
m:
	U = a2
	V = a3
	W = a4
	X = a5
	Y = a6
	Z = a7
	af = a8
	aa = 0
	goto l
d:
	if R != 0 {
		goto aV
	}
	n = L
	o = N
	p = O
	q = j
	r = P
	s = Q
	goto a
n:
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	goto d
e:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		aW = F
		aX = G
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto n
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		aW = F
		aX = G
		aY = H
		aZ = I
		a0 = J
		a1 = K
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aW = F
	aX = G
	aY = H
	aZ = I
	a0 = J
	a1 = K
	goto n
V:
	if 1073741823 < bh {
		aN = aK
		i = aL
		al = aM
		goto y
	}
	cc = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cc
	if cc != 0 {
		aN = aK
		i = aL
		al = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aN = aK
	i = aL
	al = aM
	goto y
aE:
	eO = m.G5
	b8 = 131
	b9 = 0
	aJ = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if aJ != 0 {
		goto aW
	}
	ca = 0
	E = v
	F = b9
	G = ca
	H = b8
	I = eO
	J = T
	K = ca
	goto e
aF:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	b7 = 0
	bh = b6
	aK = b7
	aL = v
	aM = b7
	goto V
aW:
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eP)+112))
	eQ = m.G5
	if cb == 0 {
		E = v
		F = b9
		G = 0
		H = b8
		I = eQ
		J = T
		K = aJ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = eR
	aK = -1
	aL = aJ
	aM = cb
	goto V
aX:
	a2 = bC
	a3 = g
	a4 = h
	a5 = 131
	a6 = d
	a7 = b
	a8 = i
	goto m
W:
	bD = 131
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		U = aU
		V = g
		W = h
		X = bD
		Y = d
		Z = b
		af = i
		aa = aV
		goto l
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		U = aU
		V = g
		W = h
		X = bD
		Y = d
		Z = b
		af = i
		aa = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	U = aU
	V = g
	W = h
	X = bD
	Y = d
	Z = b
	af = i
	aa = aV
	goto l
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	gh = Fn3163(m)
	a = m.M
	if gh != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dN
	dQ = m.G1
	if C != 0 {
		goto a0
	}
	dR = 29282
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dQ + dR
	gi = m.G34
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dQ+55781, c+48)
	a = m.M
aZ:
	bC = 0
	if C == bC {
		goto aX
	}
	aU = bC
	aV = 0
	goto W
i:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cm = 141
	cn = m.Env.PyObject_Size(m, u)
	a = m.M
	if cn == -1 {
		n = g
		o = h
		p = cm
		q = j
		r = d
		s = b
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, cn)
	a = m.M
	if t == 0 {
		n = g
		o = h
		p = cm
		q = j
		r = d
		s = b
		goto a
	}
	eZ = m.G5
	if t == eZ {
		goto Z
	}
	bm = 0
	if b == t {
		x = bm
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G25
	if co != e0 {
		goto a2
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(bn) {
		goto a3
	}
	cp = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_lt(ah, base.F64_convert_i32_s(e1*(cp-bn&3))) != 0 {
		x = cp
		goto c
	}
C:
	x = 0
c:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto aa
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if x == 0 {
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	if bu == 0 {
		goto ab
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if fe == 0 {
		goto ab
	}
	cG = 142
	cH = m.G5
	aq = m.Env.PySlice_New(m, b, cH, cH)
	a = m.M
	if aq == 0 {
		n = g
		o = h
		p = cG
		q = j
		r = d
		s = b
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	B = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, u, aq)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	if B == 0 {
		n = g
		o = h
		p = cG
		q = j
		r = d
		s = b
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cK <= aQ {
		goto ad
	}
	if aQ <= cK>>1 {
		goto ad
	}
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cL + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aQ + 1
	fg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+aQ<<2))) = B
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[36])))
	cO = m.Env.PyUnicode_Join(m, fo, j)
	a = m.M
	if cO == 0 {
		goto a6
	}
	az = g
	aA = h
	d4 = cO
	aB = j
	aC = d
	aD = b
	goto I
aG:
	ci = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ci != 0 {
		k = ci
		y = l
		goto aI
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto i
	}
	eW = m.G15
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = Fn3083(m, cj, eX)
	a = m.M
	if eY != 0 {
		goto a7
	}
	a2 = 0
	a3 = g
	a4 = h
	a5 = 131
	a6 = d
	a7 = b
	a8 = i
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(bk))) = ch + 1
	bl = bk
	goto O
aH:
	if ce <= l {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+16+l<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cg {
		bl = bj
		goto O
	}
	ch = cg
	bk = bj
	goto N
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ae:
	aW = g
	aX = h
	aY = 141
	aZ = d
	a0 = b
	a1 = t
	goto n
o:
	x = int32(uint32(aP) >> 31)
	goto c
E:
	if ap == 0 {
		x = bm
		goto c
	}
	if am&2 != 0 {
		goto a8
	}
	cC = ap
a9:
	aP = cC
	goto o
ba:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ap = fc - fd
	goto E
p:
	if ao < 0 {
		goto ae
	}
	x = ao
	goto c
Z:
	fa = m.Env.PyObject_RichCompare(m, b, t, int32(0))
	a = m.M
	fb = Fn3167(m, fa)
	a = m.M
	ao = fb
	goto p
a2:
	e7 = m.G27
	if co != e7 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if am != bo {
		goto bb
	}
	an = int32(uint32(am) >> 3)
bc:
	if an == 0 {
		x = bm
		goto c
	}
	if an == 1 {
		goto ba
	}
	cA = an<<2 + 8
	bq = t + cA
	br = b + cA
	bs = an
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(br)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	bt = e8 - e9
	if uint32(bs) < 2 {
		ap = bt
		goto E
	}
	cB = -4
	if bt == 0 {
		bq = bq + cB
		br = br + cB
		bs = bs + -1
		goto bd
	}
	ap = bt
	goto E
a3:
	if uint64(base.I64_reinterpret_f64(ah)<<1) < 18437736874454810624 {
		goto be
	}
	if base.F64_lt(ah, float64(0)) == 0 {
		goto C
	}
	x = 1
	goto c
be:
	cq = bn & 3
	if base.F64_ge(ah, float64(0)) == 0 {
		goto bf
	}
	cr = 1
	if uint32(cr) < uint32(cq) {
		goto C
	}
	if base.F64_lt(ah, float64(1.073741824e+09)) != 0 {
		x = cr
		goto c
	}
bg:
	cs = 0
	A = m.Env.PyObject_RichCompare(m, b, t, cs)
	a = m.M
	if A == cs {
		goto ae
	}
	e2 = m.G26
	if A == e2 {
		goto af
	}
	e3 = m.G14
	if A == e3 {
		goto af
	}
	e4 = m.G5
	if A != e4 {
		goto bh
	}
af:
	e5 = m.G26
	aO = base.B2i32(A == e5)
bi:
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		ao = aO
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		ao = aO
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ao = aO
	goto p
bf:
	if cq == 0 {
		x = 1
		goto c
	}
	if base.F64_gt(ah, float64(-1.073741824e+09)) != 0 {
		goto C
	}
	goto bg
bh:
	e6 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aO = e6
	goto bi
bb:
	cv = 3
	bp = am & cv
	cw = bo & cv
	if !(uint32(bp) <= uint32(cw)) {
		aP = -1
		goto o
	}
	if !(uint32(cw) <= uint32(bp)) {
		aP = 1
		goto o
	}
	cx = 3
	cy = int32(uint32(am) >> (uint(cx) % 32))
	cz = (cy - int32(uint32(bo)>>(uint(cx)%32))) * (1 - bp)
	if cz != 0 {
		aP = cz
		goto o
	}
	an = cy
	goto bc
a8:
	cC = 0 - ap
	goto a9
ab:
	fi = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fi
	fj = m.G1
	fk = m.G16
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+71878, c+64)
	a = m.M
	n = g
	o = h
	p = 142
	q = j
	r = d
	s = b
	goto a
ad:
	fh = m.Env.PyList_Append(m, j, B)
	a = m.M
	if fh != -1 {
		goto a5
	}
	a2 = 0
	a3 = g
	a4 = h
	a5 = 142
	a6 = d
	a7 = b
	a8 = B
	goto m
a6:
	n = g
	o = h
	p = 144
	q = j
	r = d
	s = b
	goto a
ag:
	goto aY
S:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	e = c9
	f = da
	goto j
aK:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto bj
	}
	E = k
	F = g
	G = h
	H = 131
	I = d
	J = b
	K = i
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(bx))) = c2 + 1
	as = c1
	at = bx
	goto R
bk:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cZ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cZ + 1
bl:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= c0 {
		as = aS
		at = bw
		goto R
	}
	c1 = aS
	bx = bw
	c2 = c0
	goto Q
P:
	if ar < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	fs = m.G1
	ft = m.G34
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+107006, c+16)
	a = m.M
	E = k
	F = g
	G = h
	H = 131
	I = d
	J = b
	K = i
	goto e
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cV == 2 {
		goto bk
	}
	ar = cV
	goto P
bm:
	cW = 131
	if ar < 0 {
		E = k
		F = g
		G = h
		H = cW
		I = d
		J = b
		K = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar
	cX = m.G1
	if ar == 1 {
		goto bn
	}
	cY = 29282
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cX + cY
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cX+55781, c+32)
	a = m.M
	E = k
	F = g
	G = h
	H = cW
	I = d
	J = b
	K = i
	goto e
bn:
	cY = 107542
	goto bo
bj:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	C = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if C == 0 {
		dN = 0
		goto ag
	}
	au = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		dN = 1
		goto ag
	}
	fA = m.T0[by].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	fB = Fn3159(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		aU = au
		aV = w
		goto W
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		e = C
		f = au
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		e = C
		f = au
		goto j
	}
	c9 = C
	da = au
	db = w
	goto S
aM:
	fP = m.Env.PyObject_RichCompare(m, f, dg, int32(2))
	a = m.M
	dm = Fn3167(m, fP)
	a = m.M
	if 0 <= dm {
		goto bp
	}
	L = e
	N = f
	O = 132
	P = d
	Q = b
	R = i
	goto d
aO:
	if bz == 0 {
		goto bq
	}
	if av&64 != 0 {
		goto br
	}
	dk = 28
bs:
	dl = f + dk
bt:
	fO = *(*int32)(unsafe.Add(a, uint32(dl)))
	aw = fO
	goto k
aP:
	fL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	aw = fM
	goto k
aN:
	if bz == 0 {
		goto bu
	}
	if av&64 != 0 {
		goto bv
	}
	dj = 28
bw:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(f+dj))))
	aw = fI
	goto k
aQ:
	di = 20
	goto aR
bu:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	aw = fK
	goto k
bv:
	dj = 20
	goto bw
bq:
	fN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dl = fN
	goto bt
br:
	dk = 20
	goto bs
bp:
	if dm == 0 {
		g = e
		h = f
		l = y
		goto b
	}
	goto T
aS:
	dq = Fn3170(m, b, d)
	a = m.M
	if !(0 <= dq) {
		L = e
		N = f
		O = 136
		P = d
		Q = b
		R = i
		goto d
	}
	if dq == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if bA == 0 {
		goto ai
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if fT == 0 {
		goto ai
	}
	ds = 137
	fU = m.G5
	ax = m.Env.PySlice_New(m, b, d, fU)
	a = m.M
	if ax == 0 {
		L = e
		N = f
		O = ds
		P = d
		Q = b
		R = i
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	D = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, u, ax)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aj:
	if D == 0 {
		L = e
		N = f
		O = ds
		P = d
		Q = b
		R = i
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv <= aT {
		goto ak
	}
	if aT <= dv>>1 {
		goto ak
	}
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dw + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aT + 1
	fW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fW+aT<<2))) = D
by:
	dx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = m.G27
	f4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[37])))
	if dz != f3 {
		goto bz
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bB&1 == 0 {
		goto bA
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dA {
		ay = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA + 1
	ay = ad
al:
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dF {
		goto am
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	if dG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	ge = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < dH {
		goto bB
	}
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = dH + 1
bB:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	gg = m.G5
	if 1073741823 < dI {
		d = gg
		g = e
		h = f
		l = y
		b = ay
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	dK = m.G5
	if dJ != 0 {
		d = dK
		g = e
		h = f
		l = y
		b = ay
		goto b
	}
	dL = dK
	dM = ay
	goto aU
ai:
	fY = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	fZ = m.G1
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, fZ+71878, c)
	a = m.M
	L = e
	N = f
	O = 137
	P = d
	Q = b
	R = i
	goto d
ak:
	fX = m.Env.PyList_Append(m, j, D)
	a = m.M
	if fX != -1 {
		goto by
	}
	E = D
	F = e
	G = f
	H = 137
	I = d
	J = b
	K = i
	goto e
g:
	if ae != 0 {
		ay = ae
		goto al
	}
	L = e
	N = f
	O = 138
	P = d
	Q = b
	R = i
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bD
	}
	dE = dD
bE:
	gd = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	ae = gd
	goto g
bz:
	ga = m.G25
	if dz != ga {
		goto bF
	}
	gp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gb = m.Env.PyFloat_FromDouble(m, base.F64_add(gp, float64(1)))
	a = m.M
	ae = gb
	goto g
bA:
	dB = bB & 2
	dC = int32(uint32(bB) >> 3)
	if dC == 1 {
		goto bC
	}
	if dC != 2 {
		goto bG
	}
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ei = gm<<30 | gn
	if dB != 0 {
		goto bH
	}
	ej = ei
bI:
	f5 = m.Env.PyLong_FromLongLong(m, ej+1)
	a = m.M
	ae = f5
	goto g
bG:
	f6 = m.G27
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	ae = f9
	goto g
bH:
	ej = 0 - ei
	goto bI
bF:
	gc = m.Env.PyNumber_Add(m, e, ad)
	a = m.M
	ae = gc
	goto g
bD:
	dE = 0 - dD
	goto bE
a0:
	dR = 107542
	goto a1
aV:
	a2 = 0
	a3 = L
	a4 = N
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	goto m
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eL, b, b0, eM, bF, bG, b1, bH, b2, eN, eO, aa, eP, b3, eQ, b4 int32
	var aN, b5, eR, b6, eS, aO, b7, bI, af, b8, eT, b9, eU, ca, bJ, eV int32
	var cb, eW, ag, eX, cc, cd, eY, eZ, e0, ce, cf, aP, cg, ch, ci, aQ int32
	var cj, i, g, ck, cl, aR, e1, e2, r, e3, e4, cm, p, cn, e5, bK int32
	var e6, ah, co, cp, e7, e8, e9, cq, D, fa, cr, fb, cs, fc, fd, E int32
	var ai, ct, cu, fe, ff, bL, bM, cv, cw, cx, cy, cz, ab, aj, cA, cB int32
	var j, cC, cD, cE, cF, cG, cH, cI, fg, fh, cJ, bN, cK, cL, cM, cN int32
	var fi, fj, fk, fl, fm, fn, fo, fp, ak, Q, fq, bO, aS, cO, n, fr int32
	var fs, cP, cQ, cR, aT, ft, bP, aU, cS, c, cT, fu, bQ, fv, al, cU int32
	var cV, fw, fx, fy, cW, F, fz, cX, fA, cY, fB, fC, G, am, cZ, c0 int32
	var fD, fE, bR, bS, c1, c2, c3, c4, ac, an, c5, c6, c7, d, c8, c9 int32
	var da, db, dc, dd, fF, fG, e, de, df, fH, fI, bT, dg, fJ, fK, aV int32
	var fL, dh, fM, di, fN, fO, aW, dj, dk, dl, f, fP, dm, dn, fQ, fR int32
	var do, dp, dq, fS, fT, dr, fU, ds, fV, h, dt, fW, du, dv, dw, aX int32
	var fX, fY, dx, dy, fZ, f0, f1, f2, dz, R, f3, f4, k, dA, dB, dC int32
	var f5, dD, dE, dF, aY, f6, f7, dG, dH, f8, S, f9, ga, l, dI, dJ int32
	var T, ad, bU, dK, gb, dL, dM, dN, aZ, gc, gd, dO, ge, U, gf, gg int32
	var o, dP, dQ, gh, a0, dR, gi, gj, gk, dS, s, gl, a1, gm, gn, gp int32
	var dT, P, a2, gq, dU, gr, gs, dV, dW, dX, dY, gt, gu, gv, gw, gx int32
	var ao, ap, aq, ar, dZ, as, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, gy, gz, gA, bV, bW, bX, ec, bY, bZ, q, t, u, v, w int32
	var x, y, z, A, B, C, ed, ee, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, ef, eg, at, au, av, aw, ax, ay, az, aA, aB, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, eh, ei, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bm, bn, bo, bp, bq, br, bs, bt, ej, ek, bu, bv, bw, bx, by, bz int32
	var V, el, em, en, eo, ep, H, I, J, K, L, N, eq, aK, W, O int32
	var X, aL, Y, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, bA int32
	var bB, bC, eD, eE, ae, Z, eF, eG, bD, eH, eI, bE, eJ, eK, aM int32
	var gB int64
	var gC float64
	_, _ = eX, e0
	eL = m.G0
	b = eL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	b0 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eM
	gB = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gB
	if l3 == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF <= -1 {
		goto c
	}
	if bF == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 76759
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 29282
	eX = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aw
	}
	cc = ag + 7868
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 0 {
		goto ay
	}
	cd = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, ag+106922, b)
	a = m.M
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cg {
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ch
	if ch != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	ci = m.G1
	Fn3061(m, ci+76747, 287, ci+1860)
	a = m.M
	aM = 0
d:
	m.G0 = b + 80
	return aM
m:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cl + 1
aB:
	aR = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[40])))
	r = Fn3056(m, e2, aR, aR)
	a = m.M
	if r == aR {
		goto aC
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[41])))
	cm = 0
	p = Fn3056(m, e4, cm, cm)
	a = m.M
	if p != 0 {
		goto aD
	}
	eo = 300
aE:
	ep = 0
	H = eo
	I = i
	J = ep
	K = aR
	L = g
	N = ep
b:
	eq = m.G1
	Fn3061(m, eq+76747, H, eq+1860)
	a = m.M
	aK = I
	W = J
	O = 0
	X = K
	aL = L
	Y = N
n:
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto L
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if p == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto p
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ez {
		goto r
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eA
	if eA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if aL == 0 {
		ae = aK
		Z = O
		goto t
	}
	bA = aK
	bB = O
	bC = aL
aF:
	eD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eD {
		ae = bA
		Z = bB
		goto t
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eE
	if eE != 0 {
		ae = bA
		Z = bB
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ae = bA
	Z = bB
t:
	eF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bE == 0 {
		aM = Z
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eJ {
		aM = Z
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eK
	if eK != 0 {
		aM = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	aM = Z
	goto d
e:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	i = cj
	g = aQ
	goto m
aG:
	if aa == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto c
I:
	switch l2 {
	case 0:
		goto aH
	case 1:
		bI = 0
		goto N
	case 2:
		goto aI
	default:
		goto av
	}
J:
	eN = m.G1
	eO = Fn3150(m, l3, l1+l2<<2, b+32, b+24, l2, bF, eN+76759)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eO < 0 {
		goto aG
	}
	if aa != 0 {
		aN = aa
		goto aJ
	}
	eP = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < b3 {
		goto aK
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = b3 + 1
aK:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	aN = b4
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b5 != 0 {
		i = b5
		g = aN
		goto m
	}
	eR = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < b6 {
		aQ = aN
		goto e
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = b6 + 1
	aQ = aN
	goto e
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = b2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	goto J
au:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < b1 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = b1 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG
	goto K
O:
	eV = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < cb {
		aQ = bJ
		goto e
	}
	eW = m.G5
	*(*int32)(unsafe.Add(a, uint32(eW))) = cb + 1
	aQ = bJ
	goto e
aH:
	eT = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < b9 {
		goto aN
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = b9 + 1
aN:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	bJ = ca
	goto O
N:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	if bI != 0 {
		i = bI
		g = af
		goto m
	}
	bJ = af
	goto O
aI:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	bI = aO
	goto N
aw:
	cc = ag + 8549
	goto ax
ay:
	cd = 0
	goto az
P:
	eo = 302
	goto aE
f:
	if V == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	en = m.G1
	Fn3061(m, en+76747, bx, en+1860)
	a = m.M
	aK = bu
	W = bv
	O = 0
	X = bw
	aL = by
	Y = bz
	goto n
Q:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		bu = bm
		bv = bn
		bw = bo
		bx = bp
		by = bq
		bz = br
		V = bs
		goto f
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek
	if ek != 0 {
		bu = bm
		bv = bn
		bw = bo
		bx = bp
		by = bq
		bz = br
		V = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	bu = bm
	bv = bn
	bw = bo
	bx = bp
	by = bq
	bz = br
	V = bs
	goto f
g:
	if aJ == 0 {
		bu = aC
		bv = aD
		bw = aE
		bx = aF
		by = aG
		bz = aH
		V = aI
		goto f
	}
	bm = aC
	bn = aD
	bo = aE
	bp = aF
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eh {
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		aH = bj
		aI = bk
		aJ = bl
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ei
	if ei != 0 {
		aC = be
		aD = bf
		aE = bg
		aF = bh
		aG = bi
		aH = bj
		aI = bk
		aJ = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aC = be
	aD = bf
	aE = bg
	aF = bh
	aG = bi
	aH = bj
	aI = bk
	aJ = bl
	goto g
h:
	if at == 0 {
		aC = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		goto g
	}
	bd = at
	be = au
	bf = av
	bg = aw
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto R
S:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		aA = ba
		aB = bb
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eg
	if eg != 0 {
		at = a3
		au = a4
		av = a5
		aw = a6
		ax = a7
		ay = a8
		az = a9
		aA = ba
		aB = bb
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	at = a3
	au = a4
	av = a5
	aw = a6
	ax = a7
	ay = a8
	az = a9
	aA = ba
	aB = bb
	goto h
a:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto T
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if C == 0 {
		at = t
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		az = z
		aA = A
		aB = B
		goto h
	}
	a3 = t
	a4 = u
	a5 = v
	a6 = w
	a7 = x
	a8 = y
	a9 = z
	ba = A
	bb = B
	bc = C
	goto S
w:
	H = bY
	I = i
	J = bZ
	K = c
	L = g
	N = 0
	goto b
U:
	bY = 303
	bZ = cG
	goto w
i:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[45])))
	k = m.Env.PyObject_Format(m, R, f4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dA {
		goto V
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dB
	if dB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	if k != 0 {
		goto aQ
	}
	H = 311
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
aC:
	dz = m.G1
	Fn3061(m, dz+76747, 299, dz+1860)
	a = m.M
	bA = i
	bB = 0
	bC = g
	goto aF
aD:
	cn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[34])))
	bK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[42])))
	e6 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, e5, bK, e6)
	a = m.M
	if ah == 0 {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		D = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	D = ah
W:
	fa = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[42])))
	fb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if cs == 0 {
		goto aS
	}
	fc = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, D, cr)
	a = m.M
	E = fc
aT:
	if E != 0 {
		goto aU
	}
	ai = 0
	bd = D
	be = i
	bf = ai
	bg = ai
	bh = 302
	bi = g
	bj = ai
	bk = ai
	bl = ai
	goto R
aR:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto aV
	}
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cp, e8)
	a = m.M
	if e9 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	cq = Fn3064(m, bK)
	a = m.M
	if cq == 0 {
		goto P
	}
	D = cq
	goto W
aS:
	fd = m.Env.PyObject_GetAttr(m, D, cr)
	a = m.M
	E = fd
	goto aT
aU:
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	fe = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ff = m.G32
	if fe == ff {
		goto aW
	}
	cz = b + 36
	ab = 0
	aj = E
	cA = -2147483648
aX:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	j = Fn3059(m, aj, cz, cA)
	a = m.M
	if ab == cB {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	cG = 0
	if j != 0 {
		goto aY
	}
	cH = 0
	H = 302
	I = i
	J = cG
	K = cH
	L = g
	N = cH
	goto b
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cv {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cv + 1
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cw + 1
a0:
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	cz = b + 32
	ab = bM
	aj = bL
	cA = 1
	goto aX
aY:
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fg = m.G27
	fh = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[43])))
	if cI != fg {
		goto a1
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bN&1 == 0 {
		goto a2
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if cK <= 1073741823 {
		goto a3
	}
	n = j
y:
	fr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fs = m.G27
	if fr != fs {
		goto a4
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if cP <= 1073741823 {
		goto a5
	}
	c = n
z:
	cT = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[34])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[44])))
	fv = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fu, bQ, fv)
	a = m.M
	if al == 0 {
		goto a6
	}
	cU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cU {
		F = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cU + 1
	F = al
aa:
	fz = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[46])))
	fA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cY == 0 {
		goto a7
	}
	fB = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, F, cX)
	a = m.M
	G = fB
a8:
	if G != 0 {
		goto a9
	}
	am = 0
	a3 = am
	a4 = i
	a5 = am
	a6 = c
	a7 = 303
	a8 = g
	a9 = am
	ba = am
	bb = am
	bc = F
	goto S
ab:
	if 1073741823 < bO {
		n = aS
		goto y
	}
	cO = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		n = aS
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = aS
	goto y
j:
	if ak != 0 {
		goto ba
	}
	Q = 0
	q = j
	t = Q
	u = i
	v = Q
	w = Q
	x = 302
	y = g
	z = Q
	A = Q
	B = Q
	C = Q
	goto a
a1:
	fn = m.G25
	if cI != fn {
		goto bb
	}
	gC = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fo = m.Env.PyFloat_FromDouble(m, base.F64_mul(gC, float64(100)))
	a = m.M
	ak = fo
	goto j
a2:
	if bN&-8 != 8 {
		goto bc
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bN&2 != 0 {
		goto bd
	}
	cN = cM
be:
	fi = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cN)*100)
	a = m.M
	ak = fi
	goto j
a3:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	bO = cL
	aS = j
	goto ab
bc:
	fj = m.G27
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+48))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+8))
	fm = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, j, cJ)
	a = m.M
	ak = fm
	goto j
bd:
	cN = 0 - cM
	goto be
bb:
	fp = m.Env.PyNumber_Multiply(m, j, cJ)
	a = m.M
	ak = fp
	goto j
ba:
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = fq
	aS = ak
	goto ab
ac:
	if 1073741823 < bP {
		c = aU
		goto z
	}
	cS = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		c = aU
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = aU
	goto z
a4:
	cR = m.Env.PyNumber_Long(m, n)
	a = m.M
	if cR != 0 {
		goto bf
	}
	aT = 0
	bm = i
	bn = aT
	bo = aT
	bp = 302
	bq = g
	br = aT
	bs = aT
	bt = n
	goto Q
a5:
	cQ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	bP = cQ
	aU = n
	goto ac
bf:
	ft = *(*int32)(unsafe.Add(a, uint32(n)))
	bP = ft
	aU = cR
	goto ac
a6:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bg
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cV, fx)
	a = m.M
	if fy == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cW = Fn3064(m, bQ)
	a = m.M
	if cW == 0 {
		goto U
	}
	F = cW
	goto aa
a7:
	fC = m.Env.PyObject_GetAttr(m, F, cX)
	a = m.M
	G = fC
	goto a8
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto ad
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	fD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fE = m.G32
	if fD == fE {
		goto bh
	}
	ac = 0
	an = G
	c5 = b + 36
	c6 = -2147483648
bi:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	d = Fn3059(m, an, c5, c6)
	a = m.M
	if ac == c7 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto ae
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	if d != 0 {
		goto bj
	}
	bY = 303
	bZ = 0
	goto w
bh:
	bR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c1 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c1 + 1
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
bl:
	c3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	ac = bS
	an = bR
	c5 = b + 32
	c6 = 1
	goto bi
bj:
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dc + 1
bm:
	dd = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	e = m.Env.PyObject_VectorcallMethod(m, fG, b+32, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	if e == 0 {
		bY = 304
		bZ = d
		goto w
	}
	fH = m.G5
	if g != fH {
		goto bn
	}
	fI = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[36])))
	dg = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dg {
		aV = bT
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dg + 1
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[36])))
	aV = fK
bo:
	fL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < dh {
		f = aV
		goto k
	}
	fM = m.G5
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = di
	if di == 0 {
		dl = aV
		goto ah
	}
	f = aV
k:
	fP = m.G5
	if i != fP {
		h = i
		goto ai
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dm + 1
bp:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	do = m.Env.PyObject_VectorcallMethod(m, fR, b+32, int32(-2147483647), dn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	fS = m.G5
	if do != 0 {
		goto bq
	}
	H = 310
	I = fS
	J = d
	K = c
	L = f
	N = e
	goto b
ah:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = dl
	goto k
bn:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[50])))
	aW = m.Env.PyNumber_Add(m, fO, g)
	a = m.M
	if aW == 0 {
		H = 308
		I = i
		J = d
		K = c
		L = g
		N = e
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		f = aW
		goto k
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		f = aW
		goto k
	}
	dl = aW
	goto ah
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+87)))
	if fW&1 == 0 {
		goto br
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		R = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	R = c
	goto i
bq:
	fT = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < dr {
		goto ak
	}
	fU = m.G5
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = ds
	if ds != 0 {
		goto ak
	}
	fV = m.G5
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ak:
	h = do
	goto ai
br:
	dv = *(*int32)(unsafe.Add(a, uint32(dt)+48))
	if dv == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+64))
	if dw == 0 {
		goto B
	}
	aX = m.T0[dw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aX == 0 {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fY = m.G27
	if fX == fY {
		R = aX
		goto i
	}
	dx = Fn3189(m, aX)
	a = m.M
	if dx != 0 {
		R = dx
		goto i
	}
	H = 311
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
B:
	dy = 311
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ != 0 {
		H = dy
		I = h
		J = d
		K = c
		L = f
		N = e
		goto b
	}
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+77750)
	a = m.M
	H = dy
	I = h
	J = d
	K = c
	L = f
	N = e
	goto b
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if f5&1 == 0 {
		goto bs
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		S = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dD + 1
	S = d
C:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[45])))
	l = m.Env.PyObject_Format(m, S, ga)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	T = 311
	ad = 0
	if l != 0 {
		goto bt
	}
	bU = 0
	q = k
	t = bU
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = bU
	C = bU
	goto a
D:
	ec = 0
	q = k
	t = bV
	u = h
	v = d
	w = c
	x = bW
	y = f
	z = e
	A = ec
	B = ec
	C = bX
	goto a
am:
	gy = m.G1
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.Env.PyErr_SetString(m, gA, gy+77750)
	a = m.M
	bV = eb
	bW = 311
	bX = 0
	goto D
bs:
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	if dE == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+64))
	if dF == 0 {
		goto E
	}
	aY = m.T0[dF].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY == 0 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	f7 = m.G27
	if f6 == f7 {
		S = aY
		goto C
	}
	dG = Fn3189(m, aY)
	a = m.M
	if dG != 0 {
		S = dG
		goto C
	}
	dH = 0
	bV = dH
	bW = 311
	bX = dH
	goto D
E:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		eb = 0
		goto am
	}
	bV = 0
	bW = 311
	bX = 0
	goto D
bt:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+87)))
	if gb&1 == 0 {
		goto bu
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		U = e
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dL + 1
	U = e
F:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[45])))
	o = m.Env.PyObject_Format(m, U, gg)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	if o == 0 {
		goto G
	}
	gh = m.G1
	a0 = m.Env.PyObject_Str(m, f)
	a = m.M
	if a0 == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = 0
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
	gj = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	gk = m.G33
	if gj == gk {
		s = a0
		goto ao
	}
	dS = Fn3161(m, a0, gi)
	a = m.M
	if dS != 0 {
		s = dS
		goto ao
	}
	q = k
	t = l
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = o
	C = 0
	goto a
G:
	dR = 0
	q = k
	t = l
	u = h
	v = d
	w = c
	x = T
	y = f
	z = e
	A = ad
	B = dR
	C = dR
	goto a
bu:
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	if dM == 0 {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+64))
	if dN == 0 {
		goto H
	}
	aZ = m.T0[dN].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aZ == 0 {
		goto H
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gd = m.G27
	if gc == gd {
		U = aZ
		goto F
	}
	dO = Fn3189(m, aZ)
	a = m.M
	if dO != 0 {
		U = dO
		goto F
	}
	goto G
H:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		eb = l
		goto am
	}
	goto G
ao:
	gl = m.G1
	a1 = m.Env.PyObject_Str(m, h)
	a = m.M
	if a1 == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = s
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	gp = m.G33
	if gn == gp {
		P = a1
		goto bv
	}
	dT = Fn3161(m, a1, gm)
	a = m.M
	if dT == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = ad
		B = o
		C = s
		goto a
	}
	P = dT
bv:
	a2 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq
	dU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dU
	gr = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	dV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	dW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	dX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	dY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ao = 25
	ap = 31
	aq = 2
	ar = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	as = Fn3162(m, b+32, 10, gt+gu+gv+gw+gx+5, dW<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dW)>>(uint(aq)%32))&ar|(dV<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dV)>>(uint(aq)%32))&ar)|(dX<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dX)>>(uint(aq)%32))&ar)|(dY<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dY)>>(uint(aq)%32))&ar)|(dZ<<(uint(ao)%32)>>(uint(ap)%32)+int32(uint32(dZ)>>(uint(aq)%32))&ar))
	a = m.M
	if as == 0 {
		q = k
		t = l
		u = h
		v = d
		w = c
		x = T
		y = f
		z = e
		A = P
		B = o
		C = s
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aq:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ar
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ea {
		aK = h
		W = d
		O = as
		X = c
		aL = f
		Y = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ea + 1
	aK = h
	W = d
	O = as
	X = c
	aL = f
	Y = e
	goto n
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, dg, b, aE, aF, dh, di, dj, aT, dk, aU, dl, aV, S, aW, dm int32
	var aX, dn, aY, B, d, do, X, aG, aZ, dp, dq, dr, ds, dt, Y, a0 int32
	var a1, aH, du, dv, dw, dx, a2, dy, a3, dz, dA, dB, dC, dD, a4, a5 int32
	var dE, al, dF, dG, dH, a6, dI, a7, dJ, aI, dK, Z, a8, a9, dL, dM int32
	var dN, dO, dP, ba, w, dQ, dR, aJ, aK, bb, bc, bd, be, aa, T, bf int32
	var bg, bh, t, bi, bj, bk, bl, dS, dT, dU, dV, dW, bm, bn, dX, bo int32
	var bp, bq, br, bs, bt, bu, dY, aL, bv, dZ, d0, bw, d1, d2, am, aM int32
	var d3, bx, d4, c, d5, d6, by, d7, bz, d8, d9, o, ea, ab, eb, ac int32
	var ec, ed, aN, ee, ef, eg, bA, eh, x, ei, ej, ek, el, em, aO, bB int32
	var bC, en, eo, ad, bD, bE, ep, an, eq, bF, er, es, k, et, bG, eu int32
	var ev, ew, ex, bH, ey, ez, bI, eA, eB, l, eC, bJ, eD, eE, eF, eG int32
	var bK, eH, bL, E, bM, eI, bN, eJ, bO, eK, eL, y, eM, ae, bP, bQ int32
	var bR, bS, F, bT, eN, bU, eO, bV, eP, eQ, z, eR, af, ag, p, eS int32
	var bW, eT, bX, eU, e, eV, eW, eX, eY, bY, bZ, b0, b1, eZ, b2, e0 int32
	var b3, e1, e2, u, ah, G, s, b4, b5, b6, b7, b8, e3, e4, e5, e6 int32
	var q, ao, b9, ca, cb, e7, e8, j, cc, aP, cd, ce, cf, e9, fa, cg int32
	var fb, ch, fc, ci, fd, fe, A, ff, cj, fg, ck, fh, fi, n, cl, cm int32
	var fj, fk, fl, fm, cn, co, cp, cq, cr, H, cs, ct, cu, fn, fo, C int32
	var cv, cw, fp, cx, fq, cy, fr, fs, v, cz, cA, ft, cB, fu, cC, fv int32
	var fw, cD, fx, fy, fz, fA, cE, D, cF, cG, ai, aQ, r, fB, fC, fD int32
	var ap, cH, cI, cJ, cK, I, J, K, L, cL, cM, N, O, P, Q, R int32
	var cN, cO, aq, ar, as, at, au, aR, f, g, h, i, cP, U, V, W int32
	var aj, cQ, cR, cS, cT, cU, cV, av, cW, cX, aw, cY, cZ, ax, c0, c1 int32
	var ay, c2, c3, az, c4, c5, aA, c6, c7, aB, c8, c9, aC, da, db, aD int32
	var dc, dd, de, ak int32
	var df, fE, fF, fG int64
	_, _, _ = dt, dx, dH
	aS = 0
	dg = m.G0
	b = dg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	aE = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == aS {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto d
	}
	if aF == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	dh = m.G1
	di = Fn3650(m, l3, l1+l2<<2, b+64, b+96, 0, aF, dh+76498)
	a = m.M
	if -1 < di {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Y = dj
an:
	if Y == 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a0 {
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1
	if a1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		goto p
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c9
	if c9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		goto q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	de = m.G1
	Fn3552(m, de+76479, 281, de+3459)
	a = m.M
	ak = 0
h:
	m.G0 = b + 128
	return ak
s:
	if V == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto t
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if U == 0 {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cS {
		goto u
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cT
	if cT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	cU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cU {
		goto E
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cY {
		goto w
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cZ
	if cZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		ak = W
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c4 {
		ak = W
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c5
	if c5 != 0 {
		ak = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ak = W
	goto h
a:
	cP = m.G1
	Fn3552(m, cP+76479, i, cP+3459)
	a = m.M
	U = f
	V = g
	W = 0
	aj = h
	goto s
F:
	dI = m.G5
	if a6 != 0 {
		c = dI
		goto i
	}
	a7 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[59])))
	aI = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[60])))
	dK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aI, dK)
	a = m.M
	if Z == 0 {
		goto ao
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		w = Z
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
	w = Z
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dR = m.G32
	if dQ == dR {
		goto ap
	}
	aa = w
	T = 0
	bf = b + 68
	bg = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bh = 0
	t = Fn3548(m, aa, bf, bg, bh)
	a = m.M
	if T == bh {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	dS = m.G5
	if t == 0 {
		aR = dS
		goto A
	}
	dT = m.G26
	if t == dT {
		goto I
	}
	dU = m.G14
	if t == dU {
		goto I
	}
	dV = m.G5
	if t != dV {
		goto ar
	}
I:
	dW = m.G26
	bo = base.B2i32(t == dW)
as:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if bo == 0 {
		goto at
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		c = br
		goto i
	}
	bt = m.G5
	bu = bs + 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	am = bt
	aM = bu
au:
	if 1073741823 < aM {
		c = am
		goto i
	}
	d3 = m.G5
	bx = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = bx
	if bx != 0 {
		c = am
		goto i
	}
	d4 = m.G5
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	c = am
i:
	d5 = m.G5
	if B != d5 {
		e = B
		goto K
	}
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[61])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto av
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, by)
	a = m.M
	o = d8
aw:
	ea = m.G5
	ab = 0
	if o != 0 {
		goto ax
	}
	f = ab
	g = c
	h = ea
	i = 297
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 76498
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 29282
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, al+106922, b+16)
	a = m.M
	goto d
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
az:
	dy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < a3 {
		goto aA
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = a3 + 1
aA:
	dA = m.G26
	if S == dA {
		goto L
	}
	dB = m.G14
	if S == dB {
		goto L
	}
	dC = m.G5
	if S != dC {
		goto aB
	}
L:
	dD = m.G26
	a6 = base.B2i32(S == dD)
	goto F
C:
	if l2 != 0 {
		goto D
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 76498
	du = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, aH+97034, b)
	a = m.M
	goto d
am:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT != 0 {
		S = aT
		goto aC
	}
	dk = m.G26
	aU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aU {
		goto aD
	}
	dl = m.G26
	*(*int32)(unsafe.Add(a, uint32(dl))) = aU + 1
aD:
	aV = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	S = aV
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW != 0 {
		B = aW
		goto aE
	}
	dm = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aX {
		goto aF
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aX + 1
aF:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	B = aY
aE:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d != 0 {
		goto aG
	}
	aG = b + 64
M:
	aZ = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aG)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 76498
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, aZ+97034, b+48)
	a = m.M
	Y = d
	goto an
aG:
	do = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if do == 0 {
		aG = b + 64 | 4
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		goto ay
	}
	aG = b + 64 | 8
	goto M
aB:
	a4 = 0
	a5 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dE = m.G5
	if a4 <= a5 {
		a6 = a5
		goto F
	}
	f = a4
	g = dE
	h = B
	i = 292
	goto a
A:
	f = 0
	g = aR
	h = B
	i = 293
	goto a
j:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	f = aq
	g = ar
	h = at
	i = au
	goto a
e:
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		f = N
		g = O
		h = Q
		i = R
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cO
	if cO != 0 {
		f = N
		g = O
		h = Q
		i = R
		goto a
	}
	aq = N
	ar = O
	as = P
	at = Q
	au = R
	goto j
ao:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aH
	}
	dL = m.G20
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.G5
	dO = m.Env.PyErr_GivenExceptionMatches(m, a9, dM)
	a = m.M
	if dO == 0 {
		aR = dN
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	dP = m.G5
	ba = Fn3555(m, aI)
	a = m.M
	if ba == 0 {
		aR = dP
		goto A
	}
	w = ba
	goto G
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb + 1
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	aa = aJ
	T = aK
	bf = b + 64
	bg = 2
	goto aq
ar:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	dX = m.G5
	if bm <= bn {
		bo = bn
		goto as
	}
	N = bm
	O = dX
	P = t
	Q = B
	R = 293
	goto e
at:
	dY = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[62])))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		bw = aL
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[62])))
	bw = d0
aK:
	d1 = m.G5
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	am = bw
	aM = d2
	goto au
f:
	cL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cL {
		f = I
		g = c
		h = K
		i = L
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	if cM == 0 {
		aq = I
		ar = c
		as = J
		at = K
		au = L
		goto j
	}
	f = I
	g = c
	h = K
	i = L
	goto a
K:
	eV = m.G26
	if c == eV {
		goto O
	}
	eW = m.G14
	if c == eW {
		goto O
	}
	eX = m.G5
	if c != eX {
		goto aL
	}
O:
	eY = m.G26
	b0 = base.B2i32(c == eY)
aM:
	if b0 == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		G = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	G = c
g:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if s != 0 {
		goto aO
	}
	I = 0
	J = G
	K = e
	L = 302
	goto f
av:
	d9 = m.Env.PyObject_GetAttr(m, d, by)
	a = m.M
	o = d9
	goto aw
ax:
	eb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[62])))
	ec = m.G5
	if ac != ec {
		goto aP
	}
	ed = m.G5
	if o != ed {
		goto k
	}
	ad = 1
l:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if ad == 0 {
		goto aQ
	}
	eq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63])))
	if an == 0 {
		goto aR
	}
	er = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, bF)
	a = m.M
	k = er
aS:
	et = m.G5
	bG = 296
	if k == 0 {
		f = ab
		g = c
		h = et
		i = bG
		goto a
	}
	eu = m.G26
	if k == eu {
		goto Q
	}
	ev = m.G14
	if k == ev {
		goto Q
	}
	ew = m.G5
	if k != ew {
		goto aT
	}
Q:
	ex = m.G26
	bS = base.B2i32(k == ex)
aU:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS != 0 {
		goto aV
	}
	if 1073741823 < F {
		goto R
	}
	bT = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	eN = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[64])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bV == 0 {
		goto aW
	}
	eP = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	z = eP
aX:
	eR = m.G5
	if z == 0 {
		f = ab
		g = c
		h = eR
		i = bG
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
	if af == 1073741823 {
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	if af == 0 {
		ag = z
		goto m
	}
	p = z
b:
	eS = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bW {
		goto S
	}
	eT = m.G5
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = bX
	if bX != 0 {
		goto S
	}
	eU = m.G5
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
S:
	e = p
	goto K
aY:
	eo = m.Env.PyUnicode_Equal(m, o, ac)
	a = m.M
	ad = base.B2i32(eo != 0)
	goto l
k:
	bA = 297
	eh = m.G5
	x = m.Env.PyObject_RichCompare(m, o, ac, int32(2))
	a = m.M
	if x != 0 {
		goto aZ
	}
	N = 0
	O = c
	P = o
	Q = eh
	R = bA
	goto e
aP:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ee = m.G25
	if aN == ee {
		goto k
	}
	ef = m.G27
	if aN != ef {
		goto a0
	}
	if o != ac {
		goto k
	}
	ad = 1
	goto l
a0:
	eg = m.G33
	if aN != eg {
		goto k
	}
	if o != ac {
		goto aY
	}
	ad = 1
	goto l
aZ:
	ei = m.G26
	if x == ei {
		goto T
	}
	ej = m.G14
	if x == ej {
		goto T
	}
	ek = m.G5
	if x != ek {
		goto a1
	}
T:
	el = m.G26
	aO = base.B2i32(x == el)
a2:
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bB {
		goto U
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bC
	if bC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	en = m.G5
	if 0 <= aO {
		ad = aO
		goto l
	}
	N = 0
	O = c
	P = o
	Q = en
	R = bA
	goto e
a1:
	em = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aO = em
	goto a2
m:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	p = ag
	goto b
V:
	I = 0
	J = bP
	K = bQ
	L = bR
	goto f
aQ:
	ez = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[65])))
	if an == 0 {
		goto a3
	}
	eA = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	l = eA
a4:
	eC = m.G5
	bJ = 298
	if l == 0 {
		f = ab
		g = c
		h = eC
		i = bJ
		goto a
	}
	eD = m.G26
	if l == eD {
		goto W
	}
	eE = m.G14
	if l == eE {
		goto W
	}
	eF = m.G5
	if l != eF {
		goto a5
	}
W:
	eG = m.G26
	bL = base.B2i32(l == eG)
a6:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if bL != 0 {
		goto a7
	}
	if 1073741823 < E {
		goto X
	}
	bM = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eI = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[64])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bO == 0 {
		goto a8
	}
	eK = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	y = eK
a9:
	eM = m.G5
	if y == 0 {
		f = ab
		g = c
		h = eM
		i = bJ
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ae {
		p = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae + 1
	if ae == 1073741823 {
		p = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae == 0 {
		ag = y
		goto m
	}
	p = y
	goto b
aR:
	es = m.Env.PyObject_GetAttr(m, d, bF)
	a = m.M
	k = es
	goto aS
aT:
	bH = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ey = m.G5
	if 0 <= bH {
		bS = bH
		goto aU
	}
	bP = k
	bQ = ey
	bR = 296
	goto V
a3:
	eB = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	l = eB
	goto a4
a5:
	bK = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	eH = m.G5
	if 0 <= bK {
		bL = bK
		goto a6
	}
	bP = l
	bQ = eH
	bR = 298
	goto V
a7:
	if 1073741823 < E {
		p = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	if E == 1073741823 {
		p = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		p = l
		goto b
	}
	ag = l
	goto m
a8:
	eL = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	y = eL
	goto a9
aV:
	if 1073741823 < F {
		p = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	if F == 1073741823 {
		p = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		p = k
		goto b
	}
	ag = k
	goto m
aW:
	eQ = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	z = eQ
	goto aX
aL:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto aM
	}
	f = bY
	g = c
	h = e
	i = 302
	goto a
Y:
	f = 0
	g = c
	h = e
	i = 302
	goto a
aN:
	eZ = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[61])))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if b3 == 0 {
		goto ba
	}
	e1 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, b2)
	a = m.M
	u = e1
bb:
	if u == 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		G = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	if ah == 1073741823 {
		G = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		G = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	G = u
	goto g
ba:
	e2 = m.Env.PyObject_GetAttr(m, d, b2)
	a = m.M
	u = e2
	goto bb
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+52))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if b7 == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto Z
	}
	e3 = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, X, s)
	a = m.M
	q = e3
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if q == 0 {
		goto bd
	}
	if 1073741823 < ao {
		goto ab
	}
	b9 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b9
	if b9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ca + 1
be:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	j = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), cb)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto B
	}
	aP = cc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		ce = aP
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd
bf:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if j != 0 {
		goto bg
	}
	f = 0
	g = c
	h = e
	i = 302
	goto a
Z:
	if b6 == 0 {
		goto bh
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if e4 != 0 {
		e5 = Fn3560(m, X, s)
		a = m.M
		q = e5
		goto aa
	}
bh:
	e6 = Fn3561(m, X, s)
	a = m.M
	q = e6
	goto aa
bi:
	if ap <= 1073741823 {
		goto bj
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
n:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if cI <= 1073741823 {
		goto bk
	}
	U = j
	V = c
	W = j
	aj = e
	goto s
ac:
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if cr != 0 {
		goto bl
	}
	if 1073741823 < H {
		goto ad
	}
	cs = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ct + 1
bm:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, fo, b+64, int32(-2147483647), cu)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if C != 0 {
		goto bn
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
bd:
	if 1073741823 < ao {
		goto Y
	}
	co = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	cp = 0
	cq = 302
	if co != 0 {
		f = cp
		g = c
		h = e
		i = cq
		goto a
	}
	aq = cp
	ar = c
	as = s
	at = e
	au = cq
	goto j
bg:
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	cg = m.Env.PySequence_Contains(m, j, fa)
	a = m.M
	if !(0 <= cg) {
		f = j
		g = c
		h = e
		i = 303
		goto a
	}
	if cg != 0 {
		goto n
	}
	fb = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[69])))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if ci == 0 {
		goto bo
	}
	fd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, d, ch)
	a = m.M
	A = fd
bp:
	if A != 0 {
		goto bq
	}
	f = j
	g = c
	h = e
	i = 306
	goto a
bo:
	fe = m.Env.PyObject_GetAttr(m, d, ch)
	a = m.M
	A = fe
	goto bp
bq:
	ff = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[67])))
	fg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ck == 0 {
		goto br
	}
	fh = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, A, cj)
	a = m.M
	n = fh
bs:
	if n != 0 {
		goto bt
	}
	I = j
	J = A
	K = e
	L = 306
	goto f
br:
	fi = m.Env.PyObject_GetAttr(m, A, cj)
	a = m.M
	n = fi
	goto bs
bt:
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	fj = m.G26
	if n == fj {
		goto ag
	}
	fk = m.G14
	if n == fk {
		goto ag
	}
	fl = m.G5
	if n != fl {
		goto bu
	}
ag:
	fm = m.G26
	cr = base.B2i32(n == fm)
	goto ac
bu:
	cn = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cn {
		cr = cn
		goto ac
	}
	N = j
	O = c
	P = n
	Q = e
	R = 306
	goto e
c:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[67])))
	fD = m.Env.PyObject_SetItem(m, j, fC, r)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if fD < 0 {
		goto bi
	}
	if 1073741823 < ap {
		goto n
	}
	cH = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto n
ah:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	r = aQ
	goto c
bn:
	fp = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[70])))
	fq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cy == 0 {
		goto bv
	}
	fr = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, C, cx)
	a = m.M
	v = fr
bw:
	if v != 0 {
		goto bx
	}
	N = j
	O = c
	P = C
	Q = e
	R = 306
	goto e
bl:
	if 1073741823 < H {
		r = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	if H == 1073741823 {
		r = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H == 0 {
		aQ = n
		goto ah
	}
	r = n
	goto c
bv:
	fs = m.Env.PyObject_GetAttr(m, C, cx)
	a = m.M
	v = fs
	goto bw
bx:
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto ai
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	ft = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[71])))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fu)+64))
	if cC == 0 {
		goto by
	}
	fv = m.G1
	fw = m.Env.Py_EnterRecursiveCall(m, fv+14230)
	a = m.M
	if fw != 0 {
		goto aj
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, v, cB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		D = cD
		goto ak
	}
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto aj
	}
	fy = m.G1
	fz = m.G24
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+53211)
	a = m.M
aj:
	I = j
	J = v
	K = e
	L = 306
	goto f
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		r = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
	if ai == 1073741823 {
		r = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	if ai != 0 {
		r = D
		goto c
	}
	aQ = D
	goto ah
by:
	cE = m.Env.PyObject_Call(m, v, cB, int32(0))
	a = m.M
	if cE != 0 {
		D = cE
		goto ak
	}
	I = j
	J = v
	K = e
	L = 306
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(j))) = cI + 1
	U = j
	V = c
	W = j
	aj = e
	goto s
bj:
	cJ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	cK = 306
	if cJ == 0 {
		aq = j
		ar = c
		as = r
		at = e
		au = cK
		goto j
	}
	f = j
	g = c
	h = e
	i = cK
	goto a
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cc, b, cd, c, s, t, at, u, au, ce, cf, cg, v, av, ch int32
	var w, aw, ci, cj, ax, ck, cl, cm, x, ay, cn, y, az, co, z, aA int32
	var cp, A, aB, cq, B, aC, cr, C, aD, cs, ct, aE, cu, cv, cw, cx int32
	var aF, cy, cz, cA, cB, aG, cC, cD, cE, cF, aH, cG, cH, cI, cJ, aI int32
	var cK, cL, cM, cN, aJ, cO, cP, cQ, cR, aK, cS, cT, cU, cV, aL, cW int32
	var cX, cY, D, aM, cZ, E, aN, c0, F, aO, c1, G, aP, c2, H, aQ int32
	var c3, I, aR, c4, J, aS, c5, K, aT, c6, L, aU, c7, N, aV, c8 int32
	var O, aW, c9, da, aX, db, dc, dd, P, aY, de, df, aZ, dg, dh, a0 int32
	var h, a1, Q, di, i, dj, dk, dl, j, a2, a3, R, a4, dm, a5, S int32
	var a6, dn, T, a7, do, dp, a8, dq, dr, ds, U, a9, dt, V, ba, du int32
	var W, bb, dv, X, bc, dw, Y, bd, dx, Z, be, dy, dz, bf, dA, dB int32
	var dC, dD, bg, dE, dF, dG, dH, bh, dI, dJ, dK, dL, bi, dM, dN, dO int32
	var dP, bj, dQ, dR, dS, dT, bk, dU, dV, dW, dX, bl, dY, dZ, d0, d1 int32
	var bm, d2, d3, d4, aa, bn, d5, ab, bo, d6, ac, bp, d7, ad, bq, d8 int32
	var ae, br, d9, af, bs, ea, ag, bt, eb, ah, bu, ec, ai, bv, ed, aj int32
	var bw, ee, ak, bx, ef, eg, by, eh, ei, ej, al, bz, ek, el, bA, em int32
	var en, bB, k, bC, l, e, eo, ep, eq, g, er, bD, bE, bF, es, et int32
	var eu, am, n, bG, bH, bI, bJ, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, bK, bL, bM, o, an, e1, e2, e3, bN int32
	var bO, e4, e5, d, bP, bQ, ao, bR, ap, e6, f, bS, e7, e8, p, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aq, b4, b5, b6, b7, ar int32
	var as, q, b8, b9, ca, cb int32
	_, _, _ = dl, er, eu
	r = 0
	cc = m.G0
	b = cc - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(132))
	cd = m.G1
	base.MemoryCopy(m, b+64, cd+799168, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87399
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bD = g + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 1 {
		goto u
	}
	bE = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if l2 < 1 {
		goto w
	}
	bF = g + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, g+106922, b)
	a = m.M
c:
	am = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+am)))
	if n == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bI = am + 4
	if bI != 132 {
		am = bI
		goto y
	}
	bJ = m.G1
	Fn5981(m, bJ+83197, 236, bJ+1665)
	a = m.M
	cb = 0
z:
	m.G0 = b + 352
	return cb
e:
	as = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+as)))
	if q == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ca = as + 4
	if ca != 132 {
		as = ca
		goto A
	}
	cb = ar
	goto z
a:
	b7 = m.G1
	Fn5981(m, b7+83197, 285, b7+1665)
	a = m.M
	ar = 0
	goto e
B:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bL = b + 68
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[72])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[73])))
	if an != e1 {
		goto D
	}
	bN = 24
E:
	bO = *(*int32)(unsafe.Add(a, uint32(o+bN)))
	if bO == 0 {
		goto j
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bL, -2147483646, 0)
	a = m.M
	d = e4
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = ao
		goto G
	}
	bR = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	ap = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[74])))
	if f == 0 {
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
I:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
	p = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		ar = b1
		goto e
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	ar = b3
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	eo = m.G1
	ep = m.G6
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+53058)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a3 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ce = m.G1
	cf = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ce+87399)
	a = m.M
	if cf < 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ci != 0 {
		goto O
	}
	cj = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ax {
		goto P
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax + 1
P:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cl
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cm != 0 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto ac
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto ad
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
ad:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cw != 0 {
		goto ae
	}
	cx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aF {
		goto af
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aF + 1
af:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cA != 0 {
		goto ag
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto ah
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
ah:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cD
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ai
	}
	cF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto aj
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
aj:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto ak
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto al
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
al:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto am
	}
	cN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aJ {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ + 1
an:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cQ != 0 {
		goto ao
	}
	cR = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aK {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aK + 1
ap:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cT
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cU != 0 {
		goto aq
	}
	cV = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aL {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL + 1
ar:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cX
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto as
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
as:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cZ != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c0 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c1 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c2 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c3 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c4 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c5 != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c6 != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if c7 != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c9 != 0 {
		goto aO
	}
	da = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aX {
		goto aP
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aX + 1
aP:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dc
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dd != 0 {
		goto aQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = P
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if de != 0 {
		goto aS
	}
	df = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aT
	}
	dg = m.G26
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aT:
	dh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dh
aS:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a0 != 0 {
		Q = a0
		goto aU
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	Q = h
aU:
	if l2 != 0 {
		l = Q
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if di != 0 {
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107542
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, i+106922, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		a5 = a3
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a4 + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a5 = dm
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R
	if a5 != 0 {
		goto aZ
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
aZ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dn != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
a1:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto a3
	}
	dp = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a8 {
		goto a4
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a8 + 1
a4:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
a3:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto a5
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dt != 0 {
		goto a7
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = V
a7:
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if du != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = W
a9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dv != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dw != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Y
bd:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dx != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dy != 0 {
		goto bh
	}
	dz = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bf {
		goto bi
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf + 1
bi:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
bh:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dC != 0 {
		goto bj
	}
	dD = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bg {
		goto bk
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg + 1
bk:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dF
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bh {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bh + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bi {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bi + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bj {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bj + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bk {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bk + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bl {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bm {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d4 != 0 {
		goto bx
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aa
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d5 != 0 {
		goto bz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bo {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ab
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d6 != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ac
bB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if d7 != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d8 != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ae
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d9 != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ea != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if eb != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ah
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ec != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai
bN:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ed != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aj
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ee != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ak
bR:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ef != 0 {
		goto bT
	}
	eg = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < by {
		goto bU
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = by + 1
bU:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ei
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej != 0 {
		goto bV
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = al
bV:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ek != 0 {
		goto bX
	}
	el = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bA {
		goto bY
	}
	em = m.G26
	*(*int32)(unsafe.Add(a, uint32(em))) = bA + 1
bY:
	en = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
bX:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bB != 0 {
		l = bB
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a3 = j
	goto p
s:
	bD = g + 8549
	goto t
u:
	bE = 1
	goto v
w:
	bF = g + 107542
	goto x
j:
	e5 = m.Env.PyObject_VectorcallDict(m, o, bL, int32(-2147483646), int32(0))
	a = m.M
	d = e5
	goto F
D:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if e2&8 == 0 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = e3
	goto E
H:
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		b5 = aq
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4
b1:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, cc, b, cd, c, s, t, at, u, au, ce, cf, cg, v, av, ch int32
	var w, aw, ci, cj, ax, ck, cl, cm, x, ay, cn, y, az, co, z, aA int32
	var cp, A, aB, cq, B, aC, cr, C, aD, cs, ct, aE, cu, cv, cw, cx int32
	var aF, cy, cz, cA, cB, aG, cC, cD, cE, cF, aH, cG, cH, cI, cJ, aI int32
	var cK, cL, cM, cN, aJ, cO, cP, cQ, cR, aK, cS, cT, cU, cV, aL, cW int32
	var cX, cY, D, aM, cZ, E, aN, c0, F, aO, c1, G, aP, c2, H, aQ int32
	var c3, I, aR, c4, J, aS, c5, K, aT, c6, L, aU, c7, N, aV, c8 int32
	var O, aW, c9, da, aX, db, dc, dd, P, aY, de, df, aZ, dg, dh, a0 int32
	var h, a1, Q, di, i, dj, dk, dl, j, a2, a3, R, a4, dm, a5, S int32
	var a6, dn, T, a7, do, dp, a8, dq, dr, ds, U, a9, dt, V, ba, du int32
	var W, bb, dv, X, bc, dw, Y, bd, dx, Z, be, dy, dz, bf, dA, dB int32
	var dC, dD, bg, dE, dF, dG, dH, bh, dI, dJ, dK, dL, bi, dM, dN, dO int32
	var dP, bj, dQ, dR, dS, dT, bk, dU, dV, dW, dX, bl, dY, dZ, d0, d1 int32
	var bm, d2, d3, d4, aa, bn, d5, ab, bo, d6, ac, bp, d7, ad, bq, d8 int32
	var ae, br, d9, af, bs, ea, ag, bt, eb, ah, bu, ec, ai, bv, ed, aj int32
	var bw, ee, ak, bx, ef, eg, by, eh, ei, ej, al, bz, ek, el, bA, em int32
	var en, bB, k, bC, l, e, eo, ep, eq, g, er, bD, bE, bF, es, et int32
	var eu, am, n, bG, bH, bI, bJ, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, bK, bL, bM, o, an, e1, e2, e3, bN int32
	var bO, e4, e5, d, bP, bQ, ao, bR, ap, e6, f, bS, e7, e8, p, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aq, b4, b5, b6, b7, ar int32
	var as, q, b8, b9, ca, cb int32
	_, _, _ = dl, er, eu
	r = 0
	cc = m.G0
	b = cc - 352
	m.G0 = b
	base.MemoryFill(m, b+208, r, int32(132))
	cd = m.G1
	base.MemoryCopy(m, b+64, cd+799168, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == r {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87399
	er = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	bD = g + 7868
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 1 {
		goto u
	}
	bE = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if l2 < 1 {
		goto w
	}
	bF = g + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, g+106922, b)
	a = m.M
c:
	am = 0
y:
	n = *(*int32)(unsafe.Add(a, uint32(b+208+am)))
	if n == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	bI = am + 4
	if bI != 132 {
		am = bI
		goto y
	}
	bJ = m.G1
	Fn5981(m, bJ+86889, 414, bJ+1665)
	a = m.M
	cb = 0
z:
	m.G0 = b + 352
	return cb
e:
	as = 0
A:
	q = *(*int32)(unsafe.Add(a, uint32(b+208+as)))
	if q == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ca = as + 4
	if ca != 132 {
		as = ca
		goto A
	}
	cb = ar
	goto z
a:
	b7 = m.G1
	Fn5981(m, b7+86889, 463, b7+1665)
	a = m.M
	ar = 0
	goto e
B:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+320))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+240))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bL = b + 68
	bM = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[72])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[73])))
	if an != e1 {
		goto D
	}
	bN = 24
E:
	bO = *(*int32)(unsafe.Add(a, uint32(o+bN)))
	if bO == 0 {
		goto j
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bL, -2147483646, 0)
	a = m.M
	d = e4
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto k
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if d == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = ao
		goto G
	}
	bR = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	ap = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e6 = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[74])))
	if f == 0 {
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bS + 1
I:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[75])))
	p = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), f)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto n
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		ar = b1
		goto e
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	ar = b3
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	eo = m.G1
	ep = m.G6
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.Env.PyErr_SetString(m, eq, eo+53058)
	a = m.M
	goto a
g:
	switch l2 + -1 {
	case 0:
		a3 = r
		goto p
	case 1:
		goto J
	default:
		goto r
	}
h:
	ce = m.G1
	cf = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ce+87399)
	a = m.M
	if cf < 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cg != 0 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
K:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch != 0 {
		goto M
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = w
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ci != 0 {
		goto O
	}
	cj = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ax {
		goto P
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = ax + 1
P:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cl
O:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cm != 0 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = y
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto U
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = z
U:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto W
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
W:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto Y
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = B
Y:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aa
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = C
aa:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto ac
	}
	ct = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aE {
		goto ad
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aE + 1
ad:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cw != 0 {
		goto ae
	}
	cx = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aF {
		goto af
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aF + 1
af:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cA != 0 {
		goto ag
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto ah
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
ah:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cD
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cE != 0 {
		goto ai
	}
	cF = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aH {
		goto aj
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aH + 1
aj:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cH
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto ak
	}
	cJ = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aI {
		goto al
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI + 1
al:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
ak:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto am
	}
	cN = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aJ {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aJ + 1
an:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cQ != 0 {
		goto ao
	}
	cR = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aK {
		goto ap
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aK + 1
ap:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cT
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cU != 0 {
		goto aq
	}
	cV = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < aL {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = aL + 1
ar:
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cX
aq:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cY != 0 {
		goto as
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
as:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cZ != 0 {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c0 != 0 {
		goto aw
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if c1 != 0 {
		goto ay
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c2 != 0 {
		goto aA
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if c3 != 0 {
		goto aC
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if c4 != 0 {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c5 != 0 {
		goto aG
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c6 != 0 {
		goto aI
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if c7 != 0 {
		goto aK
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if c8 != 0 {
		goto aM
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
aM:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c9 != 0 {
		goto aO
	}
	da = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aX {
		goto aP
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aX + 1
aP:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dc
aO:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dd != 0 {
		goto aQ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = P
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if de != 0 {
		goto aS
	}
	df = m.G26
	aZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aZ {
		goto aT
	}
	dg = m.G26
	*(*int32)(unsafe.Add(a, uint32(dg))) = aZ + 1
aT:
	dh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dh
aS:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a0 != 0 {
		Q = a0
		goto aU
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	Q = h
aU:
	if l2 != 0 {
		l = Q
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if di != 0 {
		l = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107542
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, i+106922, b+32)
	a = m.M
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	goto h
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	goto i
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		a5 = a3
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a4 + 1
	dm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a5 = dm
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R
	if a5 != 0 {
		goto aZ
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a6 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a6 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = S
aZ:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dn != 0 {
		goto a1
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
a1:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto a3
	}
	dp = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a8 {
		goto a4
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a8 + 1
a4:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
a3:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto a5
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = U
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dt != 0 {
		goto a7
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ba {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ba + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = V
a7:
	du = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if du != 0 {
		goto a9
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = W
a9:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dv != 0 {
		goto bb
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = X
bb:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dw != 0 {
		goto bd
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Y
bd:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dx != 0 {
		goto bf
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Z
bf:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dy != 0 {
		goto bh
	}
	dz = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bf {
		goto bi
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = bf + 1
bi:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dB
bh:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dC != 0 {
		goto bj
	}
	dD = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bg {
		goto bk
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bg + 1
bk:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dF
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dG != 0 {
		goto bl
	}
	dH = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bh {
		goto bm
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bh + 1
bm:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
bl:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dK != 0 {
		goto bn
	}
	dL = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bi {
		goto bo
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bi + 1
bo:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dN
bn:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dO != 0 {
		goto bp
	}
	dP = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bj {
		goto bq
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bj + 1
bq:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dR
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dS != 0 {
		goto br
	}
	dT = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bk {
		goto bs
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bk + 1
bs:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dV
br:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dW != 0 {
		goto bt
	}
	dX = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < bl {
		goto bu
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = bl + 1
bu:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if d0 != 0 {
		goto bv
	}
	d1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bm {
		goto bw
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm + 1
bw:
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d3
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if d4 != 0 {
		goto bx
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bn + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aa
bx:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d5 != 0 {
		goto bz
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bo {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bo + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ab
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d6 != 0 {
		goto bB
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ac
bB:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if d7 != 0 {
		goto bD
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ad
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if d8 != 0 {
		goto bF
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ae
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if d9 != 0 {
		goto bH
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = af
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if ea != 0 {
		goto bJ
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
bJ:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if eb != 0 {
		goto bL
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ah
bL:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ec != 0 {
		goto bN
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ai
bN:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ed != 0 {
		goto bP
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aj
bP:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ee != 0 {
		goto bR
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ak
bR:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ef != 0 {
		goto bT
	}
	eg = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < by {
		goto bU
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = by + 1
bU:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ei
bT:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ej != 0 {
		goto bV
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = al
bV:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if ek != 0 {
		goto bX
	}
	el = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bA {
		goto bY
	}
	em = m.G26
	*(*int32)(unsafe.Add(a, uint32(em))) = bA + 1
bY:
	en = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = en
bX:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bB != 0 {
		l = bB
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k
	l = k
	goto b
J:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	a3 = j
	goto p
s:
	bD = g + 8549
	goto t
u:
	bE = 1
	goto v
w:
	bF = g + 107542
	goto x
j:
	e5 = m.Env.PyObject_VectorcallDict(m, o, bL, int32(-2147483646), int32(0))
	a = m.M
	d = e5
	goto F
D:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if e2&8 == 0 {
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = e3
	goto E
H:
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		b5 = aq
		goto b1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4
b1:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6082(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, e, cd, aC, ce, cf, cg, aD, aE, I, J, aF, aG, aH, aI, aJ int32
	var aK, Y, ch, ci, cj, ck, Z, aL, aa, aM, cl, aN, ab, cm, ac, cn int32
	var aO, ad, aP, aQ, ae, aR, aS, af, K, ag, ah, aT, co, aU, aV, L int32
	var cp, N, cq, aW, g, h, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, ai, c3, c4, c5 int32
	var c6, aj, c7, c8, aX, c9, da, aY, db, dc, n, aZ, dd, a0, x, de int32
	var df, dg, a1, a2, a3, a4, a5, dh, di, o, a6, dj, a7, y, dk, dl int32
	var dm, a8, a9, ba, bb, z, bc, bd, dn, do, dp, be, bf, p, bg, bh int32
	var A, q, r, bi, bj, O, bk, bl, bm, c, b, dq, dr, ds, dt, du int32
	var D, E, dv, P, bn, dw, Q, ak, F, al, am, an, dx, dy, dz, dA int32
	var dB, bo, bp, ao, bq, dC, R, br, j, ap, s, bs, i, bt, bu, aq int32
	var bv, bw, bx, by, bz, bA, dD, dE, bB, bC, bD, B, d, C, S, bE int32
	var bF, bG, bH, bI, bJ, dF, t, T, bK, bL, dG, k, bM, dH, U, ar int32
	var G, as, at, au, dI, bN, bO, H, av, dJ, aw, bP, bQ, bR, u, dK int32
	var dL, bS, ax, ay, dM, l, V, az, W, bT, bU, aA, v, bV, bW, bX int32
	var bY, bZ, dN, dO, b0, dP, b1, b2, f, dQ, dR, b3, w, dS, b4, b5 int32
	var b6, b7, b8, dT, X, dU, b9, ca, dV, dW, cb, aB int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = cl, dE, dS
	cc = m.G0
	e = cc - 240
	m.G0 = e
	cd = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[76])))
	if aC == 0 {
		goto B
	}
	if aC != l0 {
		goto C
	}
	aB = 0
n:
	m.G0 = e + 240
	return aB
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aD + 1
D:
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[76]))) = l0
	I = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77]))) = I
	J = 0
	if I == J {
		p = J
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aF + 1
E:
	aG = m.G1
	aH = m.Env.PyImport_AddModuleRef(m, aG+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[78]))) = aH
	if aH == 0 {
		p = J
		goto e
	}
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[79]))) = aJ
	if aJ == 0 {
		p = J
		goto e
	}
	aK = 0
	Y = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[78])))
	cj = m.Env.PyObject_SetAttrString(m, ch, Y+88690, ci)
	a = m.M
	if cj < aK {
		p = aK
		goto e
	}
	ck = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(e+aL))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 15954
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 58180
	aM = e + 32
	cl = m.Env.PyOS_snprintf(m, aM, int32(200), aa+79676, e)
	a = m.M
	aN = 1
	ab = 0
	cm = m.Env.PyErr_WarnEx(m, ab, aM, aN)
	a = m.M
	if cm < ab {
		c = ab
		b = aN
		goto a
	}
F:
	ac = 0
	cn = m.G1
	aO = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[80]))) = aO
	if aO == ac {
		p = ac
		goto e
	}
	ad = 0
	aP = m.G1
	aQ = m.Env.PyBytes_FromStringAndSize(m, aP+107542, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81]))) = aQ
	if aQ == ad {
		p = ad
		goto e
	}
	ae = 0
	aR = m.G1
	aS = m.Env.PyUnicode_FromStringAndSize(m, aR+107542, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[82]))) = aS
	if aS == ae {
		c = ae
		b = 1
		goto a
	}
	af = 0
	K = af
	ag = af
	ah = af
G:
	aT = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aT+377888+K))))
	aU = co & 31
	aV = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aT+377936+ag, aU, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	if L == aV {
		N = L
		goto o
	}
	if uint32(ah) < 2 {
		N = L
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	N = cp
o:
	if N == 0 {
		goto H
	}
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+961460+K+24))) = N
	aW = ah + 1
	if aW != 12 {
		K = K + 4
		ag = ag + aU
		ah = aW
		goto G
	}
	g = 0
	h = 1
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[83])))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = g
		b = h
		goto a
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[84])))
	cw = m.Env.PyObject_Hash(m, cv)
	a = m.M
	if cw == -1 {
		c = g
		b = h
		goto a
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[85])))
	cz = m.Env.PyObject_Hash(m, cy)
	a = m.M
	if cz == -1 {
		c = g
		b = h
		goto a
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[86])))
	cC = m.Env.PyObject_Hash(m, cB)
	a = m.M
	if cC == -1 {
		c = g
		b = h
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[87])))
	cF = m.Env.PyObject_Hash(m, cE)
	a = m.M
	if cF == -1 {
		c = g
		b = h
		goto a
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[88])))
	cI = m.Env.PyObject_Hash(m, cH)
	a = m.M
	if cI == -1 {
		c = g
		b = h
		goto a
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[89])))
	cL = m.Env.PyObject_Hash(m, cK)
	a = m.M
	if cL == -1 {
		c = g
		b = h
		goto a
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[90])))
	cO = m.Env.PyObject_Hash(m, cN)
	a = m.M
	if cO == -1 {
		c = g
		b = h
		goto a
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[91])))
	cR = m.Env.PyObject_Hash(m, cQ)
	a = m.M
	if cR == -1 {
		c = g
		b = h
		goto a
	}
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
	cU = m.Env.PyObject_Hash(m, cT)
	a = m.M
	if cU == -1 {
		c = g
		b = h
		goto a
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[93])))
	cX = m.Env.PyObject_Hash(m, cW)
	a = m.M
	if cX == -1 {
		c = g
		b = h
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[94])))
	c0 = m.Env.PyObject_Hash(m, cZ)
	a = m.M
	if c0 == -1 {
		c = g
		b = h
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[95])))
	if c2 == 0 {
		goto I
	}
	ai = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[87])))
	c6 = m.Env.PyObject_SetAttr(m, c3, c4, c5)
	a = m.M
	if c6 < 0 {
		goto f
	}
I:
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		goto f
	}
	c7 = m.G1
	c8 = m.Env.PyDict_GetItemString(m, aj, c7+15954)
	a = m.M
	if c8 != 0 {
		goto J
	}
	aX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[76])))
	da = m.Env.PyDict_SetItemString(m, aj, aX+15954, c9)
	a = m.M
	if da < 0 {
		goto f
	}
J:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[94])))
	n = Fn6083(m, dc, e+32)
	a = m.M
	if n == 0 {
		goto f
	}
	aZ = 1
	dd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[85])))
	x = Fn6084(m, n, a0)
	a = m.M
	if x == 0 {
		bg = n
		bh = aZ
		goto p
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[77])))
	dg = m.Env.PyDict_SetItem(m, df, a0, x)
	a = m.M
	if dg < 0 {
		A = n
		q = aZ
		r = x
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	a5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[94])))
	o = Fn6083(m, di, e+32)
	a = m.M
	if o != 0 {
		goto K
	}
	c = 1
	b = 2
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[76])))
	if dr == 0 {
		goto L
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[77])))
	if c^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[96])))
	if E == 0 {
		goto h
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[97])))
	if P < 1 {
		goto s
	}
	bn = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(E+bn<<3)+4))
	if dw < b {
		goto h
	}
	if P == 1 {
		goto s
	}
	Q = 0
	ak = bn
M:
	F = int32(uint32(ak-Q)>>1) + Q
	al = *(*int32)(unsafe.Add(a, uint32(E+F<<3)+4))
	if b < al {
		am = Q
		an = F
		goto N
	}
	if b <= al {
		ao = F
		goto O
	}
	am = F + 1
	an = ak
N:
	if am < an {
		Q = am
		ak = an
		goto M
	}
	bo = F
	bp = al
P:
	ao = bo + base.B2i32(bp < b)
O:
	if P <= ao {
		goto h
	}
	bq = E + ao<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if dC != b {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < br {
		f = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = br + 1
	f = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[77])))
	b3 = 0
	w = m.Env.PyFrame_New(m, D, f, dR, b3)
	a = m.M
	if w == b3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = b
	dS = m.Env.PyTraceBack_Here(m, w)
	a = m.M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if w == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b7
	if b7 != 0 {
		goto c
	}
	b8 = w
R:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[76])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[76]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[76])))
	if dW != 0 {
		goto S
	}
	cb = -1
T:
	aB = cb
	goto n
C:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+101006)
	a = m.M
	aB = -1
	goto n
f:
	bm = 1
	c = bm
	b = bm
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	O = 1
	if r == 0 {
		c = O
		b = q
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		c = O
		b = q
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		c = O
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = O
	b = q
	goto a
p:
	A = bg
	q = bh
	r = 0
	goto g
e:
	c = p
	b = 1
	goto a
H:
	p = 0
	goto e
K:
	a6 = 2
	dj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	y = Fn6084(m, o, a7)
	a = m.M
	if y == 0 {
		bg = o
		bh = a6
		goto p
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[77])))
	dm = m.Env.PyDict_SetItem(m, dl, a7, y)
	a = m.M
	if dm < 0 {
		A = o
		q = a6
		r = y
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto f
	}
	bc = 0
	bd = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[77])))
	do = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[91])))
	dp = m.Env.PyDict_SetItem(m, dn, do, z)
	a = m.M
	if !(bc <= dp) {
		A = z
		q = 1
		r = bc
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ap
	if j == ap {
		goto U
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + 1
V:
	i = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if i == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bt + 1
x:
	bu = m.G1
	aq = m.Env.PyCode_NewEmpty(m, bu+1155, bu+15949, b)
	a = m.M
	if aq != 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA == 0 {
		b8 = i
		goto R
	}
	goto c
s:
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bo = 0
	bp = dB
	goto P
L:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+15949)
	a = m.M
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = j
	if S == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if C == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto l
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	dF = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[96])))
	if t != 0 {
		goto X
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[96]))) = T
	*(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[97]))) = 274877906945
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
	f = d
	goto b
U:
	bB = 0
	bC = m.G1
	bD = m.Env.PyCode_NewEmpty(m, bC+1155, bC+15949, b)
	a = m.M
	if bD == bB {
		goto c
	}
	B = bB
	d = bD
	C = ap
	goto i
W:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == i {
		B = i
		d = aq
		C = s
		goto i
	}
	dE = m.Env.PyException_SetTraceback(m, j, i)
	a = m.M
	B = i
	d = aq
	C = s
	goto i
X:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[97])))
	if k < 1 {
		goto A
	}
	bM = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(t+bM<<3)+4))
	if dH < b {
		u = k
		goto m
	}
	if k == 1 {
		goto A
	}
	U = 0
	ar = bM
Y:
	G = int32(uint32(ar-U)>>1) + U
	as = *(*int32)(unsafe.Add(a, uint32(t+G<<3)+4))
	if b < as {
		at = U
		au = G
		goto Z
	}
	if b <= as {
		H = G
		goto aa
	}
	at = G + 1
	au = ar
Z:
	if at < au {
		U = at
		ar = au
		goto Y
	}
	bN = G
	bO = as
ab:
	H = bN + base.B2i32(bO < b)
aa:
	if k <= H {
		u = H
		goto m
	}
	av = t + H<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dJ != b {
		u = H
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = d
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		f = d
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bR
	if bR != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = d
	goto b
m:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[98])))
	if k != dL {
		l = k
		V = t
		goto ad
	}
	bS = k + 64
	ax = m.Env.PyMem_Realloc(m, t, bS<<3)
	a = m.M
	if ax == 0 {
		f = d
		goto b
	}
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[98]))) = bS
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[96]))) = ax
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	l = dM
	V = ax
ad:
	if l <= u {
		b0 = l
		goto ae
	}
	az = (l - u) & 3
	if az == 0 {
		aA = l
		goto af
	}
	W = l<<3 + V + -8
	bT = az
ag:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	bU = bT + -1
	if bU != 0 {
		W = W + -8
		bT = bU
		goto ag
	}
	aA = l - az
af:
	if 4294967292 < uint32(u-l) {
		goto ah
	}
	v = aA<<3 + V + -32
	bV = aA
ai:
	bW = v + 24
	dY = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(v+32))) = dY
	bX = v + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(bX)))
	bY = v + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = d0
	*(*int64)(unsafe.Add(a, uint32(bW))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(bY))) = d1
	bZ = bV + -4
	if u < bZ {
		v = v + -32
		bV = bZ
		goto ai
	}
ah:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[97])))
	b0 = dO
ae:
	dP = m.G1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[97]))) = b0 + 1
	b1 = V + u<<3
	*(*int32)(unsafe.Add(a, uint32(b1))) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = b
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	f = d
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = 0
	bO = dI
	goto ab
S:
	cb = 0
	goto T
}
func Fn6914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, el, b, bR, aB, bS, a7, bT, a8, bU, a9, bV, ba, em, en, bb int32
	var bW, bc, bX, bd, bY, aC, eo, ep, eq, be, er, es, bZ, b0, bf, bg int32
	var et, bh, bi, Q, R, eu, ev, ew, ex, b1, b2, i, z, b3, ey, ez int32
	var b4, eA, eB, eC, g, eD, W, eE, eF, bj, eG, eH, eI, b5, n, eJ int32
	var eK, eL, eM, eN, bk, b6, b7, b8, eO, X, b9, ca, cb, eP, bl, eQ int32
	var Y, cc, cd, eR, eS, eT, ce, o, eU, cf, eV, cg, eW, eX, Z, ch int32
	var ci, bm, aa, aD, bn, cj, ck, eY, bo, eZ, ab, cl, cm, e0, e1, e2 int32
	var cn, p, e3, e4, bp, bq, co, cp, cq, cr, ac, cs, S, ct, cu, ad int32
	var cv, cw, cx, cy, e5, e6, h, cz, cA, cB, cC, e7, cD, e8, br, e9 int32
	var ae, cE, cF, fa, fb, fc, fd, fe, cG, q, ff, cH, fg, cI, fh, fi int32
	var af, fj, bs, cJ, cK, fk, cL, cM, bt, bu, fl, aE, cN, fm, c, cO int32
	var fn, bv, fo, ag, cP, cQ, fp, fq, fr, cR, e, aF, cS, f, cT, cU int32
	var fs, bw, ft, ah, cV, cW, fu, fv, fw, cX, A, bx, fx, cY, cZ, c0 int32
	var fy, by, fz, ai, c1, c2, fA, fB, fC, c3, r, c4, fD, bz, fE, aj int32
	var c5, c6, fF, fG, fH, c7, s, fI, fJ, bA, bB, c8, c9, da, db, ak int32
	var dc, T, dd, de, U, df, dg, dh, di, fK, dj, dk, dl, dm, dn, fL int32
	var do, dp, dq, dr, ds, fM, fN, dt, fO, fP, fQ, y, fR, du, fS, dv int32
	var fT, fU, B, dw, dx, dy, dz, dA, dB, dC, dD, fV, fW, d, fX, dE int32
	var fY, dF, fZ, f0, aG, dG, dH, aH, dI, f1, dJ, f2, dK, f3, f4, aI int32
	var dL, dM, aJ, dN, dO, bC, bD, bE, aK, dP, aL, t, u, v, w, x int32
	var dQ, aM, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, dR, V, al, am int32
	var an, ao, ap, aq, ar, dS, dT, C, D, E, F, G, H, I, dU, dV int32
	var as, at, au, av, aw, ax, aN, aO, aP, aQ, aR, aS, dW, dX, J, K int32
	var L, N, O, dY, dZ, d0, d1, bP, d2, j, k, l, d3, aT, aU, aV int32
	var aW, aX, aY, d4, d5, aZ, P, d6, d7, ay, a0, d8, d9, a1, ea, eb int32
	var a2, ec, ed, az, a3, f5, f6, f7, a4, ee, ef, a5, eg, eh, a6, ei int32
	var ej, ek, aA int32
	var f8, f9 int64
	_, _ = eq, f7
	bQ = 0
	el = m.G0
	b = el - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bR = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	if l3 == bQ {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto d
	}
	if aB == 0 {
		goto y
	}
	bS = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 57001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 29282
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, aC+106922, b)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 == 0 {
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eg {
		goto k
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eh
	if eh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 == 0 {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		goto l
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ej
	if ej != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	ek = m.G1
	Fn6255(m, ek+56970, 2445, ek+2714)
	a = m.M
	aA = 0
f:
	m.G0 = b + 96
	return aA
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 == 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ee {
		goto e
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ef
	if ef != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 57001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 29282
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a3+106922, b+32)
	a = m.M
	goto d
as:
	az = R + 2
	goto c
at:
	az = R + 3
	goto c
au:
	az = l2 + bg
	goto c
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ey = m.G9
	ez = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[101])))
	if b3 == ey {
		goto av
	}
	eA = m.G10
	if b3 != eA {
		goto aw
	}
av:
	eB = Fn6799(m, z, b4)
	a = m.M
	g = eB
ax:
	if g != 0 {
		goto ay
	}
	bP = 2446
B:
	d2 = 0
	j = d2
	k = bP
	l = d2
a:
	d3 = m.G1
	Fn6255(m, d3+56970, k, d3+2714)
	a = m.M
	aT = j
	aU = 0
	aV = l
C:
	if aT == 0 {
		aZ = aU
		P = aV
		goto m
	}
	aW = aT
	aX = aU
	aY = aV
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d4 {
		aZ = aX
		P = aY
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d5
	if d5 != 0 {
		aZ = aX
		P = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aZ = aX
	P = aY
m:
	if P == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	ay = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto o
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 == 0 {
		goto p
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ea {
		goto p
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eb
	if eb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a2 == 0 {
		aA = ay
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ec {
		aA = ay
		goto f
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ed
	if ed != 0 {
		aA = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aA = ay
	goto f
D:
	bZ = 3
	b0 = l2 & bZ
	if b0 == bZ {
		bi = l2
		goto aB
	}
	bf = b + 80 + l2<<2
	bg = 0
aC:
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	if et == 0 {
		goto au
	}
	bh = bg + 1
	if b0^bh != 3 {
		bf = bf + 4
		bg = bh
		goto aC
	}
	bi = l2 + bh
aB:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 80 + bi<<2
	R = bi
aD:
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eu == 0 {
		az = R
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ev != 0 {
		goto aE
	}
	az = R + 1
	goto c
ap:
	be = 0
	er = m.G1
	es = Fn6687(m, l3, bS, b+64, be, b+80, l2, aB, er+57001, be)
	a = m.M
	if es < be {
		goto d
	}
	goto D
y:
	if l2 != 3 {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	goto g
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = 0
	em = m.G1
	en = Fn6687(m, l3, bS, b+64, ba, b+80, l2, aB, em+57001, ba)
	a = m.M
	if en < ba {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	goto z
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	goto A
aE:
	ew = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if ew == 0 {
		goto as
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if ex == 0 {
		goto at
	}
	b1 = R + 4
	if b1 != 3 {
		Q = Q + 16
		R = b1
		goto aD
	}
	goto g
aw:
	eC = m.Env.PyObject_GetItem(m, z, b4)
	a = m.M
	g = eC
	goto ax
ay:
	eD = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[102])))
	eE = m.G5
	if W != eE {
		goto aL
	}
	eF = m.G5
	if g != eF {
		goto h
	}
	X = 0
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if X == 0 {
		goto aM
	}
	cb = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[103])))
	bl = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[104])))
	eQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eP, bl, eQ)
	a = m.M
	if Y == 0 {
		goto aN
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		o = Y
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
	o = Y
F:
	eU = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[105])))
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if cg == 0 {
		goto aO
	}
	eW = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, o, cf)
	a = m.M
	Z = eW
aP:
	if Z != 0 {
		goto aQ
	}
	bF = o
	bG = 0
	bH = 2447
G:
	bI = 0
	bJ = bF
	bK = bI
	bL = bG
	bM = bH
	bN = bI
	bO = bI
H:
	dR = 0
	V = bJ
	al = bK
	am = dR
	an = bL
	ao = bM
	ap = bN
	aq = bO
	ar = dR
q:
	dS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if al == 0 {
		as = am
		at = an
		au = ao
		av = ap
		aw = aq
		ax = ar
		goto r
	}
	C = al
	D = am
	E = an
	F = ao
	G = ap
	H = aq
	I = ar
j:
	dU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dU {
		as = D
		at = E
		au = F
		av = G
		aw = H
		ax = I
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dV
	if dV != 0 {
		as = D
		at = E
		au = F
		av = G
		aw = H
		ax = I
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
r:
	if aw == 0 {
		J = as
		K = at
		L = au
		N = av
		O = ax
		goto s
	}
	aN = as
	aO = at
	aP = au
	aQ = av
	aR = aw
	aS = ax
aR:
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dW {
		J = aN
		K = aO
		L = aP
		N = aQ
		O = aS
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX
	if dX != 0 {
		J = aN
		K = aO
		L = aP
		N = aQ
		O = aS
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	J = aN
	K = aO
	L = aP
	N = aQ
	O = aS
s:
	if N == 0 {
		goto t
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		goto t
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	if dZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	if K == 0 {
		j = J
		k = L
		l = O
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		j = J
		k = L
		l = O
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		j = J
		k = L
		l = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = J
	k = L
	l = O
	goto a
aS:
	eO = m.Env.PyUnicode_Equal(m, g, W)
	a = m.M
	X = base.B2i32(eO == 0)
	goto i
h:
	b5 = 2446
	n = m.Env.PyObject_RichCompare(m, g, W, int32(3))
	a = m.M
	if n != 0 {
		goto aT
	}
	bF = g
	bG = 0
	bH = b5
	goto G
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eG = m.G25
	if bj == eG {
		goto h
	}
	eH = m.G27
	if bj != eH {
		goto aU
	}
	if g != W {
		goto h
	}
	X = 0
	goto i
aU:
	eI = m.G33
	if bj != eI {
		goto h
	}
	if g != W {
		goto aS
	}
	X = 0
	goto i
aT:
	eJ = m.G26
	if n == eJ {
		goto J
	}
	eK = m.G14
	if n == eK {
		goto J
	}
	eL = m.G5
	if n != eL {
		goto aV
	}
J:
	eM = m.G26
	bk = base.B2i32(n == eM)
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	b8 = 0
	if b8 <= bk {
		X = bk
		goto i
	}
	bF = g
	bG = b8
	bH = b5
	goto G
aV:
	eN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bk = eN
	goto aW
L:
	bP = 2447
	goto B
aM:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cj + 1
aX:
	ck = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[103])))
	bo = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[106])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eY, bo, eZ)
	a = m.M
	if ab == 0 {
		goto aY
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		p = ab
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cl + 1
	p = ab
M:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e4 = m.G32
	if e3 == e4 {
		goto aZ
	}
	ac = p
	cs = b + 68
	S = 0
	ct = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	cu = 0
	ad = Fn6235(m, ac, cs, ct, cu)
	a = m.M
	if S == cu {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		goto N
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if ad == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	h = m.Env.PyObject_VectorcallMethod(m, e6, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cz {
		goto O
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cA
	if cA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
P:
	if h != 0 {
		goto a1
	}
	bP = 2448
	goto B
aN:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a2
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, cd, eS)
	a = m.M
	if eT == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	ce = Fn6258(m, bl)
	a = m.M
	if ce == 0 {
		goto L
	}
	o = ce
	goto F
aO:
	eX = m.Env.PyObject_GetAttr(m, o, cf)
	a = m.M
	Z = eX
	goto aP
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto Q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		aa = 0
		C = Z
		D = aa
		E = aa
		F = 2447
		G = aa
		H = aa
		I = aa
		goto j
	}
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD == 0 {
		bn = 0
		bJ = bm
		bK = Z
		bL = bn
		bM = 2447
		bN = bn
		bO = bn
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = Z
	ay = aD
	goto aA
v:
	aM = 0
	bJ = i
	bK = aM
	bL = aM
	bM = 2448
	bN = aM
	bO = aM
	goto H
aY:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto a3
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cm, e1)
	a = m.M
	if e2 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cn = Fn6258(m, bo)
	a = m.M
	if cn == 0 {
		goto v
	}
	p = cn
	goto M
aZ:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < co {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = co + 1
a4:
	cp = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cp + 1
a5:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	ac = bp
	cs = b + 64
	S = bq
	ct = 2
	goto a0
a1:
	e7 = m.G5
	if h != e7 {
		goto a6
	}
	cD = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[103])))
	br = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[104])))
	e9 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e8, br, e9)
	a = m.M
	if ae == 0 {
		goto a7
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		q = ae
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE + 1
	q = ae
S:
	ff = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[105])))
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cI == 0 {
		goto a8
	}
	fh = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, q, cH)
	a = m.M
	af = fh
a9:
	fj = m.G5
	if af != 0 {
		goto ba
	}
	bs = 0
	aN = fj
	aO = bs
	aP = 2450
	aQ = bs
	aR = q
	aS = bs
	goto aR
T:
	j = dQ
	k = 2450
	l = 0
	goto a
a6:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto bb
	}
	j = h
	k = 2452
	l = 0
	goto a
a7:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bc
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.G5
	fd = m.Env.PyErr_GivenExceptionMatches(m, cF, fb)
	a = m.M
	if fd == 0 {
		dQ = fc
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	fe = m.G5
	cG = Fn6258(m, br)
	a = m.M
	if cG == 0 {
		dQ = fe
		goto T
	}
	q = cG
	goto S
a8:
	fi = m.Env.PyObject_GetAttr(m, q, cH)
	a = m.M
	af = fi
	goto a9
ba:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	fk = m.G5
	cL = 2450
	cM = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		bu = 0
		C = af
		D = fk
		E = cM
		F = cL
		G = bu
		H = bu
		I = bu
		goto j
	}
	fl = m.G5
	aE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aE == 0 {
		cN = 0
		C = af
		D = fl
		E = cM
		F = cL
		G = cN
		H = bt
		I = cN
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = af
	fm = m.G5
	aW = fm
	aX = aE
	aY = 0
	goto az
bb:
	cO = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[103])))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[108])))
	fo = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bv, fo)
	a = m.M
	if ag == 0 {
		goto bd
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		e = ag
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP + 1
	e = ag
V:
	aF = 2453
	cS = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto be
	}
	cT = 0
	t = cT
	u = cS
	v = aF
	w = cT
	x = e
b:
	V = c
	al = t
	am = h
	an = u
	ao = v
	ap = w
	aq = x
	ar = 0
	goto q
W:
	aL = 0
	t = aL
	u = aL
	v = 2452
	w = aL
	x = aL
	goto b
bd:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bf
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cQ, fq)
	a = m.M
	if fr == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cR = Fn6258(m, bv)
	a = m.M
	if cR == 0 {
		goto W
	}
	e = cR
	goto V
be:
	cU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[103])))
	bw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	ft = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bw, ft)
	a = m.M
	if ah == 0 {
		goto bg
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		A = ah
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV + 1
	A = ah
X:
	bx = 0
	fx = m.Env.PyDict_SetItem(m, f, A, h)
	a = m.M
	if bx <= fx {
		goto bh
	}
	t = f
	u = A
	v = aF
	w = bx
	x = e
	goto b
Y:
	t = f
	u = cS
	v = aF
	w = 0
	x = e
	goto b
bg:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bi
	}
	fu = m.G20
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cW, fv)
	a = m.M
	if fw == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cX = Fn6258(m, bw)
	a = m.M
	if cX == 0 {
		goto Y
	}
	A = cX
	goto X
bh:
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	c0 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[103])))
	by = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[110])))
	fz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fy, by, fz)
	a = m.M
	if ai == 0 {
		goto bj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c1 {
		r = ai
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c1 + 1
	r = ai
aa:
	c4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[103])))
	bz = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[111])))
	fE = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bz, fE)
	a = m.M
	if aj == 0 {
		goto bk
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		s = aj
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5 + 1
	s = aj
ab:
	fI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fJ = m.G32
	if fI == fJ {
		goto bl
	}
	ak = s
	dc = b + 68
	T = 0
	dd = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	de = 0
	U = Fn6235(m, ak, dc, dd, de)
	a = m.M
	if T == de {
		goto w
	}
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto w
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dg
	if dg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	if U != 0 {
		goto bn
	}
	t = f
	u = r
	v = 2454
	w = 0
	x = e
	goto b
ad:
	dP = 0
	t = f
	u = dP
	v = 2454
	w = dP
	x = e
	goto b
bj:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bo
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, c2, fB)
	a = m.M
	if fC == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	c3 = Fn6258(m, by)
	a = m.M
	if c3 == 0 {
		goto ad
	}
	r = c3
	goto aa
ae:
	t = f
	u = r
	v = 2454
	w = bx
	x = e
	goto b
bk:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	fF = m.G20
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, c6, fG)
	a = m.M
	if fH == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn6258(m, bz)
	a = m.M
	if c7 == 0 {
		goto ae
	}
	s = c7
	goto ab
bl:
	bA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	ak = bA
	dc = b + 64
	T = bB
	dd = 2
	goto bm
bn:
	fK = m.Env.PyDict_SetItem(m, f, r, U)
	a = m.M
	if fK < 0 {
		t = f
		u = r
		v = aF
		w = U
		x = e
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	dn = 0
	fL = m.Env.PyDict_SetItem(m, c, e, f)
	a = m.M
	if !(dn <= fL) {
		t = f
		u = dn
		v = 2452
		w = 0
		x = e
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	dq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	ds = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fM = m.G9
	fN = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[112])))
	if ds == fM {
		goto bs
	}
	fO = m.G10
	if ds != fO {
		goto bt
	}
bs:
	fP = Fn6799(m, z, dt)
	a = m.M
	y = fP
bu:
	if y != 0 {
		goto bv
	}
	j = h
	k = 2457
	l = c
	goto a
bt:
	fQ = m.Env.PyObject_GetItem(m, z, dt)
	a = m.M
	y = fQ
	goto bu
bv:
	fR = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[113])))
	fS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if dv == 0 {
		goto bw
	}
	fT = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, i, du)
	a = m.M
	B = fT
bx:
	dw = 2457
	if B == 0 {
		bD = y
		bE = dw
		goto x
	}
	dx = 0
	dy = m.Env.PySequence_Contains(m, B, y)
	a = m.M
	if dx <= dy {
		goto by
	}
	dz = 0
	V = y
	al = B
	am = h
	an = dx
	ao = dw
	ap = dz
	aq = dz
	ar = c
	goto q
bw:
	fU = m.Env.PyObject_GetAttr(m, i, du)
	a = m.M
	B = fU
	goto bx
x:
	aK = 0
	V = bD
	al = aK
	am = h
	an = aK
	ao = bE
	ap = aK
	aq = aK
	ar = c
	goto q
by:
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dA {
		goto ak
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dB
	if dB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[104])))
	d = Fn6228(m, fW)
	a = m.M
	if dy != 0 {
		goto bz
	}
	if d != 0 {
		goto bA
	}
	j = h
	k = 2458
	l = c
	goto a
am:
	bC = 0
	C = d
	D = h
	E = bC
	F = dO
	G = bC
	H = bC
	I = c
	goto j
bz:
	if d != 0 {
		goto bB
	}
	j = h
	k = 2459
	l = c
	goto a
bA:
	fX = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[114])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dF == 0 {
		goto bC
	}
	fZ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, d, dE)
	a = m.M
	aG = fZ
bD:
	if aG != 0 {
		goto bE
	}
	dO = 2458
	goto am
bC:
	f0 = m.Env.PyObject_GetAttr(m, d, dE)
	a = m.M
	aG = f0
	goto bD
bE:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	aH = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aH == 0 {
		bD = aG
		bE = 2458
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aG
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = c
	aT = h
	aU = aH
	aV = c
	goto C
bB:
	f1 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[115])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if dK == 0 {
		goto bG
	}
	f3 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	aI = f3
bH:
	if aI != 0 {
		goto bI
	}
	dO = 2459
	goto am
bG:
	f4 = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	aI = f4
	goto bH
bI:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	aJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aJ == 0 {
		bD = aI
		bE = 2459
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = aI
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = c
	aT = h
	aU = aJ
	aV = c
	goto C
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, d4, b, e, d5, d6, a4, d7, d8, d9, a5, ea, aA, eb, K, a6 int32
	var a7, ec, ed, ee, a8, a9, o, ba, bb, z, bc, bd, ef, eg, be, bf int32
	var bg, bh, eh, aB, ei, L, bi, bj, ej, ek, el, bk, em, en, eo, ep int32
	var eq, f, bl, er, aC, es, N, bm, bn, et, eu, ev, bo, j, ew, bp int32
	var ex, bq, ey, ez, k, br, aD, bs, bt, eA, eB, aE, aF, bu, bv, bw int32
	var bx, A, by, bz, u, eC, eD, eE, v, bA, O, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, eF, eG, aG, aH, bL, bM, bN, bO, B, P, bP int32
	var bQ, bR, Q, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, eH, ak, b2 int32
	var b3, d, b4, eI, eJ, b5, b6, al, b7, eK, b8, aI, b9, ca, R, eL int32
	var eM, eN, eO, cb, cc, cd, eP, eQ, eR, am, ce, aJ, cf, cg, ch, aK int32
	var S, T, ci, cj, g, ck, cl, eS, aL, w, U, cm, eT, eU, cn, co int32
	var cp, cq, cr, i, V, cs, ct, eV, eW, p, cu, cv, cw, cx, cy, eX int32
	var eY, eZ, q, e0, cz, e1, cA, e2, e3, h, cB, cC, aM, cD, e4, e5 int32
	var cE, e6, e7, e8, r, aN, cF, cG, aO, an, cH, cI, e9, cJ, fa, C int32
	var ao, cK, cL, fb, aP, fc, W, fd, fe, aQ, aR, cM, cN, cO, cP, cQ int32
	var cR, X, aS, Y, cS, cT, cU, cV, cW, cX, cY, cZ, ap, c0, c1, c2 int32
	var c3, ff, aT, fg, Z, c4, c5, fh, fi, fj, c6, x, y, c7, c8, l int32
	var fk, fl, aU, aV, c9, da, db, dc, aa, dd, D, de, fm, fn, fo, df int32
	var s, dg, dh, di, dj, dk, dl, dm, fp, aq, aW, dn, fq, do, dp, dq int32
	var ab, fr, fs, ft, fu, dr, ds, fv, fw, t, fx, dt, fy, du, fz, fA int32
	var n, dv, dw, fB, fC, aX, aY, dx, dy, dz, dA, ac, dB, aZ, dC, fD int32
	var dD, dE, dF, dG, dH, dI, a0, fE, E, F, G, H, I, dJ, dK, dL int32
	var dM, dN, fF, dO, dP, fG, fH, fI, ad, ae, af, ag, ar, dQ, dR, as int32
	var at, J, au, av, aw, ax, dS, dT, ah, a1, a2, ai, aj, dU, dV, dW int32
	var dX, dY, dZ, ay, az, d0, d1, c, fJ, d2, fK, d3 int32
	var fL int64
	_, _, _, _ = eq, eO, eR, fI
	a3 = 0
	d4 = m.G0
	b = d4 - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d5 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		d3 = a3
	}
am:
	m.G0 = b + 96
	return d3
t:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d3 = fK
	goto am
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8175(m, l0)
	a = m.M
	goto t
a:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fJ == 0 {
		goto b
	}
	d2 = m.G1
	Fn8383(m)
	a = m.M
	Fn8164(m, d2+46992, c, d2+1010)
	a = m.M
	goto b
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d0 {
		c = ay
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d1
	if d1 != 0 {
		c = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	c = ay
	goto a
v:
	if ai == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	if aj == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	if ah == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	if a2 == 0 {
		c = a1
		goto a
	}
	ay = a1
	az = a2
	goto u
d:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ah = at
	a1 = au
	a2 = av
	ai = aw
	aj = ax
	goto v
x:
	as = 0
	at = as
	J = dQ
	au = dR
	av = as
	aw = as
	ax = as
	goto d
y:
	dQ = f
	dR = 273
	goto x
e:
	ar = 0
	if ad != 0 {
		at = ar
		J = ad
		au = ae
		av = af
		aw = ag
		ax = ar
		goto d
	}
	ah = ar
	a1 = ae
	a2 = af
	ai = ag
	aj = ar
	goto v
z:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	fF = Fn8391(m)
	a = m.M
	if fF != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	dO = m.G1
	if w != 0 {
		goto ao
	}
	dP = 29282
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO + dP
	fG = m.G34
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, dO+55781, b+48)
	a = m.M
an:
	ad = w
	ae = 273
	af = 0
	ag = 0
	goto e
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		ad = E
		ae = F
		af = G
		ag = I
		goto e
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		ad = E
		ae = F
		af = G
		ag = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ad = E
	ae = F
	af = G
	ag = I
	goto e
k:
	fk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = m.G32
	if fk == fl {
		goto aq
	}
	aa = l
	dd = b + 64 | 4
	D = 0
	de = -2147483645
ar:
	fm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	fn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fo
	df = 0
	s = Fn8157(m, aa, dd, de, df)
	a = m.M
	if D == df {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto l
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto B
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if s != 0 {
		goto as
	}
	c = 276
	goto a
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		c = y
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
at:
	c3 = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[116])))
	aT = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[121])))
	fg = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ff, aT, fg)
	a = m.M
	if Z == 0 {
		goto au
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		l = Z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4 + 1
	l = Z
	goto k
av:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	cI = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	cJ = 0
	fa = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[123])))
	C = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483646), cJ)
	a = m.M
	Fn8127(m, an)
	a = m.M
	if C != 0 {
		goto ax
	}
	E = r
	F = aN
	G = 0
	H = h
	I = cJ
	goto f
C:
	aO = 0
	E = aO
	F = cF
	G = aO
	H = cG
	I = aO
	goto f
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G13
	if b4 == eI {
		goto ay
	}
	eJ = m.G11
	if b4 != eJ {
		goto az
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 != 2 {
		R = b5
		goto D
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		b8 = b6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b7 + 1
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = eK
aA:
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b9 <= 1073741823 {
		cg = al
		ch = b9
		aK = aI
		goto E
	}
	S = al
	T = aI
F:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		i = S
		V = T
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj == 0 {
		cp = d
		cq = S
		cr = T
		goto G
	}
	i = S
	V = T
g:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aB:
	ct = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	p = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483646), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto H
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if p != 0 {
		goto aC
	}
	c = 274
	goto a
n:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	if bb == 0 {
		goto aD
	}
	z = m.T0[bb].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		goto aE
	}
	Fn8419(m)
	a = m.M
aF:
	x = o
	y = 272
	goto c
al:
	if l2 != 0 {
		goto aG
	}
	c = 273
	goto a
ak:
	d6 = m.G5
	if l2 == d6 {
		goto aH
	}
	a4 = 271
	if l2 == 0 {
		c = a4
		goto a
	}
	d7 = m.G1
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	m.Env.PyErr_SetString(m, d9, d7+68508)
	a = m.M
	c = a4
	goto a
aH:
	a5 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[116])))
	aA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[117])))
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aA, eb)
	a = m.M
	if K == 0 {
		goto aI
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		o = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	o = K
	goto n
aI:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto I
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, a7, ed)
	a = m.M
	if ee != 0 {
		goto aJ
	}
	c = 272
	goto a
I:
	a8 = Fn8167(m, aA)
	a = m.M
	if a8 != 0 {
		o = a8
		goto n
	}
	c = 272
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a9 {
		d = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a9 + 1
	d = l2
	goto m
o:
	bl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	aC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[120])))
	es = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, er, aC, es)
	a = m.M
	if N == 0 {
		goto aK
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bm {
		j = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bm + 1
	j = N
J:
	ew = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[125])))
	ex = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bq == 0 {
		goto aL
	}
	ey = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, j, bp)
	a = m.M
	k = ey
aM:
	br = 273
	if k != 0 {
		goto aN
	}
	aD = 0
	at = j
	J = f
	au = br
	av = aD
	aw = aD
	ax = aD
	goto d
aD:
	em = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	en = m.G1
	eo = m.G16
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, en+38654, b)
	a = m.M
	goto aF
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[118])))
	be = Fn8420(m, z, eg)
	a = m.M
	if be == 0 {
		cF = 272
		cG = z
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = be
	bh = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
	aB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[119])))
	ei = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, eh, aB, ei)
	a = m.M
	if L == 0 {
		goto aO
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		f = L
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	f = L
	goto o
aO:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto M
	}
	ej = m.G20
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bj, ek)
	a = m.M
	if el != 0 {
		goto aP
	}
	c = 273
	goto a
M:
	bk = Fn8167(m, aB)
	a = m.M
	if bk != 0 {
		f = bk
		goto o
	}
	c = 273
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aK:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aQ
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bn, eu)
	a = m.M
	if ev == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bo = Fn8167(m, aC)
	a = m.M
	if bo == 0 {
		goto y
	}
	j = bo
	goto J
aL:
	ez = m.Env.PyObject_GetAttr(m, j, bp)
	a = m.M
	k = ez
	goto aM
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G32
	if eA == eB {
		goto aR
	}
	A = k
	by = b + 68
	bz = -2147483647
	u = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	eC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD
	eE = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[126])))
	if v == 0 {
		bI = A
		bJ = u
		goto aT
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bA + 1
aU:
	O = m.Env.PyObject_Vectorcall(m, A, by, bz, v)
	a = m.M
	if u == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto p
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if O != 0 {
		goto aV
	}
	bH = 0
	bI = bH
	bJ = bH
aT:
	bK = 0
	at = bK
	J = f
	au = br
	av = bI
	aw = bK
	ax = bJ
	goto d
aR:
	aE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bu + 1
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bv + 1
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	A = aE
	by = b + 64
	bz = 2
	u = aF
	goto aS
aV:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eG = m.G32
	if eF == eG {
		goto aY
	}
	B = 0
	P = f
	bP = b + 64 | 4
	bQ = -2147483645
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fL = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = fL
	bR = 0
	Q = Fn8157(m, P, bP, bQ, bR)
	a = m.M
	if B == bR {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto S
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	bY = 273
	if Q == 0 {
		c = bY
		goto a
	}
	bZ = Fn8382(m, l0, Q, b+92)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if bZ == 1 {
		goto a0
	}
	if bZ != 0 {
		c = bY
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d = eH
	goto m
aY:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bL + 1
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bM + 1
a2:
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
	B = aH
	P = aG
	bP = b + 64
	bQ = 4
	goto aZ
a0:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
G:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	i = cq
	V = cr
	goto g
az:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a3
	}
	x = d
	y = 273
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(aK))) = ch + 1
	S = cg
	T = aK
	goto F
a4:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ce + 1
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= cf {
		S = am
		T = aJ
		goto F
	}
	cg = am
	ch = cf
	aK = aJ
	goto E
D:
	if R < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eL = m.G1
	eM = m.G34
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+107006, b+16)
	a = m.M
	x = d
	y = 273
	goto c
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 2 {
		goto a4
	}
	R = ca
	goto D
a6:
	cb = 273
	if R < 0 {
		x = d
		y = cb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	cc = m.G1
	if R == 1 {
		goto a7
	}
	cd = 29282
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc + cd
	eP = m.G34
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, cc+55781, b+32)
	a = m.M
	x = d
	y = cb
	goto c
a7:
	cd = 107542
	goto a8
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(eS)+112))
	w = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		dL = 0
		goto z
	}
	U = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if U == 0 {
		dL = 1
		goto z
	}
	cm = 0
	eT = m.T0[aL].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eU = Fn8388(m, eT, 2)
	a = m.M
	if !(cm <= eU) {
		E = w
		F = 273
		G = cm
		H = g
		I = U
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		i = w
		V = U
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		i = w
		V = U
		goto g
	}
	cp = g
	cq = w
	cr = U
	goto G
aC:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cw + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	eX = m.G5
	if p == eX {
		goto at
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[127])))
	q = Fn8156(m, eZ)
	a = m.M
	if q == 0 {
		c = 275
		goto a
	}
	e0 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[128])))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cA == 0 {
		goto ba
	}
	e2 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, q, cz)
	a = m.M
	h = e2
bb:
	if h != 0 {
		goto bc
	}
	dQ = q
	dR = 275
	goto x
ba:
	e3 = m.Env.PyObject_GetAttr(m, q, cz)
	a = m.M
	h = e3
	goto bb
bc:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	e4 = m.G9
	e5 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[129])))
	if cD == e4 {
		goto bd
	}
	e6 = m.G10
	if cD != e6 {
		goto be
	}
bd:
	e7 = Fn8390(m, aM, cE)
	a = m.M
	r = e7
bf:
	aN = 275
	if r != 0 {
		goto av
	}
	cF = aN
	cG = h
	goto C
be:
	e8 = m.Env.PyObject_GetItem(m, aM, cE)
	a = m.M
	r = e8
	goto bf
ax:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cK + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	cL = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	aP = 0
	fc = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[123])))
	W = m.Env.PyObject_VectorcallMethod(m, fc, b+64, int32(-2147483646), aP)
	a = m.M
	Fn8127(m, ao)
	a = m.M
	if W == aP {
		E = r
		F = aN
		G = C
		H = h
		I = aP
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fe = m.G32
	if fd == fe {
		goto bh
	}
	cQ = b + 64 | 4
	cR = -2147483645
	X = h
	aS = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	Y = Fn8157(m, X, cQ, cR, 0)
	a = m.M
	Fn8127(m, aS)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto Y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	cY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	ap = 275
	if Y == 0 {
		c = ap
		goto a
	}
	c0 = 0
	Fn8197(m, Y, c0, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		c = ap
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		c = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c = ap
	goto a
bh:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cM + 1
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cN {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cN + 1
bk:
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	cQ = b + 64
	cR = 4
	X = aQ
	aS = aR
	goto bi
au:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ad
	}
	fh = m.G20
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, c5, fi)
	a = m.M
	if fj != 0 {
		goto bl
	}
	c = 276
	goto a
ad:
	c6 = Fn8167(m, aT)
	a = m.M
	if c6 != 0 {
		l = c6
		goto k
	}
	c = 276
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c9 + 1
bm:
	da = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = da + 1
bn:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	aa = aU
	dd = b + 64
	D = aV
	de = 4
	goto ar
as:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dk {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dk + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto af
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	fp = m.G5
	if s == fp {
		goto bp
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dn {
		do = aW
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dn + 1
	fq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	do = fq
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = do
	if aq == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dp {
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dq
	if dq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
bp:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fr = m.G26
	if ab == fr {
		goto ag
	}
	fs = m.G14
	if ab == fs {
		goto ag
	}
	ft = m.G5
	if ab != ft {
		goto br
	}
ag:
	fu = m.G26
	ds = base.B2i32(ab == fu)
bs:
	if ds == 0 {
		goto bt
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[120])))
	t = Fn8156(m, fw)
	a = m.M
	if t != 0 {
		goto bu
	}
	c = 278
	goto a
br:
	dr = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= dr {
		ds = dr
		goto bs
	}
	c = 278
	goto a
s:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	Fn8127(m, fE)
	a = m.M
	goto b
bt:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		a0 = dG
		goto s
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	a0 = dI
	goto s
bu:
	fx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[131])))
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if du == 0 {
		goto bv
	}
	fz = m.T0[du].(func(*base.Module, int32, int32) int32)(m, t, dt)
	a = m.M
	n = fz
bw:
	if n != 0 {
		goto bx
	}
	ay = 278
	az = t
	goto u
bv:
	fA = m.Env.PyObject_GetAttr(m, t, dt)
	a = m.M
	n = fA
	goto bw
bx:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	fB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fC = m.G32
	if fB == fC {
		goto by
	}
	ac = n
	dB = b + 68
	aZ = 0
	dC = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	fD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	dD = Fn8157(m, ac, dB, dC, 0)
	a = m.M
	Fn8127(m, aZ)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	if dD != 0 {
		a0 = dD
		goto s
	}
	c = 278
	goto a
by:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dx {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dx + 1
bA:
	dy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dy + 1
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	ac = aX
	dB = b + 64
	aZ = aY
	dC = 2
	goto bz
ao:
	dP = 107542
	goto ap
}
func Fn11218(m *base.Module, l0 int32) int32 {
	a := m.M
	var dN, g, dO, ba, dP, dQ, dR, bb, bc, al, aC, bd, be, bf, bg, bh int32
	var bi, aD, dS, dT, dU, dV, aE, bj, aF, bk, dW, bl, aG, dX, bm, dY int32
	var bn, bo, bp, bq, br, bs, bt, aH, s, U, bu, bv, aI, dZ, d0, Q int32
	var am, G, d1, d2, bw, bx, d3, by, bz, aJ, V, d4, d5, aK, an, aL int32
	var aM, ao, ap, aN, aq, aO, aP, d6, d7, bA, bB, ar, d8, as, bC, bD int32
	var d9, bE, bF, ea, at, bG, eb, bH, ec, bI, ed, bJ, bK, bL, aQ, bM int32
	var ee, ef, eg, bN, bO, eh, bP, ei, bQ, W, bR, bS, bT, bU, ej, ek int32
	var bV, el, em, en, eo, aR, ep, eq, er, es, aS, et, eu, bW, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, R, bX, bY, eE, eF, eG, bZ, b0, b1 int32
	var eH, eI, S, aT, b2, eJ, eK, eL, b3, b4, eM, eN, C, eO, b5, eP int32
	var b6, eQ, eR, H, b7, b8, i, aU, b9, ca, cb, au, h, cc, cd, ce int32
	var cf, r, cg, aV, ch, eS, eT, e, ci, eU, eV, cj, ck, cl, u, cm int32
	var av, X, eW, eX, eY, eZ, B, e0, e1, e2, e3, e4, cn, e5, e6, co int32
	var cp, cq, cr, aw, Y, e7, e8, e9, fa, D, fb, fc, fd, fe, cs, ff int32
	var fg, ct, cu, cv, fh, fi, E, fj, cw, cx, cy, fk, fl, fm, cz, cA int32
	var cB, cC, cD, cE, cF, cG, fn, fo, F, fp, cH, fq, cI, fr, fs, I int32
	var cJ, cK, cL, cM, cN, j, cO, cP, cQ, cR, f, cS, cT, k, J, cU int32
	var cV, ft, d, fu, fv, cW, cX, v, cY, fw, fx, fy, cZ, fz, fA, fB int32
	var fC, fD, fE, c0, fF, fG, c1, c2, c3, c4, Z, fH, fI, fJ, fK, K int32
	var fL, L, c5, c6, fM, fN, fO, c7, fP, fQ, c8, c9, da, db, fR, fS int32
	var N, fT, dc, dd, fU, fV, fW, de, df, dg, dh, di, dj, dk, dl, T int32
	var dm, dn, fX, fY, fZ, do, dp, aW, aX, aY, dq, aZ, a0, a1, a2, a3 int32
	var w, x, t, y, z, A, dr, ds, l, n, o, p, q, dt, du, aa int32
	var ab, ac, ad, ae, af, ag, ah, dv, dw, ai, aj, ak, ax, ay, az, dx int32
	var dy, O, P, aA, dz, dA, dB, a4, a5, dC, dD, f0, f1, f2, a6, a7 int32
	var dE, dF, dG, dH, b, c, f3, dI, f4, f5, a8, dJ, aB, f6, dK, dL int32
	var f7, f8, f9, ga, gb, gc, dM, a9 int32
	_, _, _, _, _, _, _ = dW, e0, e1, fb, fj, fL, fT
	dN = m.G0
	g = dN - 256
	m.G0 = g
	dO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[132])))
	if ba == 0 {
		goto S
	}
	if ba != l0 {
		goto T
	}
	a9 = 0
j:
	m.G0 = g + 256
	return a9
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb + 1
U:
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[132]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[133]))) = al
	aC = 0
	if al != 0 {
		goto V
	}
	b = 1
	c = aC
a:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[132])))
	if dI == 0 {
		goto W
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[133])))
	if c^1|base.B2i32(f5 == 0) != 0 {
		aB = dI
		goto X
	}
	a8 = m.G1
	Fn11234(m, a8+21036, b, a8+1572)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[132])))
	if dJ == 0 {
		goto e
	}
	aB = dJ
X:
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[132]))) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
e:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[132])))
	if gc != 0 {
		goto Y
	}
	dM = -1
Z:
	a9 = dM
	goto j
T:
	dP = m.G1
	dQ = m.G6
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+102082)
	a = m.M
	a9 = -1
	goto j
V:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bd {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bd + 1
aa:
	be = m.G1
	bf = m.Env.PyImport_AddModuleRef(m, be+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134]))) = bf
	if bf == 0 {
		b = 1
		c = aC
		goto a
	}
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[135]))) = bh
	if bh == 0 {
		b = 1
		c = aC
		goto a
	}
	bi = 0
	aD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[134])))
	dU = m.Env.PyObject_SetAttrString(m, dS, aD+88690, dT)
	a = m.M
	if !(bi <= dU) {
		b = 1
		c = bi
		goto a
	}
	dV = m.G7
	aE = *(*int32)(unsafe.Add(a, uint32(dV)))
	if aE&-65536 == 51314688 {
		goto ab
	}
	bj = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(aE) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(aE)>>(uint(bj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aF + 21041
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aF + 58180
	bk = g + 48
	dW = m.Env.PyOS_snprintf(m, bk, int32(200), aF+79676, g+bj)
	a = m.M
	bl = 1
	aG = 0
	dX = m.Env.PyErr_WarnEx(m, aG, bk, bl)
	a = m.M
	if dX < aG {
		b = bl
		c = aG
		goto a
	}
ab:
	bm = 0
	dY = m.G1
	bn = m.Env.PyTuple_New(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[136]))) = bn
	if bn == 0 {
		b = 1
		c = bm
		goto a
	}
	bo = 0
	bp = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, bp+107542, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[137]))) = bq
	if bq == 0 {
		b = 1
		c = bo
		goto a
	}
	br = 0
	bs = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, bs+107542, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[138]))) = bt
	if bt == 0 {
		b = 1
		c = br
		goto a
	}
	aH = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aH, int32(947))
	a = m.M
	if s == aH {
		b = 1
		c = aH
		goto a
	}
	U = s + 16
	bu = 0
	bv = bu
	aI = bu
ac:
	dZ = m.G1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+629520+aI))))
	Q = bv
	am = d0 | 65280
	G = aI + 1
ad:
	if am&1 == 0 {
		goto ae
	}
	d1 = m.G1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+629520+G))))
	*(*uint8)(unsafe.Add(a, uint32(U+Q))) = uint8(d2)
	bw = 1
	ao = Q + bw
	ap = G + bw
af:
	if 947 <= uint32(ao) {
		goto ag
	}
	if am&512 == 0 {
		bv = ao
		aI = ap
		goto ac
	}
	Q = ao
	am = int32(uint32(am) >> 1)
	G = ap
	goto ad
ag:
	if ap != 696 {
		goto ah
	}
	aN = 0
	aq = aN
	aO = aN
	aP = aN
ai:
	d6 = m.G1
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+629296+aq))))
	bA = d7 & 511
	bB = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aO, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ar
	if ar == bB {
		as = ar
		goto k
	}
	if uint32(aP) < 8 {
		as = ar
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	as = d8
k:
	if as != 0 {
		goto aj
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	b = 1
	c = 0
	goto a
ae:
	bx = G + 2
	d3 = m.G1
	by = d3 + 629520 + G
	bz = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	aJ = bz & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(by+1))))
	if bz <= -1 {
		goto ak
	}
	aK = bx
	an = V
	aL = aJ
m:
	aM = an + 3
	if aM == 0 {
		goto al
	}
	base.MemoryCopy(m, U+Q, U+(Q-(aL+an))+-3, aM)
al:
	ao = aM + Q
	ap = aK
	goto af
ak:
	if !(base.I32_extend8_s(V) < 0) {
		aK = bx
		an = V & 31
		aL = V<<2&384 + aJ
		goto m
	}
	d4 = m.G1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+629520+G+2))))
	aK = G + 3
	an = d5
	aL = V<<7&16256 + aJ
	goto m
n:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = dG
	c = dH
	goto a
ah:
	f0 = m.G1
	f1 = m.G6
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+78180)
	a = m.M
	a6 = 1
	a7 = 0
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dE {
		b = a6
		c = a7
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dF
	if dF != 0 {
		b = a6
		c = a7
		goto a
	}
	dG = a6
	dH = a7
	goto n
am:
	ea = m.G1
	at = U + bE
	bG = m.Env.PyBytes_FromStringAndSize(m, at, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[139]))) = bG
	if bG == 0 {
		goto f
	}
	eb = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, at+9, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[140]))) = bH
	if bH == 0 {
		goto f
	}
	ec = m.G1
	bI = m.Env.PyBytes_FromStringAndSize(m, at+32, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[141]))) = bI
	if bI == 0 {
		goto f
	}
	ed = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, at+59, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[142]))) = bJ
	if bJ == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aQ = 112
an:
	bM = 0
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee+1024836+aQ)))
	eg = m.Env.PyObject_Hash(m, ef)
	a = m.M
	if eg == -1 {
		goto ao
	}
	bN = aQ + 4
	if bN == 352 {
		goto ap
	}
	aQ = bN
	goto an
aj:
	d9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d9+1024836+aq+112))) = as
	bE = aO + bA
	bF = aP + 1
	if bF != 56 {
		aq = aq + 4
		aO = bE
		aP = bF
		goto ai
	}
	goto am
f:
	a4 = 1
	a5 = 0
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		b = a4
		c = a5
		goto a
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dD
	if dD == 0 {
		dG = a4
		dH = a5
		goto n
	}
	b = a4
	c = a5
	goto a
ap:
	bO = 1
	eh = m.G1
	bP = m.Env.PyLong_FromLong(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[143]))) = bP
	if bP == 0 {
		b = bO
		c = bM
		goto a
	}
	ei = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = ei
	bQ = 1
	W = m.Env.PyTuple_Pack(m, bQ, g)
	a = m.M
	if W == 0 {
		goto aq
	}
	bR = m.G1
	bS = Fn11219(m, 0, bR+887680, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144]))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bT {
		bV = bS
		goto ar
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bU
	if bU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[144])))
	bV = ek
ar:
	if bV != 0 {
		goto p
	}
aq:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto p
	}
	b = 1
	c = bQ
	goto a
ao:
	b = 1
	c = bM
	goto a
p:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto c
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[145])))
	if eo == 0 {
		goto at
	}
	aR = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	eq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[146])))
	er = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[147])))
	es = m.Env.PyObject_SetAttr(m, ep, eq, er)
	a = m.M
	if es < 0 {
		goto c
	}
at:
	aS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aS == 0 {
		goto c
	}
	et = m.G1
	eu = m.Env.PyDict_GetItemString(m, aS, et+21041)
	a = m.M
	if eu != 0 {
		goto au
	}
	bW = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[132])))
	ew = m.Env.PyDict_SetItemString(m, aS, bW+21041, ev)
	a = m.M
	if ew < 0 {
		goto c
	}
au:
	ex = Fn11220(m)
	a = m.M
	if ex < 0 {
		goto c
	}
	ey = Fn11221(m)
	a = m.M
	if ey < 0 {
		goto c
	}
	ez = Fn11222(m)
	a = m.M
	if ez < 0 {
		goto c
	}
	eA = Fn11223(m)
	a = m.M
	if eA < 0 {
		goto c
	}
	eB = Fn11224(m)
	a = m.M
	if eB < 0 {
		goto c
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[148])))
	R = Fn11225(m, eD)
	a = m.M
	if R == 0 {
		goto c
	}
	bX = 0
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[133])))
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[148])))
	eG = m.Env.PyDict_SetItem(m, eE, eF, R)
	a = m.M
	if bX <= eG {
		goto av
	}
	aW = 1
	aX = R
	aY = bX
q:
	dq = 0
	aZ = aW
	a0 = dq
	a1 = aX
	a2 = aY
	a3 = dq
r:
	w = aZ
	x = a0
	t = a1
	y = 0
	z = a2
	A = a3
d:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto s
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if z == 0 {
		aa = w
		ab = x
		ac = y
		ad = A
		goto g
	}
	l = w
	n = x
	o = y
	p = z
	q = A
b:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		aa = l
		ab = n
		ac = o
		ad = q
		goto g
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		aa = l
		ab = n
		ac = o
		ad = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = l
	ab = n
	ac = o
	ad = q
g:
	if ab == 0 {
		ai = aa
		aj = ac
		ak = ad
		goto h
	}
	ae = aa
	af = ab
	ag = ac
	ah = ad
t:
	dv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dv {
		ai = ae
		aj = ag
		ak = ah
		goto h
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dw
	if dw != 0 {
		ai = ae
		aj = ag
		ak = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ai = ae
	aj = ag
	ak = ah
h:
	if ak == 0 {
		O = ai
		P = aj
		goto i
	}
	ax = ai
	ay = aj
	az = ak
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		O = ax
		P = ay
		goto i
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		O = ax
		P = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	O = ax
	P = ay
i:
	aA = 1
	if P == 0 {
		b = O
		c = aA
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		b = O
		c = aA
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		b = O
		c = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = O
	c = aA
	goto a
c:
	dB = 1
	b = dB
	c = dB
	goto a
av:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	b1 = 1
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[149])))
	S = Fn11225(m, eI)
	a = m.M
	if S == 0 {
		b = 2
		c = b1
		goto a
	}
	aT = 0
	b2 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[133])))
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[149])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, S)
	a = m.M
	if !(aT <= eL) {
		aW = 2
		aX = S
		aY = aT
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[148])))
	C = Fn11226(m, eN)
	a = m.M
	if C == 0 {
		b = 6
		c = b1
		goto a
	}
	eO = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[150])))
	eP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b6 == 0 {
		goto ax
	}
	eQ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, C, b5)
	a = m.M
	H = eQ
ay:
	if H != 0 {
		goto az
	}
	aW = 6
	aX = C
	aY = aT
	goto q
ax:
	eR = m.Env.PyObject_GetAttr(m, C, b5)
	a = m.M
	H = eR
	goto ay
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = H
	i = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if i == 0 {
		aU = 0
		l = 6
		n = aU
		o = aU
		p = H
		q = aU
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aA:
	au = 6
	h = Fn11227(m, i)
	a = m.M
	if h == 0 {
		cc = 0
		aZ = au
		a0 = cc
		a1 = i
		a2 = i
		a3 = cc
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	cf = 0
	r = Fn11228(m, h)
	a = m.M
	if r == 0 {
		cg = 0
		w = au
		x = h
		t = i
		y = cf
		z = cg
		A = cg
		goto d
	}
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151])))
	eS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	e = Fn11229(m, r, h, ch, ch, eS, eT)
	a = m.M
	if e == 0 {
		w = au
		x = h
		t = i
		y = cf
		z = r
		A = 0
		goto d
	}
	if h == i {
		goto aB
	}
	ci = 0
	eU = m.G1
	eV = m.Env.PyDict_SetItemString(m, e, eU+89022, i)
	a = m.M
	if eV < ci {
		w = au
		x = h
		t = i
		y = ci
		z = r
		A = e
		goto d
	}
aB:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	cl = 0
	u = m.Env.PyList_New(m, cl)
	a = m.M
	if u == 0 {
		l = 6
		n = h
		o = cl
		p = r
		q = e
		goto b
	}
	cm = 21
	av = 0
	X = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[154])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[152])))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	B = Fn11230(m, X+887632, av, eW, av, eX, eY, eZ)
	a = m.M
	if B == av {
		w = cm
		x = h
		t = u
		y = av
		z = r
		A = e
		goto d
	}
	e0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	e1 = m.Env.PyList_Append(m, u, B)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = m.G9
	e4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[156])))
	if e2 != e3 {
		goto aC
	}
	e5 = m.Env.PyDict_SetItem(m, e, cn, B)
	a = m.M
	co = e5
aD:
	if 0 <= co {
		goto aE
	}
	w = cm
	x = h
	t = u
	y = B
	z = r
	A = e
	goto d
aC:
	e6 = m.Env.PyObject_SetItem(m, e, cn, B)
	a = m.M
	co = e6
	goto aD
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto A
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	cr = 24
	aw = 0
	Y = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[157])))
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152])))
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133])))
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[158])))
	D = Fn11230(m, Y+887648, aw, e7, aw, e8, e9, fa)
	a = m.M
	if D == aw {
		w = cr
		x = h
		t = u
		y = aw
		z = r
		A = e
		goto d
	}
	fb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = m.G9
	fe = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[159])))
	if fc != fd {
		goto aF
	}
	ff = m.Env.PyDict_SetItem(m, e, cs, D)
	a = m.M
	ct = ff
aG:
	if 0 <= ct {
		goto aH
	}
	w = cr
	x = h
	t = u
	y = D
	z = r
	A = e
	goto d
aF:
	fg = m.Env.PyObject_SetItem(m, e, cs, D)
	a = m.M
	ct = fg
	goto aG
aH:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto B
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[151])))
	E = Fn11231(m, r, fi, h, e)
	a = m.M
	if E == 0 {
		aZ = 6
		a0 = h
		a1 = u
		a2 = r
		a3 = e
		goto r
	}
	fj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	Fn11232(m, u, E)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	cy = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[133])))
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[151])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, E)
	a = m.M
	if !(0 <= fm) {
		l = 6
		n = h
		o = E
		p = r
		q = e
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[149])))
	F = Fn11226(m, fo)
	a = m.M
	if F == 0 {
		b = 28
		c = 1
		goto a
	}
	fp = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[160])))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cI == 0 {
		goto aI
	}
	fr = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, F, cH)
	a = m.M
	I = fr
aJ:
	if I != 0 {
		goto aK
	}
	cJ = 0
	ae = 28
	af = F
	ag = cJ
	ah = cJ
	goto t
aI:
	fs = m.Env.PyObject_GetAttr(m, F, cH)
	a = m.M
	I = fs
	goto aJ
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = I
	cM = 28
	cN = 0
	j = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if j == 0 {
		cO = 0
		l = cM
		n = cO
		o = cN
		p = I
		q = cO
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cR + 1
aL:
	f = Fn11227(m, j)
	a = m.M
	if f == 0 {
		l = cM
		n = j
		o = cN
		p = j
		q = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto J
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	k = Fn11228(m, f)
	a = m.M
	if k == 0 {
		ae = 28
		af = j
		ag = 0
		ah = f
		goto t
	}
	J = 28
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[161])))
	ft = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[152])))
	d = Fn11229(m, k, f, cV, cV, ft, 0)
	a = m.M
	if d == 0 {
		l = J
		n = j
		o = 0
		p = k
		q = f
		goto b
	}
	if f == j {
		goto aM
	}
	fu = m.G1
	fv = m.Env.PyDict_SetItemString(m, d, fu+89022, j)
	a = m.M
	if fv < 0 {
		l = J
		n = j
		o = d
		p = k
		q = f
		goto b
	}
aM:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		l = J
		n = 0
		o = d
		p = k
		q = f
		goto b
	}
	cY = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[162])))
	fx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[163])))
	fy = m.Env.PyDict_SetItem(m, v, fw, fx)
	a = m.M
	if fy < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	cZ = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[164])))
	fA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[163])))
	fB = m.Env.PyDict_SetItem(m, v, fz, fA)
	a = m.M
	if fB < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = m.G9
	fE = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[165])))
	if fC != fD {
		goto aN
	}
	fF = m.Env.PyDict_SetItem(m, d, c0, v)
	a = m.M
	c1 = fF
aO:
	if c1 < 0 {
		l = J
		n = v
		o = d
		p = k
		q = f
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c2 {
		goto L
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c3
	if c3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	c4 = 0
	Z = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[166])))
	fI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167])))
	K = Fn11230(m, Z+887664, 2, fH, c4, fI, fJ, fK)
	a = m.M
	if K != 0 {
		goto aP
	}
	l = 32
	n = c4
	o = d
	p = k
	q = f
	goto b
aN:
	fG = m.Env.PyObject_SetItem(m, d, c0, v)
	a = m.M
	c1 = fG
	goto aO
aP:
	fL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	L = Fn11233(m, K)
	a = m.M
	if L == 0 {
		l = 32
		n = K
		o = d
		p = k
		q = f
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G9
	fO = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[168])))
	if fM != fN {
		goto aQ
	}
	fP = m.Env.PyDict_SetItem(m, d, c7, L)
	a = m.M
	c8 = fP
aR:
	c9 = 0
	if c9 <= c8 {
		goto aS
	}
	w = 32
	x = c9
	t = L
	y = d
	z = k
	A = f
	goto d
aQ:
	fQ = m.Env.PyObject_SetItem(m, d, c7, L)
	a = m.M
	c8 = fQ
	goto aR
aS:
	da = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < da {
		goto N
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = db
	if db != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[161])))
	N = Fn11231(m, k, fS, f, d)
	a = m.M
	if N == 0 {
		l = J
		n = 0
		o = d
		p = k
		q = f
		goto b
	}
	fT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	dc = 0
	dd = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[133])))
	fV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[161])))
	fW = m.Env.PyDict_SetItem(m, fU, fV, N)
	a = m.M
	if !(dc <= fW) {
		w = 28
		x = dc
		t = N
		y = d
		z = k
		A = f
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto Q
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto c
	}
	dm = 0
	dn = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[133])))
	fY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[169])))
	fZ = m.Env.PyDict_SetItem(m, fX, fY, T)
	a = m.M
	if !(dm <= fZ) {
		ax = 1
		ay = dm
		az = T
		goto aw
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto e
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
W:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 != 0 {
		goto e
	}
	f8 = m.G1
	f9 = m.G3
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.Env.PyErr_SetString(m, ga, f8+21036)
	a = m.M
	goto e
Y:
	dM = 0
	goto Z
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e8, b, bO, e9, aS, aT, bP, aU, bQ, fa, fb, bR, fc, bS, fd, bT int32
	var aV, fe, at, ff, fg, fh, au, bU, bV, av, bW, aW, aX, bX, fi, bY int32
	var fj, bZ, R, aY, b0, q, fk, aZ, H, fl, b1, a0, J, fm, b2, b3 int32
	var b4, fn, fo, fp, aw, b5, b6, b7, b8, a1, b9, fq, ax, i, j, ca int32
	var cb, fr, a2, fs, S, cc, cd, ft, fu, fv, ce, y, fw, fx, ay, a3 int32
	var cf, cg, ch, ci, cj, T, ck, cl, U, az, cm, cn, co, cp, cq, aA int32
	var cr, cs, ct, cu, cv, cw, aB, cx, cy, F, cz, cA, V, cB, K, cC int32
	var c, z, cD, fy, a4, fz, W, cE, cF, fA, fB, fC, cG, g, cH, fD int32
	var a5, fE, X, cI, cJ, fF, fG, fH, cK, e, a6, fI, fJ, fK, Y, a7 int32
	var a8, cL, cM, a9, ba, cN, bb, fL, bc, cO, fM, cP, bd, cQ, be, bf int32
	var cR, cS, bg, cT, fN, n, aC, fO, fP, Z, cU, cV, cW, cX, fQ, fR int32
	var aD, cY, cZ, c0, c1, c2, c3, bh, c4, aE, c5, c6, c7, c8, aF, c9 int32
	var da, db, dc, dd, de, r, fS, bi, I, fT, df, bj, dg, bk, dh, fU int32
	var aG, k, l, di, fV, bl, fW, aa, dj, dk, fX, fY, fZ, dl, A, f0 int32
	var f1, bm, bn, dm, dn, do, dp, L, ab, dq, dr, f2, ds, dt, du, dv int32
	var ac, dw, aH, dx, dy, dz, dA, dB, dC, G, dD, dE, N, dF, ad, dG int32
	var s, d, dH, f3, bo, f4, ae, dI, dJ, f5, f6, f7, dK, h, dL, f8 int32
	var bp, f9, af, dM, dN, ga, gb, gc, dO, f, bq, gd, ge, gf, ag, br int32
	var bs, dP, dQ, bt, bu, dR, bv, gg, bw, dS, gh, dT, bx, dU, by, bz int32
	var dV, dW, bA, dX, gi, o, aI, gj, gk, ah, dY, dZ, d0, d1, gl, gm int32
	var aJ, d2, d3, d4, d5, d6, d7, bB, d8, aK, d9, ea, eb, ec, aL, ed int32
	var ee, ef, eg, eh, ei, gn, aM, gp, gq, gr, ej, bC, gs, gt, ai, bD int32
	var bE, ek, el, bF, gu, gv, aj, em, en, eo, O, ep, eq, er, P, bG int32
	var ak, al, am, an, es, aN, et, eu, ev, ew, bH, ex, ey, ez, bI, ao int32
	var ap, aq, ar, eA, aO, eB, eC, eD, eE, bJ, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, t, u, v, w, x, eO, eP, eQ, eR, eS, eT, eU, bK int32
	var bL, bM, bN, B, C, D, E, aP, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var Q, e3, p, aQ, e4, e5, aR, e6, e7, as int32
	var gw int64
	_, _, _, _, _ = fh, fm, fp, fR, gm
	e8 = m.G0
	b = e8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bO = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e9
	gw = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gw
	if l3 == 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 55113
	fm = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aB
	}
	b2 = J + 7868
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 1 {
		goto aD
	}
	b3 = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	if l2 < 1 {
		goto aF
	}
	b4 = J + 29282
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b4
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, J+106922, b)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	b7 = m.G1
	Fn11831(m, b7+55103, 54, b7+1278)
	a = m.M
	as = 0
i:
	m.G0 = b + 80
	return as
aa:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cb = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[172])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[173])))
	fs = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a2, fs)
	a = m.M
	if S == ca {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		y = S
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cc + 1
	y = S
ab:
	fw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fx = m.G32
	if fw == fx {
		goto aI
	}
	cj = 0
	T = y
	ck = b0
	cl = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cj
	U = Fn11824(m, T, ck, cl)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < co {
		goto ac
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cp
	if cp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	if U == 0 {
		goto aK
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ax
	if aA == 0 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cr {
		goto p
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cs
	if cs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if i == 0 {
		p = U
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		p = U
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = U
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		as = p
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		as = p
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		as = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	as = p
	goto i
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b8 + 1
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b9 + 1
aN:
	fq = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ax = H
	i = fq
	j = a1
	goto aa
j:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b0 = b + 68
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aZ = fk
aO:
	H = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if H == 0 {
		goto aP
	}
	fl = m.G5
	if H != fl {
		goto aL
	}
aP:
	b1 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if b1 != 0 {
		aZ = b1
		goto aO
	}
	a0 = 0
	ax = a0
	i = a0
	j = a0
	goto aa
X:
	switch l2 + -1 {
	case 0:
		aW = 0
		goto ad
	case 1:
		goto aQ
	default:
		goto aA
	}
m:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto h
Y:
	fa = m.G1
	fb = Fn12017(m, l3, l1+l2<<2, b+64, b+56, l2, aS, fa+55113)
	a = m.M
	if fb < 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bR != 0 {
		aV = bR
		goto aR
	}
	fc = m.G26
	bS = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bS {
		goto aS
	}
	fd = m.G26
	*(*int32)(unsafe.Add(a, uint32(fd))) = bS + 1
aS:
	bT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	aV = bT
aR:
	if l2 != 0 {
		R = aV
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fe != 0 {
		R = aV
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 55113
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 107542
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, at+106922, b+32)
	a = m.M
	goto m
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bQ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bQ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	goto Y
az:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto Z
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if aW != 0 {
		R = aW
		goto j
	}
	fi = m.G26
	bY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bY {
		goto aW
	}
	fj = m.G26
	*(*int32)(unsafe.Add(a, uint32(fj))) = bY + 1
aW:
	bZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	R = bZ
	goto j
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aW = av
	goto ad
aB:
	b2 = J + 8549
	goto aC
aD:
	b3 = 1
	goto aE
aF:
	b4 = J + 107542
	goto aG
d:
	F = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cz
	if F != 0 {
		goto aY
	}
	cA = 0
	c = cA
	z = cA
s:
	cD = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[172])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[174])))
	fz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a4, fz)
	a = m.M
	if W == 0 {
		goto aZ
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		g = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cE + 1
	g = W
ae:
	cH = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[172])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[175])))
	fE = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a5, fE)
	a = m.M
	if X == 0 {
		goto a0
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		e = X
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cI + 1
	e = X
af:
	a6 = 0
	if c == g {
		Z = a6
		goto k
	}
	if c == e {
		Z = a6
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if -1 < fJ {
		goto ag
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fK&64 == 0 {
		goto ag
	}
	if g == 0 {
		goto a1
	}
	Y = 1
	if c == g {
		n = Y
		goto a
	}
	if c == e {
		n = Y
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if a7 != 0 {
		goto a2
	}
	a8 = c
a3:
	if a8 == 0 {
		goto a4
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cL != g {
		a8 = cL
		goto a3
	}
	n = Y
a:
	aC = n
t:
	Z = base.B2i32(aC == 0)
k:
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	if F == 0 {
		goto aj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if fQ == z {
		goto aj
	}
	fR = m.Env.PyException_SetTraceback(m, F, z)
	a = m.M
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = F
	if aD == 0 {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if z == 0 {
		goto w
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if Z == bh {
		goto a5
	}
	c4 = 0
	ao = c4
	ap = bh
	aq = 71
	ar = c4
a6:
	eA = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = ax
	if aO == 0 {
		goto x
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eB {
		goto x
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC
	if eC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bJ = 0
	if i == bJ {
		t = ao
		u = ap
		v = bJ
		w = aq
		x = ar
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		t = ao
		u = ap
		v = bJ
		w = aq
		x = ar
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	eH = 0
	if eG != 0 {
		t = ao
		u = ap
		v = eH
		w = aq
		x = ar
		goto e
	}
	eI = ao
	eJ = ap
	eK = eH
	eL = i
	eM = aq
	eN = ar
a7:
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	t = eI
	u = eJ
	v = eK
	w = eM
	x = eN
e:
	if u == 0 {
		bK = t
		bL = v
		bM = w
		bN = x
		goto ak
	}
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eO {
		bK = t
		bL = v
		bM = w
		bN = x
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eP
	if eP != 0 {
		B = v
		C = t
		D = w
		E = x
		goto f
	}
	eQ = t
	eR = u
	eS = v
	eT = w
	eU = x
a8:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	bK = eQ
	bL = eS
	bM = eT
	bN = eU
ak:
	B = bL
	C = bK
	D = bM
	E = bN
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP == 0 {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eV {
		goto z
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW
	if eW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		goto B
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if B == 0 {
		Q = D
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		Q = D
		goto g
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		Q = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Q = D
g:
	e3 = m.G1
	Fn11831(m, e3+55103, Q, e3+1278)
	a = m.M
	p = 0
	goto c
aH:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a9
	}
	ft = m.G20
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, cd, fu)
	a = m.M
	if fv == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ce = Fn11838(m, a2)
	a = m.M
	if ce == 0 {
		goto d
	}
	y = ce
	goto ab
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf + 1
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cg + 1
bb:
	ch = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ch {
		goto al
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ci
	if ci != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	cj = ay
	T = a3
	ck = b + 64
	cl = 3
	goto aJ
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto d
aY:
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cB + 1
bc:
	K = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		c = V
		z = 0
		goto s
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		c = V
		z = K
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cC + 1
	c = V
	z = K
	goto s
C:
	ao = F
	ap = c
	aq = 72
	ar = bI
	goto a6
am:
	bI = 0
	goto C
aZ:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bd
	}
	fA = m.G20
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cF, fB)
	a = m.M
	if fC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cG = Fn11838(m, a4)
	a = m.M
	if cG == 0 {
		goto am
	}
	g = cG
	goto ae
a0:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto be
	}
	fF = m.G20
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cJ, fG)
	a = m.M
	if fH == 0 {
		bI = g
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cK = Fn11838(m, a5)
	a = m.M
	if cK == 0 {
		bI = g
		goto C
	}
	e = cK
	goto af
ag:
	fO = m.Env.PyErr_GivenExceptionMatches(m, c, g)
	a = m.M
	if fO != 0 {
		Z = a6
		goto k
	}
	fP = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Z = base.B2i32(fP == 0)
	goto k
a1:
	cP = 1
	if c == e {
		n = cP
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bd == 0 {
		goto bf
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 1 <= cQ {
		goto bg
	}
	aC = 0
	goto t
a4:
	fL = m.G23
	if g == fL {
		n = Y
		goto a
	}
	bc = c
bh:
	if bc == 0 {
		goto bi
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if cO != e {
		bc = cO
		goto bh
	}
	n = Y
	goto a
a2:
	cM = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if !(1 <= cM) {
		aC = 0
		goto t
	}
	a9 = a7 + 16
	ba = cM + -1
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = base.B2i32(cN == g) | base.B2i32(cN == e)
	if bb != 0 {
		n = bb
		goto a
	}
	if ba != 0 {
		a9 = a9 + 4
		ba = ba + -1
		goto bj
	}
	n = bb
	goto a
bi:
	fM = m.G23
	aC = base.B2i32(e == fM)
	goto t
bf:
	bg = c
bk:
	if bg == 0 {
		goto bl
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if cT != e {
		bg = cT
		goto bk
	}
	n = cP
	goto a
bg:
	be = bd + 16
	bf = cQ + -1
bm:
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	cS = base.B2i32(cR == e)
	if cR == e {
		n = cS
		goto a
	}
	if bf != 0 {
		be = be + 4
		bf = bf + -1
		goto bm
	}
	n = cS
	goto a
bl:
	fN = m.G23
	n = base.B2i32(e == fN)
	goto a
a5:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+88))
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = c5
	if aE == c5 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ax
	if aF == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto F
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto G
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bi = fS
bn:
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	if I == 0 {
		goto bo
	}
	fT = m.G5
	if I != fT {
		goto bp
	}
bo:
	df = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if df != 0 {
		bi = df
		goto bn
	}
	bj = 0
	aG = bj
	k = bj
	l = bj
bq:
	di = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[172])))
	bl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[176])))
	fW = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bl, fW)
	a = m.M
	if aa == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dj {
		A = aa
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj + 1
	A = aa
an:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f1 = m.G32
	if f0 == f1 {
		goto bs
	}
	L = 0
	ab = A
	dq = -2147483646
	dr = b0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f2 = Fn11824(m, ab, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f2
	if L == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ds {
		goto H
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dt
	if dt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	du = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto I
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aG
	if aH == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if l == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if k == 0 {
		p = ac
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		p = ac
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		p = ac
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = ac
	goto c
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dg + 1
bu:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dh {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dh + 1
bv:
	fU = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	aG = I
	k = fU
	l = bk
	goto bq
I:
	G = *(*int32)(unsafe.Add(a, uint32(r)+88))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dD
	if G != 0 {
		goto bw
	}
	dE = 0
	s = dE
	d = dE
L:
	dH = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[172])))
	bo = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[174])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bo, f4)
	a = m.M
	if ae == 0 {
		goto bx
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		h = ae
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI + 1
	h = ae
ap:
	dL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[172])))
	bp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[175])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bp, f9)
	a = m.M
	if af == 0 {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		f = af
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	f = af
aq:
	bq = 0
	if d == h {
		ah = bq
		goto l
	}
	if d == f {
		ah = bq
		goto l
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto ar
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gf&64 == 0 {
		goto ar
	}
	if h == 0 {
		goto bz
	}
	ag = 1
	if d == h {
		o = ag
		goto b
	}
	if d == f {
		o = ag
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if br != 0 {
		goto bA
	}
	bs = d
bB:
	if bs == 0 {
		goto bC
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dP != h {
		bs = dP
		goto bB
	}
	o = ag
b:
	aI = o
M:
	ah = base.B2i32(aI == 0)
l:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto at
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if G == 0 {
		goto au
	}
	gl = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if gl == s {
		goto au
	}
	gm = m.Env.PyException_SetTraceback(m, G, s)
	a = m.M
au:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = G
	if aJ == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto O
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if s == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	if ah == bB {
		goto bD
	}
	d8 = 0
	ak = d8
	al = bB
	am = d8
	an = 76
bE:
	es = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aG
	if aN == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if l == 0 {
		goto R
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	bH = 0
	if k == bH {
		t = ak
		u = al
		v = am
		w = an
		x = bH
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		t = ak
		u = al
		v = am
		w = an
		x = bH
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	ez = 0
	if ey != 0 {
		t = ak
		u = al
		v = am
		w = an
		x = ez
		goto e
	}
	eI = ak
	eJ = al
	eK = am
	eL = k
	eM = an
	eN = ez
	goto a7
br:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bF
	}
	fX = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, dk, fY)
	a = m.M
	if fZ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dl = Fn11838(m, bl)
	a = m.M
	if dl == 0 {
		goto I
	}
	A = dl
	goto an
bs:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dm {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dm + 1
bG:
	dn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dn {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dn + 1
bH:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto av
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	L = bn
	ab = bm
	dq = 3
	dr = b + 64
	goto bt
bw:
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dF + 1
bI:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == 0 {
		s = 0
		d = N
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		s = ad
		d = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG + 1
	s = ad
	d = N
	goto L
S:
	ak = s
	al = G
	am = bG
	an = 77
	goto bE
aw:
	bG = 0
	goto S
bx:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bJ
	}
	f5 = m.G20
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, f6)
	a = m.M
	if f7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dK = Fn11838(m, bo)
	a = m.M
	if dK == 0 {
		goto aw
	}
	h = dK
	goto ap
by:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bK
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, dN, gb)
	a = m.M
	if gc == 0 {
		bG = h
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dO = Fn11838(m, bp)
	a = m.M
	if dO == 0 {
		bG = h
		goto S
	}
	f = dO
	goto aq
ar:
	gj = m.Env.PyErr_GivenExceptionMatches(m, d, h)
	a = m.M
	if gj != 0 {
		ah = bq
		goto l
	}
	gk = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ah = base.B2i32(gk == 0)
	goto l
bz:
	dT = 1
	if d == f {
		o = dT
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bx == 0 {
		goto bL
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= dU {
		goto bM
	}
	aI = 0
	goto M
bC:
	gg = m.G23
	if h == gg {
		o = ag
		goto b
	}
	bw = d
bN:
	if bw == 0 {
		goto bO
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dS != f {
		bw = dS
		goto bN
	}
	o = ag
	goto b
bA:
	dQ = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= dQ) {
		aI = 0
		goto M
	}
	bt = br + 16
	bu = dQ + -1
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(dR == h) | base.B2i32(dR == f)
	if bv != 0 {
		o = bv
		goto b
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bP
	}
	o = bv
	goto b
bO:
	gh = m.G23
	aI = base.B2i32(f == gh)
	goto M
bL:
	bA = d
bQ:
	if bA == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dX != f {
		bA = dX
		goto bQ
	}
	o = dT
	goto b
bM:
	by = bx + 16
	bz = dU + -1
bS:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	dW = base.B2i32(dV == f)
	if dV == f {
		o = dW
		goto b
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bS
	}
	o = dW
	goto b
bR:
	gi = m.G23
	o = base.B2i32(f == gi)
	goto b
bD:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+88))
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = d9
	if aK == d9 {
		goto T
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = aG
	if aL == 0 {
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto U
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	if l == 0 {
		goto V
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		goto V
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eg
	if eg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if k == 0 {
		goto W
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	gn = m.G1
	aM = m.Env.PyObject_Repr(m, aY)
	a = m.M
	if aM == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
		Q = 80
		goto g
	}
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[177])))
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gr = m.G33
	if gq != gr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
bU:
	bC = 80
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[178])))
	ai = Fn12019(m, b+76, gt)
	a = m.M
	if ai != 0 {
		goto bV
	}
	bD = 0
	B = bD
	C = bD
	D = bC
	E = bD
	goto f
bT:
	ej = Fn12018(m, aM, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ej
	if ej != 0 {
		goto bU
	}
	Q = 80
	goto g
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ek = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ax:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	gu = m.G34
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aj = Fn11824(m, gv, b+68, -2147483647)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto ay
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	if aj == 0 {
		eo = 0
		B = bF
		C = eo
		D = bC
		E = eo
		goto f
	}
	O = 0
	Fn11865(m, aj, O, O, O)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		B = O
		C = O
		D = bC
		E = O
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	er = 80
	P = 0
	if eq != 0 {
		B = P
		C = P
		D = er
		E = P
		goto f
	}
	eQ = P
	eR = aj
	eS = P
	eT = er
	eU = P
	goto a8
}
