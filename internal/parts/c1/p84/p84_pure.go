//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p83"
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
	d1 = m.Env.PyErr_Format(m, d0, ae+107279, b)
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
	fC = m.Env.PyErr_Format(m, fB, au+107279, b+32)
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
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dU, b, V, aC, aD, a6, aE, dV, dW, a7, dX, a8, dY, a9, aF int32
	var ba, dZ, bb, d0, bc, aG, bd, d1, be, d2, bf, aH, bg, d3, bh, d4 int32
	var bi, aI, bj, d5, bk, d6, bl, aJ, bm, d7, bn, d8, bo, aK, d9, W int32
	var ea, eb, ec, X, bp, bq, aL, br, ed, Y, ee, bs, ef, eg, eh, E int32
	var ei, bt, bu, ej, bv, ek, el, bw, aM, em, en, J, bx, c, F, Z int32
	var aa, ab, ac, ad, by, bz, eo, aN, ep, K, bA, ae, eq, er, es, af int32
	var bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, ak, bL int32
	var bM, bN, bO, et, eu, ev, bP, r, ew, ex, aO, aP, bQ, bR, bS, bT int32
	var bU, o, y, bV, ey, z, bW, al, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, ez, eA, b7, b8, eB, eC, b9, aQ, eD, ca, cb, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cc, aR, cd, ce, cf, cg, eM, s, ch, ci, e int32
	var eN, cj, eO, ck, eP, eQ, g, cl, eR, eS, cm, cn, co, L, eT, cp int32
	var eU, am, aS, an, ao, cq, ap, d, N, cr, p, q, eV, eW, cs, eX int32
	var aT, ct, aU, cu, cv, aV, aW, cw, cx, eY, eZ, e0, cy, cz, cA, O int32
	var f, cB, cC, G, e1, e2, e3, cD, e4, A, cE, e5, e6, aq, cF, cG int32
	var cH, cI, e7, P, ar, e8, e9, fa, cJ, x, cK, fb, fc, fd, cL, H int32
	var cM, cN, fe, B, cO, ff, fg, as, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var fh, aX, fi, Q, cX, cY, fj, fk, fl, cZ, t, fm, fn, aY, aZ, c0 int32
	var c1, c2, c3, C, I, c4, c5, fo, D, c6, at, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, R, dl, dm, dn, do, dp, dq int32
	var a0, a1, a2, a3, dr, h, i, n, j, k, l, ds, dt, du, dv, dw int32
	var dx, dy, u, v, w, dz, S, T, au, dA, dB, dC, dD, av, dE, dF int32
	var aw, dG, dH, ax, dI, dJ, ay, dK, dL, az, dM, dN, aA, dO, dP, aB int32
	var dQ, dR, U int32
	var a4, fp, fq, fr, fs, ft, fu, dS, dT int64
	var fv float64
	_, _ = ec, es
	a5 = 0
	a4 = 0
	dU = m.G0
	b = dU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	V = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	if l3 == a5 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto i
	}
	if aC == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 60760
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 107899
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ae+107279, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	bN = m.G1
	Fn277(m, bN+60756, 847, bN+2009)
	a = m.M
	U = 0
e:
	m.G0 = b + 144
	return U
H:
	if T == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		U = S
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		U = S
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		U = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	U = S
	goto e
b:
	dz = m.G1
	Fn277(m, dz+60756, v, dz+2009)
	a = m.M
	S = 0
	T = u
	au = w
	goto H
J:
	u = 0
	v = dy
	w = c
	goto b
K:
	dy = 848
	goto J
w:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G32
	if ew == ex {
		goto an
	}
	bU = b + 96 | 4
	o = 0
	y = r
	bV = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ey = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14])))
	if z == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aq:
	al = m.Env.PyObject_Vectorcall(m, y, bU, bV, z)
	a = m.M
	if o == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	b3 = 0
	if al != 0 {
		goto ar
	}
	u = b3
	v = 848
	w = c
	goto b
as:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto at
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bO, eu)
	a = m.M
	if ev == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bP = Fn278(m, aN)
	a = m.M
	if bP == 0 {
		goto K
	}
	r = bP
	goto w
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
au:
	bz = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[2])))
	aN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[15])))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aN, ep)
	a = m.M
	if K == 0 {
		goto as
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		r = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
	r = K
	goto w
F:
	if l2 != 1 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	ed = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Y < 1073741824 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
N:
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = m.G14
	E = *(*int32)(unsafe.Add(a, uint32(eh)))
	if E < 1073741824 {
		goto ax
	}
	ei = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
ay:
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	ej = *(*int32)(unsafe.Add(a, uint32(bu)))
	aM = ej
az:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	if 1073741823 < aM {
		goto O
	}
	en = m.G14
	*(*int32)(unsafe.Add(a, uint32(en))) = aM + 1
O:
	J = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bx = m.G5
	c = bx
	F = bx
	Z = J
	aa = J
	ab = J
	ac = J
	goto y
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bp {
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	if bq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
G:
	aE = 0
	dV = m.G1
	dW = Fn411(m, l3, l1+l2<<2, b+96, aE, b+64, l2, aC, dV+60760, aE)
	a = m.M
	if dW < aE {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 != 0 {
		aF = a7
		goto aA
	}
	dX = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < a8 {
		goto aB
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = a8 + 1
aB:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	aF = a9
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba != 0 {
		aG = ba
		goto aC
	}
	dZ = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bb {
		goto aD
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb + 1
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	aG = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd != 0 {
		aH = bd
		goto aE
	}
	d1 = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < be {
		goto aF
	}
	d2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d2))) = be + 1
aF:
	bf = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	aH = bf
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg != 0 {
		aI = bg
		goto aG
	}
	d3 = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bh {
		goto aH
	}
	d4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d4))) = bh + 1
aH:
	bi = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	aI = bi
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj != 0 {
		aJ = bj
		goto aI
	}
	d5 = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bk {
		goto aJ
	}
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d6))) = bk + 1
aJ:
	bl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	aJ = bl
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm != 0 {
		aK = bm
		goto aK
	}
	d7 = m.G14
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto aL
	}
	d8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
aL:
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	aK = bo
aK:
	if l2 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 60760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 107899
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, W+107279, b+32)
	a = m.M
	goto i
al:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	goto G
aw:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	if Y == 1073741823 {
		goto N
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = Y + 2
	goto N
aN:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	if E < 1073741822 {
		goto aO
	}
	ek = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	goto O
ax:
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto ay
aO:
	el = m.G14
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(el))) = bw
	aM = bw
	goto az
an:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ + 1
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bU = b + 96
	o = aP
	y = aO
	bV = 2
	goto ao
a:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if h == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if j == 0 {
		u = i
		v = k
		w = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		u = i
		v = k
		w = l
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		u = i
		v = k
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = i
	v = k
	w = l
	goto b
A:
	dr = 0
	h = dr
	i = a0
	n = a1
	j = dr
	k = a2
	l = a3
	goto a
R:
	a0 = f
	a1 = d
	a2 = 856
	a3 = e
	goto A
S:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		dq = dn
		goto aR
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	dq = dp
aR:
	S = dq
	T = dl
	au = dm
	goto H
f:
	eN = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[16])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ck == 0 {
		goto aS
	}
	eP = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, ad, cj)
	a = m.M
	g = eP
aT:
	if g != 0 {
		goto aU
	}
	u = b3
	v = 852
	w = e
	goto b
c:
	if s != 0 {
		goto aV
	}
	dy = 851
	goto J
B:
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto aX
	}
	cg = cf
aY:
	eM = m.Env.PyLong_FromLong(m, cg+-1)
	a = m.M
	s = eM
	goto c
ap:
	cc = 848
	aR = 0
	if o == aR {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	b6 = m.G5
	if c == b6 {
		e = b6
		goto f
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[17])))
	b7 = Fn469(m, c, eA)
	a = m.M
	if !(0 <= b7) {
		u = 0
		v = 849
		w = c
		goto b
	}
	if b7 == 0 {
		dl = 0
		dm = c
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	eC = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[18])))
	if b8 != eB {
		goto aZ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ&1 == 0 {
		goto a0
	}
	eD = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = eD
	goto c
aZ:
	eJ = m.G25
	if b8 != eJ {
		goto a1
	}
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eK = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, float64(-1)))
	a = m.M
	s = eK
	goto c
a0:
	ca = aQ & 2
	cb = int32(uint32(aQ) >> 3)
	if cb == 1 {
		goto aW
	}
	if cb != 2 {
		goto a2
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dS = ft<<30 | fu
	if ca != 0 {
		goto a3
	}
	dT = dS
a4:
	eE = m.Env.PyLong_FromLongLong(m, dT+-1)
	a = m.M
	s = eE
	goto c
a2:
	eF = m.G27
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	s = eI
	goto c
a3:
	dT = 0 - dS
	goto a4
a1:
	eL = m.Env.PyNumber_Subtract(m, c, b9)
	a = m.M
	s = eL
	goto c
aX:
	cg = 0 - cf
	goto aY
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		e = s
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto f
aS:
	eQ = m.Env.PyObject_GetAttr(m, ad, cj)
	a = m.M
	g = eQ
	goto aT
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = m.G11
	if cl == eR {
		goto a5
	}
	eS = m.G13
	if cl != eS {
		goto a6
	}
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm <= 1073741823 {
		goto a7
	}
	ap = 0
	d = g
	N = 0
C:
	cr = b + 100
	p = 0
	q = ap
g:
	if N != 0 {
		goto a8
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eV != eW {
		goto a9
	}
	if cs <= q {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eX+q<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ct < 1073741824 {
		cv = ct
		aV = aT
		goto U
	}
	aW = aT
V:
	O = q + 1
	f = aW
ba:
	if p == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	G = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	e3 = m.Env.PyObject_HasAttrWithError(m, f, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = G
		i = f
		n = d
		j = G
		k = 853
		l = e
		goto a
	case 1:
		p = f
		q = O
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	e4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[20])))
	if A == cD {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cE + 1
bc:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[21])))
	aq = m.Env.PyObject_Vectorcall(m, e6, cr, int32(-2147483648), A)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if aq != 0 {
		goto bd
	}
bb:
	h = 0
	i = f
	n = d
	j = G
	k = 854
	l = e
	goto a
X:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	dk = 852
	R = 0
	if L == R {
		u = R
		v = dk
		w = e
		goto b
	}
	h = R
	i = R
	n = L
	j = R
	k = dk
	l = e
	goto a
Z:
	if 1073741823 < aS {
		ap = am
		d = an
		N = ao
		goto C
	}
	cq = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		ap = am
		d = an
		N = ao
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	d = an
	N = ao
	goto C
a6:
	L = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if L == 0 {
		goto X
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cp == 0 {
		goto X
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	am = -1
	aS = eU
	an = L
	ao = cp
	goto Z
a7:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	co = 0
	am = co
	aS = cn
	an = g
	ao = co
	goto Z
h:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dl = p
	dm = e
	goto S
a8:
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cw != 0 {
		O = q
		f = cw
		goto ba
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn276(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto be
	}
	cy = 0
	h = cy
	i = p
	n = d
	j = cy
	k = 852
	l = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
	aW = aV
	goto V
a9:
	if cs <= q {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cu {
		aW = aU
		goto V
	}
	cv = cu
	aV = aU
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	e7 = m.G1
	P = 855
	ar = m.Env.PyObject_Repr(m, f)
	a = m.M
	if ar == 0 {
		h = 0
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[22])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fa = m.G33
	if e9 == fa {
		x = ar
		goto ac
	}
	cJ = Fn501(m, ar, e8)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto ac
	}
	h = 0
	i = f
	n = d
	j = G
	k = P
	l = e
	goto a
ac:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	H = Fn462(m, b+132, 3, fd+16, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if H == 0 {
		h = x
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	fe = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[20])))
	if B == 0 {
		h = 0
		i = f
		n = d
		j = H
		k = P
		l = e
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cO + 1
bf:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[21])))
	as = m.Env.PyObject_Vectorcall(m, fg, cr, int32(-2147483647), B)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if as == 0 {
		cT = 0
		h = cT
		i = f
		n = d
		j = cT
		k = P
		l = e
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	cW = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[25])))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aX, fi)
	a = m.M
	if Q == 0 {
		goto bg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		t = Q
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
	t = Q
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fn = m.G32
	if fm == fn {
		goto bh
	}
	C = 0
	I = t
	c4 = -2147483647
	c5 = b + 96 | 4
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fo = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[26])))
	if D == 0 {
		de = C
		df = I
		goto bj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c6 + 1
bk:
	at = m.Env.PyObject_Vectorcall(m, I, c5, c4, D)
	a = m.M
	if C == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	if at != 0 {
		goto bl
	}
	dd = 0
	de = dd
	df = dd
bj:
	h = de
	i = f
	n = d
	j = df
	k = 856
	l = e
	goto a
bg:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bm
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cY, fk)
	a = m.M
	if fl == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cZ = Fn278(m, aX)
	a = m.M
	if cZ == 0 {
		goto R
	}
	t = cZ
	goto ah
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	C = aZ
	I = aY
	c4 = 2
	c5 = b + 96
	goto bi
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		p = f
		q = O
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		p = f
		q = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = f
	q = O
	goto g
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, dW, b, dX, bf, bg, bG, bh, dY, dZ, z, aC, d0, d1, d2, aD int32
	var bH, bi, bI, j, bJ, aE, d3, d4, d5, bK, bL, bM, d6, bj, d7, aj int32
	var bN, bO, d8, d9, ea, bP, t, eb, ec, bk, bl, bQ, bR, bS, bT, Y int32
	var ak, bU, bV, bW, n, bX, bY, bZ, b0, b1, ed, ee, b2, b3, b4, b5 int32
	var aF, al, ef, b6, aG, eg, bm, aH, aI, aJ, b7, aK, d, am, an, e int32
	var q, f, g, h, i, eh, ei, b8, ej, bn, b9, bo, ca, cb, bp, bq int32
	var cc, cd, ek, el, em, ce, cf, cg, ch, Z, c, ci, en, eo, cj, ck int32
	var aL, cl, ep, br, aM, cm, eq, bs, aN, cn, er, co, bt, cp, cq, ao int32
	var es, et, eu, ev, cr, cs, ew, ex, ey, aO, ct, aP, cu, aQ, cv, bu int32
	var cw, bv, cx, cy, cz, cA, ap, aq, ar, as, cB, cC, k, cD, cE, ez int32
	var eA, at, w, bw, eB, cF, A, eC, aa, eD, au, eE, eF, cG, cH, cI int32
	var cJ, cK, cL, cM, l, o, r, p, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var eG, cV, eH, bx, eI, av, cW, cX, eJ, eK, eL, cY, u, eM, eN, by int32
	var bz, cZ, c0, c1, c2, aw, ab, c3, c4, c5, s, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, aR, dg, eO, eP, dh, di, bA, aS, aT, ax, ay int32
	var dj, dk, eQ, eR, eS, eT, eU, bB, aU, aV, aW, aX, bC, dl, dm, x int32
	var B, C, D, E, F, G, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var bD, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, H, I, J, K, L int32
	var N, ac, O, P, Q, R, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var az, ad, ae, af, ag, ah, ai, dH, eV, a8, bE, a9, ba, bb, bc, bd int32
	var dI, S, T, U, V, W, X, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, y, v, be, dT, dU, dV, aA, aB int32
	var eW int64
	_, _, _, _, _ = d2, d5, ev, ey, eU
	bF = 0
	dW = m.G0
	b = dW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	dX = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	if l3 == bF {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto a
	}
	if bf == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE + 107899
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aE+107279, b+48)
	a = m.M
a:
	dV = m.G1
	Fn277(m, dV+22434, 977, dV+2009)
	a = m.M
	aA = 0
	aB = b
f:
	m.G0 = aB + 128
	return aA
c:
	be = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if be == 0 {
		aA = y
		aB = v
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dT {
		aA = y
		aB = v
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dU
	if dU != 0 {
		aA = y
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aA = y
	aB = v
	goto f
ae:
	bM = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[28])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, d6, bj, d7)
	a = m.M
	if aj == 0 {
		goto af
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bN {
		t = aj
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bN + 1
	t = aj
G:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ec = m.G32
	if eb == ec {
		goto ag
	}
	Y = 0
	ak = t
	bU = b + 116
	bV = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bW = 0
	n = Fn261(m, ak, bU, bV, bW)
	a = m.M
	if Y == bW {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	if n == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ed = m.G11
	if b1 == ed {
		goto ai
	}
	ee = m.G13
	if b1 != ee {
		goto aj
	}
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b2 <= 1073741823 {
		goto ak
	}
	aK = 0
	d = n
	am = 0
l:
	an = 0
	e = an
	q = aK
	f = an
	g = an
	h = an
	i = an
d:
	if am != 0 {
		goto al
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eh != ei {
		goto am
	}
	if b8 <= q {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ej+q<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if b9 < 1073741824 {
		cb = b9
		bp = bn
		goto I
	}
	bq = bn
J:
	Z = q + 1
	c = bq
an:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = m.G13
	if ci == en {
		goto ao
	}
	eo = m.G11
	if ci != eo {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != 4 {
		ao = cj
		goto K
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cl {
		br = ck
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = ep
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cm {
		bs = br
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cm + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = eq
ar:
	aN = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cn {
		co = bs
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cn + 1
	er = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = er
as:
	bt = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cp <= 1073741823 {
		bv = bt
		cx = aN
		cy = aM
		cz = aL
		cA = cp
		goto L
	}
	ap = bt
	aq = aN
	ar = aM
	as = aL
M:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		l = ap
		o = aq
		r = ar
		p = as
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC == 0 {
		cI = ap
		cJ = c
		cK = aq
		cL = ar
		cM = as
		goto N
	}
	l = ap
	o = aq
	r = ar
	p = as
h:
	if i == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	eG = m.G5
	if l == eG {
		e = l
		q = Z
		g = o
		h = r
		i = p
		goto d
	}
	cV = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[2])))
	bx = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[29])))
	eI = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, eH, bx, eI)
	a = m.M
	if av == 0 {
		goto at
	}
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cW {
		u = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cW + 1
	u = av
O:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eN = m.G32
	if eM == eN {
		goto au
	}
	aw = u
	ab = 0
	c3 = -2147483645
	c4 = b + 112 | 4
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	c5 = 0
	s = Fn261(m, aw, c4, c3, c5)
	a = m.M
	if ab == c5 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	if s == 0 {
		goto r
	}
	if f == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dc = m.G5
	if s == dc {
		e = l
		q = Z
		f = dc
		g = o
		h = r
		i = p
		goto d
	}
	dd = 0
	de = m.Env.PySequence_Contains(m, j, s)
	a = m.M
	if dd <= de {
		goto aw
	}
	dh = 989
ax:
	di = 0
	aY = di
	aZ = dh
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = s
	a6 = di
	a7 = dd
t:
	H = aY
	I = aZ
	J = a0
	K = a1
	L = a2
	N = a3
	ac = a4
	O = a5
	P = 0
	Q = a6
	R = a7
u:
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dx {
		goto Q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy
	if dy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	if R == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dF {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dG
	if dG != 0 {
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ad = I
	ae = J
	af = K
	ag = L
	ah = N
	ai = O
e:
	dH = m.G1
	Fn277(m, dH+22434, ad, dH+2009)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = 0
	bE = eV
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
ay:
	if 1073741823 < bE {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	dI = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		S = a8
		T = a9
		U = ba
		V = bb
		W = bc
		X = bd
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	S = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
y:
	if T == 0 {
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if V == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if U == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if X == 0 {
		y = S
		v = b
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dR {
		y = S
		v = b
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dS
	if dS != 0 {
		y = S
		v = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	y = S
	v = b
	goto c
az:
	if z == 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
D:
	bI = 0
	j = m.Env.PyList_New(m, bI)
	a = m.M
	if j != 0 {
		goto ae
	}
	bJ = m.G1
	Fn277(m, bJ+22434, 983, bJ+2009)
	a = m.M
	y = bI
	v = b
	goto c
E:
	if l2 != 1 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bH + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	bi = aD
	goto D
F:
	bh = 0
	dY = m.G1
	dZ = Fn411(m, l3, l1+l2<<2, b+112, bh, b+108, l2, bf, dY+22438, bh)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dZ < bh {
		goto az
	}
	if l2 != 0 {
		bi = z
		goto D
	}
	if z != 0 {
		bi = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC + 107899
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, aC+107279, b+80)
	a = m.M
	goto a
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	goto F
k:
	az = 0
	ad = 984
	ae = az
	af = az
	ag = az
	ah = az
	ai = az
	goto e
af:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aC
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bO, d9)
	a = m.M
	if ea == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	bP = Fn278(m, bj)
	a = m.M
	if bP == 0 {
		goto k
	}
	t = bP
	goto G
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bQ + 1
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bR + 1
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Y = bl
	ak = bk
	bU = b + 112
	bV = 2
	goto ah
S:
	bD = 0
	aY = bD
	aZ = dq
	a0 = dr
	a1 = ds
	a2 = dt
	a3 = du
	a4 = dv
	a5 = dw
	a6 = bD
	a7 = bD
	goto t
b:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	dp = 984
	if F == 0 {
		ad = dp
		ae = B
		af = C
		ag = D
		ah = E
		ai = G
		goto e
	}
	dq = dp
	dr = B
	ds = C
	dt = D
	du = E
	dv = F
	dw = G
	goto S
U:
	if 1073741823 < bm {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	b7 = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b7
	if b7 != 0 {
		aK = aH
		d = aI
		am = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aK = aH
	d = aI
	am = aJ
	goto l
aj:
	b5 = 0
	aF = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aF != 0 {
		goto aF
	}
	al = 0
	x = n
	B = b5
	C = al
	D = al
	E = al
	F = al
	G = al
	goto b
ak:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	b4 = 0
	bm = b3
	aH = b4
	aI = n
	aJ = b4
	goto U
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(ef)+112))
	if b6 == 0 {
		aG = 0
		x = n
		B = b5
		C = aG
		D = aG
		E = aG
		F = aF
		G = aG
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = eg
	aH = -1
	aI = aF
	aJ = b6
	goto U
aG:
	aY = bB
	aZ = 984
	a0 = i
	a1 = e
	a2 = g
	a3 = h
	a4 = d
	a5 = f
	a6 = ay
	a7 = ax
	goto t
V:
	bC = 984
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		H = aU
		I = bC
		J = i
		K = e
		L = g
		N = h
		ac = d
		O = f
		P = aW
		Q = aX
		R = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	H = aU
	I = bC
	J = i
	K = e
	L = g
	N = h
	ac = d
	O = f
	P = aW
	Q = aX
	R = aV
	goto u
i:
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	eQ = Fn281(m)
	a = m.M
	if eQ != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	eR = m.G1
	eS = m.G34
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, eR+56102, b+32)
	a = m.M
aH:
	bB = 0
	if w == bB {
		goto aG
	}
	aU = bB
	aV = ax
	aW = 0
	aX = ay
	goto V
r:
	bA = 0
	aY = bA
	aZ = 986
	a0 = p
	a1 = l
	a2 = o
	a3 = r
	a4 = d
	a5 = f
	a6 = bA
	a7 = bA
	goto t
X:
	dh = 990
	goto ax
g:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if cg <= 1073741823 {
		goto aI
	}
	S = j
	T = i
	U = e
	V = g
	W = h
	X = f
	goto y
al:
	cc = m.T0[am].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cc != 0 {
		Z = q
		c = cc
		goto an
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto g
	}
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = Fn276(m, cd, el)
	a = m.M
	if em != 0 {
		goto aJ
	}
	dq = 984
	dr = i
	ds = e
	dt = g
	du = h
	dv = d
	dw = f
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
	bq = bp
	goto J
am:
	if b8 <= q {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ca {
		bq = bo
		goto J
	}
	cb = ca
	bp = bo
	goto I
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aI:
	ch = cg + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	a8 = j
	bE = ch
	a9 = i
	ba = e
	bb = g
	bc = h
	bd = f
	goto ay
N:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	l = cI
	o = cK
	r = cL
	p = cM
	goto h
ap:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k == 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	at = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	w = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if w != 0 {
		goto aK
	}
	bw = 0
	aS = bw
	aT = ez + 29282
	ax = bw
	ay = bw
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cA + 1
	ap = bv
	aq = cx
	ar = cy
	as = cz
	goto M
aL:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ct {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cv + 1
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cw {
		ap = bu
		aq = aQ
		ar = aP
		as = aO
		goto M
	}
	bv = bu
	cx = aQ
	cy = aP
	cz = aO
	cA = cw
	goto L
K:
	if ao < 5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	es = m.G1
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, es+107363, b)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cq == 4 {
		goto aL
	}
	ao = cq
	goto K
aP:
	if ao < 0 {
		x = c
		B = i
		C = e
		D = g
		E = h
		F = d
		G = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	cr = m.G1
	if ao == 1 {
		goto aQ
	}
	cs = 29282
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cr + cs
	ew = m.G34
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cr+56102, b+16)
	a = m.M
	x = c
	B = i
	C = e
	D = g
	E = h
	F = d
	G = f
	goto b
aQ:
	cs = 107899
	goto aR
aK:
	eB = m.G1
	cF = 0
	A = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if A == 0 {
		aS = 1
		aT = eB + 107899
		ax = 0
		ay = cF
		goto i
	}
	eC = m.G1
	aa = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aa == 0 {
		aS = 2
		aT = eC + 29282
		ax = A
		ay = cF
		goto i
	}
	eD = m.G1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if au == 0 {
		aS = 3
		aT = eD + 29282
		ax = A
		ay = aa
		goto i
	}
	eE = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eF = Fn409(m, eE, 4)
	a = m.M
	if !(0 <= eF) {
		aU = au
		aV = A
		aW = k
		aX = aa
		goto V
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		l = au
		o = aa
		r = A
		p = w
		goto h
	}
	cI = au
	cJ = k
	cK = aa
	cL = A
	cM = w
	goto N
at:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto aS
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cX, eK)
	a = m.M
	if eL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cY = Fn278(m, bx)
	a = m.M
	if cY == 0 {
		goto r
	}
	u = cY
	goto O
au:
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cZ + 1
aT:
	c0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c0 + 1
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	aw = by
	ab = bz
	c3 = 4
	c4 = b + 112
	goto av
aw:
	if de != 0 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df <= aR {
		goto ab
	}
	if aR <= df>>1 {
		goto ab
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR + 1
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(eO+aR<<2))) = s
	e = l
	q = Z
	f = s
	g = o
	h = r
	i = p
	goto d
ab:
	eP = m.Env.PyList_Append(m, j, s)
	a = m.M
	if eP != -1 {
		e = l
		q = Z
		f = s
		g = o
		h = r
		i = p
		goto d
	}
	goto X
	goto X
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
	dx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	fm = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 29282
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, U+107279, b)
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
	Fn277(m, dv+87354, 1057, dv+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29282
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, ae+107279, b+32)
	a = m.M
	goto h
d:
	bb = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d2 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	ax = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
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
	Fn277(m, cV+87354, aH, cV+2009)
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
	dz = Fn411(m, l3, l1+l2<<2, b+64, ar, b+112, l2, ao, dy+87756, ar)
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
	Fn277(m, cS+87354, e, cS+2009)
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
	Fn277(m, cR+87354, aG, cR+2009)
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
	cb = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[37])))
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
	Fn277(m, bV+87354, 1058, bV+2009)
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
	bt = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[38])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[39])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[40])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	bC = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[38])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[41])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[42])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[43])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[44])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[45])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[46])))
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
	cD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[47])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[48])))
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
	cJ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[49])))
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
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, eF, b, eG, bj, bk, bQ, eH, eI, w, aL, eJ, eK, eL, aM, bR int32
	var q, bS, bT, eM, bl, eN, aa, bU, aN, eO, eP, eQ, bV, bW, bX, eR int32
	var eS, eT, bY, r, eU, eV, bm, bn, bZ, b0, b1, b2, J, ab, b3, b4 int32
	var l, b5, b6, b7, b8, b9, ca, cb, cc, eW, bo, cd, eX, eY, ac, ce int32
	var eZ, bp, e0, ad, cf, cg, e1, e2, e3, ch, s, e4, e5, bq, br, ci int32
	var cj, ck, cl, K, ae, cm, cn, n, co, cp, cq, cr, cs, e6, e7, ct int32
	var cu, cv, cw, aO, cx, e8, cy, e9, bs, aP, aQ, aR, cz, aS, g, af int32
	var cA, c, k, e, f, fa, fb, cB, fc, bt, cC, bu, cD, cE, bv, bw int32
	var cF, cG, fd, fe, ff, bx, cH, cI, fg, cJ, fh, cK, fi, fj, fk, fl int32
	var cL, fm, fn, fo, cM, cN, by, i, o, cO, fp, fq, cP, cQ, aT, cR int32
	var fr, cS, bz, cT, cU, ag, fs, ft, fu, fv, cV, cW, fw, fx, fy, aU int32
	var cX, bA, cY, bB, cZ, c0, ah, ai, c1, c2, p, c3, c4, fz, bC, t int32
	var aj, fA, fB, c5, c6, c7, c8, c9, d, j, da, db, dc, dd, fC, de int32
	var fD, fE, fF, fG, ak, bD, df, dg, fH, dh, fI, fJ, fK, fL, fM, di int32
	var fN, dj, fO, al, dk, fP, dl, dm, fQ, fR, L, bE, dn, do, dp, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, dq, dr, f3, N, am, ds int32
	var dt, f4, du, f5, f6, f7, an, bF, dv, dw, f8, dx, f9, ga, gb, gc int32
	var gd, dy, ge, dz, gf, ao, dA, gg, dB, dC, gh, gi, dD, bG, gj, dE int32
	var dF, gk, gl, gm, gn, gp, gq, gr, gs, dG, dH, gt, h, dI, dJ, gu int32
	var gv, O, gw, ap, bH, dK, bI, dL, dM, dN, dO, aq, dP, dQ, bJ, bK int32
	var bL, gx, gy, bM, dR, bN, gz, dS, gA, gB, ar, dT, aV, dU, gC, dV int32
	var gD, dW, gE, dX, gF, gG, as, at, au, dY, dZ, d0, d1, d2, d3, gH int32
	var d4, d5, gI, gJ, gK, P, u, Q, R, S, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, av, aw, ax, ay, az, aA, aB, aC, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ef, eg, x, y, z, A, B, C, D, E, F int32
	var eh, ei, ej, ek, el, em, aD, aE, aF, aG, aH, aI, en, eo, bO, a6 int32
	var a7, a8, a9, ba, bb, ep, T, U, V, W, X, Y, bc, bd, be, bf int32
	var bg, bh, eq, er, G, Z, v, H, I, es, et, eu, ev, ew, ex, bi int32
	var ey, ez, eA, aJ, aK int32
	var gL, gM, gN, eB, eC, gO, gP, eD, eE int64
	var gQ, gR, gS float64
	_, _, _, _, _ = eL, eQ, fv, fy, gK
	bP = 0
	eF = m.G0
	b = eF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	eG = m.G1
	gL = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	if l3 == bP {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto b
	}
	if bj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 22634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 107899
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aN+107279, b+48)
	a = m.M
b:
	eA = m.G1
	Fn3061(m, eA+22622, 193, eA+1860)
	a = m.M
	aJ = b
	aK = 0
g:
	m.G0 = aJ + 112
	return aK
h:
	if I == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bi == 0 {
		aJ = v
		aK = H
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		aJ = v
		aK = H
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		aJ = v
		aK = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aJ = v
	aK = H
	goto g
J:
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eq {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = er
	if er != 0 {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	G = bc
	Z = bd
	v = be
	H = bg
	I = bh
	goto h
d:
	if W == 0 {
		G = T
		Z = U
		v = V
		H = X
		I = Y
		goto h
	}
	bc = T
	bd = U
	be = V
	bf = W
	bg = X
	bh = Y
	goto J
i:
	ep = m.G1
	Fn3061(m, ep+22622, ba, ep+1860)
	a = m.M
	T = a6
	U = a7
	V = a8
	W = a9
	X = 0
	Y = bb
	goto d
K:
	bO = 0
	a6 = bO
	a7 = q
	a8 = b
	a9 = bO
	ba = 195
	bb = bO
	goto i
r:
	eU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eV = m.G32
	if eU == eV {
		goto am
	}
	J = 0
	ab = r
	b3 = b + 108
	b4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	l = Fn3059(m, ab, b3, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	b9 = 0
	if l != 0 {
		goto ao
	}
	ca = 0
	a6 = ca
	a7 = q
	a8 = b
	a9 = ca
	ba = 195
	bb = b9
	goto i
ap:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aq
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bX, eS)
	a = m.M
	if eT == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bY = Fn3064(m, bl)
	a = m.M
	if bY == 0 {
		goto K
	}
	r = bY
	goto r
ar:
	if w == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bS + 1
as:
	bT = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[51])))
	bl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[52])))
	eN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eM, bl, eN)
	a = m.M
	if aa == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		r = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
	r = aa
	goto r
G:
	if l2 != 1 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	q = aM
	goto t
H:
	eH = m.G1
	eI = Fn3150(m, l3, l1+l2<<2, b+104, b+100, l2, bj, eH+22634)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eI < 0 {
		goto ar
	}
	if l2 != 0 {
		q = w
		goto t
	}
	if w != 0 {
		q = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 22634
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 107899
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aL+107279, b+80)
	a = m.M
	goto b
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto H
am:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b0 + 1
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	J = bn
	ab = bm
	b3 = b + 104
	b4 = 2
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	eW = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[53])))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		ac = bo
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[53])))
	ac = eY
ax:
	ce = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[51])))
	bp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[54])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, bp, e0)
	a = m.M
	if ad == 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		s = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	s = ad
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = m.G32
	if e4 == e5 {
		goto az
	}
	K = 0
	ae = s
	cm = b + 108
	cn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	n = Fn3059(m, ae, cm, cn)
	a = m.M
	if K == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	if n != 0 {
		goto aB
	}
	en = 198
	eo = 0
aC:
	a6 = 0
	a7 = l
	a8 = b
	a9 = ac
	ba = en
	bb = eo
	goto i
Q:
	en = 198
	eo = b9
	goto aC
ay:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aD
	}
	e1 = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cg, e2)
	a = m.M
	if e3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ch = Fn3064(m, bp)
	a = m.M
	if ch == 0 {
		goto Q
	}
	s = ch
	goto O
az:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	K = br
	ae = bq
	cm = b + 104
	cn = 2
	goto aA
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G11
	if cs == e6 {
		goto aG
	}
	e7 = m.G13
	if cs != e7 {
		goto aH
	}
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if ct <= 1073741823 {
		goto aI
	}
	aS = 0
	g = n
	af = 0
v:
	cA = 0
	c = ac
	k = aS
	e = cA
	f = cA
a:
	if af != 0 {
		goto aJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa != fb {
		goto aK
	}
	if cB <= k {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fc+k<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cC < 1073741824 {
		cE = cC
		bv = bt
		goto S
	}
	bw = bt
T:
	i = bw
	o = k + 1
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G13
	if cO == fp {
		goto aM
	}
	fq = m.G11
	if cO != fq {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cP != 2 {
		ag = cP
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		cS = cQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
	fr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = fr
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cT <= 1073741823 {
		bB = bz
		cZ = cT
		c0 = aT
		goto V
	}
	ah = bz
	ai = aT
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		d = ah
		j = ai
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = ah
		c8 = i
		c9 = ai
		goto X
	}
	d = ah
	j = ai
k:
	if e == 0 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	fC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[55])))
	if d == de {
		goto y
	}
	fD = m.G5
	if d == fD {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = m.G33
	if fE != fF {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fG != 1 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = ak & 32
	df = int32(uint32(ak)>>2) & 7
	if df == 1 {
		goto aR
	}
	if df != 2 {
		goto aS
	}
	if bD == 0 {
		goto aT
	}
	if ak&64 != 0 {
		goto aU
	}
	dg = 28
aV:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(d+dg))))
	al = fH
l:
	if al == 40 {
		goto y
	}
Y:
	f4 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[56])))
	if d == du {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = m.G33
	if f5 != f6 {
		goto aW
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f7 != 1 {
		k = o
		e = j
		f = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = an & 32
	dv = int32(uint32(an)>>2) & 7
	if dv == 1 {
		goto aX
	}
	if dv != 2 {
		goto aY
	}
	if bF == 0 {
		goto aZ
	}
	if an&64 != 0 {
		goto a0
	}
	dw = 28
a1:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dw))))
	ao = f8
m:
	if ao != 41 {
		k = o
		e = j
		f = d
		goto a
	}
z:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G27
	gi = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[57])))
	if dC != gh {
		goto a2
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto a3
	}
	gj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = gj
e:
	if h != 0 {
		goto a4
	}
	as = c
	at = 202
	au = 0
n:
	dY = 0
	av = as
	aw = dY
	ax = at
	ay = j
	az = d
	aA = dY
	aB = g
	aC = au
A:
	if aB == 0 {
		x = av
		y = aw
		z = b
		A = ax
		B = ay
		C = az
		D = l
		E = aA
		F = aC
		goto B
	}
	aW = av
	aX = aw
	aY = b
	aZ = ax
	a0 = ay
	a1 = az
	a2 = l
	a3 = aA
	a4 = aB
	a5 = aC
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ef {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eg
	if eg != 0 {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	x = aW
	y = aX
	z = aY
	A = aZ
	B = a0
	C = a1
	D = a2
	E = a3
	F = a5
B:
	if E == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto D
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if F == 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aD = x
	aE = z
	aF = A
	aG = B
	aH = C
	aI = D
o:
	a6 = aH
	a7 = aI
	a8 = aE
	a9 = aD
	ba = aF
	bb = aG
	goto i
Z:
	av = d8
	aw = d9
	ax = ea
	ay = eb
	az = ec
	aA = ed
	aB = ee
	aC = 0
	goto A
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	d8 = P
	d9 = 0
	ea = 198
	eb = Q
	ec = R
	ed = 0
	ee = S
	goto Z
ab:
	if 1073741823 < bs {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	cz = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	g = aQ
	af = aR
	goto v
aH:
	cw = 0
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO != 0 {
		goto a6
	}
	cx = 0
	P = ac
	u = n
	Q = cw
	R = cx
	S = cx
	goto c
aI:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	cv = 0
	bs = cu
	aP = cv
	aQ = n
	aR = cv
	goto ab
a6:
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	if cy == 0 {
		P = ac
		u = n
		Q = cw
		R = 0
		S = aO
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = e9
	aP = -1
	aQ = aO
	aR = cy
	goto ab
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	d2 = 198
	d3 = 0
	gH = Fn3163(m)
	a = m.M
	if gH != 0 {
		d8 = c
		d9 = d3
		ea = d2
		eb = e
		ec = f
		ed = t
		ee = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ
	d4 = m.G1
	if t != 0 {
		goto a7
	}
	d5 = 29282
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, d4+56102, b+32)
	a = m.M
	av = c
	aw = d3
	ax = d2
	ay = e
	az = f
	aA = t
	aB = g
	aC = 0
	goto A
a9:
	gC = m.G14
	dV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dV {
		goto ba
	}
	gD = m.G14
	*(*int32)(unsafe.Add(a, uint32(gD))) = dV + 1
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	gE = m.G14
	if dW <= 1073741823 {
		goto bb
	}
	T = d
	U = l
	V = b
	W = h
	X = gE
	Y = j
	goto d
j:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[53])))
	fh = m.G26
	if c != cJ {
		goto bc
	}
	T = f
	U = l
	V = b
	W = c
	X = fh
	Y = e
	goto d
aJ:
	cF = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cF != 0 {
		i = cF
		o = k
		goto aL
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto j
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = Fn3083(m, cG, fe)
	a = m.M
	if ff != 0 {
		goto bd
	}
	bx = 0
	aW = c
	aX = bx
	aY = b
	aZ = 198
	a0 = e
	a1 = f
	a2 = l
	a3 = bx
	a4 = g
	a5 = bx
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cE + 1
	bw = bv
	goto T
aK:
	if cB <= k {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+k<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cD {
		bw = bu
		goto T
	}
	cE = cD
	bv = bu
	goto S
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G27
	if cK != fi {
		goto be
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fk = m.G14
	fl = m.G26
	if fj&1 != 0 {
		goto bf
	}
	cL = fk
bg:
	by = cL
af:
	bc = f
	bd = l
	be = b
	bf = c
	bg = by
	bh = e
	goto J
bh:
	aD = c
	aE = b
	aF = 205
	aG = e
	aH = f
	aI = l
	goto o
be:
	fm = m.G25
	if cK != fm {
		goto bi
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fn = m.G14
	fo = m.G26
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto bj
	}
	cM = fn
bk:
	by = cM
	goto af
bf:
	cL = fl
	goto bg
bi:
	cN = m.Env.PyObject_RichCompare(m, c, cJ, int32(2))
	a = m.M
	if cN == 0 {
		goto bh
	}
	by = cN
	goto af
bj:
	cM = fo
	goto bk
X:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c7
	j = c9
	goto k
aN:
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	t = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t != 0 {
		goto bl
	}
	dZ = 0
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
	ah = bB
	ai = c0
	goto W
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bn:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= cY {
		ah = bA
		ai = aU
		goto W
	}
	bB = bA
	cZ = cY
	c0 = aU
	goto V
U:
	if ag < 3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fs = m.G1
	ft = m.G34
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+107363, b)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cU == 2 {
		goto bm
	}
	ag = cU
	goto U
bo:
	if ag < 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cV = m.G1
	if ag == 1 {
		goto bp
	}
	cW = 29282
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV + cW
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cV+56102, b+16)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
bp:
	cW = 107899
	goto bq
bl:
	aj = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aj == 0 {
		dZ = 1
		goto ac
	}
	fA = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fB = Fn3159(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		av = c
		aw = aj
		ax = 198
		ay = e
		az = f
		aA = t
		aB = g
		aC = p
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		d = aj
		j = t
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		d = aj
		j = t
		goto k
	}
	c7 = aj
	c8 = p
	c9 = t
	goto X
E:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	k = o
	e = j
	f = d
	goto a
f:
	if N != 0 {
		am = N
		goto E
	}
	as = c
	at = 200
	au = 0
	goto n
br:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if do != 0 {
		goto bs
	}
	dr = dq
bt:
	f3 = m.Env.PyLong_FromLong(m, dr+1)
	a = m.M
	N = f3
	goto f
aP:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[56])))
	f2 = m.G5
	if f1 != f2 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
y:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G27
	fR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[57])))
	if dm != fQ {
		goto bu
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE&1 == 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dn {
		am = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dn + 1
	am = L
	goto E
aQ:
	dk = 0
	fP = m.Env.PyObject_RichCompare(m, d, de, int32(2))
	a = m.M
	dl = Fn3167(m, fP)
	a = m.M
	if dk <= dl {
		goto bw
	}
	as = c
	at = 199
	au = dk
	goto n
aS:
	if bD == 0 {
		goto bx
	}
	if ak&64 != 0 {
		goto by
	}
	di = 28
bz:
	dj = d + di
bA:
	fO = *(*int32)(unsafe.Add(a, uint32(dj)))
	al = fO
	goto l
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	al = fM
	goto l
aR:
	if bD == 0 {
		goto bB
	}
	if ak&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh))))
	al = fI
	goto l
aU:
	dg = 20
	goto aV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	al = fK
	goto l
bC:
	dh = 20
	goto bD
bx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dj = fN
	goto bA
by:
	di = 20
	goto bz
bw:
	if dl == 0 {
		goto Y
	}
	goto y
bu:
	fX = m.G25
	if dm != fX {
		goto bE
	}
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(gR, float64(1)))
	a = m.M
	N = fY
	goto f
bv:
	do = bE & 2
	dp = int32(uint32(bE) >> 3)
	if dp == 1 {
		goto br
	}
	if dp != 2 {
		goto bF
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eB = gM<<30 | gN
	if do != 0 {
		goto bG
	}
	eC = eB
bH:
	fS = m.Env.PyLong_FromLongLong(m, eC+1)
	a = m.M
	N = fS
	goto f
bF:
	fT = m.G27
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	N = fW
	goto f
bG:
	eC = 0 - eB
	goto bH
bE:
	fZ = m.Env.PyNumber_InPlaceAdd(m, c, L)
	a = m.M
	N = fZ
	goto f
bs:
	dr = 0 - dq
	goto bt
aW:
	dA = 0
	gg = m.Env.PyObject_RichCompare(m, d, du, int32(2))
	a = m.M
	dB = Fn3167(m, gg)
	a = m.M
	if dA <= dB {
		goto bI
	}
	as = c
	at = 201
	au = dA
	goto n
aY:
	if bF == 0 {
		goto bJ
	}
	if an&64 != 0 {
		goto bK
	}
	dy = 28
bL:
	dz = d + dy
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(dz)))
	ao = gf
	goto m
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
	ao = gd
	goto m
aX:
	if bF == 0 {
		goto bN
	}
	if an&64 != 0 {
		goto bO
	}
	dx = 28
bP:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+dx))))
	ao = f9
	goto m
a0:
	dw = 20
	goto a1
bN:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	ao = gb
	goto m
bO:
	dx = 20
	goto bP
bJ:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dz = ge
	goto bM
bK:
	dy = 20
	goto bL
bI:
	if dB == 0 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	gt = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	h = gt
	goto e
a2:
	gq = m.G25
	if dC != gq {
		goto bT
	}
	gS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gS, float64(-1)))
	a = m.M
	h = gr
	goto e
a3:
	dE = bG & 2
	dF = int32(uint32(bG) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eD = gO<<30 | gP
	if dE != 0 {
		goto bV
	}
	eE = eD
bW:
	gk = m.Env.PyLong_FromLongLong(m, eE+-1)
	a = m.M
	h = gk
	goto e
bU:
	gl = m.G27
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	h = gp
	goto e
bV:
	eE = 0 - eD
	goto bW
bT:
	gs = m.Env.PyNumber_InPlaceSubtract(m, c, dD)
	a = m.M
	h = gs
	goto e
bR:
	dH = 0 - dG
	goto bS
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	gu = m.G5
	gv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[53])))
	if h == gu {
		goto ai
	}
	gw = m.G5
	if O == gw {
		goto ai
	}
	if h == O {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ap != bH {
		goto bX
	}
	aq = int32(uint32(ap) >> 3)
bY:
	if aq == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if aq == 1 {
		goto bZ
	}
	dP = aq << 2
	dQ = 8
	bJ = h + dP + dQ
	bK = aq
	bL = O + dP + dQ
b0:
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = gx - gy
	if uint32(bK) < 2 {
		ar = bM
		goto aj
	}
	dR = -4
	if bM == 0 {
		bJ = bJ + dR
		bK = bK + -1
		bL = bL + dR
		goto b0
	}
	ar = bM
aj:
	if ar == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if ap&2 != 0 {
		goto b1
	}
	dT = ar
b2:
	aV = dT
F:
	dU = int32(uint32(aV) >> 31)
b3:
	if dU == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	goto a9
bZ:
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ar = gA - gB
	goto aj
ai:
	bN = 0
	gz = m.Env.PyObject_RichCompare(m, h, O, bN)
	a = m.M
	dS = Fn3167(m, gz)
	a = m.M
	if bN <= dS {
		dU = dS
		goto b3
	}
	as = h
	at = 203
	au = bN
	goto n
bX:
	dK = 3
	bI = ap & dK
	dL = bH & dK
	if !(uint32(bI) <= uint32(dL)) {
		aV = -1
		goto F
	}
	if !(uint32(dL) <= uint32(bI)) {
		aV = 1
		goto F
	}
	dM = 3
	dN = int32(uint32(ap) >> (uint(dM) % 32))
	dO = (dN - int32(uint32(bH)>>(uint(dM)%32))) * (1 - bI)
	if dO != 0 {
		aV = dO
		goto F
	}
	aq = dN
	goto bY
b1:
	dT = 0 - ar
	goto b2
bb:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	gF = m.G14
	if dX != 0 {
		T = d
		U = l
		V = b
		W = h
		X = gF
		Y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	gG = m.G14
	T = d
	U = l
	V = b
	W = h
	X = gG
	Y = j
	goto d
a7:
	d5 = 107899
	goto a8
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, dI, b, bi, aM, aN, bj, aO, bk, aP, bl, dJ, dK, bm, dL, ah int32
	var bn, aQ, bo, dM, ai, bp, aR, dN, aj, dO, dP, dQ, ak, bq, br, al int32
	var bs, bt, am, bu, aS, aT, aU, bv, dR, an, bw, aV, dS, ao, bx, ap int32
	var L, f, A, dT, dU, S, dV, N, dW, by, bz, bA, dX, dY, dZ, aq int32
	var bB, bC, ar, bD, bE, bF, bG, bH, d0, aW, d1, T, bI, bJ, d2, d3 int32
	var d4, bK, aX, bL, d5, d6, bM, bN, as, bO, d7, aY, at, bP, d8, bQ int32
	var au, bR, bS, U, d9, ea, eb, ec, aZ, bT, bU, bV, ed, ee, ef, V int32
	var bW, W, bX, X, bY, av, g, eg, aw, Y, eh, Z, ei, aa, ej, bZ int32
	var ek, el, b0, b1, B, c, e, em, b2, en, b3, eo, b4, ep, h, b5 int32
	var eq, b6, er, es, a0, et, eu, b7, ev, b8, ew, ex, ey, ez, i, b9 int32
	var ca, O, eA, a1, C, eB, cb, a2, cc, a3, cd, eC, ax, j, k, eD int32
	var eE, ce, d, cf, eF, eG, ay, cg, ch, ci, cj, ck, eH, eI, eJ, a4 int32
	var eK, eL, cl, eM, cm, eN, eO, eP, eQ, P, cn, az, co, cp, cq, cr int32
	var cs, ct, cu, D, aA, cv, eR, E, w, eS, cw, eT, eU, eV, eW, eX int32
	var a5, cx, a6, cy, eY, cz, a7, cA, eZ, e0, a8, aB, e1, a9, e2, ab int32
	var cB, cC, e3, e4, e5, cD, n, e6, e7, ba, bb, cE, cF, cG, cH, cI int32
	var ac, Q, cJ, cK, cL, cM, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT int32
	var cU, x, cV, aC, cW, cX, cY, cZ, ad, c0, c1, bf, bg, c2, c3, c4 int32
	var e8, e9, fa, fb, fc, y, fd, fe, aD, aE, c5, c6, c7, c8, c9, R int32
	var ae, da, bh, db, dc, dd, de, df, o, p, dg, dh, di, aF, F, G int32
	var H, l, I, J, K, aG, dj, dk, aH, dl, dm, aI, dn, do, dp, dq int32
	var dr, q, r, s, t, u, v, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, z, aJ, dC, dD, aK, dE, dF, aL, dG, dH, af int32
	var ff, fg int64
	_, _, _, _, _, _ = dQ, dW, dZ, ec, ef, fc
	ag = 0
	dI = m.G0
	b = dI - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bi = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	if l3 == ag {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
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
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 61530
	dW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	by = N + 7868
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto al
	}
	bz = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto an
	}
	bA = N + 29282
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, N+107279, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	bF = m.G1
	Fn3061(m, bF+61518, 452, bF+1860)
	a = m.M
	af = 0
h:
	m.G0 = b + 160
	return af
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		af = z
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		af = z
		goto h
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		af = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	af = z
	goto h
c:
	if q == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if s == 0 {
		z = r
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		z = r
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		z = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = r
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dr = m.G1
	Fn3061(m, dr+61518, I, dr+1860)
	a = m.M
	q = F
	r = 0
	s = G
	t = H
	u = J
	v = K
	goto c
K:
	aF = 0
	F = aF
	G = dg
	H = aF
	l = dh
	I = di
	J = aF
	K = aF
	goto b
a:
	dg = 0
	dh = o
	di = p
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G32
	if fd == fe {
		goto ap
	}
	c9 = b + 132
	R = 0
	ae = y
	da = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	bh = Fn3059(m, ae, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if R == 0 {
		goto x
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto x
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if bh != 0 {
		z = bh
		goto d
	}
	o = dd
	p = 455
	goto a
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G13
	if bL == d5 {
		goto as
	}
	d6 = m.G11
	if bL != d6 {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bM != 3 {
		U = bM
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		aY = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = d7
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	at = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bP {
		bQ = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bP + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = d8
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	B = as
	c = au
	e = at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	em = m.G5
	if B != em {
		h = B
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b2 + 1
ay:
	en = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < b3 {
		goto O
	}
	eo = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = b4
	if b4 != 0 {
		goto O
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
O:
	h = L
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b5 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	b6 = b + 132
	er = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[61])))
	es = m.G42
	a0 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if er != a0 {
		goto az
	}
	b7 = 24
aA:
	ev = m.G42
	b8 = *(*int32)(unsafe.Add(a, uint32(ev+b7)))
	if b8 == 0 {
		goto P
	}
	ew = m.G42
	ex = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, ew, b6, -2147483646, 0)
	a = m.M
	i = ex
aB:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i != 0 {
		goto aC
	}
	ca = 0
	F = h
	G = ca
	H = ca
	l = b9
	I = 464
	J = c
	K = e
	goto b
Q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[51])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[62])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aW, d1)
	a = m.M
	if T == bG {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	y = T
	goto L
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+87)))
	if dU&4 == A {
		goto Q
	}
	S = 0
	dV = m.Env.PyObject_Size(m, f)
	a = m.M
	switch dV + 1 {
	case 0:
		F = S
		G = S
		H = S
		l = A
		I = 454
		J = S
		K = S
		goto b
	default:
		goto Q
	case 4:
		goto ar
	}
G:
	switch l2 + -1 {
	case 0:
		aS = 0
		aT = ag
		goto R
	case 1:
		bt = ag
		goto S
	case 2:
		goto aF
	default:
		goto ai
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
H:
	dJ = m.G1
	dK = Fn3150(m, l3, l1+l2<<2, b+128, b+112, l2, aM, dJ+61530)
	a = m.M
	if dK < 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm != 0 {
		aQ = bm
		goto aG
	}
	dL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[63])))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aQ = ah
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		aR = bo
		goto aI
	}
	dM = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aR = ai
aI:
	if l2 != 0 {
		ap = aQ
		L = aR
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		ap = aQ
		L = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 61530
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 107899
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+107279, b+80)
	a = m.M
	goto k
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto H
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto I
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto J
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if aS != 0 {
		aV = aS
		goto aO
	}
	dR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[63])))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	aV = an
aO:
	if aT != 0 {
		ap = aV
		L = aT
		goto i
	}
	dS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[64])))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = aV
	L = ao
	goto i
S:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	aS = am
	aT = bt
	goto R
aF:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	bt = al
	goto S
aj:
	by = N + 8549
	goto ak
al:
	bz = 1
	goto am
an:
	bA = N + 107899
	goto ao
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bJ, d3)
	a = m.M
	if d4 != 0 {
		goto aT
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	o = bK
	p = 455
	goto a
T:
	aX = Fn3064(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		y = aX
		goto L
	}
	o = 0
	p = 455
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	c4 = 0
	e8 = Fn3163(m)
	a = m.M
	if e8 != 0 {
		o = c4
		p = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+56102, b+64)
	a = m.M
	o = c4
	p = av
	goto a
at:
	av = 459
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g == 0 {
		o = A
		p = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	Y = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	eh = m.G1
	if Y != 0 {
		goto aU
	}
	bf = 0
	bg = eh + 29282
	goto y
aV:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aW:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
aX:
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		B = V
		c = X
		e = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bY + 1
	B = V
	c = X
	e = W
	goto e
N:
	if U < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	d9 = m.G1
	ea = m.G34
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+107363, b+32)
	a = m.M
	o = A
	p = 459
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS == 3 {
		goto aV
	}
	U = bS
	goto N
aY:
	aZ = 0
	bT = 459
	if U < aZ {
		o = aZ
		p = bT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	bU = m.G1
	if U == 1 {
		goto aZ
	}
	bV = 29282
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + bV
	ed = m.G34
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, bU+56102, b+48)
	a = m.M
	o = aZ
	p = bT
	goto a
aZ:
	bV = 107899
	goto a0
aU:
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	ei = m.G1
	if Z == 0 {
		bf = 1
		bg = ei + 107899
		goto y
	}
	aa = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ej = m.G1
	if aa == 0 {
		bf = 2
		bg = ej + 29282
		goto y
	}
	bZ = 0
	ek = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	el = Fn3159(m, ek, 3)
	a = m.M
	if !(bZ <= el) {
		dg = bZ
		dh = g
		di = av
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = Y
	c = aa
	e = Z
	goto e
P:
	ey = m.G42
	ez = m.Env.PyObject_VectorcallDict(m, ey, b6, int32(-2147483646), int32(0))
	a = m.M
	i = ez
	goto aB
az:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+85)))
	if et&8 == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	b7 = eu
	goto aA
aC:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(O)+92))
	a1 = eA
a1:
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C == 0 {
		goto a2
	}
	eB = m.G5
	if C != eB {
		goto a3
	}
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cb != 0 {
		a1 = cb
		goto a1
	}
	a2 = 0
	ax = a2
	j = a2
	k = a2
a4:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[65])))
	ce = 0
	d = Fn3056(m, eE, ce, ce)
	a = m.M
	if d != 0 {
		goto a5
	}
	D = 468
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	cv = *(*int32)(unsafe.Add(a, uint32(O)+88))
	eR = m.G52
	if cv == aA {
		x = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	w = *(*int32)(unsafe.Add(a, uint32(eR)))
	if E == w {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if cw&67108864 == 0 {
		goto a6
	}
	eT = Fn3151(m, E, w)
	a = m.M
	a8 = eT
W:
	if a8 == 0 {
		x = D
		goto f
	}
z:
	aB = m.G1
	Fn3061(m, aB+61518, D, aB+1860)
	a = m.M
	Fn3160(m, O, b+152, b+148, b+156)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[62])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a9, e2)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		n = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB + 1
	n = ab
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e7 = m.G32
	if e6 == e7 {
		goto a8
	}
	cI = -2147483647
	ac = n
	Q = 0
	cJ = b + 132
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	cK = Fn3059(m, ac, cJ, cI)
	a = m.M
	if Q == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if cK == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn3156(m, O, j, ax, k)
	a = m.M
	q = h
	r = cK
	s = d
	t = i
	u = c
	v = e
	goto c
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + 1
ba:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bb:
	eC = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ax = C
	j = a3
	k = eC
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, eG, b+128, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if ay == 0 {
		D = 469
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ck = b + 128 | 4
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[61])))
	eJ = m.G33
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eI != a4 {
		goto bd
	}
	cl = 24
be:
	eM = m.G33
	cm = *(*int32)(unsafe.Add(a, uint32(eM+cl)))
	if cm == 0 {
		goto ae
	}
	eN = m.G33
	eO = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, eN, ck, -2147483645, 0)
	a = m.M
	P = eO
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if P != 0 {
		goto bg
	}
	D = 470
	goto V
ae:
	eP = m.G33
	eQ = m.Env.PyObject_VectorcallDict(m, eP, ck, int32(-2147483645), int32(0))
	a = m.M
	P = eQ
	goto bf
bd:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+85)))
	if eK&8 == 0 {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	cl = eL
	goto be
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(O)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	if az == co {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = h
	r = P
	s = d
	t = i
	u = c
	v = e
	goto c
f:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ax
	if aC == 0 {
		goto E
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ad = 0
	if k == ad {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = h
	G = d
	H = i
	l = ad
	I = x
	J = c
	K = e
	goto b
a6:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto j
	}
	if -1 < cw {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if eW&1073741824 == 0 {
		goto j
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eX&64 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a5 == 0 {
		goto bh
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cx < 1 {
		x = D
		goto f
	}
	a6 = a5 + 16
	cy = cx
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eY == w {
		goto z
	}
	cz = cy + -1
	if cz == 0 {
		x = D
		goto f
	}
	a6 = a6 + 4
	cy = cz
	goto bi
j:
	e0 = m.Env.PyErr_GivenExceptionMatches(m, E, w)
	a = m.M
	a8 = e0
	goto W
bh:
	a7 = E
bj:
	if a7 == 0 {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cA != w {
		a7 = cA
		goto bj
	}
	goto z
bk:
	eZ = m.G23
	a8 = base.B2i32(w == eZ)
	goto W
B:
	x = 473
	goto f
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bl
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cC, e4)
	a = m.M
	if e5 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cD = Fn3064(m, a9)
	a = m.M
	if cD == 0 {
		goto B
	}
	n = cD
	goto X
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cE + 1
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	cI = 2
	ac = ba
	Q = bb
	cJ = b + 128
	goto a9
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	c9 = b + 128
	R = aD
	ae = aE
	da = 2
	goto aq
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dt, b, du, am, an, aR, dv, dw, q, af, dx, dy, dz, ag, aS int32
	var x, aT, dA, ao, dB, G, aU, ah, dC, dD, dE, aV, aW, aX, dF, dG int32
	var dH, aY, k, dI, dJ, ap, aq, aZ, a0, a1, a2, a3, H, y, a4, d int32
	var a5, a6, a7, a8, a9, dK, ar, dL, I, ba, bb, bc, dM, dN, dO, as int32
	var dP, J, at, bd, be, dQ, au, dR, K, bf, bg, bh, dS, dT, dU, av int32
	var dV, L, aw, bi, bj, dW, ax, dX, N, bk, bl, dY, dZ, d0, bm, bn int32
	var l, d1, d2, ay, az, bo, bp, bq, br, O, z, bs, bt, j, bu, bv int32
	var bw, bx, by, ai, bz, d3, bA, bB, P, d4, d5, bC, bD, bE, bF, r int32
	var bG, d6, Q, d7, d8, d9, ea, eb, h, bH, bI, bJ, bK, ec, ed, bL int32
	var ee, ef, eg, R, bM, bN, bO, bP, bQ, eh, ei, bR, aj, bS, bT, bU int32
	var bV, bW, bX, bY, ej, aA, ek, S, bZ, b0, b1, el, em, en, aB, eo int32
	var T, aC, b2, b3, ep, aD, eq, U, b4, b5, er, es, et, b6, i, b7 int32
	var eu, aE, ev, V, b8, b9, ew, ex, ey, ca, n, ez, eA, aF, aG, cb int32
	var cc, cd, ce, W, A, cf, cg, B, ch, ci, cj, ck, cl, X, cm, cn int32
	var eB, eC, aH, aI, co, cp, cq, cr, C, cs, Y, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, eD, aJ, eE, Z, cD, cE, eF, eG, eH, cF, o int32
	var eI, eJ, aK, aL, cG, cH, cI, cJ, aa, cK, D, cL, e, cM, cN, cO int32
	var cP, eK, eL, eM, eN, cQ, cR, cS, s, cT, cU, eO, aM, eP, ab, cV int32
	var cW, eQ, eR, eS, cX, p, eT, eU, aN, aO, cY, cZ, c0, c1, E, ac int32
	var c2, c3, f, c4, c5, c6, c7, eV, eW, eX, eY, c8, c9, da, t, db int32
	var eZ, e0, e1, dc, dd, de, e2, e3, df, e4, e5, ad, dg, aP, u, v int32
	var ak, F, dh, di, dj, dk, dl, c, dm, g, dn, do, w, al, dp, dq int32
	var dr, ae int32
	var e6, ds int64
	_, _, _, _ = dz, dE, d4, ei
	aQ = 0
	dt = m.G0
	b = dt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	du = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e6
	if l3 == aQ {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 5050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 107899
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ah+107279, b)
	a = m.M
d:
	dr = m.G1
	Fn3396(m, dr+5027, 92, dr+2957)
	a = m.M
	ae = 0
f:
	m.G0 = b + 64
	return ae
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		ae = w
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		ae = w
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ae = w
	goto f
b:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		w = g
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		w = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = g
	goto g
a:
	dm = m.G1
	Fn3396(m, dm+5027, c, dm+2957)
	a = m.M
	g = 0
	goto b
h:
	c = 94
	goto a
k:
	bY = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[68])))
	aA = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[70])))
	ek = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aA, ek)
	a = m.M
	if S == 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if bZ < 1073741824 {
		goto au
	}
	if d == S {
		goto l
	}
B:
	cC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[68])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[71])))
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aJ, eE)
	a = m.M
	if Z == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		o = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
	o = Z
C:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eJ = m.G32
	if eI == eJ {
		goto aw
	}
	aa = o
	cK = b + 60
	D = 0
	cL = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	e = Fn3393(m, aa, cK, cL)
	a = m.M
	if D == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if e != 0 {
		goto ay
	}
	c = 101
	goto a
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d2 = m.G32
	if d1 == d2 {
		goto az
	}
	O = l
	z = 0
	bs = b + 60
	bt = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	j = Fn3393(m, O, bs, bt)
	a = m.M
	if z == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if j != 0 {
		goto aB
	}
	c = 95
	goto a
p:
	bn = m.G1
	Fn3396(m, bn+5027, 93, bn+2957)
	a = m.M
	w = 0
	goto g
q:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G32
	if dI == dJ {
		goto aC
	}
	a3 = b + 60
	H = k
	y = 0
	a4 = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	d = Fn3393(m, H, a3, a4)
	a = m.M
	if y == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if d == 0 {
		goto p
	}
	a9 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[72])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if ba < 1073741824 {
		goto aF
	}
	if d != I {
		goto s
	}
e:
	bj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ax, dX)
	a = m.M
	if N == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		l = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bk + 1
	l = N
	goto n
aH:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto aI
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aX, dG)
	a = m.M
	if dH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aY = Fn3399(m, ao)
	a = m.M
	if aY == 0 {
		goto p
	}
	k = aY
	goto q
aJ:
	if q == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
t:
	aT = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	ao = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[69])))
	dB = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ao, dB)
	a = m.M
	if G == 0 {
		goto aH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		k = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
	k = G
	goto q
z:
	if l2 != 1 {
		goto as
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	x = ag
	goto t
A:
	dv = m.G1
	dw = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, am, dv+5050)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dw < 0 {
		goto aJ
	}
	if l2 != 0 {
		x = q
		goto t
	}
	if q != 0 {
		x = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 5050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 107899
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, af+107279, b+32)
	a = m.M
	goto d
ar:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto A
aC:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ + 1
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	a3 = b + 56
	H = ap
	y = aq
	a4 = 2
	goto aD
s:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[68])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[74])))
	dR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, au, dR)
	a = m.M
	if K == 0 {
		goto aO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf < 1073741824 {
		goto aP
	}
	if d == K {
		goto e
	}
	goto k
H:
	if 1073741823 < at {
		goto I
	}
	bd = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if d != J {
		goto s
	}
	goto e
aE:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aQ
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bc, dN)
	a = m.M
	if dO == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	as = Fn3399(m, ar)
	a = m.M
	if as == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	J = as
	at = dP
	goto H
aF:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	J = I
	at = bb
	goto H
I:
	if d == J {
		goto e
	}
	goto s
J:
	if 1073741823 < aw {
		goto K
	}
	bi = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if d != L {
		goto k
	}
	goto e
aO:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aR
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bh, dT)
	a = m.M
	if dU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	av = Fn3399(m, au)
	a = m.M
	if av == 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	L = av
	aw = dV
	goto J
aP:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	L = K
	aw = bg
	goto J
K:
	if d != L {
		goto k
	}
	goto e
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bl, dZ)
	a = m.M
	if d0 != 0 {
		goto aS
	}
	c = 95
	goto a
L:
	bm = Fn3399(m, ax)
	a = m.M
	if bm != 0 {
		l = bm
		goto n
	}
	c = 95
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	O = ay
	z = az
	bs = b + 56
	bt = 2
	goto aA
aB:
	by = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[75])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[76])))
	if bz < 1 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if d3 != 16 {
		goto N
	}
	bA = m.G1
	bB = bz + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[76]))) = bB
	P = *(*int32)(unsafe.Add(a, uint32(bA+940532+bB<<2)+760))
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(P))) = ds
	d4 = m.Env.PyObject_Init(m, P, ai)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	r = P
aV:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aW:
	d6 = m.G2
	Q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[77])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[78])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[80])))
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81])))
	h = Fn3401(m, d7, d6+1755, d8, r, d9, ea, eb)
	a = m.M
	if h == 0 {
		R = r
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ed)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	if ec == bL {
		goto aX
	}
	ee = m.G1
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+58699)
	a = m.M
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto i
	}
	bW = h
aZ:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
i:
	bX = m.G1
	Fn3396(m, bX+5027, 95, bX+2957)
	a = m.M
	g = 0
	goto b
aX:
	eh = m.G5
	ei = Fn3414(m, h, eh, b+56)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(bR)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == bR {
		goto aY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		g = aj
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		g = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = aj
	goto b
u:
	bM = m.G1
	Fn3396(m, bM+33818, 95, bM+2957)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ == 0 {
		bW = j
		goto aZ
	}
	goto i
N:
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+152))
	bC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, ai, 0)
	a = m.M
	if bC != 0 {
		r = bC
		goto aV
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		R = bD
		goto u
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	R = bF
	goto u
j:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto R
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if v == 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	dl = m.G1
	Fn3396(m, dl+5027, ak, dl+2957)
	a = m.M
	g = 0
	goto b
l:
	b3 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[82])))
	eq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aD, eq)
	a = m.M
	if U == 0 {
		goto a0
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		i = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	i = U
S:
	b7 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[73])))
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aE, ev)
	a = m.M
	if V == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
	n = V
T:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = m.G32
	if ez == eA {
		goto a2
	}
	W = n
	A = 0
	cf = b + 60
	cg = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = Fn3393(m, W, cf, cg)
	a = m.M
	if A == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	cl = 98
	if B == 0 {
		cB = cl
		goto V
	}
	X = Fn3508(m, B)
	a = m.M
	if X == 0 {
		v = B
		ak = cl
		F = i
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = m.G32
	if eB == eC {
		goto a4
	}
	C = 0
	cs = b + 60
	Y = i
	ct = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	cu = Fn3393(m, Y, cs, ct)
	a = m.M
	if C == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if cu != 0 {
		g = cu
		goto b
	}
	c = 98
	goto a
Z:
	if 1073741823 < aC {
		goto aa
	}
	b2 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if d != T {
		goto B
	}
	goto l
at:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ab
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, b1, em)
	a = m.M
	if en != 0 {
		goto a6
	}
	c = 97
	goto a
au:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	T = S
	aC = b0
	goto Z
ab:
	aB = Fn3399(m, aA)
	a = m.M
	if aB != 0 {
		goto a7
	}
	c = 97
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = aB
	aC = eo
	goto Z
aa:
	if d != T {
		goto B
	}
	goto l
a0:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, b5, es)
	a = m.M
	if et != 0 {
		goto a8
	}
	c = 98
	goto a
ac:
	b6 = Fn3399(m, aD)
	a = m.M
	if b6 != 0 {
		i = b6
		goto S
	}
	c = 98
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
V:
	v = 0
	ak = cB
	F = i
	goto j
ad:
	cB = 98
	goto V
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a9
	}
	ew = m.G20
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b9, ex)
	a = m.M
	if ey == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ca = Fn3399(m, aE)
	a = m.M
	if ca == 0 {
		goto ad
	}
	n = ca
	goto T
a2:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cb + 1
ba:
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	W = aF
	A = aG
	cf = b + 56
	cg = 2
	goto a3
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	C = aI
	cs = b + 56
	Y = aH
	ct = 2
	goto a5
av:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ag
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cE, eG)
	a = m.M
	if eH != 0 {
		goto be
	}
	c = 101
	goto a
ag:
	cF = Fn3399(m, aJ)
	a = m.M
	if cF != 0 {
		o = cF
		goto C
	}
	c = 101
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	aa = aK
	cK = b + 56
	D = aL
	cL = 2
	goto ax
ay:
	eK = m.G26
	if e == eK {
		goto ai
	}
	eL = m.G14
	if e == eL {
		goto ai
	}
	eM = m.G5
	if e != eM {
		goto bh
	}
ai:
	eN = m.G26
	cS = base.B2i32(e == eN)
bi:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if cS != 0 {
		goto bj
	}
	if 1073741823 < s {
		goto aj
	}
	cT = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	cU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[68])))
	aM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[71])))
	eP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aM, eP)
	a = m.M
	if ab == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		p = ab
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
	p = ab
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eU = m.G32
	if eT == eU {
		goto bl
	}
	E = 0
	ac = p
	c2 = b + 60
	c3 = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	f = Fn3393(m, ac, c2, c3)
	a = m.M
	if E == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto al
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c7
	if c7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	if f != 0 {
		goto bn
	}
	c = 102
	goto a
bh:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bi
	}
	v = cQ
	ak = 101
	F = e
	goto j
c:
	g = u
	goto b
am:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aP
	goto c
bj:
	if 1073741823 < s {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		u = e
		goto c
	}
	aP = e
	goto am
bk:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto an
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cW, eR)
	a = m.M
	if eS != 0 {
		goto bo
	}
	c = 102
	goto a
an:
	cX = Fn3399(m, aM)
	a = m.M
	if cX != 0 {
		p = cX
		goto ak
	}
	c = 102
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bl:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY + 1
bp:
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cZ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cZ + 1
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto ao
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	E = aO
	ac = aN
	c2 = b + 56
	c3 = 2
	goto bm
bn:
	eV = m.G26
	if f == eV {
		goto ap
	}
	eW = m.G14
	if f == eW {
		goto ap
	}
	eX = m.G5
	if f != eX {
		goto br
	}
ap:
	eY = m.G26
	da = base.B2i32(f == eY)
bs:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if da != 0 {
		goto bt
	}
	if 1073741823 < t {
		goto aq
	}
	db = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[83])))
	e1 = m.Env.PyObject_HasAttrWithError(m, d, e0)
	a = m.M
	switch e1 + 1 {
	case 0:
		c = 103
		goto a
	case 1:
		goto bu
	default:
	}
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		g = dc
		goto b
	}
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	g = de
	goto b
br:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bs
	}
	v = c8
	ak = 102
	F = f
	goto j
bu:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[84])))
	df = m.Env.PyObject_HasAttrWithError(m, d, e3)
	a = m.M
	if df != -1 {
		goto bv
	}
	c = 104
	goto a
bt:
	if 1073741823 < t {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	if t == 1073741823 {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		aP = f
		goto am
	}
	u = f
	goto c
bv:
	e4 = m.G14
	e5 = m.G26
	if df != 0 {
		goto bw
	}
	ad = e4
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		g = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dg + 1
	g = ad
	goto b
bw:
	ad = e5
	goto bx
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eZ, b, bX, e0, aL, bY, bh, bZ, bi, b0, e1, e2, bj, b1, bk, b2 int32
	var aM, e3, e4, e5, e6, e7, b3, bl, bm, b4, e8, b5, b6, bn, S, T int32
	var e9, fa, fb, fc, b7, U, aN, b8, e, b9, ca, fd, bo, fe, Z, cb int32
	var cc, ff, fg, fh, cd, s, fi, fj, bp, bq, ce, cf, cg, ch, aa, ci int32
	var cj, V, ck, i, cl, cm, cn, co, br, bs, cp, fk, fl, cq, cr, cs int32
	var aO, fm, ct, fn, bt, aP, aQ, aR, cu, aS, f, ab, bu, j, k, l int32
	var t, fo, fp, cv, fq, bv, cw, bw, cx, cy, bx, by, cz, cA, fr, fs int32
	var ft, ac, cB, cC, cD, cE, cF, cG, cH, cI, fu, D, cJ, fv, cK, fw int32
	var fx, fy, fz, fA, cL, cM, fB, fC, cN, fD, cO, fE, fF, p, cP, cQ int32
	var cR, fG, fH, q, cS, bz, cT, cU, cV, cW, fI, fJ, cX, cY, fK, fL int32
	var cZ, c0, c1, c2, c3, fM, fN, fO, fP, c4, c5, fQ, fR, ad, c6, c7 int32
	var aT, c8, aU, u, c9, da, db, fS, bA, fT, ae, dc, dd, fU, fV, fW int32
	var de, v, fX, fY, bB, bC, df, dg, dh, di, af, dj, dk, W, dl, n int32
	var dm, dn, do, dp, E, ag, dq, fZ, f0, dr, ds, dt, aV, du, f1, dv int32
	var f2, aW, aX, bD, aY, dw, aZ, c, ah, F, g, h, f3, f4, dx, f5 int32
	var bE, dy, bF, dz, bG, dA, bH, dB, dC, f6, f7, f8, dD, dE, dF, dG int32
	var d, dH, f9, ga, dI, dJ, a0, dK, gb, dL, bI, dM, dN, ai, gc, gd int32
	var ge, gf, bJ, dO, dP, gg, gh, gi, a1, dQ, bK, dR, dS, bL, dT, aj int32
	var ak, dU, dV, o, dW, dX, gj, bM, G, al, dY, gk, gl, dZ, d0, d1 int32
	var d2, d3, H, X, d4, d5, d6, d7, gm, a2, d8, d9, ea, gn, eb, ec int32
	var gp, gq, gr, am, an, ao, ap, aq, ed, ee, ef, eg, eh, ei, ej, ek int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, ar, as, at, au, av, aw, ax, ay int32
	var az, a3, a4, a5, a6, a7, a8, a9, ba, bb, el, em, I, J, K, L int32
	var N, O, P, Q, en, eo, aA, ep, eq, er, aB, aC, aD, aE, es, et int32
	var eu, ev, ew, ex, ey, bV, w, x, y, Y, z, R, aF, A, B, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bW, aG int32
	var aH, eO, eP, C, r, bc, eQ, eR, bd, eS, eT, aI, be, gs, gt, gu int32
	var bf, eU, eV, bg, eW, eX, eY, aJ, aK int32
	var gv int64
	_, _, _, _, _, _ = e5, fz, gf, gi, gr, gu
	eZ = m.G0
	b = eZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e0
	gv = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	if l3 == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto c
	}
	if aL == 0 {
		goto M
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto N
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM + 78923
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM + 29282
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aM+107279, b+64)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	eY = m.G1
	Fn4659(m, eY+78896, 1267, eY+1823)
	a = m.M
	aJ = 0
	aK = b
e:
	m.G0 = aK + 144
	return aJ
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf == 0 {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eV
	if eV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 78923
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 29282
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, be+107279, b+96)
	a = m.M
	goto c
ax:
	aI = S + 2
	goto a
ay:
	aI = S + 3
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b8 = 0
	e = m.Env.PySet_New(m, b8)
	a = m.M
	if e != 0 {
		goto az
	}
	b9 = m.G1
	Fn4659(m, b9+78896, 1272, b9+1823)
	a = m.M
	C = b8
	r = b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if bc == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if bd == 0 {
		aJ = C
		aK = r
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eS {
		aJ = C
		aK = r
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT
	if eT != 0 {
		aJ = C
		aK = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aJ = C
	aK = r
	goto e
O:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bn = l2
		goto aA
	}
	bl = l2
	bm = b + 136 + l2<<2
	b4 = b3
aB:
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if e8 == 0 {
		aI = bl
		goto a
	}
	b5 = bl + 1
	b6 = b4 + -1
	if b6 != 0 {
		bl = b5
		bm = bm + 4
		b4 = b6
		goto aB
	}
	bn = b5
aA:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = bn
	T = b + 136 + bn<<2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e9 == 0 {
		aI = S
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fa != 0 {
		goto aD
	}
	aI = S + 1
	goto a
au:
	e6 = m.G1
	e7 = Fn4926(m, l3, bY, b+120, b+136, l2, aL, e6+78923)
	a = m.M
	if e7 < 0 {
		goto c
	}
	goto O
M:
	if l2 != 2 {
		goto aw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	goto f
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	e1 = m.G1
	e2 = Fn4926(m, l3, bY, b+120, b+136, l2, aL, e1+78923)
	a = m.M
	if e2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto O
av:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	goto N
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fb == 0 {
		goto ax
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fc == 0 {
		goto ay
	}
	b7 = S + 4
	if b7 != 2 {
		S = b7
		T = T + 16
		goto aC
	}
	goto f
az:
	ca = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[87])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[88])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if Z == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		s = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb + 1
	s = Z
P:
	fi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fj = m.G32
	if fi == fj {
		goto aJ
	}
	aa = s
	ci = -2147483647
	cj = b + 124
	V = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	ck = 0
	i = Fn4655(m, aa, cj, ci, ck)
	a = m.M
	if V == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	br = 1274
	bs = 0
	if i != 0 {
		goto aL
	}
	aB = 0
	aC = bs
	aD = e
	aE = br
h:
	es = 0
	et = aB
	eu = es
	ev = aC
	ew = aD
	ex = aE
	ey = es
aM:
	bV = 0
	w = bV
	x = et
	y = eu
	Y = ev
	z = bV
	R = ew
	aF = ex
	A = ey
	B = bV
i:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if x == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	eN = m.G1
	Fn4659(m, eN+78896, aF, eN+1823)
	a = m.M
	bW = 0
	if Y == bW {
		C = bW
		r = b
		goto g
	}
	aG = bW
	aH = Y
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eO {
		C = aG
		r = b
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eP
	if eP != 0 {
		C = aG
		r = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	C = aG
	r = b
	goto g
T:
	er = 0
	aB = er
	aC = er
	aD = e
	aE = 1274
	goto h
aI:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aN
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cc, fg)
	a = m.M
	if fh == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cd = Fn4666(m, bo)
	a = m.M
	if cd == 0 {
		goto T
	}
	s = cd
	goto P
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	aa = bp
	ci = 2
	cj = b + 120
	V = bq
	goto aK
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = m.G11
	if cp == fk {
		goto aQ
	}
	fl = m.G13
	if cp != fl {
		goto aR
	}
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq <= 1073741823 {
		goto aS
	}
	aS = 0
	f = i
	ab = 0
x:
	bu = 0
	j = bu
	k = bu
	l = bu
	t = aS
y:
	if ab != 0 {
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fp = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo != fp {
		goto aU
	}
	if cv <= t {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(fq+t<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cw < 1073741824 {
		cy = cw
		bx = bv
		goto V
	}
	by = bv
W:
	aU = t + 1
	u = by
aV:
	if j == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	db = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[87])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bA, fT)
	a = m.M
	if ae == 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		v = ae
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc + 1
	v = ae
X:
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G32
	if fX == fY {
		goto aX
	}
	af = v
	dj = b + 124
	dk = -2147483647
	W = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	dl = 0
	n = Fn4655(m, af, dj, dk, dl)
	a = m.M
	if W == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	E = 0
	ag = 1275
	if n == E {
		ej = ag
		ek = E
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = m.G11
	if dq == fZ {
		goto aZ
	}
	f0 = m.G13
	if dq != f0 {
		goto a0
	}
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr <= 1073741823 {
		goto a1
	}
	aZ = 0
	c = n
	ah = 0
B:
	F = aZ
	g = k
	h = l
a2:
	if ah != 0 {
		goto a3
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f3 != f4 {
		goto a4
	}
	if dx <= F {
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f5+F<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dy < 1073741824 {
		bG = bE
		dA = dy
		goto aa
	}
	bH = bE
ab:
	dG = F + 1
	d = bH
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G13
	if dH == f9 {
		goto a6
	}
	ga = m.G11
	if dH != ga {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI != 2 {
		ai = dI
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dK {
		dL = dJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gb
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dM <= 1073741823 {
		dS = a0
		bL = bI
		dT = dM
		goto ad
	}
	aj = a0
	ak = bI
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		H = aj
		X = ak
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d1 = d
		d2 = aj
		d3 = ak
		goto af
	}
	H = aj
	X = ak
l:
	if g == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	gm = m.Env.PySet_Add(m, e, H)
	a = m.M
	if gm == 0 {
		F = dG
		g = H
		h = X
		goto a2
	}
	a2 = 0
	a3 = u
	a4 = c
	a5 = a2
	a6 = a2
	a7 = H
	a8 = X
	a9 = a2
	ba = 1273
	bb = a2
a9:
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	I = a3
	J = a4
	K = a5
	L = a6
	N = a7
	O = a9
	P = ba
	Q = bb
E:
	if N == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	aA = 0
	if I == aA {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = J
	x = K
	y = L
	Y = aA
	z = O
	R = e
	aF = P
	A = f
	B = Q
	goto i
ag:
	if 1073741823 < bt {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	cu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = aP
	f = aQ
	ab = aR
	goto x
aR:
	aO = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aO == 0 {
		aB = i
		aC = bs
		aD = e
		aE = br
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	if ct != 0 {
		goto ba
	}
	et = i
	eu = 0
	ev = bs
	ew = e
	ex = br
	ey = aO
	goto aM
aS:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	cs = 0
	bt = cr
	aP = cs
	aQ = i
	aR = cs
	goto ag
ba:
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = fn
	aP = -1
	aQ = aO
	aR = ct
	goto ag
m:
	if aw == 0 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = ax
		P = ay
		Q = az
		goto E
	}
	a3 = ar
	a4 = as
	a5 = at
	a6 = au
	a7 = av
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	goto a9
G:
	ar = u
	as = bO
	at = 0
	au = bP
	av = bQ
	aw = bR
	ax = bS
	ay = bT
	az = bU
	goto m
Z:
	bN = 0
	bO = bN
	bP = bN
	bQ = k
	bR = l
	bS = bN
	bT = ej
	bU = ek
	goto G
ah:
	ej = 1275
	ek = 0
	goto Z
ai:
	ar = u
	as = ed
	at = ee
	au = 0
	av = ef
	aw = eg
	ax = eh
	ay = ag
	az = ei
	goto m
b:
	ed = am
	ee = an
	ef = ao
	eg = ap
	eh = 0
	ei = aq
	goto ai
aj:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto ak
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	gn = Fn4931(m)
	a = m.M
	if gn != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	eb = m.G1
	if G != 0 {
		goto bc
	}
	ec = 29282
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	gp = m.G34
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, eb+56102, b+32)
	a = m.M
bb:
	bO = c
	bP = G
	bQ = g
	bR = h
	bS = 0
	bT = ag
	bU = 0
	goto G
j:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if l == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	fu = m.G1
	D = Fn5000(m, fu+950820, e, U)
	a = m.M
	if D != 0 {
		goto be
	}
	aT = 1278
K:
	c8 = m.G1
	Fn4659(m, c8+78896, aT, c8+1823)
	a = m.M
	aG = 0
	aH = e
	goto S
aT:
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cz != 0 {
		aU = t
		u = cz
		goto aV
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto j
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = Fn4694(m, cA, fs)
	a = m.M
	if ft != 0 {
		goto bf
	}
	ac = 0
	ar = j
	as = ac
	at = ac
	au = ac
	av = k
	aw = l
	ax = ac
	ay = 1274
	az = ac
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
	by = bx
	goto W
aU:
	if cv <= t {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cx {
		by = bw
		goto W
	}
	cy = cx
	bx = bw
	goto V
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fv = m.G44
	if cJ != fv {
		cK = m.G1
		fw = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + 13096
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
		fx = m.G16
		fy = *(*int32)(unsafe.Add(a, uint32(fx)))
		fz = m.Env.PyErr_Format(m, fy, cK+29047, b+48)
		a = m.M
		aB = 0
		aC = e
		aD = D
		aE = 1278
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	fB = m.G26
	if fA != 0 {
		ad = fB
		goto an
	}
	fC = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[90])))
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cO == 0 {
		goto bg
	}
	fE = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, aN, cN)
	a = m.M
	p = fE
bh:
	cP = 1279
	if p == 0 {
		aT = cP
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
bi:
	cR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = m.Env.PyObject_VectorcallMethod(m, fH, b+120, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto L
	}
	bz = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		cU = bz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT
bj:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if q == 0 {
		aT = cP
		goto K
	}
	cW = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[93])))
	cX = Fn4981(m, q, fJ)
	a = m.M
	if cX < cW {
		c7 = cW
		goto ao
	}
	if cX != 0 {
		goto bk
	}
	cY = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[94])))
	cZ = Fn4981(m, q, fL)
	a = m.M
	if cZ < cY {
		c7 = cY
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	if cZ != 0 {
		goto n
	}
bl:
	fR = m.G14
	ad = fR
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6 + 1
bm:
	aG = ad
	aH = e
	goto S
ao:
	aB = c7
	aC = e
	aD = q
	aE = 1279
	goto h
bg:
	fF = m.Env.PyObject_GetAttr(m, aN, cN)
	a = m.M
	p = fF
	goto bh
n:
	fM = m.G26
	if U == fM {
		goto aq
	}
	fN = m.G14
	if U == fN {
		goto aq
	}
	fO = m.G5
	if U != fO {
		goto bn
	}
aq:
	fP = m.G26
	c5 = base.B2i32(U == fP)
bo:
	fQ = m.G26
	if c5 != 0 {
		ad = fQ
		goto an
	}
	goto bl
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
bn:
	c4 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bo
	}
	aT = 1279
	goto K
aW:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, dd, fV)
	a = m.M
	if fW == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn4666(m, bA)
	a = m.M
	if de == 0 {
		goto ah
	}
	v = de
	goto X
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	af = bB
	dj = b + 120
	dk = 2
	W = bC
	goto aY
as:
	if 1073741823 < bD {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	dw = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aZ = aW
	c = aX
	ah = aY
	goto B
a0:
	aV = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aV != 0 {
		goto bs
	}
	du = 0
	ed = du
	ee = n
	ef = k
	eg = l
	eh = du
	ei = E
	goto ai
a1:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	dt = 0
	aW = dt
	aX = n
	bD = ds
	aY = dt
	goto as
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	if dv == 0 {
		am = aV
		an = n
		ao = k
		ap = l
		aq = E
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = -1
	aX = aV
	bD = f2
	aY = dv
	goto as
k:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	k = g
	l = h
	t = aU
	goto y
a3:
	dB = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dB != 0 {
		dG = F
		d = dB
		goto a5
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = Fn4694(m, dC, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	dD = 0
	bO = c
	bP = dD
	bQ = g
	bR = h
	bS = dD
	bT = ag
	bU = E
	goto G
aa:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
	bH = bG
	goto ab
a4:
	if dx <= F {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+F<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dz {
		bH = bF
		goto ab
	}
	bG = bF
	dA = dz
	goto aa
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
af:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	H = d2
	X = d3
	goto l
a7:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o == 0 {
		am = c
		an = d
		ao = g
		ap = h
		aq = E
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	G = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto bu
	}
	d8 = 0
	goto aj
ad:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dT + 1
	aj = dS
	ak = bL
	goto ae
bv:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dR {
		aj = a1
		ak = bK
		goto ae
	}
	dS = a1
	bL = bK
	dT = dR
	goto ad
ac:
	if ai < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+107363, b)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = E
	goto b
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 2 {
		goto bv
	}
	ai = dN
	goto ac
bx:
	bJ = 0
	if ai < bJ {
		am = c
		an = d
		ao = g
		ap = h
		aq = bJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dO = m.G1
	if ai == 1 {
		goto by
	}
	dP = 29282
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO + dP
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dO+56102, b+16)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = bJ
	goto b
by:
	dP = 107899
	goto bz
bu:
	al = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		d8 = 1
		goto aj
	}
	dY = 0
	gk = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gl = Fn4934(m, gk, 2)
	a = m.M
	if !(dY <= gl) {
		ar = u
		as = c
		at = dY
		au = G
		av = g
		aw = h
		ax = al
		ay = ag
		az = o
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		H = G
		X = al
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		H = G
		X = al
		goto l
	}
	d1 = o
	d2 = G
	d3 = al
	goto af
bc:
	ec = 107899
	goto bd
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
	base.MemoryCopy(m, b+64, cd+801440, int32(136))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87756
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
	eu = m.Env.PyErr_Format(m, et, g+107279, b)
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
	Fn5981(m, bJ+87246, 414, bJ+1665)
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
	Fn5981(m, b7+87246, 463, b7+1665)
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
	o = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[95])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[96])))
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
	f = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[97])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[98])))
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
	m.Env.PyErr_SetString(m, eq, eo+53379)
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
	cf = Fn6038(m, l3, l1+l2<<2, b+64, b+208, l2, s, ce+87756)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, i+107279, b+32)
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
	bF = g + 107899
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
func Fn6958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, cn, b, co, j, D, E, au, F, av, G, cp, cq, cr, H, aw int32
	var cs, ct, ax, cu, cv, cw, cx, ay, cy, cz, cA, cB, az, cC, cD, cE int32
	var cF, aA, cG, cH, cI, cJ, aB, cK, cL, cM, cN, I, aC, cO, cP, aD int32
	var cQ, cR, cS, cT, aE, cU, cV, cW, cX, aF, cY, cZ, c0, c1, aG, c2 int32
	var c3, c4, c5, aH, c6, c7, c8, c9, aI, da, db, dc, dd, aJ, de, df int32
	var dg, dh, aK, di, dj, dk, dl, aL, dm, dn, do, dp, aM, dq, dr, ds int32
	var dt, aN, du, dv, dw, J, aO, dx, dy, aP, dz, dA, dB, dC, aQ, dD int32
	var dE, dF, dG, aR, dH, dI, aS, r, aT, s, aU, dJ, aV, dK, aW, t int32
	var aX, dL, aY, dM, aZ, u, dN, K, dO, L, a0, N, a1, dP, O, a2 int32
	var dQ, dR, a3, dS, dT, dU, dV, a4, dW, dX, dY, dZ, a5, d0, d1, d2 int32
	var d3, a6, d4, d5, d6, d7, a7, d8, d9, ea, eb, P, a8, ec, ed, a9 int32
	var ee, ef, eg, eh, ba, ei, ej, ek, el, bb, em, en, eo, ep, bc, eq int32
	var er, es, et, bd, eu, ev, ew, ex, be, ey, ez, eA, eB, bf, eC, eD int32
	var eE, eF, bg, eG, eH, eI, eJ, bh, eK, eL, eM, eN, bi, eO, eP, eQ int32
	var eR, bj, eS, eT, eU, Q, bk, eV, eW, bl, eX, eY, eZ, e0, bm, e1 int32
	var e2, e3, e4, bn, e5, e6, bo, v, bp, R, bq, e7, br, e8, bs, S int32
	var bt, e9, bu, fa, bv, w, fb, fc, fd, f, g, h, bw, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, x, bx, fe, by, bz, y, ff, fg, bA, bB, bC int32
	var bD, bE, c, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, z, d int32
	var b6, fh, fi, fj, b7, fk, fl, fm, n, b8, fn, fo, fp, fq, e, o int32
	var p, b9, ca, k, l, cb, q, i, cc, cd, ar, A, ce, cf, cg, ch int32
	var B, fr, fs, ft, as, C, ci, cj, ck, cl, cm int32
	_, _, _ = fd, ff, ft
	at = 0
	cn = m.G0
	b = cn - 288
	m.G0 = b
	base.MemoryFill(m, b+176, at, int32(108))
	co = m.G1
	base.MemoryCopy(m, b+64, co+822336, int32(112))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 62903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 29282
	fb = m.G16
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, w+107279, b)
	a = m.M
d:
	as = 0
q:
	C = *(*int32)(unsafe.Add(a, uint32(b+176+as)))
	if C == 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	ck = as + 4
	if ck != 108 {
		as = ck
		goto q
	}
	cl = m.G1
	Fn6255(m, cl+62838, 3515, cl+2714)
	a = m.M
	cm = 0
r:
	m.G0 = b + 288
	return cm
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 62903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, B+107279, b+32)
	a = m.M
	goto d
b:
	bw = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+268))
	U = *(*int32)(unsafe.Add(a, uint32(b)+264))
	V = *(*int32)(unsafe.Add(a, uint32(b)+260))
	W = *(*int32)(unsafe.Add(a, uint32(b)+256))
	X = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+244))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+224))
	af = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+200))
	al = *(*int32)(unsafe.Add(a, uint32(b)+196))
	am = *(*int32)(unsafe.Add(a, uint32(b)+192))
	an = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	x = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[100])))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[101])))
	if bx < 1 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if fe != 116 {
		goto m
	}
	by = m.G1
	bz = bx + -1
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101]))) = bz
	y = *(*int32)(unsafe.Add(a, uint32(by+965924+bz<<2)+uint32(_consts[104])))
	base.MemoryFill(m, y, int32(0), int32(116))
	ff = m.Env.PyObject_Init(m, y, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	c = y
s:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aq
	bF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ao
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bH {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bH + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = an
	bI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bI {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bI + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = am
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ak
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aj
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ah
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bO {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bQ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ad
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bS {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bS + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ab
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bU {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bV {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bV + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Y
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bY + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b3 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b4 + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
T:
	z = 3569
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = c
		l = z
		goto a
	}
	b6 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	fi = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[103])))
	fj = m.Env.PyDict_SetItem(m, d, fh, fi)
	a = m.M
	if fj < 0 {
		goto f
	}
	b7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[105])))
	fl = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[103])))
	fm = m.Env.PyDict_SetItem(m, d, fk, fl)
	a = m.M
	if fm < 0 {
		goto f
	}
	n = m.G1
	b8 = 0
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	e = Fn6233(m, n+822448, b8, fn, c, fo, fp, fq)
	a = m.M
	if e == b8 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		q = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		q = e
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = e
	i = c
c:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ar = 0
U:
	A = *(*int32)(unsafe.Add(a, uint32(b+176+ar)))
	if A == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	cg = ar + 4
	if cg != 108 {
		ar = cg
		goto U
	}
	cm = q
	goto r
i:
	if l2 != 2 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	dP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dP != 0 {
		goto X
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a2 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a2 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
X:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dQ != 0 {
		goto Z
	}
	dR = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < a3 {
		goto aa
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = a3 + 1
aa:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dT
Z:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dU != 0 {
		goto ab
	}
	dV = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < a4 {
		goto ac
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = a4 + 1
ac:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dX
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY != 0 {
		goto ad
	}
	dZ = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < a5 {
		goto ae
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = a5 + 1
ae:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d1
ad:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d2 != 0 {
		goto af
	}
	d3 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < a6 {
		goto ag
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = a6 + 1
ag:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d5
af:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d6 != 0 {
		goto ah
	}
	d7 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < a7 {
		goto ai
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = a7 + 1
ai:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d9
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ea != 0 {
		goto aj
	}
	eb = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[99])))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = P
aj:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ec != 0 {
		goto al
	}
	ed = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a9 {
		goto am
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a9 + 1
am:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
al:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eg != 0 {
		goto an
	}
	eh = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ba {
		goto ao
	}
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(ei))) = ba + 1
ao:
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ej
an:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ek != 0 {
		goto ap
	}
	el = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < bb {
		goto aq
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = bb + 1
aq:
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = en
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if eo != 0 {
		goto ar
	}
	ep = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < bc {
		goto as
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bc + 1
as:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = er
ar:
	es = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if es != 0 {
		goto at
	}
	et = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bd {
		goto au
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = bd + 1
au:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ev
at:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ew != 0 {
		goto av
	}
	ex = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < be {
		goto aw
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = be + 1
aw:
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ez
av:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if eA != 0 {
		goto ax
	}
	eB = m.G26
	bf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bf {
		goto ay
	}
	eC = m.G26
	*(*int32)(unsafe.Add(a, uint32(eC))) = bf + 1
ay:
	eD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eD
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if eE != 0 {
		goto az
	}
	eF = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bg {
		goto aA
	}
	eG = m.G14
	*(*int32)(unsafe.Add(a, uint32(eG))) = bg + 1
aA:
	eH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eH
az:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eI != 0 {
		goto aB
	}
	eJ = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bh {
		goto aC
	}
	eK = m.G14
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh + 1
aC:
	eL = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eL
aB:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if eM != 0 {
		goto aD
	}
	eN = m.G14
	bi = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bi {
		goto aE
	}
	eO = m.G14
	*(*int32)(unsafe.Add(a, uint32(eO))) = bi + 1
aE:
	eP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eP
aD:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if eQ != 0 {
		goto aF
	}
	eR = m.G26
	bj = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bj {
		goto aG
	}
	eS = m.G26
	*(*int32)(unsafe.Add(a, uint32(eS))) = bj + 1
aG:
	eT = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eT
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if eU != 0 {
		goto aH
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
aH:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if eV != 0 {
		goto aJ
	}
	eW = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bl {
		goto aK
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = bl + 1
aK:
	eY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eY
aJ:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if eZ != 0 {
		goto aL
	}
	e0 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bm {
		goto aM
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bm + 1
aM:
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e2
aL:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if e3 != 0 {
		goto aN
	}
	e4 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bn {
		goto aO
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bn + 1
aO:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e6
aN:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bo != 0 {
		R = bo
		goto aP
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = v
	R = v
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bq != 0 {
		S = bq
		goto aR
	}
	e7 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < br {
		goto aS
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = br + 1
aS:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	S = bs
aR:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bt != 0 {
		f = bt
		g = S
		h = R
		goto b
	}
	e9 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < bu {
		goto aT
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = bu + 1
aT:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bv
	f = bv
	g = S
	h = R
	goto b
j:
	G = 0
	cp = m.G1
	cq = Fn6687(m, l3, l1+l2<<2, b+64, G, b+176, l2, D, cp+62903, G)
	a = m.M
	if cq < G {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cr != 0 {
		goto aU
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = H
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cs != 0 {
		goto aW
	}
	ct = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ax {
		goto aX
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ax + 1
aX:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
aW:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cw != 0 {
		goto aY
	}
	cx = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ay {
		goto aZ
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = ay + 1
aZ:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cz
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cA != 0 {
		goto a0
	}
	cB = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < az {
		goto a1
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = az + 1
a1:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cD
a0:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cE != 0 {
		goto a2
	}
	cF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aA {
		goto a3
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aA + 1
a3:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cH
a2:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cI != 0 {
		goto a4
	}
	cJ = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aB {
		goto a5
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aB + 1
a5:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cL
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cM != 0 {
		goto a6
	}
	cN = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[99])))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aC {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aC + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
a6:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cO != 0 {
		goto a8
	}
	cP = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aD {
		goto a9
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aD + 1
a9:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cR
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cS != 0 {
		goto ba
	}
	cT = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aE {
		goto bb
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aE + 1
bb:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cV
ba:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cW != 0 {
		goto bc
	}
	cX = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aF {
		goto bd
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aF + 1
bd:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cZ
bc:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c0 != 0 {
		goto be
	}
	c1 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aG {
		goto bf
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aG + 1
bf:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c3
be:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto bg
	}
	c5 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aH {
		goto bh
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aH + 1
bh:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c7
bg:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c8 != 0 {
		goto bi
	}
	c9 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < aI {
		goto bj
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = aI + 1
bj:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = db
bi:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dc != 0 {
		goto bk
	}
	dd = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aJ {
		goto bl
	}
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(de))) = aJ + 1
bl:
	df = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = df
bk:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dg != 0 {
		goto bm
	}
	dh = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aK {
		goto bn
	}
	di = m.G14
	*(*int32)(unsafe.Add(a, uint32(di))) = aK + 1
bn:
	dj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
bm:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dk != 0 {
		goto bo
	}
	dl = m.G14
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto bp
	}
	dm = m.G14
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
bp:
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dn
bo:
	do = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if do != 0 {
		goto bq
	}
	dp = m.G14
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto br
	}
	dq = m.G14
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
br:
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dr
bq:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ds != 0 {
		goto bs
	}
	dt = m.G26
	aN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aN {
		goto bt
	}
	du = m.G26
	*(*int32)(unsafe.Add(a, uint32(du))) = aN + 1
bt:
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dv
bs:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dw != 0 {
		goto bu
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
bu:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dx != 0 {
		goto bw
	}
	dy = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aP {
		goto bx
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aP + 1
bx:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
bw:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dB != 0 {
		goto by
	}
	dC = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < aQ {
		goto bz
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = aQ + 1
bz:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
by:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dF != 0 {
		goto bA
	}
	dG = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < aR {
		goto bB
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = aR + 1
bB:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dI
bA:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aS != 0 {
		s = aS
		goto bC
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r
	s = r
bC:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aU != 0 {
		t = aU
		goto bE
	}
	dJ = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aV {
		goto bF
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = aV + 1
bF:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	t = aW
bE:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aX != 0 {
		u = aX
		goto bG
	}
	dL = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < aY {
		goto bH
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = aY + 1
bH:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aZ
	u = aZ
bG:
	if 1 < uint32(l2) {
		f = u
		g = t
		h = s
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if dN == 0 {
		ch = l2
		goto l
	}
	K = l2 + 1
	if K == 2 {
		f = u
		g = t
		h = s
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b+176+K<<2)))
	if dO == 0 {
		ch = K
		goto l
	}
	f = u
	g = t
	h = s
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	goto j
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	goto k
a:
	cb = m.G1
	Fn6255(m, cb+62838, l, cb+2714)
	a = m.M
	q = 0
	i = k
	goto c
m:
	fg = *(*int32)(unsafe.Add(a, uint32(x)+152))
	bA = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if bA != 0 {
		c = bA
		goto s
	}
	bB = 3515
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		k = bC
		l = bB
		goto a
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	k = bE
	l = bB
	goto a
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		k = c
		l = z
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		k = c
		l = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	l = z
	goto a
}
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, eb, b, e, br, bs, f, bt, bu, bv, aU, aV, bw, bx, ec, ed int32
	var ee, at, by, d, bz, bA, bB, ef, bC, eg, bD, eh, au, ei, ej, ek int32
	var av, bE, bF, el, c, aW, em, en, eo, ep, bG, bH, bI, aw, eq, aX int32
	var A, er, bJ, aY, bK, aZ, bL, es, K, p, q, bM, et, bN, eu, bO int32
	var ev, ew, n, L, bP, bQ, ex, ey, N, bR, bS, bT, bU, a0, bV, a1 int32
	var ez, eA, eB, bW, bX, bY, bZ, eC, ae, a2, b0, b1, O, eD, eE, a3 int32
	var P, af, b2, b3, b4, b5, b6, a4, b7, b8, b9, ag, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, a5, cj, ah, ck, ai, cl, cm, cn, ax, co, cp int32
	var x, r, ay, cq, cr, y, cs, eF, B, z, eG, ct, eH, eI, eJ, eK int32
	var eL, a6, cu, cv, a7, eM, cw, a8, cx, eN, eO, a9, eP, cy, eQ, cz int32
	var eR, eS, az, h, s, eT, cA, eU, cB, eV, eW, g, aA, eX, eY, eZ int32
	var e0, e1, e2, e3, aj, cC, cD, ba, e4, bb, cE, cF, t, bc, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, cG, cH, ff, cI, fg, cJ, fh, fi int32
	var bd, cK, be, fj, fk, cL, bf, cM, C, cN, bg, cO, cP, D, E, ak int32
	var Q, fl, cQ, fm, fn, cR, fo, fp, fq, fr, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, F, G, R, c0, bh, fs, c1, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, fC, fD, aB, l, bi, bj, al, aC, fE, c2, c3, c4, c5, aD int32
	var fF, c6, c7, fG, bk, c8, bl, fH, o, aE, bm, aF, H, aG, c9, da int32
	var fI, aH, db, aI, aJ, aK, fJ, dc, fK, dd, fL, de, fM, bn, bo, bp int32
	var bq, df, fN, dg, dh, fO, di, u, dj, fP, fQ, dk, dl, fR, fS, am int32
	var dm, dn, do, dp, dq, fT, fU, an, dr, ds, S, dt, du, aL, i, j int32
	var k, dv, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, ao, ap, aq, ar int32
	var T, U, V, W, X, Y, aN, dF, dG, Z, aa, ab, ac, v, w, aO int32
	var dH, dI, aP, dJ, dK, dL, dM, dN, dO, dP, aQ, aR, as, aS, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, aT, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, I, J int32
	_, _, _ = ek, fe, fG
	ad = 0
	eb = m.G0
	b = eb - 80
	m.G0 = b
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == ad {
		I = b
		J = ad
		goto c
	}
	br = 1
	if br < l2 {
		goto aj
	}
	bs = br
ak:
	f = m.Env.PyTuple_FromArray(m, l1+4, bs+-1)
	a = m.M
	if f != 0 {
		goto al
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		I = b
		J = ad
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu == 0 {
		d4 = b
		d5 = ad
		goto D
	}
	I = b
	J = ad
c:
	m.G0 = I + 80
	return J
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	ea = m.G1
	Fn8953(m, ea+94922, 380, ea+1770)
	a = m.M
	I = b
	J = 0
	goto c
D:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = d4
	J = d5
	goto c
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	if l3 == bv {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU <= -1 {
		goto d
	}
	if aU == 0 {
		goto G
	}
	if l2 == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	bx = 0
	ec = m.G1
	ed = Fn9114(m, l3, l1+l2<<2, b+48, e, b+36, bx, aU, ec+95387, 1)
	a = m.M
	if ed < bx {
		goto an
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = ee
ao:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bA + 1
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bB + 1
aq:
	ef = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[110])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bD == 0 {
		goto ar
	}
	eh = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, d, bC)
	a = m.M
	c = eh
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	if c != 0 {
		goto at
	}
	aW = 0
	Z = e
	aa = aW
	ab = 381
	ac = f
	v = aW
	w = aW
e:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if w == 0 {
		goto q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dN {
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dO
	if dO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	dP = m.G1
	Fn8953(m, dP+94922, ab, dP+1770)
	a = m.M
	aQ = Z
	aR = 0
	as = aa
	aS = ac
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
I:
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	if c == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		goto t
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aT == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d2 {
		I = b
		J = aR
		goto c
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	if d3 != 0 {
		I = b
		J = aR
		goto c
	}
	d4 = b
	d5 = aR
	goto D
aj:
	bs = l2
	goto ak
ar:
	el = m.Env.PyObject_GetAttr(m, d, bC)
	a = m.M
	c = el
	goto as
an:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if av == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 107899
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, au+107279, b)
	a = m.M
	goto d
G:
	if l2 < 1 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	d = at
	goto ao
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	em = m.G26
	if c == em {
		goto L
	}
	en = m.G14
	if c == en {
		goto L
	}
	eo = m.G5
	if c != eo {
		goto aw
	}
L:
	ep = m.G26
	bI = base.B2i32(c == ep)
ax:
	if bI == 0 {
		goto ay
	}
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	aX = eq
az:
	A = *(*int32)(unsafe.Add(a, uint32(aX)))
	if A == 0 {
		goto aA
	}
	er = m.G5
	if A != er {
		goto aB
	}
aA:
	bJ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bJ != 0 {
		aX = bJ
		goto az
	}
	aY = 0
	K = aY
	p = aY
	q = aY
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bM + 1
aD:
	et = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[111])))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bO == 0 {
		goto aE
	}
	ev = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, d, bN)
	a = m.M
	n = ev
aF:
	if n == 0 {
		goto M
	}
	L = m.Env.PyNumber_Add(m, n, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	N = m.Env.PyObject_VectorcallMethod(m, ey, b+48, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if N != 0 {
		goto aG
	}
	ah = 384
h:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	x = N
	r = ah
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cs = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	eF = m.G19
	if cs != 0 {
		goto aH
	}
	i = r
	j = y
	k = 0
a:
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = K
	if aM == 0 {
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto w
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto x
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		ao = x
		ap = i
		aq = j
		ar = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ao = x
	ap = i
	aq = j
	ar = k
j:
	T = e
	U = ao
	V = ap
	W = f
	X = aq
	Y = ar
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN == 0 {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dF {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dG
	if dG != 0 {
		Z = T
		aa = U
		ab = V
		ac = W
		v = X
		w = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = T
	aa = U
	ab = V
	ac = W
	v = X
	w = Y
	goto e
R:
	dE = 0
	ao = dE
	ap = dC
	aq = dE
	ar = dD
	goto j
aw:
	bG = 0
	bH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bG <= bH {
		bI = bH
		goto ax
	}
	dC = 382
	dD = bG
	goto R
k:
	c0 = m.G1
	Fn8953(m, c0+94922, r, c0+1770)
	a = m.M
	Fn9165(m, aw, b+76, b+68, b+72)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G33
	if bh != fs {
		goto aI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		l = c
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
	l = c
S:
	bi = 389
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bj == -1 {
		i = bi
		j = y
		k = l
		goto a
	}
	al = b + 63
	aC = bj
aJ:
	fE = m.G1
	c2 = 100
	c3 = base.I32_div_s(aC, c2)
	c4 = aC - c3*c2
	c5 = c4 >> 31
	aD = c4 ^ c5 - c5
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE+494592+aD<<1))))
	*(*uint16)(unsafe.Add(a, uint32(al+-3))) = uint16(fF)
	c6 = al + -2
	if 198 < uint32(aC+99) {
		al = c6
		aC = c3
		goto aJ
	}
	c7 = al + -3
	fG = base.B2i32(uint32(aD) < 10)
	if uint32(aD) < 10 {
		goto aK
	}
	bk = c7
aL:
	c8 = b + 62 - bk
	if -1 < bj {
		o = c8
		aE = bk
		goto aM
	}
	if uint32(aD) < 10 {
		goto aN
	}
	bl = al + -4
aO:
	fH = 45
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fH)
	o = c8 + 1
	aE = bl
aM:
	if o == 1 {
		goto aP
	}
	bm = 0
	if bm < o {
		goto aQ
	}
	aF = bm
aR:
	H = m.Env.PyUnicode_New(m, aF, int32(127))
	a = m.M
	if H == 0 {
		i = bi
		j = bm
		k = l
		goto a
	}
	aG = aF - o
	c9 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c9&32 == 0 {
		goto aS
	}
	if c9&64 != 0 {
		goto aT
	}
	da = 28
aU:
	aH = H + da
aV:
	if aG < 1 {
		goto T
	}
	if aG == 0 {
		goto T
	}
	base.MemoryFill(m, aH, int32(32), aG)
T:
	if o < 1 {
		u = H
		goto y
	}
	db = o & 3
	if uint32(o) < 4 {
		bo = 0
		goto aW
	}
	aI = 0
aX:
	aJ = aH + aG + aI
	aK = aE + aI
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fJ)
	dc = 1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aK+dc))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dc))) = uint8(fK)
	dd = 2
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+dd))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+dd))) = uint8(fL)
	de = 3
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aK+de))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+de))) = uint8(fM)
	bn = aI + 4
	if o&2147483644 != bn {
		aI = bn
		goto aX
	}
	if db == 0 {
		u = H
		goto y
	}
	bo = bn
aW:
	bp = aH + (bo + aF - o)
	bq = aE + bo
	df = db
aY:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fN)
	dg = 1
	dh = df + -1
	if dh != 0 {
		bp = bp + dg
		bq = bq + dg
		df = dh
		goto aY
	}
	u = H
y:
	dj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	dk = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	dl = 387
	fR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = Fn9168(m, b+48, 4, fR+fS+72, dk<<25>>31+int32(uint32(dk)>>2)&7)
	a = m.M
	if am != 0 {
		goto aZ
	}
	i = dl
	j = u
	k = l
	goto a
f:
	eT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[115])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cB == 0 {
		goto a0
	}
	eV = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	g = eV
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = 0
	if g == aA {
		R = aA
		goto g
	}
	eX = m.G5
	if g != eX {
		goto a2
	}
	eY = m.G1
	eZ = m.G16
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+67955)
	a = m.M
	R = aA
g:
	T = e
	U = h
	V = 392
	W = s
	X = 0
	Y = R
	goto Q
ay:
	eP = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[111])))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cz == 0 {
		goto a3
	}
	eR = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	az = eR
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	if az != 0 {
		goto a5
	}
	dC = 391
	dD = 0
	goto R
aB:
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bK + 1
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bL + 1
a7:
	es = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	K = A
	p = aZ
	q = es
	goto aC
aE:
	ew = m.Env.PyObject_GetAttr(m, d, bN)
	a = m.M
	n = ew
	goto aF
M:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	ax = 384
	if n == cn {
		x = ai
		r = ax
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		x = ai
		r = ax
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		x = ai
		r = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = ai
	r = ax
	goto i
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		a1 = a0
		goto a8
	}
	bV = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	a1 = bV
a8:
	ez = m.G5
	if c != ez {
		goto a9
	}
	P = 0
	af = a1
z:
	if 1073741823 < af {
		goto V
	}
	b2 = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = b3 + P
	b5 = 0
	if b5 < b4 {
		goto ba
	}
	b6 = b5
bb:
	if P < 0 {
		goto bc
	}
	a4 = P
bd:
	b7 = b3 - a4
	b8 = 0
	if b8 < b7 {
		goto be
	}
	b9 = b8
bf:
	ag = m.Env.PyTuple_FromArray(m, f+a4<<2+16, b9)
	a = m.M
	if ag != 0 {
		goto bg
	}
	ah = 385
	goto h
bh:
	a5 = 385
	if 1073741823 < a3 {
		ah = a5
		goto h
	}
	cj = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		ah = a5
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = a5
	goto h
a9:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&1 == 0 {
		goto bi
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bX = int32(uint32(bW) >> 3)
	switch bX {
	case 0:
		P = bX
		af = a1
		goto z
	case 1:
		goto bj
	default:
	}
	eC = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	O = eC
l:
	if O != -1 {
		eD = *(*int32)(unsafe.Add(a, uint32(c)))
		P = O
		af = eD
		goto z
	}
bk:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if eE != 0 {
		goto bh
	}
	P = -1
	af = a3
	goto z
bi:
	ae = m.Env.PyNumber_Index(m, c)
	a = m.M
	if ae == 0 {
		goto bk
	}
	a2 = Fn9150(m, ae)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b0 {
		O = a2
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1
	if b1 != 0 {
		O = a2
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = a2
	goto l
bj:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bW&2 != 0 {
		goto bl
	}
	bZ = bY
bm:
	O = bZ
	goto l
bl:
	bZ = 0 - bY
	goto bm
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	if p == cc {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	if q == 0 {
		h = N
		s = ag
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		h = N
		s = ag
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		h = N
		s = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = N
	s = ag
	goto f
ba:
	b6 = b4
	goto bb
bc:
	a4 = b6
	goto bd
be:
	b9 = b7
	goto bf
aH:
	B = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	z = *(*int32)(unsafe.Add(a, uint32(eF)))
	if B == z {
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if ct&67108864 == 0 {
		goto bn
	}
	eH = Fn8960(m, B, z)
	a = m.M
	a9 = eH
X:
	if a9 != 0 {
		goto k
	}
	i = r
	j = y
	k = 0
	goto a
bn:
	eI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+84))
	if -1 < eJ {
		goto m
	}
	if -1 < ct {
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if eK&1073741824 == 0 {
		goto m
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if eL&64 == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a6 == 0 {
		goto bo
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if 1 <= cu {
		goto bp
	}
	i = r
	j = y
	k = 0
	goto a
m:
	eO = m.Env.PyErr_GivenExceptionMatches(m, B, z)
	a = m.M
	a9 = eO
	goto X
bo:
	a8 = B
bq:
	if a8 == 0 {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+128))
	if cx == z {
		goto k
	}
	a8 = cx
	goto bq
bp:
	cv = cu
	a7 = a6 + 16
bs:
	eM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if eM == z {
		goto k
	}
	cw = cv + -1
	if cw != 0 {
		cv = cw
		a7 = a7 + 4
		goto bs
	}
	i = r
	j = y
	k = 0
	goto a
br:
	eN = m.G23
	a9 = base.B2i32(z == eN)
	goto X
a3:
	eS = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	az = eS
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	h = az
	s = f
	goto f
a0:
	eW = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	g = eW
	goto a1
a2:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G9
	if e1 != e2 {
		goto bt
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e3 != 1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	t = g
n:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	e5 = m.Env.PyDict_Update(m, t, e)
	a = m.M
	if -1 < e5 {
		goto bv
	}
	e6 = m.G4
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_ExceptionMatches(m, e7)
	a = m.M
	if e8 == 0 {
		R = bc
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fa
	fb = m.G1
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, fb+59551, b+32)
	a = m.M
	R = bc
	goto g
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	e4 = m.G9
	bb = Fn8941(m, e4, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	if bb == ba {
		R = ba
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	t = bb
	goto n
bu:
	aj = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if aj == 0 {
		R = aA
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(cC <= 1073741823) {
		t = aj
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		t = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = aj
	goto n
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ff = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[116])))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cJ == 0 {
		goto bw
	}
	fh = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	bd = fh
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	cK = 393
	be = 0
	if bd == be {
		F = cK
		G = be
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fk = m.G13
	if fj != fk {
		goto by
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cL + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	cM = h
bA:
	C = m.Env.PyNumber_Add(m, cM, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bB
	}
	cN = 0
	Z = t
	aa = h
	ab = 393
	ac = s
	v = cN
	w = cN
	goto e
bw:
	fi = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	bd = fi
	goto bx
b:
	T = t
	U = h
	V = F
	W = s
	X = 0
	Y = G
	goto Q
by:
	bf = m.Env.PySequence_Tuple(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	if bf == 0 {
		F = cK
		G = be
		goto b
	}
	cM = bf
	goto bA
bB:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aa:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	E = m.Env.PyDict_Copy(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ak = 393
	if E == D {
		F = ak
		G = D
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fl)+64))
	if cQ == 0 {
		goto bC
	}
	fm = m.G1
	fn = m.Env.Py_EnterRecursiveCall(m, fm+14230)
	a = m.M
	if fn != 0 {
		F = ak
		G = D
		goto b
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, Q, C, E)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		cT = cR
		goto ab
	}
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo != 0 {
		F = ak
		G = D
		goto b
	}
	fp = m.G1
	fq = m.G24
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetString(m, fr, fp+53532)
	a = m.M
	F = ak
	G = D
	goto b
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aQ = t
	aR = cT
	as = h
	aS = s
	goto au
bC:
	cS = m.Env.PyObject_Call(m, Q, C, E)
	a = m.M
	if cS == 0 {
		F = ak
		G = D
		goto b
	}
	cT = cS
	goto ab
aI:
	ft = m.G27
	if bh != ft {
		goto bD
	}
	fu = m.G27
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = fw
af:
	if aB != 0 {
		l = aB
		goto S
	}
	i = 389
	j = y
	k = 0
	goto a
bD:
	fx = m.G25
	if bh == fx {
		fy = m.G25
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aB = fA
		goto af
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[117])))
	fD = m.Env.PyObject_Format(m, c, fC)
	a = m.M
	aB = fD
	goto af
aK:
	bk = c6
	goto aL
aN:
	bl = c7
	goto aO
aP:
	fO = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	di = m.Env.PyUnicode_FromOrdinal(m, fO)
	a = m.M
	if di == 0 {
		i = bi
		j = y
		k = l
		goto a
	}
	u = di
	goto y
aQ:
	aF = o
	goto aR
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	aH = fI
	goto aV
aT:
	da = 20
	goto aU
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ag
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	an = Fn8941(m, fU, b+44, -2147483647)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if an == 0 {
		aL = dq
		goto C
	}
	S = 0
	Fn8986(m, an, S, S, S)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		aL = S
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		aL = S
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aL = S
C:
	i = dl
	j = 0
	k = aL
	goto a
}
func Fn11277(m *base.Module, l0 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[118]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119]))) = al
	aC = 0
	if al != 0 {
		goto V
	}
	b = 1
	c = aC
a:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[118])))
	if dI == 0 {
		goto W
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[119])))
	if c^1|base.B2i32(f5 == 0) != 0 {
		aB = dI
		goto X
	}
	a8 = m.G1
	Fn11293(m, a8+21036, b, a8+1572)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[118])))
	if dJ == 0 {
		goto e
	}
	aB = dJ
X:
	f6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[118]))) = 0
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[118])))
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
	m.Env.PyErr_SetString(m, dR, dP+102439)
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
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120]))) = bf
	if bf == 0 {
		b = 1
		c = aC
		goto a
	}
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[121]))) = bh
	if bh == 0 {
		b = 1
		c = aC
		goto a
	}
	bi = 0
	aD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[118])))
	dT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[120])))
	dU = m.Env.PyObject_SetAttrString(m, dS, aD+89047, dT)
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
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aF + 58501
	bk = g + 48
	dW = m.Env.PyOS_snprintf(m, bk, int32(200), aF+80033, g+bj)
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
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[122]))) = bn
	if bn == 0 {
		b = 1
		c = bm
		goto a
	}
	bo = 0
	bp = m.G1
	bq = m.Env.PyBytes_FromStringAndSize(m, bp+107899, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123]))) = bq
	if bq == 0 {
		b = 1
		c = bo
		goto a
	}
	br = 0
	bs = m.G1
	bt = m.Env.PyUnicode_FromStringAndSize(m, bs+107899, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[124]))) = bt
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
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+631792+aI))))
	Q = bv
	am = d0 | 65280
	G = aI + 1
ad:
	if am&1 == 0 {
		goto ae
	}
	d1 = m.G1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1+631792+G))))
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
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6+631568+aq))))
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
	by = d3 + 631792 + G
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
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+631792+G+2))))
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
	m.Env.PyErr_SetString(m, f2, f0+78537)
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
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[125]))) = bG
	if bG == 0 {
		goto f
	}
	eb = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, at+9, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[126]))) = bH
	if bH == 0 {
		goto f
	}
	ec = m.G1
	bI = m.Env.PyBytes_FromStringAndSize(m, at+32, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127]))) = bI
	if bI == 0 {
		goto f
	}
	ed = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, at+59, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[128]))) = bJ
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
	ef = *(*int32)(unsafe.Add(a, uint32(ee+1029668+aQ)))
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
	*(*int32)(unsafe.Add(a, uint32(d9+1029668+aq+112))) = as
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
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[129]))) = bP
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
	bS = Fn11278(m, 0, bR+891520, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[130]))) = bS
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
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[130])))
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
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[131])))
	if eo == 0 {
		goto at
	}
	aR = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[118])))
	eq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[132])))
	er = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[133])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[118])))
	ew = m.Env.PyDict_SetItemString(m, aS, bW+21041, ev)
	a = m.M
	if ew < 0 {
		goto c
	}
au:
	ex = Fn11279(m)
	a = m.M
	if ex < 0 {
		goto c
	}
	ey = Fn11280(m)
	a = m.M
	if ey < 0 {
		goto c
	}
	ez = Fn11281(m)
	a = m.M
	if ez < 0 {
		goto c
	}
	eA = Fn11282(m)
	a = m.M
	if eA < 0 {
		goto c
	}
	eB = Fn11283(m)
	a = m.M
	if eB < 0 {
		goto c
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[134])))
	R = Fn11284(m, eD)
	a = m.M
	if R == 0 {
		goto c
	}
	bX = 0
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[119])))
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[134])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[135])))
	S = Fn11284(m, eI)
	a = m.M
	if S == 0 {
		b = 2
		c = b1
		goto a
	}
	aT = 0
	b2 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[119])))
	eK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[135])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[134])))
	C = Fn11285(m, eN)
	a = m.M
	if C == 0 {
		b = 6
		c = b1
		goto a
	}
	eO = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[136])))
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
	h = Fn11286(m, i)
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
	r = Fn11287(m, h)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	eS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[139])))
	e = Fn11288(m, r, h, ch, ch, eS, eT)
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
	eV = m.Env.PyDict_SetItemString(m, e, eU+89379, i)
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
	eW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	eX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	eY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[119])))
	eZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[141])))
	B = Fn11289(m, X+891472, av, eW, av, eX, eY, eZ)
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
	cn = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[142])))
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
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[143])))
	e8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[119])))
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	D = Fn11289(m, Y+891488, aw, e7, aw, e8, e9, fa)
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
	cs = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[145])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[137])))
	E = Fn11290(m, r, fi, h, e)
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
	Fn11291(m, u, E)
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
	fk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[119])))
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[137])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[135])))
	F = Fn11285(m, fo)
	a = m.M
	if F == 0 {
		b = 28
		c = 1
		goto a
	}
	fp = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[146])))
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
	f = Fn11286(m, j)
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
	k = Fn11287(m, f)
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[147])))
	ft = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	d = Fn11288(m, k, f, cV, cV, ft, 0)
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
	fv = m.Env.PyDict_SetItemString(m, d, fu+89379, j)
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
	fw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[148])))
	fx = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[149])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[150])))
	fA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[149])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[151])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	fI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	fK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	K = Fn11289(m, Z+891504, 2, fH, c4, fI, fJ, fK)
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
	L = Fn11292(m, K)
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
	c7 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[154])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[147])))
	N = Fn11290(m, k, fS, f, d)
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
	fU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[119])))
	fV = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[147])))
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
	fX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[119])))
	fY = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[155])))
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
