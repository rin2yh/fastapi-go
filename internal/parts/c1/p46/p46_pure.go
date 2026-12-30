//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p45"
	"unsafe"
)

func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 12046
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 26280
	dZ = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ae+98397, b)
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
	Fn508(m, dQ+12042, 343, dQ+2099)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 12046
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 26280
	fA = m.G26
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, au+98397, b+32)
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
	f = Fn492(m, O, bs, bt, bu)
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
	Fn508(m, dt+12042, do, dt+2099)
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
	d3 = Fn641(m, l3, a9, b+64, aF, b+80, l2, ad, d2+12046, aF)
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
	dY = Fn641(m, l3, a9, b+64, aB, b+80, l2, ad, dX+12046, aB)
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
	Fn508(m, dv+12042, j, dv+2099)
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
	Fn508(m, dg+12042, ap, dg+2099)
	a = m.M
	a4 = ao
	a5 = d
	a6 = 0
	goto K
o:
	b4 = m.G1
	Fn508(m, b4+12042, 348, b4+2099)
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
	ec = m.G8
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bm, ed)
	a = m.M
	if ee == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bn = Fn509(m, aK)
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
	ej = m.G8
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bB, ek)
	a = m.M
	if el == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bC = Fn509(m, aN)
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
	eo = m.G8
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bF, ep)
	a = m.M
	if eq == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bG = Fn509(m, aO)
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
		et = Fn660(m, h, f)
		a = m.M
		s = et
		goto I
	}
aZ:
	eu = Fn661(m, h, f)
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
	d = Fn492(m, R, bR, bS, bT)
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
	ez = m.G8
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
	b3 = Fn509(m, aR)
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
	i = Fn492(m, U, ch, ci, cj)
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
	e4 = m.G11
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
	ff = m.G11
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
	x = Fn680(m, v, w, cX)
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
	fp = m.G11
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
	a2 = Fn680(m, x, y, 1)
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
	eF = m.G8
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cb, eG)
	a = m.M
	if eH == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cc = Fn509(m, aS)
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
	eK = m.G33
	if i == eK {
		goto an
	}
	eL = m.G34
	if i == eL {
		goto an
	}
	eM = m.G5
	if i != eM {
		goto bp
	}
an:
	eN = m.G33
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
	eQ = m.G8
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cr, eR)
	a = m.M
	if eS == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cs = Fn509(m, aW)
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
	eT = m.G11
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
	e0 = m.G12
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
	eW = m.G11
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
	fb = m.G12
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
	e7 = m.G11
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
	fw = m.G12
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
	fm = m.G12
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
	fi = m.G11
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
	fs = m.G11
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
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kT, c, b, kU, kV, eA, kW, kX, kY, eB, kZ, cJ, k0, a5, eC, eD int32
	var k1, k2, k3, eE, eF, eG, k4, N, eH, k5, k6, eI, k7, k8, k9, cK int32
	var cL, eJ, eK, la, eL, cM, lb, eM, lc, ld, cN, le, eN, cO, lf, eO int32
	var lg, lh, cP, i, eP, li, cQ, lj, a6, eQ, eR, lk, ll, lm, eS, K int32
	var ln, eT, cR, lo, eU, lp, lq, aK, eV, lr, ls, cS, cT, eW, eX, eY int32
	var eZ, e0, a7, aL, e1, e2, z, e3, e4, e5, e6, e7, e8, e9, lt, lu int32
	var fa, fb, fc, fd, fe, bV, lv, ff, lw, cU, bW, bX, bY, fg, j, bZ int32
	var a8, O, lx, ly, fh, lz, cV, fi, cW, fj, fk, cX, cY, fl, fm, lA int32
	var lB, lC, fn, fo, lD, cZ, fp, lE, lF, lG, a9, c0, fq, fr, h, b0 int32
	var fs, lH, lI, ft, fu, b1, fv, lJ, c1, b2, fw, lK, c2, b3, fx, lL int32
	var fy, c3, fz, fA, ba, lM, lN, lO, lP, c4, fB, fC, fD, lQ, lR, lS int32
	var b4, fE, b5, fF, b6, fG, c5, fH, fI, fJ, fK, c6, fL, bb, bc, bd int32
	var be, fM, fN, s, fO, fP, lT, lU, bf, aa, c7, lV, fQ, ab, lW, aM int32
	var lX, bg, lY, lZ, fR, fS, fT, fU, fV, fW, fX, bh, bi, bj, bk, b7 int32
	var fY, fZ, c8, f0, f1, b8, f2, f3, b9, f4, f5, f6, l3, c9, l4, bl int32
	var f7, f8, l5, l6, l7, f9, d, g, bm, l8, ga, l9, ma, da, gb, mb int32
	var db, gc, dc, P, mc, md, me, mf, mg, ca, gd, ge, mh, gf, mi, cb int32
	var dd, gg, gh, gi, gj, gk, bn, gl, gm, de, df, dg, mj, mk, gn, gp int32
	var ml, dh, gq, mm, di, gr, dj, Q, mn, mo, mp, mq, mr, cc, gs, gt int32
	var ms, mt, mu, mv, mw, gu, mx, dk, dl, my, mz, mA, gv, mB, mC, dm int32
	var dn, mD, mE, gw, mF, mG, mH, gx, mI, do, cd, mJ, gy, mK, gz, mL int32
	var mM, mN, dp, ce, mO, gA, mP, gB, mQ, mR, R, mS, mT, mU, mV, mW int32
	var cf, gC, gD, dq, dr, U, gE, mX, mY, e, gF, gG, S, ds, gH, mZ int32
	var gI, dt, gJ, m0, gK, m1, du, m2, m3, gL, gM, k, dv, dw, gN, f int32
	var ac, m4, m5, l, gO, gP, m6, m7, gQ, gR, cg, gS, m8, gT, dx, gU int32
	var gV, bo, m9, na, nb, nc, dy, gW, gX, gY, nd, ne, nf, ch, gZ, dz int32
	var g0, dA, g1, g2, bp, bq, g3, g4, A, g5, g6, ng, dB, ad, br, g7 int32
	var nh, ni, g8, g9, ha, hb, hc, bs, bt, ci, hd, he, cj, hf, hg, hh int32
	var ck, hi, hj, hk, nj, nk, aN, dC, hl, hm, hn, nl, nm, nn, no, np int32
	var nq, nr, ns, ho, hp, hq, hr, hs, ht, hu, hv, hw, nt, aO, B, hx int32
	var hy, dD, hz, nu, nv, hA, bu, nw, ae, nx, L, hB, ny, nz, nA, bv int32
	var dE, hC, dF, hD, hE, hF, hG, bw, hH, hI, dG, dH, dI, nB, nC, dJ int32
	var hJ, nD, nE, dK, hK, nF, nG, bx, hL, cl, hM, nH, E, hN, nI, nJ int32
	var hO, dL, nK, hP, hQ, nL, nM, nN, nO, nP, nQ, nR, nS, hR, hS, nT int32
	var x, hT, cm, hU, hV, hW, hX, nU, nV, nW, nX, cn, hY, hZ, co, h0 int32
	var h1, V, h2, nY, nZ, h3, dM, n0, h4, h5, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, h6, h7, n9, y, h8, dN, cp, h9, ia, ib, ic, oa, ob, oc int32
	var od, cq, id, ie, cr, ig, ih, dO, oe, af, ii, ij, of, dP, og, by int32
	var ik, il, oh, oi, oj, im, ag, in, io, ip, iq, ir, dQ, aP, ok, W int32
	var is, ol, dR, om, bz, it, iu, on, oo, op, iv, ah, iw, ix, iy, iz int32
	var iA, cs, oq, ai, iB, iC, or, dS, os, bA, iD, iE, ot, ou, ov, iF int32
	var aj, iG, iH, iI, iJ, iK, dT, aQ, ow, X, iL, ox, dU, oy, bB, iM int32
	var iN, oz, oA, oB, iO, ak, iP, iQ, iR, iS, iT, dV, oC, al, iU, iV int32
	var oD, dW, oE, bC, iW, iX, oF, oG, oH, iY, am, iZ, i0, i1, i2, i3 int32
	var i4, oI, dX, oJ, bD, i5, i6, oK, oL, oM, i7, F, dY, dZ, oN, aR int32
	var i8, i9, oO, bE, oP, oQ, bF, bG, ja, jb, d0, d1, jc, jd, an, Y int32
	var ct, cu, oR, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, d2, cv, jo int32
	var jp, jq, oS, d3, oT, bH, jr, js, oU, oV, oW, jt, G, d4, d5, oX int32
	var aS, ju, oY, bI, oZ, o0, bJ, bK, jv, jw, d6, d7, jx, jy, Z, ao int32
	var cw, cx, o1, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, bL, cy, jJ int32
	var jK, H, o2, o3, o4, jL, d8, jM, jN, jO, o5, o6, o7, o8, o9, jP int32
	var d9, pa, pb, bM, jQ, T, cz, jR, jS, jT, jU, pc, pd, pe, pf, bN int32
	var jV, jW, jX, bO, ea, jY, pg, jZ, eb, j0, ph, j1, cA, j2, j3, j4 int32
	var j5, ec, ed, ee, ef, eg, j6, j7, j8, eh, ei, ej, j9, ka, cB, cC int32
	var cD, cE, kb, t, u, v, w, ek, el, em, en, eo, kc, kd, ke, pi int32
	var kf, kg, pj, pk, pl, ep, cF, cG, bP, bQ, kh, ki, kj, eq, pm, pn int32
	var po, pp, pq, er, o, n, p, q, r, kk, kl, es, et, eu, ev, km int32
	var kn, ko, kp, kq, kr, ks, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, kt, ku, kv, bR, kw, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, kx, ky, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, C, I, D, J, ew, pr int32
	var kL, bS, cH, cI, ex, ey int32
	var ps, pt, bT, bU, pu, pv, pw float64
	var px, py, kM, kN, pz, pA, kO, kP, pB, pC, kQ, kR, pD, pE, kS, ez int64
	_, _, _, _, _, _ = lP, lS, nc, nf, pl, pq
	kT = m.G0
	c = kT - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kU {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
		ex = c
		ey = 0
	}
ah:
	m.G0 = ex + 112
	return ey
l:
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = -1
	Fn525(m, bS)
	a = m.M
	ex = cH
	ey = cI
	goto ah
e:
	ew = 0
	pr = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if pr == ew {
		bS = C
		cH = D
		cI = ew
		goto l
	}
	kL = m.G1
	Fn705(m)
	a = m.M
	Fn508(m, kL+14241, J, kL+2099)
	a = m.M
	bS = C
	cH = D
	cI = ew
	goto l
m:
	if aJ == 0 {
		goto x
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kz {
		goto x
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kA
	if kA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kB {
		goto y
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kC
	if kC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aH == 0 {
		goto z
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kD {
		goto z
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kE
	if kE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto A
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aI == 0 {
		goto B
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kH {
		goto B
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kI
	if kI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aG == 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kJ {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kK
	if kK != 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aA
	I = aB
	D = aD
	J = aE
	goto e
n:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aA = aU
	aB = aV
	aC = aW
	aD = aX
	aE = aY
	aF = aZ
	aG = a1
	aH = a2
	aI = a3
	aJ = a4
	goto m
ai:
	aT = 0
	aU = l0
	aV = l1
	aW = aT
	aX = c
	aY = kw
	aZ = aT
	a0 = i
	a1 = aT
	a2 = aT
	a3 = aT
	a4 = aT
	goto n
aj:
	kw = 1018
	goto ai
ak:
	bR = 0
	aU = l0
	aV = l1
	aW = bR
	aX = c
	aY = kt
	aZ = ku
	a0 = kv
	a1 = bR
	a2 = bR
	a3 = bR
	a4 = bR
	goto n
g:
	if av == 0 {
		aA = ap
		aB = aq
		aC = ar
		aD = as
		aE = at
		aF = au
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto m
	}
	aU = ap
	aV = aq
	aW = ar
	aX = as
	aY = at
	aZ = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	a4 = az
	goto n
al:
	ks = 0
	ap = l0
	aq = l1
	ar = km
	as = c
	at = kn
	au = ko
	av = kp
	aw = ks
	ax = kq
	ay = ks
	az = kr
	goto g
C:
	ev = 0
	km = ev
	kn = es
	ko = et
	kp = eu
	kq = ev
	kr = ev
	goto al
am:
	es = 1018
	et = j
	eu = i
	goto C
c:
	kk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kk {
		goto an
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kl
	if kl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	km = o
	kn = p
	ko = q
	kp = r
	kq = 0
	kr = 0
	goto al
D:
	o = 0
	n = er
	p = 1018
	q = j
	r = i
	goto c
o:
	kh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kh {
		goto ao
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ki
	if ki != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	kj = 1018
	eq = 0
	pm = Fn512(m)
	a = m.M
	if pm == eq {
		goto bG
	}
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
ap:
	es = 1019
	et = j
	eu = i
	goto C
E:
	o = 0
	n = d
	p = 1019
	q = j
	r = i
	goto c
F:
	gN = c + 96 | 4
	f = dv
	ac = dw
p:
	m4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m4 <= ac {
		goto bH
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(m5+ac<<2)))
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gO + 1
bI:
	gP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m6 = m.G16
	if gP == m6 {
		goto bJ
	}
	m7 = m.G22
	if gP != m7 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gQ != 2 {
		bo = gQ
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gS {
		gT = gR
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gS + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gT = m8
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if gU <= 1073741823 {
		dA = dx
		g1 = gU
		g2 = cg
		goto ar
	}
	bp = dx
	bq = cg
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		bs = bp
		bt = bq
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 == 0 {
		ha = bp
		hb = l
		hc = bq
		goto at
	}
	bs = bp
	bt = bq
q:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	if ci == 0 {
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hd {
		goto G
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = he
	if he != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	if cj == 0 {
		goto H
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hf {
		goto H
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hg
	if hg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
H:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if ck == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G11
	nk = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[10])))
	if hk != nj {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dC&1 == 0 {
		goto bO
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		B = aN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hl + 1
	B = aN
au:
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	dD = 0
	hz = 1021
	nu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hA = Fn670(m, nu, nv)
	a = m.M
	if hA < dD {
		cD = hz
		cE = dD
		goto r
	}
	bu = ac + 1
	if hA == 0 {
		f = B
		ac = bu
		goto p
	}
	nw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[8])))
	nx = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == nx {
		goto aw
	}
	if L == ae {
		E = L
		goto J
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = m.G12
	if hB != ny {
		goto bP
	}
	nz = Fn747(m, L, ae)
	a = m.M
	dK = nz
bQ:
	hK = 0
	if dK < hK {
		ef = hz
		eg = hK
		goto K
	}
	hM = dK
bR:
	if hM == 0 {
		f = B
		ac = bu
		goto p
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = nH
J:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nI = m.G11
	nJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[10])))
	if hN != nI {
		goto bS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dL&1 == 0 {
		goto bT
	}
	nK = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = nK
i:
	if x != 0 {
		goto bU
	}
	hT = 0
	t = hT
	u = 1022
	v = dD
	w = hT
d:
	ek = t
	el = u
	em = v
	en = 0
	eo = w
ax:
	aU = l0
	aV = l1
	aW = ek
	aX = c
	aY = el
	aZ = k
	a0 = B
	a1 = 0
	a2 = em
	a3 = en
	a4 = eo
	goto n
L:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k5 = m.G23
	k6 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[11])))
	if eH == k5 {
		goto bV
	}
	k7 = m.G18
	if eH != k7 {
		goto bW
	}
bV:
	k8 = Fn491(m, N, eI)
	a = m.M
	cK = k8
bX:
	if cK != 0 {
		goto bY
	}
	cL = 0
	o = cL
	n = N
	p = 1014
	q = cL
	r = cL
	goto c
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	if l2 == 0 {
		goto bZ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = eF
	dv = eG
	dw = k4
	goto F
bE:
	kV = m.G5
	if l2 == kV {
		goto b0
	}
	eA = 1007
	if l2 == 0 {
		C = l0
		I = l1
		D = c
		J = eA
		goto e
	}
	kW = m.G1
	kX = m.G26
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+35711)
	a = m.M
	C = l0
	I = l1
	D = c
	J = eA
	goto e
b0:
	eB = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[12])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cJ, k0)
	a = m.M
	if a5 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		N = a5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC + 1
	N = a5
	goto L
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	k1 = m.G8
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 != 0 {
		goto b2
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
ay:
	eE = Fn509(m, cJ)
	a = m.M
	if eE != 0 {
		N = eE
		goto L
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	es = 1031
	et = eF
	eu = eG
	goto C
bW:
	k9 = m.Env.PyObject_GetItem(m, N, eI)
	a = m.M
	cK = k9
	goto bX
bY:
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	la = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[13])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eM == 0 {
		goto b3
	}
	lc = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cM, eL)
	a = m.M
	cN = lc
b4:
	if cN != 0 {
		goto b5
	}
	C = l0
	I = l1
	D = c
	J = 1016
	goto e
b3:
	ld = m.Env.PyObject_GetAttr(m, cM, eL)
	a = m.M
	cN = ld
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	le = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[14])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eO == 0 {
		goto b6
	}
	lg = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cO, eN)
	a = m.M
	cP = lg
b7:
	if cP != 0 {
		goto b8
	}
	C = l0
	I = l1
	D = c
	J = 1017
	goto e
b6:
	lh = m.Env.PyObject_GetAttr(m, cO, eN)
	a = m.M
	cP = lh
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		C = l0
		I = l1
		D = c
		J = 1018
		goto e
	}
	eP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[2])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[15])))
	lj = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, li, cQ, lj)
	a = m.M
	if a6 == 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eQ {
		K = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ + 1
	K = a6
aA:
	ln = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[16])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eU == 0 {
		goto ca
	}
	lp = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cR, eT)
	a = m.M
	aK = lp
cb:
	eV = 1018
	if aK == 0 {
		kt = eV
		ku = K
		kv = i
		goto ak
	}
	lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ls = m.G32
	if lr == ls {
		goto cc
	}
	e0 = c + 100
	a7 = K
	aL = 0
	e1 = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	e2 = 0
	z = Fn492(m, a7, e0, e1, e2)
	a = m.M
	if aL == e2 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		goto aB
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6
	if e6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto aC
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if z == 0 {
		kw = eV
		goto ai
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lt = m.G22
	if e9 == lt {
		goto ce
	}
	lu = m.G16
	if e9 != lu {
		goto cf
	}
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa <= 1073741823 {
		goto cg
	}
	j = z
	bZ = 0
	a8 = 0
N:
	O = bZ
O:
	if a8 != 0 {
		goto ch
	}
	lx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ly = m.G22
	fh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx != ly {
		goto ci
	}
	if fh <= O {
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(lz+O<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fi < 1073741824 {
		fk = fi
		cX = cV
		goto aD
	}
	cY = cV
aE:
	h = cY
	b0 = O + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lH = m.G16
	if fs == lH {
		goto ck
	}
	lI = m.G22
	if fs != lI {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ft != 4 {
		ba = ft
		goto aF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fv {
		c1 = fu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fv + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = lJ
cm:
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fw {
		c2 = c1
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw + 1
	lK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = lK
cn:
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		fy = c2
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
	lL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = lL
co:
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fz <= 1073741823 {
		fI = b3
		fJ = fz
		fK = b1
		c6 = c3
		fL = b2
		goto aG
	}
	bb = b3
	bc = b1
	bd = c3
	be = b2
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		bh = bb
		bi = bc
		bj = bd
		bk = be
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN == 0 {
		fT = bb
		fU = h
		fV = bc
		fW = bd
		fX = be
		goto aI
	}
	bh = bb
	bi = bc
	bj = bd
	bk = be
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	if b7 == 0 {
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fY {
		goto P
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fZ
	if fZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	f0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	if b8 == 0 {
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f2 {
		goto Q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = f3
	if f3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if b9 == 0 {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < f4 {
		goto R
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = f5
	if f5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	f6 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[17])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, l3, c9, l4)
	a = m.M
	if bl == 0 {
		goto cp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f7 {
		d = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7 + 1
	d = bl
aK:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l8 = m.G12
	if bm != l8 {
		goto cq
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G12
	if ga != l9 {
		goto cr
	}
	ps = *(*float64)(unsafe.Add(a, uint32(g)+8))
	pt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(ps, pt) != 0 {
		goto b
	}
	e = 1
a:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		O = b0
		goto O
	}
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		goto am
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gH {
		gI = ds
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gH + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gI = mZ
cs:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gI
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gJ {
		gK = dt
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gJ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gK = m0
ct:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gK
	m1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if m1 <= du {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = du + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(m2+du<<2))) = S
	O = b0
	goto O
b9:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto cv
	}
	lk = m.G8
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eR, ll)
	a = m.M
	if lm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eS = Fn509(m, cQ)
	a = m.M
	if eS == 0 {
		goto aj
	}
	K = eS
	goto aA
ca:
	lq = m.Env.PyObject_GetAttr(m, cR, eT)
	a = m.M
	aK = lq
	goto cb
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eW + 1
cw:
	eX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eX + 1
cx:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	e0 = c + 96
	a7 = cS
	aL = cT
	e1 = 2
	goto cd
aN:
	if 1073741823 < cU {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	fg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = bW
	bZ = bX
	a8 = bY
	goto N
cf:
	fd = 1018
	fe = 0
	bV = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bV != 0 {
		goto cy
	}
	o = fe
	n = z
	p = fd
	q = 0
	r = i
	goto c
cg:
	fb = fa + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	fc = 0
	cU = fb
	bW = z
	bX = fc
	bY = fc
	goto aN
cy:
	lv = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+112))
	if ff == 0 {
		o = fe
		n = z
		p = fd
		q = bV
		r = i
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = lw
	bW = bV
	bX = -1
	bY = ff
	goto aN
s:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aO
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	lD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[18])))
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fp <= 1073741823 {
		goto cz
	}
	a9 = i
	c0 = cZ
cA:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		k = a9
		dv = c0
		dw = fq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr + 1
	k = a9
	dv = c0
	dw = fq
	goto F
ch:
	fl = m.T0[a8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fl != 0 {
		h = fl
		b0 = O
		goto cj
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto s
	}
	lA = m.G37
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn507(m, fm, lB)
	a = m.M
	if lC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(cX))) = fk + 1
	cY = cX
	goto aE
ci:
	if fh <= O {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+16+O<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fj {
		cY = cW
		goto aE
	}
	fk = fj
	cX = cW
	goto aD
cz:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fp + 1
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[18])))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = lG
	c0 = lF
	goto cA
aI:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	bh = fT
	bi = fV
	bj = fW
	bk = fX
	goto t
cl:
	s = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if s == 0 {
		er = h
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(lU)+112))
	aa = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cB
	}
	c7 = 0
	cF = lT + 26280
	cG = c7
	bP = c7
	bQ = c7
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
	bb = fI
	bc = fK
	bd = c6
	be = fL
	goto aH
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
cD:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fF {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fF + 1
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fG {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fG + 1
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= fH {
		bb = b6
		bc = b4
		bd = c5
		be = b5
		goto aH
	}
	fI = b6
	fJ = fH
	fK = b4
	c6 = c5
	fL = b5
	goto aG
aF:
	if ba < 5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	lM = m.G1
	lN = m.G39
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, lM+98481, c)
	a = m.M
	er = h
	goto D
ck:
	fA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fA == 4 {
		goto cC
	}
	ba = fA
	goto aF
cG:
	c4 = 0
	fB = 1018
	if ba < c4 {
		o = c4
		n = h
		p = fB
		q = j
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	fC = m.G1
	if ba == 1 {
		goto cH
	}
	fD = 26280
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fC + fD
	lQ = m.G39
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, fC+49410, c+16)
	a = m.M
	o = c4
	n = h
	p = fB
	q = j
	r = i
	goto c
cH:
	fD = 99017
	goto cI
cB:
	lV = m.G1
	fQ = 0
	ab = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		cF = lV + 99017
		cG = 1
		bP = 0
		bQ = fQ
		goto o
	}
	lW = m.G1
	aM = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		cF = lW + 26280
		cG = 2
		bP = ab
		bQ = fQ
		goto o
	}
	lX = m.G1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bg == 0 {
		cF = lX + 26280
		cG = 3
		bP = ab
		bQ = aM
		goto o
	}
	lY = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	lZ = Fn639(m, lY, 4)
	a = m.M
	if !(0 <= lZ) {
		ap = l0
		aq = l1
		ar = aM
		as = c
		at = 1018
		au = j
		av = i
		aw = s
		ax = aa
		ay = bg
		az = ab
		goto g
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fT = aM
	fU = s
	fV = aa
	fW = bg
	fX = ab
	goto aI
cp:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cJ
	}
	l5 = m.G8
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f8, l6)
	a = m.M
	if l7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	f9 = Fn509(m, c9)
	a = m.M
	if f9 == 0 {
		goto ap
	}
	d = f9
	goto aK
cK:
	mX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = base.B2i32(mX-mY != 0)
	goto a
f:
	gE = 0
	if gE <= U {
		e = U
		goto a
	}
	o = gE
	n = d
	p = 1019
	q = j
	r = i
	goto c
S:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	U = dr
	goto f
h:
	R = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if R == 0 {
		goto E
	}
	mS = m.G33
	if R == mS {
		goto aQ
	}
	mT = m.G34
	if R == mT {
		goto aQ
	}
	mU = m.G5
	if R != mU {
		goto cL
	}
aQ:
	mV = m.G33
	cf = base.B2i32(R == mV)
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gC {
		U = cf
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gD
	if gD != 0 {
		U = cf
		goto f
	}
	dq = R
	dr = cf
	goto S
b:
	e = 0
	goto a
cq:
	mh = m.G11
	if bm != mh {
		goto cN
	}
	if g == d {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mi = m.G11
	if gf != mi {
		goto cO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb != dd {
		goto cP
	}
	bn = int32(uint32(cb) >> 3)
cQ:
	if bn != 0 {
		goto cR
	}
	e = 0
	goto a
cr:
	ma = m.G11
	if ga != ma {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(da) {
		goto cS
	}
	gb = 1
	mb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bT, base.F64_convert_i32_s(mb*(gb-da&3))) != 0 {
		e = gb
		goto a
	}
	goto b
cS:
	db = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bT)<<1) {
		e = db
		goto a
	}
	gc = da & 3
	if base.F64_ge(bT, float64(0)) == 0 {
		goto cT
	}
	dc = 1
	if uint32(dc) < uint32(gc) {
		e = dc
		goto a
	}
	if base.F64_lt(bT, float64(1.073741824e+09)) != 0 {
		e = dc
		goto a
	}
cU:
	P = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if P == 0 {
		goto E
	}
	mc = m.G33
	if P == mc {
		goto aR
	}
	md = m.G34
	if P == md {
		goto aR
	}
	me = m.G5
	if P != me {
		goto cV
	}
aR:
	mf = m.G33
	ca = base.B2i32(P == mf)
cW:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		U = ca
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge == 0 {
		dq = P
		dr = ca
		goto S
	}
	U = ca
	goto f
cT:
	if gc == 0 {
		e = db
		goto a
	}
	if base.F64_gt(bT, float64(-1.073741824e+09)) != 0 {
		e = db
		goto a
	}
	goto cU
cV:
	mg = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ca = mg
	goto cW
cN:
	ms = m.G15
	if bm != ms {
		goto cX
	}
	if g == d {
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mu = m.G15
	if mt != mu {
		goto h
	}
	mv = m.Env.PyUnicode_Equal(m, g, d)
	a = m.M
	e = base.B2i32(mv == 0)
	goto a
cO:
	ml = m.G12
	if gf != ml {
		goto h
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto cY
	}
	gq = 1
	mm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ne(bU, base.F64_convert_i32_s(mm*(gq-dh&3))) != 0 {
		e = gq
		goto a
	}
	goto b
cP:
	gg = 3
	gh = cb & gg
	if gh != dd&gg {
		e = 1
		goto a
	}
	gi = 1
	gj = 3
	gk = int32(uint32(cb) >> (uint(gj) % 32))
	if base.B2i32(gk-int32(uint32(dd)>>(uint(gj)%32)) != 0)&base.B2i32(gh != gi) != 0 {
		e = gi
		goto a
	}
	bn = gk
	goto cQ
cR:
	if bn == 1 {
		goto cK
	}
	gl = bn << 2
	gm = 8
	de = g + gl + gm
	df = d + gl + gm
	dg = bn
cZ:
	mj = *(*int32)(unsafe.Add(a, uint32(de)))
	mk = *(*int32)(unsafe.Add(a, uint32(df)))
	gn = mj - mk
	if uint32(dg) < 2 {
		goto c0
	}
	gp = -4
	if gn == 0 {
		de = de + gp
		df = df + gp
		dg = dg + -1
		goto cZ
	}
c0:
	e = base.B2i32(gn != 0)
	goto a
cY:
	di = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bU)<<1) {
		e = di
		goto a
	}
	gr = dh & 3
	if base.F64_ge(bU, float64(0)) == 0 {
		goto c1
	}
	dj = 1
	if uint32(dj) < uint32(gr) {
		e = dj
		goto a
	}
	if base.F64_lt(bU, float64(1.073741824e+09)) != 0 {
		e = dj
		goto a
	}
c2:
	Q = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if Q == 0 {
		goto E
	}
	mn = m.G33
	if Q == mn {
		goto aS
	}
	mo = m.G34
	if Q == mo {
		goto aS
	}
	mp = m.G5
	if Q != mp {
		goto c3
	}
aS:
	mq = m.G33
	cc = base.B2i32(Q == mq)
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		U = cc
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt == 0 {
		dq = Q
		dr = cc
		goto S
	}
	U = cc
	goto f
c1:
	if gr == 0 {
		e = di
		goto a
	}
	if base.F64_gt(bU, float64(-1.073741824e+09)) != 0 {
		e = di
		goto a
	}
	goto c2
c3:
	mr = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	cc = mr
	goto c4
cX:
	mw = m.G17
	if bm != mw {
		goto c5
	}
	if g == d {
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G17
	if gu != mx {
		goto c6
	}
	dk = 1
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != my {
		e = dk
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mz != mA {
		e = dk
		goto a
	}
	if dl == 1 {
		goto b
	}
	gv = 16
	mB = m.Env.Memcmp(m, g+gv, d+gv, dl)
	a = m.M
	if mB != 0 {
		e = dk
		goto a
	}
	goto b
c5:
	mH = m.G25
	if bm != mH {
		goto h
	}
	if g == d {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = m.G25
	if gx != mI {
		goto c7
	}
	do = 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != mJ {
		e = do
		goto a
	}
	if cd == 0 {
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if mK != mL {
		e = do
		goto a
	}
	if cd == 1 {
		goto b
	}
	mM = m.Env.Memcmp(m, gy, gz, cd)
	a = m.M
	if mM == 0 {
		goto b
	}
	e = do
	goto a
c6:
	mC = m.G25
	if gu != mC {
		goto h
	}
	dm = 1
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != mD {
		e = dm
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if mE != mF {
		e = dm
		goto a
	}
	if dn == 1 {
		goto b
	}
	mG = m.Env.Memcmp(m, g+16, gw, dn)
	a = m.M
	if mG != 0 {
		e = dm
		goto a
	}
	goto b
c7:
	mN = m.G17
	if gx != mN {
		goto h
	}
	dp = 1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != mO {
		e = dp
		goto a
	}
	if ce == 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gB = d + 16
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if mP != mQ {
		e = dp
		goto a
	}
	if ce == 1 {
		goto b
	}
	mR = m.Env.Memcmp(m, gA, gB, ce)
	a = m.M
	if mR != 0 {
		e = dp
		goto a
	}
	goto b
cL:
	mW = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cf = mW
	goto cM
cu:
	m3 = m.Env.PyList_Append(m, i, S)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aT:
	if m3 == 0 {
		O = b0
		goto O
	}
	er = S
	goto D
aU:
	kd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kd {
		goto aV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	pi = Fn512(m)
	a = m.M
	if pi != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kc
	kf = m.G1
	if ad != 0 {
		goto c9
	}
	kg = 26280
da:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kf + kg
	pj = m.G39
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, kf+49410, c+80)
	a = m.M
c8:
	ep = 0
	ap = l0
	aq = l1
	ar = ep
	as = c
	at = 1020
	au = k
	av = f
	aw = ep
	ax = 0
	ay = ad
	az = ep
	goto g
r:
	kb = 0
	t = kb
	u = cD
	v = cE
	w = kb
	goto d
u:
	o = 0
	n = cB
	p = cC
	q = k
	r = B
	goto c
aW:
	cB = af
	cC = 1024
	goto u
aX:
	o = j9
	n = ka
	p = 1024
	q = k
	r = B
	goto c
T:
	t = eh
	u = ei
	v = ej
	w = 0
	goto d
aY:
	cB = ai
	cC = 1025
	goto u
aZ:
	o = j7
	n = j8
	p = 1025
	q = k
	r = B
	goto c
K:
	j6 = 0
	t = j6
	u = ef
	v = j6
	w = eg
	goto d
U:
	t = ec
	u = ed
	v = 0
	w = ee
	goto d
a0:
	cB = al
	cC = 1026
	goto u
db:
	i4 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[2])))
	dX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[19])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dX, oJ)
	a = m.M
	if bD == 0 {
		goto dc
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		F = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i5 + 1
	F = bD
a1:
	dY = 1027
	dZ = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = Fn664(m, oN, dZ, dZ)
	a = m.M
	if aR != 0 {
		goto dd
	}
	i8 = 0
	ek = i8
	el = dY
	em = dZ
	en = F
	eo = i8
	goto ax
j:
	if aO != 0 {
		B = aO
		goto au
	}
	kt = 1020
	ku = k
	kv = f
	goto ak
de:
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hm != 0 {
		goto df
	}
	hw = hv
dg:
	nt = m.Env.PyLong_FromLong(m, hw+1)
	a = m.M
	aO = nt
	goto j
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto a3
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hr
	if hr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		bS = l0
		cH = c
		cI = hs
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	bS = l0
	cH = c
	cI = hu
	goto l
at:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	bs = ha
	bt = hc
	goto q
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	ng = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(ng)+112))
	ad = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ad != 0 {
		goto di
	}
	kc = 0
	goto aU
a5:
	o = 0
	n = l
	p = 1020
	q = k
	r = f
	goto c
bK:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dh
	}
	goto a5
ar:
	*(*int32)(unsafe.Add(a, uint32(dA))) = g1 + 1
	bp = dA
	bq = g2
	goto as
dj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gZ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ + 1
dk:
	dz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741824 <= g0 {
		bp = dz
		bq = ch
		goto as
	}
	dA = dz
	g1 = g0
	g2 = ch
	goto ar
aq:
	if bo < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m9 = m.G1
	na = m.G39
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, m9+98481, c+48)
	a = m.M
	goto a5
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gV == 2 {
		goto dj
	}
	bo = gV
	goto aq
dl:
	dy = 0
	gW = 1020
	if bo < dy {
		o = dy
		n = l
		p = gW
		q = k
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	gX = m.G1
	if bo == 1 {
		goto dm
	}
	gY = 26280
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gX + gY
	nd = m.G39
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, gX+49410, c+64)
	a = m.M
	o = dy
	n = l
	p = gW
	q = k
	r = f
	goto c
dm:
	gY = 99017
	goto dn
di:
	br = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if br == 0 {
		kc = 1
		goto aU
	}
	g7 = 0
	nh = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ni = Fn639(m, nh, 2)
	a = m.M
	if !(g7 <= ni) {
		ap = l0
		aq = l1
		ar = br
		as = c
		at = 1020
		au = k
		av = f
		aw = 0
		ax = g7
		ay = ad
		az = A
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g8 {
		bs = br
		bt = ad
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	if g9 != 0 {
		bs = br
		bt = ad
		goto q
	}
	ha = br
	hb = A
	hc = ad
	goto at
bN:
	nq = m.G12
	if hk != nq {
		goto do
	}
	pu = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nr = m.Env.PyFloat_FromDouble(m, base.F64_add(pu, float64(1)))
	a = m.M
	aO = nr
	goto j
bO:
	hm = dC & 2
	hn = int32(uint32(dC) >> 3)
	if hn == 1 {
		goto de
	}
	if hn != 2 {
		goto dp
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	kM = px<<30 | py
	if hm != 0 {
		goto dq
	}
	kN = kM
dr:
	nl = m.Env.PyLong_FromLongLong(m, kN+1)
	a = m.M
	aO = nl
	goto j
dp:
	nm = m.G11
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+48))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.T0[no].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	aO = np
	goto j
dq:
	kN = 0 - kM
	goto dr
do:
	ns = m.Env.PyNumber_Add(m, f, aN)
	a = m.M
	aO = ns
	goto j
df:
	hw = 0 - hv
	goto dg
v:
	hM = int32(uint32(cl^-1) >> 31)
	goto bR
V:
	if bx == 0 {
		E = L
		goto J
	}
	if bv&2 != 0 {
		goto ds
	}
	hL = bx
dt:
	cl = hL
	goto v
du:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bx = nF - nG
	goto V
aw:
	nD = m.Env.PyObject_RichCompare(m, L, ae, int32(5))
	a = m.M
	nE = Fn515(m, nD)
	a = m.M
	dK = nE
	goto bQ
bP:
	nA = m.G11
	if hB != nA {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bv != dE {
		goto dv
	}
	bw = int32(uint32(bv) >> 3)
dw:
	if bw == 0 {
		E = L
		goto J
	}
	if bw == 1 {
		goto du
	}
	hH = bw << 2
	hI = 8
	dG = L + hH + hI
	dH = bw
	dI = ae + hH + hI
dx:
	nB = *(*int32)(unsafe.Add(a, uint32(dG)))
	nC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = nB - nC
	if uint32(dH) < 2 {
		bx = dJ
		goto V
	}
	hJ = -4
	if dJ == 0 {
		dG = dG + hJ
		dH = dH + -1
		dI = dI + hJ
		goto dx
	}
	bx = dJ
	goto V
dv:
	hC = 3
	dF = bv & hC
	hD = dE & hC
	if !(uint32(dF) <= uint32(hD)) {
		cl = -1
		goto v
	}
	if !(uint32(hD) <= uint32(dF)) {
		cl = 1
		goto v
	}
	hE = 3
	hF = int32(uint32(bv) >> (uint(hE) % 32))
	hG = (hF - int32(uint32(dE)>>(uint(hE)%32))) * (1 - dF)
	if hG != 0 {
		cl = hG
		goto v
	}
	bw = hF
	goto dw
ds:
	hL = 0 - bx
	goto dt
dy:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if hP != 0 {
		goto dz
	}
	hS = hR
dA:
	nT = m.Env.PyLong_FromLong(m, hS+-1)
	a = m.M
	x = nT
	goto i
bS:
	nQ = m.G12
	if hN != nQ {
		goto dB
	}
	pv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	nR = m.Env.PyFloat_FromDouble(m, base.F64_add(pv, float64(-1)))
	a = m.M
	x = nR
	goto i
bT:
	hP = dL & 2
	hQ = int32(uint32(dL) >> 3)
	if hQ == 1 {
		goto dy
	}
	if hQ != 2 {
		goto dC
	}
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	kO = pz<<30 | pA
	if hP != 0 {
		goto dD
	}
	kP = kO
dE:
	nL = m.Env.PyLong_FromLongLong(m, kP+-1)
	a = m.M
	x = nL
	goto i
dC:
	nM = m.G11
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+48))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	nP = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, E, hO)
	a = m.M
	x = nP
	goto i
dD:
	kP = 0 - kO
	goto dE
dB:
	nS = m.Env.PyNumber_Subtract(m, E, hO)
	a = m.M
	x = nS
	goto i
dz:
	hS = 0 - hR
	goto dA
bU:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hU = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+52))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+56))
	if hW == 0 {
		goto a6
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX == 0 {
		goto a6
	}
	nU = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, cm, x)
	a = m.M
	cn = nU
a7:
	if cn != 0 {
		goto dF
	}
	cB = x
	cC = 1022
	goto u
a6:
	if hV == 0 {
		goto dG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if nV != 0 {
		nW = Fn660(m, cm, x)
		a = m.M
		cn = nW
		goto a7
	}
dG:
	nX = Fn661(m, cm, x)
	a = m.M
	cn = nX
	goto a7
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a8:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	if co == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nY = m.G11
	nZ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[8])))
	if h2 != nY {
		goto dH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dM&1 == 0 {
		goto dI
	}
	n0 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	y = n0
k:
	h8 = 1023
	dN = 0
	if y == dN {
		cD = h8
		cE = dN
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+56))
	if ib == 0 {
		goto a9
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic == 0 {
		goto a9
	}
	oa = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, cp, y)
	a = m.M
	cq = oa
ba:
	if cq == 0 {
		eh = y
		ei = h8
		ej = dN
		goto T
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		goto bb
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if cr == 0 {
		goto X
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	dO = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn664(m, oe, dO, dO)
	a = m.M
	if af != 0 {
		goto dJ
	}
	ii = 0
	t = ii
	u = 1024
	v = dO
	w = ii
	goto d
dK:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h4 != 0 {
		goto dL
	}
	h7 = h6
dM:
	n9 = m.Env.PyLong_FromLong(m, h7+-2)
	a = m.M
	y = n9
	goto k
dH:
	n6 = m.G12
	if h2 != n6 {
		goto dN
	}
	pw = *(*float64)(unsafe.Add(a, uint32(V)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(pw, float64(-2)))
	a = m.M
	y = n7
	goto k
dI:
	h4 = dM & 2
	h5 = int32(uint32(dM) >> 3)
	if h5 == 1 {
		goto dK
	}
	if h5 != 2 {
		goto dO
	}
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	kQ = pB<<30 | pC
	if h4 != 0 {
		goto dP
	}
	kR = kQ
dQ:
	n1 = m.Env.PyLong_FromLongLong(m, kR+-2)
	a = m.M
	y = n1
	goto k
dO:
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, V, h3)
	a = m.M
	y = n5
	goto k
dP:
	kR = 0 - kQ
	goto dQ
dN:
	n8 = m.Env.PyNumber_Subtract(m, V, h3)
	a = m.M
	y = n8
	goto k
dL:
	h7 = 0 - h6
	goto dM
a9:
	if ia == 0 {
		goto dR
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ob != 0 {
		oc = Fn660(m, cp, y)
		a = m.M
		cq = oc
		goto ba
	}
dR:
	od = Fn661(m, cp, y)
	a = m.M
	cq = od
	goto ba
dJ:
	ij = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[2])))
	dP = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[20])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if by == 0 {
		goto dS
	}
	ik = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ik {
		ag = by
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ik + 1
	ag = by
bc:
	in = m.Env.PySequence_Contains(m, ag, af)
	a = m.M
	if in < 0 {
		j9 = ag
		ka = af
		goto aX
	}
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	if in == 1 {
		goto dT
	}
	dQ = 1024
	aP = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = Fn664(m, ok, aP, aP)
	a = m.M
	if W == aP {
		cD = dQ
		cE = aP
		goto r
	}
	is = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[2])))
	dR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[21])))
	om = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, ol, dR, om)
	a = m.M
	if bz == 0 {
		goto dU
	}
	it = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < it {
		ah = bz
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = it + 1
	ah = bz
bf:
	iw = Fn670(m, W, ah)
	a = m.M
	if iw < 0 {
		j9 = W
		ka = ah
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ix {
		goto bg
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iy
	if iy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	iz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iz {
		goto bh
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	if iw == 0 {
		f = B
		ac = bu
		goto p
	}
dT:
	cs = 0
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = Fn664(m, oq, cs, cs)
	a = m.M
	if ai != 0 {
		goto dV
	}
	iB = 0
	t = iB
	u = 1025
	v = cs
	w = iB
	goto d
dS:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto dW
	}
	oh = m.G8
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, il, oi)
	a = m.M
	if oj == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	im = Fn509(m, dP)
	a = m.M
	if im == 0 {
		goto aW
	}
	ag = im
	goto bc
dU:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto dX
	}
	on = m.G8
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, iu, oo)
	a = m.M
	if op == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	iv = Fn509(m, dR)
	a = m.M
	if iv == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	ah = iv
	goto bf
dV:
	iC = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[2])))
	dS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[20])))
	os = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, or, dS, os)
	a = m.M
	if bA == 0 {
		goto dY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		aj = bA
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
	aj = bA
bi:
	iG = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if iG < 0 {
		j7 = aj
		j8 = ai
		goto aZ
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bj:
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	if iG == 1 {
		goto Y
	}
	dT = 1025
	aQ = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn664(m, ow, aQ, aQ)
	a = m.M
	if X == aQ {
		ef = dT
		eg = aQ
		goto K
	}
	iL = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[2])))
	dU = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[22])))
	oy = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dU, oy)
	a = m.M
	if bB == 0 {
		goto dZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		ak = bB
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM + 1
	ak = bB
bl:
	iP = Fn670(m, X, ak)
	a = m.M
	if iP < 0 {
		j7 = X
		j8 = ak
		goto aZ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iQ {
		goto bm
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iR
	if iR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	iS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iS {
		goto bn
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iT
	if iT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	if iP != 0 {
		goto Y
	}
	dV = 0
	oC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn664(m, oC, dV, dV)
	a = m.M
	if al != 0 {
		goto d0
	}
	iU = 0
	t = iU
	u = 1026
	v = iU
	w = dV
	goto d
dY:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto d1
	}
	ot = m.G8
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, iE, ou)
	a = m.M
	if ov == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	iF = Fn509(m, dS)
	a = m.M
	if iF == 0 {
		goto aY
	}
	aj = iF
	goto bi
Y:
	goto db
dZ:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oz = m.G8
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iN, oA)
	a = m.M
	if oB == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn509(m, dU)
	a = m.M
	if iO == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	ak = iO
	goto bl
d0:
	iV = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[21])))
	oE = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oD, dW, oE)
	a = m.M
	if bC == 0 {
		goto d3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iW {
		am = bC
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = iW + 1
	am = bC
bo:
	iZ = Fn670(m, al, am)
	a = m.M
	if 0 <= iZ {
		goto d4
	}
	o = am
	n = al
	p = 1026
	q = k
	r = B
	goto c
d3:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto d5
	}
	oF = m.G8
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iX, oG)
	a = m.M
	if oH == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iY = Fn509(m, dW)
	a = m.M
	if iY == 0 {
		goto a0
	}
	am = iY
	goto bo
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	if iZ == 0 {
		f = B
		ac = bu
		goto p
	}
	goto Y
br:
	j5 = 0
	t = j5
	u = 1027
	v = cs
	w = j5
	goto d
dc:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto d6
	}
	oK = m.G8
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, i6, oL)
	a = m.M
	if oM == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	i7 = Fn509(m, dX)
	a = m.M
	if i7 == 0 {
		goto br
	}
	F = i7
	goto a1
dd:
	i9 = 0
	oO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = Fn664(m, oO, 1, i9)
	a = m.M
	if bE == 0 {
		ek = 0
		el = dY
		em = i9
		en = F
		eo = aR
		goto ax
	}
	oP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oQ = m.G32
	if oP == oQ {
		goto d7
	}
	an = F
	Y = 0
	ct = -2147483645
	cu = gN
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	oR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = oR
	je = 0
	jf = Fn492(m, an, cu, ct, je)
	a = m.M
	if Y == je {
		goto aa
	}
	jg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jg {
		goto aa
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jh
	if jh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bs
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bt:
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	d2 = 0
	if jf == d2 {
		cD = dY
		cE = d2
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if cv == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jo {
		goto ab
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jp
	if jp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ab:
	jq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[2])))
	d3 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[19])))
	oT = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d3, oT)
	a = m.M
	if bH == 0 {
		goto d8
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jr {
		G = bH
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jr + 1
	G = bH
bv:
	d4 = 1028
	d5 = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = Fn664(m, oX, d5, d5)
	a = m.M
	if aS != 0 {
		goto d9
	}
	t = 0
	u = d4
	v = G
	w = d5
	goto d
d7:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ja {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ja + 1
ea:
	jb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jb {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jb + 1
eb:
	d0 = 4
	d1 = c + 96
	jc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jc {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jd
	if jd != 0 {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = bF
	Y = bG
	ct = d0
	cu = d1
	goto Z
bw:
	j4 = 0
	t = j4
	u = 1028
	v = d2
	w = j4
	goto d
d8:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto ec
	}
	oU = m.G8
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, js, oV)
	a = m.M
	if oW == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	jt = Fn509(m, d3)
	a = m.M
	if jt == 0 {
		goto bw
	}
	G = jt
	goto bv
d9:
	ju = 0
	oY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = Fn664(m, oY, 1, ju)
	a = m.M
	if bI == 0 {
		t = ju
		u = d4
		v = G
		w = aS
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o0 = m.G32
	if oZ == o0 {
		goto ed
	}
	Z = 0
	ao = G
	cw = -2147483645
	cx = gN
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Z
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o1
	jz = 0
	jA = Fn492(m, ao, cx, cw, jz)
	a = m.M
	if Z == jz {
		goto ad
	}
	jB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jB {
		goto ad
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jC
	if jC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	jF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jF {
		goto by
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jG
	if jG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
by:
	jH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jH {
		goto bz
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jI
	if jI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bz:
	bL = 0
	if jA == bL {
		ef = d4
		eg = bL
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	if cy == 0 {
		goto ae
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jJ {
		goto ae
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jK
	if jK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ae:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o3 = m.G11
	o4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[8])))
	if o2 != o3 {
		goto af
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if d8&1 == 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jM {
		T = H
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jM + 1
	T = H
bA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+56))
	if jT == 0 {
		goto bB
	}
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if jU == 0 {
		goto bB
	}
	pc = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, cz, T)
	a = m.M
	bN = pc
bC:
	jV = 1031
	if bN == 0 {
		ec = T
		ed = jV
		ee = bL
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto bD
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jX
	if jX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bD:
	bO = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bO != 0 {
		goto ef
	}
	t = 0
	u = jV
	v = bN
	w = bL
	goto d
ed:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jv + 1
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jw {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jw + 1
eh:
	d6 = 4
	d7 = c + 96
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = bK
	ao = bJ
	cw = d6
	cx = d7
	goto ac
w:
	if bM != 0 {
		T = bM
		goto bA
	}
	jQ = 0
	t = jQ
	u = 1031
	v = jQ
	w = bL
	goto d
ei:
	pb = m.Env.PyLong_FromLong(m, int32(uint32(d9)>>2))
	a = m.M
	bM = pb
	goto w
af:
	pa = m.Env.PyNumber_Rshift(m, H, jL)
	a = m.M
	bM = pa
	goto w
ee:
	jN = d8 & 2
	jO = int32(uint32(d8) >> 3)
	if jO == 1 {
		goto ej
	}
	if jO != 2 {
		goto ek
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kS = pD<<30 | pE
	if jN != 0 {
		goto el
	}
	ez = kS
em:
	if ez < 0 {
		goto af
	}
	o5 = m.Env.PyLong_FromLongLong(m, int64(uint64(ez)>>2))
	a = m.M
	bM = o5
	goto w
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jN != 0 {
		goto en
	}
	d9 = jP
eo:
	if 0 <= d9 {
		goto ei
	}
	goto af
ek:
	o6 = m.G11
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+48))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+48))
	o9 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, H, jL)
	a = m.M
	bM = o9
	goto w
el:
	ez = 0 - kS
	goto em
en:
	d9 = 0 - jP
	goto eo
bB:
	if jS == 0 {
		goto ep
	}
	pd = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	if pd != 0 {
		pe = Fn660(m, cz, T)
		a = m.M
		bN = pe
		goto bC
	}
ep:
	pf = Fn661(m, cz, T)
	a = m.M
	bN = pf
	goto bC
ef:
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = bN
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jY = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jY {
		jZ = ea
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jY + 1
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jZ = pg
eq:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = jZ
	eb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		j1 = eb
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = j0 + 1
	ph = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j1 = ph
er:
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j2 {
		goto ag
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j3
	if j3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ex = c
	ey = bO
	goto ah
c9:
	kg = 99017
	goto da
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	pn = m.G1
	po = m.G39
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+49410, c+32)
	a = m.M
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, iR, b, cs, bA, dj, ct, dk, cu, dl, cv, dm, cw, dn, cx, iS int32
	var iT, cy, iU, iV, iW, iX, bB, iY, iZ, i0, cz, i1, i2, do, dp, dq int32
	var cA, cB, i3, dr, ds, cC, az, aA, i4, i5, i6, i7, dt, du, bC, dv int32
	var i8, i9, ja, jb, jc, jd, dw, h, je, cD, aR, jf, Y, dx, jg, cE int32
	var dy, aB, aC, ah, d, f, e, dz, dA, dB, jh, c, aS, dC, dD, ji int32
	var jj, dE, cF, jk, aT, g, dF, dG, aU, jl, cG, ai, jm, dH, cH, dI int32
	var cI, dJ, jn, aj, r, E, dK, jo, jp, aD, dL, dM, bD, jq, bE, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, R, jr, dW, js, dX, ak, ad, jt int32
	var dY, ju, jv, jw, jx, jy, cJ, jz, dZ, cK, d0, jA, d1, cL, d2, jB int32
	var jC, cM, d3, d4, jD, d5, jE, jF, K, jG, d6, bF, d7, jH, d8, d9 int32
	var aV, jI, jJ, ea, eb, ec, ed, al, ee, jK, aW, jL, jM, jN, jO, jP int32
	var S, ef, eg, eh, ei, jQ, jR, ej, ek, jS, jT, aX, bG, el, em, en int32
	var eo, jU, jV, jW, jX, ep, jY, eq, T, er, es, jZ, j0, j1, j2, j3 int32
	var et, eu, ev, ew, ex, j4, ey, j5, ez, j6, j7, L, j8, am, eA, j9 int32
	var ka, kb, kc, kd, eB, eC, bH, eD, eE, eF, bI, eG, eH, eI, bJ, eJ int32
	var eK, eL, bK, eM, eN, eO, eP, eQ, eR, eS, ke, eT, eU, aE, kf, aF int32
	var kg, kh, eV, eW, eX, aG, ki, aH, kj, eY, eZ, N, kk, e0, e1, e2 int32
	var e3, e4, e5, aI, kl, cN, aJ, km, e6, e7, cO, kn, ko, e8, e9, fa int32
	var kp, fb, kq, fc, kr, ks, O, kt, fd, ku, kv, kw, kx, ky, fe, ff int32
	var fg, fh, fi, fj, kz, cP, fk, aK, kA, kB, cQ, fl, fm, fn, fo, fp int32
	var fq, kC, cR, kD, aY, fr, fs, kE, kF, kG, ft, kH, cS, kI, ae, kJ int32
	var kK, bL, bM, fu, fv, fw, fx, aZ, aL, fy, fz, s, fA, fB, fC, fD int32
	var cT, kL, fE, fF, kM, kN, kO, kP, kQ, fG, fH, fI, fJ, fK, kR, kS int32
	var U, fL, fM, fN, kT, fO, kU, kV, kW, kX, kY, fP, fQ, fR, fS, fT int32
	var i, fU, bN, kZ, k0, V, k1, k2, k3, fV, bO, fW, k4, k5, fX, k6 int32
	var fY, k7, fZ, bP, f0, f1, f2, f3, f4, an, k8, f5, f6, f7, a0, k9 int32
	var bQ, f8, f9, ga, gb, gc, la, cU, lb, a1, gd, ge, lc, ld, le, gf int32
	var lf, cV, lg, af, lh, li, bR, bS, gg, gh, gi, gj, a2, aM, gk, gl int32
	var j, gm, gn, gp, gq, cW, lj, gr, gs, lk, ll, lm, ln, lo, gt, gu int32
	var gv, gw, gx, lp, lq, W, gy, gz, bT, lr, gA, ls, lt, lu, lv, lw int32
	var gB, gC, gD, gE, gF, gG, X, lx, cX, ly, lz, gH, bU, gI, lA, lB int32
	var gJ, lC, gK, lD, gL, bV, gM, gN, gO, gP, gQ, aN, lE, cY, aO, lF int32
	var gR, gS, cZ, lG, lH, gT, gU, gV, a3, a4, a5, a6, a7, P, t, F int32
	var G, lI, c0, c1, c2, c3, c4, gW, gX, gY, bW, bX, bY, a8, a9, ba int32
	var bb, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, c5, c6, c7, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, aP, u, v, w, x, bZ, b0, b1 int32
	var b2, b3, c8, hj, hk, hl, lJ, lK, lL, lM, b4, lN, aQ, hm, lO, ag int32
	var lP, hn, lQ, ho, lR, lS, y, lT, hp, hq, hr, lU, hs, lV, ht, lW int32
	var lX, q, lY, hu, c9, lZ, hv, hw, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, me, b5, mf, mg, da, b6, hx, Q, db, mh, hy, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, b7, mt, Z, b8, mu, mv, mw, hz int32
	var mx, my, hA, hB, hC, hD, hE, bc, hF, hG, hH, hI, mz, mA, dc, dd int32
	var hJ, hK, hL, hM, hN, de, bd, hO, be, hP, hQ, hR, hS, mB, bf, mC int32
	var hT, hU, mD, mE, b9, ca, cb, cc, hV, bg, bh, bi, bj, df, aa, ab int32
	var ac, dg, ao, ap, aq, ar, as, at, bk, bl, bm, bn, bo, bp, bq, hW int32
	var cd, hX, hY, hZ, h0, h1, h2, z, A, k, l, B, n, H, I, o int32
	var p, C, D, ce, h3, h4, cf, h5, h6, cg, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, mF, dh, br, bs, bt, bu, bv, bw, ik, il int32
	var au, av, aw, J, ax, ay, im, in, io, ip, iq, ir, is, it, ch, iu int32
	var iv, ci, iw, ix, cj, iy, iz, ck, iA, iB, cl, iC, iD, bx, cm, mG int32
	var mH, mI, cn, iE, iF, co, iG, iH, cp, iI, iJ, cq, iK, iL, cr, iM int32
	var iN, iO, by, bz int32
	var iP, mJ, mK, mL, iQ int64
	_, _, _, _, _, _ = iX, i0, jc, jI, jX, mI
	di = 0
	iR = m.G0
	b = iR - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	cs = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mL
	if l3 == di {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto f
	}
	if bA == 0 {
		goto al
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB + 5549
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 26280
	iY = m.G26
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bB+98397, b+16)
	a = m.M
m:
	co = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if co == 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iG {
		goto u
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iH
	if iH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cp == 0 {
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iI {
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ
	if iJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iK {
		goto w
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iL
	if iL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cr == 0 {
		goto x
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iM {
		goto x
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iN
	if iN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	iO = m.G1
	Fn1009(m, iO+5522, 2858, iO+2354)
	a = m.M
	by = 0
	bz = b
n:
	m.G0 = bz + 176
	return by
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cn == 0 {
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iE {
		goto m
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iF
	if iF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 5549
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 26280
	mG = m.G26
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, cm+98397, b+64)
	a = m.M
	goto f
bp:
	bx = aA + 2
	goto i
bq:
	bx = aA + 3
	goto i
y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC != 0 {
		goto br
	}
	dv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv + 5549
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = m.G26
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, dv+88246, b+48)
	a = m.M
	goto f
ap:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		cC = l2
		goto bs
	}
	dq = dp
	cA = b + 128 + l2<<2
	cB = l2
bt:
	i3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if i3 == 0 {
		bx = cB
		goto i
	}
	dr = cB + 1
	ds = dq + -1
	if ds != 0 {
		dq = ds
		cA = cA + 4
		cB = dr
		goto bt
	}
	cC = dr
bs:
	if uint32(l2+-1) < 3 {
		goto y
	}
	az = b + 128 + cC<<2
	aA = cC
bu:
	i4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if i4 == 0 {
		bx = aA
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if i5 != 0 {
		goto bv
	}
	bx = aA + 1
	goto i
bm:
	cz = 0
	i1 = m.G1
	i2 = Fn1155(m, l3, dj, b+96, cz, b+128, l2, bA, i1+5549, cz)
	a = m.M
	if i2 < cz {
		goto f
	}
	goto ap
al:
	if l2 != 4 {
		goto bo
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 5549
	iU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = m.G26
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, cy+88246, b)
	a = m.M
	goto f
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = 0
	iS = m.G1
	iT = Fn1155(m, l3, dj, b+96, cx, b+128, l2, bA, iS+5549, cx)
	a = m.M
	if iT < cx {
		goto f
	}
	if 3 < uint32(l2) {
		goto y
	}
	goto ap
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dm + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dl + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	goto an
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	goto ao
bv:
	i6 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if i6 == 0 {
		goto bp
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if i7 == 0 {
		goto bq
	}
	dt = 4
	du = aA + dt
	if du != dt {
		az = az + 16
		aA = du
		goto bu
	}
	goto y
br:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	aR = m.Env.PySequence_List(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jf = m.G1
	if aR != 0 {
		goto bA
	}
	Y = 0
	z = Y
	A = Y
	k = Y
	l = Y
	B = Y
	n = cD
	H = jf + 2354
	I = 2859
	o = Y
	p = Y
	C = Y
	D = Y
b:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == 0 {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto A
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto A
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == 0 {
		goto B
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto B
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ib {
		goto D
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ic
	if ic != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto G
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	mF = m.G1
	Fn1009(m, mF+5522, I, H)
	a = m.M
	dh = 0
	if B == dh {
		au = z
		av = A
		aw = dh
		J = b
		ax = C
		ay = D
		goto H
	}
	br = z
	bs = A
	bt = dh
	bu = B
	bv = C
	bw = D
aq:
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = br
	av = bs
	aw = bt
	J = b
	ax = bv
	ay = bw
H:
	if au == 0 {
		goto I
	}
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto I
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if av == 0 {
		goto J
	}
	io = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < io {
		goto J
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ip
	if ip != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iq {
		goto K
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ir
	if ir != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < is {
		goto L
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = it
	if it != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if ch == 0 {
		goto M
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iu {
		goto M
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if ci == 0 {
		goto N
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iw {
		goto N
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ix
	if ix != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if cj == 0 {
		goto O
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iy {
		goto O
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iz
	if iz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+140))
	if ck == 0 {
		goto P
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iA {
		goto P
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iB
	if iB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	cl = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if cl == 0 {
		by = aw
		bz = J
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iC {
		by = aw
		bz = J
		goto n
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iD
	if iD != 0 {
		by = aw
		bz = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	by = aw
	bz = J
	goto n
bA:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if jg != 0 {
		goto bB
	}
	cE = 0
	c0 = cE
	c1 = cE
	c2 = aR
	c3 = dx
	c4 = cE
bC:
	gW = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < gX {
		br = c0
		bs = c1
		bt = gW
		bu = c2
		bv = c3
		bw = c4
		goto aq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = gX + 1
	br = c0
	bs = c1
	bt = gY
	bu = c2
	bv = c3
	bw = c4
	goto aq
ar:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aj
	if cd == 0 {
		goto Q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hX {
		goto Q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hY
	if hY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if E == 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h1 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h2
	if h2 != 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = c
	A = g
	k = bk
	l = bl
	B = d
	n = bm
	H = bn
	I = bo
	o = bp
	p = bq
	C = f
	D = e
	goto b
e:
	bk = 0
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	goto ar
d:
	dg = 0
	ao = dg
	ap = aa
	aq = ab
	ar = ac
	as = dg
	at = dg
	goto e
as:
	aa = R
	ab = bE
	ac = bD
	goto d
j:
	df = 0
	bk = bg
	bl = df
	bm = bh
	bn = bi
	bo = bj
	bp = df
	bq = df
	goto ar
o:
	hV = 0
	ao = b9
	ap = ca
	aq = cb
	ar = cc
	as = hV
	at = hV
	goto e
at:
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hl
	if hl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	if hj == 0 {
		goto bD
	}
	lJ = m.Env.PyThreadState_Get(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn1034(m, lJ, lK, lL, lM)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	lN = m.G1
	aa = b4
	ab = lN + 2354
	ac = 2873
	goto d
p:
	c8 = 0
	z = c
	A = g
	k = c8
	l = c8
	B = d
	n = bZ
	H = b0
	I = b1
	o = b2
	p = c8
	C = f
	D = b3
	goto b
a:
	bZ = u
	b0 = v
	b1 = w
	b2 = 0
	b3 = x
	goto p
g:
	u = 0
	v = aP
	w = eT
	x = e
	goto a
av:
	bZ = 0
	b0 = hh
	b1 = 2887
	b2 = hi
	b3 = e
	goto p
aw:
	hg = 0
	z = c
	A = g
	k = hg
	l = hg
	B = d
	n = hb
	H = hc
	I = hd
	o = he
	p = hf
	C = f
	D = s
	goto b
S:
	ha = 0
	hb = ha
	hc = c5
	hd = c6
	he = ha
	hf = c7
	goto aw
ax:
	hb = g7
	hc = g8
	hd = 2889
	he = g9
	hf = 0
	goto aw
ay:
	g7 = g5
	g8 = g6
	g9 = 0
	goto ax
az:
	g4 = 0
	z = c
	A = g
	k = g4
	l = g4
	B = d
	n = gZ
	H = g0
	I = g1
	o = g2
	p = g3
	C = f
	D = j
	goto b
k:
	gZ = a8
	g0 = a9
	g1 = ba
	g2 = bb
	g3 = 0
	goto az
q:
	a8 = 0
	a9 = bW
	ba = bX
	bb = bY
	goto k
bB:
	dy = b + 100
	aB = 0
	aC = aB
	ah = aB
	d = aR
	f = aB
	e = aB
	dz = aB
	dA = aB
bE:
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[27])))
	c = Fn1242(m, d, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto bF
	}
	aS = 0
	z = aC
	A = ah
	k = aS
	l = aS
	B = d
	n = aS
	H = dB + 2354
	I = 2861
	o = aS
	p = aS
	C = f
	D = e
	goto b
bG:
	c0 = c
	c1 = g
	c2 = t
	c3 = F
	c4 = G
	goto bC
bF:
	if aC == 0 {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = m.G15
	if ji != jj {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	g = c
bJ:
	if ah == 0 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cG = jl
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ai == 0 {
		goto bL
	}
	jm = m.G5
	if ai != jm {
		goto bM
	}
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if dH != 0 {
		cG = dH
		goto bK
	}
	cH = 0
	aj = cH
	r = cH
	E = cH
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dK + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	aD = m.Env.PyObject_VectorcallMethod(m, jp, b+96, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aD != 0 {
		goto bP
	}
	bD = 2864
bQ:
	jq = m.G1
	if aD != 0 {
		goto bR
	}
	bE = jq + 2354
bS:
	if aD == 0 {
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if r == dP {
		goto V
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if aj == 0 {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if E == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV == 0 {
		goto aC
	}
h:
	ke = m.G1
	eT = 2879
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eU != -1 {
		goto bU
	}
	aP = ke + 2354
	goto g
bH:
	cF = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	jk = m.G1
	if cF != 0 {
		g = cF
		goto bJ
	}
	aT = 0
	z = c
	A = ah
	k = aT
	l = aT
	B = d
	n = aT
	H = jk + 2354
	I = 2862
	o = aT
	p = aT
	C = f
	D = e
	goto b
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
bV:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dJ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dJ + 1
bW:
	jn = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	r = cI
	E = jn
	goto bN
bP:
	bD = dA
	goto bQ
bR:
	bE = dz
	goto bS
aC:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bT:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	jr = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	js = m.G54
	dX = 2864
	if dW == 0 {
		aa = R
		ab = jr + 2354
		ac = dX
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(js)))
	if ak == ad {
		goto X
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if dY&67108864 == 0 {
		goto bX
	}
	ju = Fn1269(m, ak, ad)
	a = m.M
	cM = ju
aD:
	if cM == 0 {
		goto as
	}
X:
	d3 = m.G1
	Fn1009(m, d3+5522, bD, bE)
	a = m.M
	Fn1169(m, aU, b+172, b+168, b+164)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[29])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if d5 == 0 {
		goto bY
	}
	jE = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	K = jE
bZ:
	jG = m.G1
	if K != 0 {
		goto b0
	}
	aa = R
	ab = jG + 2354
	ac = 2867
	goto d
bX:
	jv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if -1 < jw {
		goto r
	}
	if -1 < dY {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if jx&1073741824 == 0 {
		goto r
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if jy&64 == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cJ == 0 {
		goto b1
	}
	jz = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= dZ {
		goto b2
	}
	aa = R
	ab = jz + 2354
	ac = dX
	goto d
r:
	jC = m.Env.PyErr_GivenExceptionMatches(m, ak, ad)
	a = m.M
	cM = jC
	goto aD
b1:
	cL = ak
b3:
	if cL == 0 {
		goto b4
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if d2 != ad {
		cL = d2
		goto b3
	}
	goto X
b2:
	cK = cJ + 16
	d0 = dZ
b5:
	jA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jA == ad {
		goto X
	}
	d1 = d0 + -1
	if d1 != 0 {
		cK = cK + 4
		d0 = d1
		goto b5
	}
	goto as
b4:
	jB = m.G30
	cM = base.B2i32(ad == jB)
	goto aD
bY:
	jF = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	K = jF
	goto bZ
b0:
	d6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[30])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[31])))
	if d7 < 1 {
		goto aE
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if jH != 16 {
		goto aE
	}
	d8 = m.G1
	d9 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[31]))) = d9
	aV = *(*int32)(unsafe.Add(a, uint32(d8+883668+d9<<2)+uint32(_consts[32])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(aV))) = iQ
	jI = m.Env.PyObject_Init(m, aV, bF)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	al = aV
b6:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ee + 1
b7:
	jK = m.G2
	aW = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33])))
	jM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	jN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	jO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	S = Fn1167(m, jL, jK+421, jM, al, jN, jO, jP)
	a = m.M
	if S == 0 {
		aX = al
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aG:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+60)))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(jR)
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	if jQ != ej {
		ek = m.G1
		jS = m.G39
		jT = *(*int32)(unsafe.Add(a, uint32(jS)))
		m.Env.PyErr_SetString(m, jT, ek+51096)
		a = m.M
		b9 = S
		ca = R
		cb = ek + 2354
		cc = 2866
		goto o
	}
	jW = m.G5
	jX = Fn1025(m, S, jW, b+96)
	a = m.M
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(ep)
	jY = m.G1
	eq = 2866
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T != 0 {
		goto b8
	}
	b9 = S
	ca = ep
	cb = jY + 2354
	cc = eq
	goto o
Y:
	bG = 2866
	el = m.G1
	em = el + 2354
	Fn1009(m, el+31023, bG, em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < en {
		bg = K
		bh = R
		bi = em
		bj = bG
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eo
	jU = m.G1
	if eo == 0 {
		goto b9
	}
	bg = K
	bh = R
	bi = jU + 2354
	bj = bG
	goto j
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(bF)+152))
	ea = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, bF, 0)
	a = m.M
	if ea != 0 {
		al = ea
		goto b6
	}
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		aX = eb
		goto Y
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	aX = ed
	goto Y
b9:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	jV = m.G1
	bg = K
	bh = R
	bi = jV + 2354
	bj = bG
	goto j
b8:
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aH
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	jZ = m.G33
	if T == jZ {
		goto aI
	}
	j0 = m.G34
	if T == j0 {
		goto aI
	}
	j1 = m.G5
	if T != j1 {
		goto ca
	}
aI:
	j2 = m.G33
	ev = base.B2i32(T == j2)
cb:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aJ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	if ev != 0 {
		goto cc
	}
	j4 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[38])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if ez == 0 {
		goto cd
	}
	j6 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, bC, ey)
	a = m.M
	L = j6
ce:
	j8 = m.G1
	am = 0
	eA = 2871
	if L != 0 {
		goto cf
	}
	b9 = am
	ca = 0
	cb = j8 + 2354
	cc = eA
	goto o
ca:
	j3 = m.G1
	et = 0
	eu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if et <= eu {
		ev = eu
		goto cb
	}
	bg = T
	bh = et
	bi = j3 + 2354
	bj = eq
	goto j
cc:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto Z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == eF {
		goto aa
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bJ == eI {
		goto ab
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aj
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eM
	if bK == eM {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if E == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto h
	}
	goto aC
cd:
	j7 = m.Env.PyObject_GetAttr(m, bC, ey)
	a = m.M
	L = j7
	goto ce
cf:
	j9 = m.G33
	if L == j9 {
		goto aK
	}
	ka = m.G34
	if L == ka {
		goto aK
	}
	kb = m.G5
	if L != kb {
		goto cg
	}
aK:
	kc = m.G33
	hj = base.B2i32(L == kc)
	goto at
cg:
	kd = m.G1
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eB <= eC {
		hj = eC
		goto at
	}
	bg = L
	bh = eB
	bi = kd + 2354
	bj = eA
	goto j
bU:
	aE = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	kf = m.G1
	if aE == 0 {
		aP = kf + 2354
		goto g
	}
	aF = Fn1176(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	kg = m.G1
	if aF == 0 {
		aP = kg + 2354
		goto g
	}
	kh = m.G1
	eV = m.Env.PyObject_Size(m, aF)
	a = m.M
	if eV == -1 {
		aP = kh + 2354
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	aG = m.Env.PyLong_FromSsize_t(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	ki = m.G1
	if aG == 0 {
		aP = ki + 2354
		goto g
	}
	aH = Fn1384(m, dw, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	kj = m.G1
	if aH == 0 {
		aP = kj + 2354
		goto g
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	kk = m.G1
	e0 = Fn1385(m, aE, aH)
	a = m.M
	if !(N <= e0) {
		u = N
		v = kk + 2354
		w = eT
		x = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto aO
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e5
	if e0 == e5 {
		goto ch
	}
	aI = Fn1176(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	kl = m.G1
	cN = 2880
	if aI != 0 {
		goto ci
	}
	u = N
	v = kl + 2354
	w = cN
	x = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lI != 0 {
		aC = c
		ah = g
		d = t
		f = F
		e = G
		dz = bE
		dA = bD
		goto bE
	}
	goto bG
l:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	t = a5
	F = a6
	G = a7
	goto c
ch:
	kp = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[39])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fc == 0 {
		goto cj
	}
	kr = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	O = kr
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	kt = m.G1
	fd = 2885
	if O != 0 {
		goto cl
	}
	u = N
	v = kt + 2354
	w = fd
	x = e
	goto a
ci:
	aJ = m.Env.PyNumber_InPlaceAdd(m, aI, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	km = m.G1
	if aJ == 0 {
		u = N
		v = km + 2354
		w = cN
		x = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	kn = Fn1244(m, h, -1, aJ, 1)
	a = m.M
	ko = m.G1
	if !(cO <= kn) {
		u = cO
		v = ko + 2354
		w = cN
		x = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(e8 <= 1073741823) {
		P = b + 164
		t = d
		F = f
		G = e
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	fa = b + 164
	if e9 == 0 {
		a3 = aJ
		a4 = fa
		a5 = d
		a6 = f
		a7 = e
		goto l
	}
	P = fa
	t = d
	F = f
	G = e
	goto c
cj:
	ks = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	O = ks
	goto ck
cl:
	ku = m.G33
	if O == ku {
		goto aQ
	}
	kv = m.G34
	if O == kv {
		goto aQ
	}
	kw = m.G5
	if O != kw {
		goto cm
	}
aQ:
	kx = m.G33
	fg = base.B2i32(O == kx)
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fj
	if fg == fj {
		i = e
		goto ae
	}
	kz = m.G1
	cP = 2886
	fk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fk != -1 {
		goto co
	}
	u = N
	v = kz + 2354
	w = cP
	x = e
	goto a
cm:
	ky = m.G1
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fe <= ff {
		fg = ff
		goto cn
	}
	bZ = 0
	b0 = ky + 2354
	b1 = fd
	b2 = fe
	b3 = e
	goto p
cp:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	gc = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[40])))
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[41])))
	lb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, la, cU, lb)
	a = m.M
	if a1 == gb {
		goto cq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	af = a1
cs:
	lh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	li = m.G32
	if lh == li {
		goto ct
	}
	a2 = af
	aM = 0
	gk = -2147483647
	gl = dy
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	j = Fn1001(m, a2, gl, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	if aM == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gp {
		goto aS
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gq
	if gq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	lj = m.G1
	if j != 0 {
		goto cv
	}
	u = cW
	v = lj + 2354
	w = 2897
	x = i
	goto a
cw:
	an = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	k8 = m.G1
	if an != 0 {
		goto cx
	}
	u = N
	v = k8 + 2354
	w = 2893
	x = i
	goto a
aT:
	V = m.Env.PyNumber_Add(m, s, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	k1 = m.G1
	if V != 0 {
		goto cy
	}
	g7 = 0
	g8 = k1 + 2354
	g9 = cT
	goto ax
ae:
	fU = m.G1
	bN = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[28])))
	k0 = m.Env.PyObject_HasAttrWithError(m, c, kZ)
	a = m.M
	switch k0 + 1 {
	case 0:
		z = c
		A = g
		k = bN
		l = bN
		B = d
		n = N
		H = fU + 2354
		I = 2891
		o = bN
		p = bN
		C = f
		D = i
		goto b
	case 1:
		goto cw
	default:
		goto cp
	}
co:
	aK = m.Env.PyLong_FromSsize_t(m, fk+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	kA = m.G1
	if aK == 0 {
		u = N
		v = kA + 2354
		w = cP
		x = e
		goto a
	}
	kB = m.G1
	cQ = 0
	fl = Fn1385(m, aK, dw)
	a = m.M
	if !(cQ <= fl) {
		bZ = 0
		b0 = kB + 2354
		b1 = cP
		b2 = cQ
		b3 = e
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto aU
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	if fl == fo {
		i = e
		goto ae
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[40])))
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[41])))
	kD = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cR, kD)
	a = m.M
	if aY == fp {
		goto cz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	ae = aY
cB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kK = m.G32
	if kJ == kK {
		goto cC
	}
	aZ = ae
	aL = 0
	fy = -2147483647
	fz = dy
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	s = Fn1001(m, aZ, fz, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	if aL == 0 {
		goto ag
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fA {
		goto ag
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB
	if fB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto aV
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fD
	if fD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	kL = m.G1
	if s != 0 {
		goto cE
	}
	hh = kL + 2354
	hi = cT
	goto av
cz:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	kE = m.G8
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fs, kF)
	a = m.M
	if kG != 0 {
		goto cF
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	kH = m.G1
	u = ft
	v = kH + 2354
	w = 2887
	x = e
	goto a
aW:
	cS = Fn1012(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	kI = m.G1
	if cS != 0 {
		ae = cS
		goto cB
	}
	hh = kI + 2354
	hi = cQ
	goto av
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cC:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fu {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fu + 1
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fv {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	aZ = bM
	aL = bL
	fy = 2
	fz = b + 96
	goto cD
cE:
	if e == 0 {
		goto ah
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kM = m.G33
	if s == kM {
		goto aY
	}
	kN = m.G34
	if s == kN {
		goto aY
	}
	kO = m.G5
	if s != kO {
		goto cI
	}
aY:
	kP = m.G33
	fI = base.B2i32(s == kP)
cJ:
	if fI != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, kS, b+96, int32(-2147483647), fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	kT = m.G1
	fO = 2888
	if U != 0 {
		goto cL
	}
	c5 = kT + 2354
	c6 = fO
	c7 = fN
	goto S
cI:
	kQ = m.G1
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fG <= fH {
		fI = fH
		goto cJ
	}
	c5 = kQ + 2354
	c6 = 2888
	c7 = fG
	goto S
cL:
	kU = m.G33
	if U == kU {
		goto a0
	}
	kV = m.G34
	if U == kV {
		goto a0
	}
	kW = m.G5
	if U != kW {
		goto cM
	}
a0:
	kX = m.G33
	fR = base.B2i32(U == kX)
cN:
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fR != 0 {
		goto aT
	}
	i = s
	goto ae
cM:
	kY = m.G1
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto cN
	}
	c5 = kY + 2354
	c6 = fO
	c7 = fP
	goto S
cy:
	k2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k3 = m.G22
	if k2 != k3 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fV <= bO {
		goto a2
	}
	if bO <= fV>>1 {
		goto a2
	}
	fW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fW {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fW + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bO + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bO<<2))) = V
s:
	f2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f2 <= 1073741823 {
		goto cQ
	}
	P = b + 164
	t = d
	F = f
	G = s
	goto c
cO:
	fY = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	fZ = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k7, b+96, int32(-2147483646), fZ)
	a = m.M
	if bP != 0 {
		goto cR
	}
	g5 = fZ
	g6 = fY + 2354
	goto ay
a2:
	k5 = m.G1
	fX = 0
	k6 = m.Env.PyList_Append(m, h, V)
	a = m.M
	if fX <= k6 {
		goto s
	}
	g5 = fX
	g6 = k5 + 2354
	goto ay
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
cQ:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f3
	f4 = b + 164
	if f3 == 0 {
		a3 = V
		a4 = f4
		a5 = d
		a6 = f
		a7 = s
		goto l
	}
	P = f4
	t = d
	F = f
	G = s
	goto c
cx:
	if f == 0 {
		goto ai
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto ai
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	a0 = m.Env.PyNumber_Add(m, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	k9 = m.G1
	if a0 == 0 {
		bQ = 0
		z = c
		A = g
		k = bQ
		l = bQ
		B = d
		n = f7
		H = k9 + 2354
		I = 2894
		o = bQ
		p = bQ
		C = an
		D = i
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(f8 <= 1073741823) {
		P = b + 164
		t = a0
		F = an
		G = i
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f9
	ga = b + 164
	if f9 == 0 {
		a3 = d
		a4 = ga
		a5 = a0
		a6 = an
		a7 = i
		goto l
	}
	P = ga
	t = a0
	F = an
	G = i
	goto c
cq:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto a3
	}
	lc = m.G8
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, ge, ld)
	a = m.M
	if le != 0 {
		goto cS
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	lf = m.G1
	u = gf
	v = lf + 2354
	w = 2897
	x = i
	goto a
a3:
	cV = Fn1012(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	lg = m.G1
	if cV != 0 {
		af = cV
		goto cs
	}
	u = N
	v = lg + 2354
	w = 2897
	x = i
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
ct:
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gg + 1
cT:
	gh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gi {
		goto a4
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	if gj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a4:
	a2 = bS
	aM = bR
	gk = 2
	gl = b + 96
	goto cu
cv:
	if i == 0 {
		goto aj
	}
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto aj
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	lk = m.G33
	if j == lk {
		goto a5
	}
	ll = m.G34
	if j == ll {
		goto a5
	}
	lm = m.G5
	if j != lm {
		goto cV
	}
a5:
	ln = m.G33
	gv = base.B2i32(j == ln)
cW:
	if gv != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gw + 1
cX:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	W = m.Env.PyObject_VectorcallMethod(m, lq, b+96, int32(-2147483647), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto a7
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	lr = m.G1
	gA = 2898
	if W != 0 {
		goto cY
	}
	bW = lr + 2354
	bX = gA
	bY = bT
	goto q
cV:
	lo = m.G1
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cW
	}
	bW = lo + 2354
	bX = 2898
	bY = gt
	goto q
cZ:
	aN = Fn1176(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	lE = m.G1
	cY = 2902
	if aN != 0 {
		goto c0
	}
	bW = lE + 2354
	bX = cY
	bY = bT
	goto q
a6:
	X = m.Env.PyNumber_Add(m, j, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	lx = m.G1
	cX = 2899
	if X != 0 {
		goto c1
	}
	a8 = cW
	a9 = lx + 2354
	ba = cX
	bb = 0
	goto k
cY:
	ls = m.G33
	if W == ls {
		goto a8
	}
	lt = m.G34
	if W == lt {
		goto a8
	}
	lu = m.G5
	if W != lu {
		goto c2
	}
a8:
	lv = m.G33
	gE = base.B2i32(W == lv)
c3:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a9:
	if gE == 0 {
		goto cZ
	}
	goto a6
c2:
	lw = m.G1
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gB <= gC {
		gE = gC
		goto c3
	}
	gD = 0
	gZ = gD
	g0 = lw + 2354
	g1 = gA
	g2 = gD
	g3 = gB
	goto az
c1:
	ly = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lz = m.G22
	if ly != lz {
		goto c4
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= bU {
		goto ba
	}
	if bU <= gH>>1 {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gI + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU + 1
	lA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lA+bU<<2))) = X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if gO <= 1073741823 {
		goto c6
	}
	P = b + 164
	t = d
	F = f
	G = j
	goto c
c4:
	gK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	gL = 0
	bV = m.Env.PyObject_VectorcallMethod(m, lD, b+96, int32(-2147483646), gL)
	a = m.M
	if bV != 0 {
		goto c7
	}
	a8 = gL
	a9 = gK + 2354
	ba = cX
	bb = 0
	goto k
ba:
	lB = m.G1
	gJ = 0
	lC = m.Env.PyList_Append(m, h, X)
	a = m.M
	if gJ <= lC {
		goto t
	}
	a8 = gJ
	a9 = lB + 2354
	ba = cX
	bb = 0
	goto k
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gM {
		goto t
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gN
	if gN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto t
c6:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	gQ = b + 164
	if gP == 0 {
		a3 = X
		a4 = gQ
		a5 = d
		a6 = f
		a7 = j
		goto l
	}
	P = gQ
	t = d
	F = f
	G = j
	goto c
c0:
	aO = m.Env.PyNumber_InPlaceAdd(m, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	lF = m.G1
	if aO == 0 {
		bW = lF + 2354
		bX = cY
		bY = bT
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	lG = Fn1244(m, h, -1, aO, 1)
	a = m.M
	lH = m.G1
	if !(cZ <= lG) {
		a8 = cZ
		a9 = lH + 2354
		ba = cY
		bb = 0
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if !(gT <= 1073741823) {
		P = b + 172
		t = d
		F = f
		G = j
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gU
	gV = b + 172
	if gU != 0 {
		P = gV
		t = d
		F = f
		G = j
		goto c
	}
	a3 = aO
	a4 = gV
	a5 = d
	a6 = f
	a7 = j
	goto l
bD:
	aQ = 2875
	hm = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[44])))
	ag = Fn998(m, lO)
	a = m.M
	if ag == 0 {
		b9 = am
		ca = 0
		cb = hm + 2354
		cc = aQ
		goto o
	}
	lP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[45])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ho == 0 {
		goto c8
	}
	lR = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ag, hn)
	a = m.M
	y = lR
c9:
	lT = m.G1
	if y != 0 {
		goto da
	}
	hp = 0
	ao = am
	ap = hp
	aq = lT + 2354
	ar = aQ
	as = hp
	at = ag
	goto e
c8:
	lS = m.Env.PyObject_GetAttr(m, ag, hn)
	a = m.M
	y = lS
	goto c9
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bc:
	lU = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[46])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if ht == 0 {
		goto db
	}
	lW = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	q = lW
dc:
	lY = m.G1
	if q != 0 {
		goto dd
	}
	hu = 0
	ao = am
	ap = hu
	aq = lY + 2354
	ar = 2876
	as = y
	at = hu
	goto e
db:
	lX = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	q = lX
	goto dc
dd:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G15
	if c9 != lZ {
		goto de
	}
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if hv <= 1073741823 {
		goto df
	}
	Q = q
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mh = m.G15
	if db != mh {
		goto dg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		Z = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	Z = c
bd:
	b8 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	my = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hB = 25
	hC = 31
	hD = 2
	hE = 7
	bc = Fn1163(m, b+96, 5, mx+my+66, hA<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hA)>>(uint(hD)%32))&hE|(hz<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hz)>>(uint(hD)%32))&hE))
	a = m.M
	if bc != 0 {
		goto dh
	}
	ao = am
	ap = Q
	aq = b8 + 2354
	ar = 2876
	as = y
	at = Z
	goto e
be:
	if 1073741823 < da {
		Q = b6
		goto ak
	}
	hx = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		Q = b6
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = b6
	goto ak
de:
	l4 = m.G11
	if c9 != l4 {
		goto di
	}
	l5 = m.G11
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b5 = l7
bf:
	mf = m.G1
	if b5 != 0 {
		goto dj
	}
	ao = am
	ap = 0
	aq = mf + 2354
	ar = 2876
	as = y
	at = q
	goto e
df:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	da = hw
	b6 = q
	goto be
di:
	l8 = m.G12
	if c9 == l8 {
		l9 = m.G12
		ma = *(*int32)(unsafe.Add(a, uint32(l9)+44))
		mb = m.T0[ma].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		b5 = mb
		goto bf
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[50])))
	me = m.Env.PyObject_Format(m, q, md)
	a = m.M
	b5 = me
	goto bf
dj:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	da = mg
	b6 = b5
	goto be
dg:
	mi = m.G11
	if db != mi {
		goto dk
	}
	mj = m.G11
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
	ml = m.T0[mk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b7 = ml
bg:
	mt = m.G1
	if b7 != 0 {
		Z = b7
		goto bd
	}
	ao = am
	ap = Q
	aq = mt + 2354
	ar = 2876
	as = y
	at = 0
	goto e
dk:
	mm = m.G12
	if db == mm {
		mn = m.G12
		mo = *(*int32)(unsafe.Add(a, uint32(mn)+44))
		mp = m.T0[mo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b7 = mp
		goto bg
	}
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[50])))
	ms = m.Env.PyObject_Format(m, c, mr)
	a = m.M
	b7 = ms
	goto bg
dh:
	hF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hF {
		goto bh
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hG
	if hG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mA = m.G32
	if mz == mA {
		goto dl
	}
	hN = -2147483647
	de = 0
	bd = y
	hO = b + 160
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	be = Fn1001(m, bd, hO, hN)
	a = m.M
	Fn975(m, de)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto bj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bj:
	hR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bk:
	mB = m.G1
	if be != 0 {
		goto dn
	}
	aa = 0
	ab = mB + 2354
	ac = aQ
	goto d
dl:
	dc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hJ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hJ + 1
do:
	hK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hK + 1
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bl:
	hN = 2
	de = dd
	bd = dc
	hO = b + 156
	goto dm
dn:
	bf = 0
	Fn1044(m, be, bf, bf)
	a = m.M
	mC = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(hT <= 1073741823) {
		aa = bf
		ab = mC + 2354
		ac = aQ
		goto d
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hU
	mD = m.G1
	if hU != 0 {
		aa = bf
		ab = mD + 2354
		ac = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	mE = m.G1
	aa = bf
	ab = mE + 2354
	ac = aQ
	goto d
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k3, b, eq, k4, er, c7, c8, es, c9, et, k5, k6, eu, b8, ev, da int32
	var k7, b9, k8, k9, la, ca, ew, ex, cb, ey, db, dc, ez, cc, eA, i int32
	var d, eB, aj, ak, lb, dd, al, lc, eC, de, aG, ld, eD, eE, eF, le int32
	var lf, lg, cd, eG, eH, eI, eJ, df, eK, lh, aH, J, K, li, lj, eL int32
	var eM, lk, ll, ce, eN, eO, eP, eQ, eR, lm, eS, ln, lo, dg, lp, lq int32
	var eT, lr, eU, ls, lt, lu, lv, a7, eV, eW, eX, eY, u, eZ, e0, e1 int32
	var e2, e3, e4, e5, cf, lw, lx, j, e6, e7, e8, e9, fa, ly, dh, lz int32
	var a8, fb, fc, lA, lB, lC, fd, am, fe, ff, fg, fh, fi, lD, di, lE int32
	var a9, fj, fk, lF, lG, lH, fl, G, fm, fn, fo, fp, lI, lJ, lK, lL int32
	var aI, fq, fr, fs, ft, dj, an, lM, dk, ao, lN, fu, dl, fv, dm, fw int32
	var lO, ap, v, w, fx, lP, dn, lQ, ba, fy, fz, lR, lS, lT, fA, H int32
	var lU, fB, lV, fC, lW, lX, L, cg, fD, lY, lZ, do, dp, fE, fF, fG int32
	var fH, bb, fI, aJ, fJ, N, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var I, ch, fQ, fR, l8, dq, l9, bc, fS, fT, ma, mb, mc, fU, O, md int32
	var fV, me, fW, mf, mg, P, fX, fY, fZ, mh, mi, dr, ds, f0, f1, f2 int32
	var f3, f4, aK, bd, f5, be, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, bf, mj, ci, cj, aq, X, mk, gl, ml, mm, mn int32
	var mo, mp, dt, gm, du, gn, mq, gp, dv, gq, mr, ms, dw, gr, mt, ck int32
	var gs, cl, gt, gu, gv, cm, gw, gx, gy, gz, gA, gB, gC, gD, dx, dy int32
	var dz, c, e, mu, gE, mv, gF, mw, mx, gG, dA, gH, my, dB, mz, bg int32
	var gI, gJ, mA, mB, mC, gK, Q, mD, gL, mE, gM, mF, mG, x, gN, gO int32
	var gP, mH, gQ, mI, gR, mJ, mK, R, gS, mL, dC, mM, bh, gT, gU, mN int32
	var mO, mP, gV, bi, gW, mQ, dD, mR, bj, gX, gY, mS, mT, mU, gZ, cn int32
	var Y, mV, g0, mW, mX, mY, mZ, dE, dF, g1, g2, g3, g4, bk, g5, aL int32
	var g6, k, g7, g8, g9, ha, hb, hc, hd, he, hf, m0, m1, hg, hh, co int32
	var hi, m2, dG, cp, hj, m3, hk, dH, hl, hm, bl, m4, m5, m6, m7, dI int32
	var hn, ho, hp, m8, m9, na, cq, hq, cr, hr, dJ, hs, dK, ht, hu, hv int32
	var bm, bn, bo, hw, hx, y, hy, hz, nb, nc, cs, aM, hA, nd, aN, ne int32
	var bp, hB, nf, ng, hC, hD, hE, hF, hG, hH, hI, t, f, g, nh, ni int32
	var nj, nk, hJ, hK, nl, hL, nm, hM, nn, no, bq, hN, hO, h, np, hP int32
	var nq, hQ, nr, ns, hR, nt, hS, nu, hT, nv, nw, hU, nx, ny, Z, nz int32
	var hV, nA, hW, nB, nC, S, hX, hY, nD, nE, dL, dM, hZ, h0, h1, h2 int32
	var dN, br, h3, h4, ar, h5, h6, nF, h7, nG, h8, nH, nI, h9, ia, ib int32
	var nJ, nK, aa, nL, ic, nM, id, nN, nO, B, ie, ig, nP, ih, nQ, ii int32
	var nR, nS, as, nT, ij, nU, ik, nV, nW, aO, dO, nX, nY, dP, dQ, il int32
	var im, in, io, ip, bs, iq, dR, at, ir, is, it, iu, iv, iw, nZ, ix int32
	var n0, iy, n1, n2, iz, iA, iB, n3, n4, ab, n5, iC, n6, iD, n7, n8 int32
	var C, dS, iE, iF, n9, iG, oa, iH, ob, oc, au, od, iI, oe, iJ, of int32
	var og, aP, iK, oh, oi, dT, dU, iL, iM, iN, iO, bt, iP, dV, iQ, av int32
	var iR, iS, iT, iU, iV, iW, oj, iX, ok, iY, ol, om, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, ct, dW, dX, dY, i7, i8, on, oo, op, oq, or, cu int32
	var dZ, d0, i9, aQ, aR, aS, aT, aU, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, d1, jr, aV, aW, aX, js, cv int32
	var jt, ju, jv, jw, jx, jy, jz, bu, jA, jB, jC, jD, jE, jF, aY, cw int32
	var cx, cy, d2, d3, d4, d5, d6, jG, d7, jH, os, jI, aw, ac, ot, jJ int32
	var ou, ov, ow, ox, oy, d8, jK, jL, d9, oz, jM, ea, jN, oA, oB, eb int32
	var jO, z, jP, jQ, oC, jR, A, jS, D, jT, jU, jV, jW, bv, jX, jY int32
	var jZ, j0, E, T, F, j1, j2, j3, oD, ec, oE, bw, j4, j5, oF, oG int32
	var oH, j6, U, oI, j7, oJ, j8, oK, oL, V, bx, j9, ka, oM, oN, ed int32
	var ee, kb, kc, kd, ke, by, kf, kg, aZ, bz, kh, ki, kj, kk, bA, kl int32
	var km, ef, ad, ae, af, ag, ah, kn, cz, ko, kp, kq, kr, ks, kt, W int32
	var cA, cB, cC, cD, cE, cF, cG, a0, cH, cI, ku, kv, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bB, cJ, a1, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, kw, kx, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ky, kz, bN, bO, bP int32
	var bQ, bR, bS, ax, bT, bU, bV, kA, kB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, kC, kD, ay, az, aA, aB, aC, aD, aE, aF, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, l, n, o, p, q, r, s, kO, b5, a2 int32
	var a3, ai, a4, a5, a6, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, c5 int32
	var kZ, k0, c6, k1, k2, b6, b7 int32
	var oO int64
	_, _, _, _, _, _ = la, ld, lg, m7, na, or
	k3 = m.G0
	b = k3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	eq = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	oO = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oO
	er = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto p
	}
	if c7 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 77850
	ld = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bx
	}
	eD = aG + 7019
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bz
	}
	eE = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bB
	}
	eF = aG + 26280
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	le = m.G26
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, aG+98397, b)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	eI = m.G1
	Fn1768(m, eI+74422, 239, eI+1169)
	a = m.M
	b6 = 0
	b7 = b
i:
	m.G0 = b7 + 128
	return b6
ae:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+87)))
	if lj&16 == 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eL + 1
bE:
	eM = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ce = m.Env.PyObject_VectorcallMethod(m, ll, b+112, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ce != 0 {
		goto bF
	}
	d7 = 246
bG:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	os = m.G59
	jI = 0
	if jH == jI {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(os)))
	if aw == ac {
		goto r
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if jJ&67108864 == 0 {
		goto bH
	}
	ou = Fn1832(m, aw, ac)
	a = m.M
	eb = ou
ag:
	if eb == 0 {
		goto j
	}
r:
	jO = m.G1
	Fn1768(m, jO+74422, d7, jO+1169)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = jP
	if z != 0 {
		goto bI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	oC = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	E = jR
	T = oC
	F = jP
f:
	if T == 0 {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j1 {
		goto s
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j2
	if j2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	j3 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[55])))
	ec = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[56])))
	oE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oD, ec, oE)
	a = m.M
	if bw == 0 {
		goto bJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j4 {
		U = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = j4 + 1
	U = bw
ah:
	oI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[57])))
	oJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if j8 == 0 {
		goto bK
	}
	oK = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, U, j7)
	a = m.M
	V = oK
bL:
	bx = 250
	if V == 0 {
		ad = z
		ae = E
		af = F
		ag = U
		ah = bx
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	oM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oN = m.G32
	if oM == oN {
		goto bM
	}
	by = V
	kf = -2147483647
	kg = aj
	aZ = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bz = Fn1795(m, by, kg, kf)
	a = m.M
	if aZ == 0 {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kh {
		goto t
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ki
	if ki != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	kj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bA = 0
	if bz == bA {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	Fn1817(m, bz)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kl {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = km
	if km != 0 {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ad = z
	ae = E
	af = F
	ag = bA
	ah = bx
d:
	kn = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = aH
	if cz == 0 {
		goto u
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto v
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kr
	if kr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto w
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kt
	if kt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	W = 0
	if af == W {
		eg = i
		eh = ad
		ei = ae
		ej = W
		ek = b
		el = W
		em = W
		en = ag
		eo = W
		ep = ah
		goto bO
	}
	cA = i
	cB = ad
	cC = ae
	cD = W
	cE = W
	cF = W
	cG = W
	a0 = af
	cH = ag
	cI = ah
x:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto ak
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	eg = cA
	eh = cB
	ei = cC
	ej = cE
	ek = b
	el = cD
	em = cG
	en = cH
	eo = cF
	ep = cI
bO:
	bB = 0
	if eh == bB {
		bC = eg
		bD = ei
		bE = ej
		bF = ek
		bG = el
		bH = bB
		bI = em
		bJ = bB
		bK = en
		bL = eo
		bM = ep
		goto y
	}
	cJ = eg
	a1 = eh
	cK = ei
	cL = ej
	cM = ek
	cN = el
	cO = bB
	cP = em
	cQ = bB
	cR = en
	cS = eo
	cT = ep
z:
	kw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kw {
		goto al
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kx
	if kx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
al:
	bC = cJ
	bD = cK
	bE = cL
	bF = cM
	bG = cN
	bH = cO
	bI = cP
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
y:
	if bD == 0 {
		bN = bC
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		ax = bJ
		bT = bK
		bU = bL
		bV = bM
		goto A
	}
	cU = bC
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
bP:
	ky = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ky {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kz
	if kz != 0 {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bN = cU
	bO = cW
	bP = cX
	bQ = cY
	bR = cZ
	bS = c0
	ax = c1
	bT = c2
	bU = c3
	bV = c4
A:
	if ax == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if bT == 0 {
		ay = bN
		az = bO
		aA = bP
		aB = bQ
		aC = bR
		aD = bS
		aE = bU
		aF = bV
		goto C
	}
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
am:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	aE = b3
	aF = b4
C:
	if aC == 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kE {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kF
	if kF != 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kG = ay
	kH = az
	kI = aA
	kJ = aB
	kK = aC
	kL = aD
	kM = aE
	kN = aF
bQ:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	l = kG
	n = kH
	o = kI
	p = kJ
	q = kL
	r = kM
	s = kN
a:
	kO = m.G1
	Fn1768(m, kO+74422, s, kO+1169)
	a = m.M
	b5 = l
	a2 = 0
	a3 = n
	ai = o
	a4 = p
	a5 = q
	a6 = r
an:
	if a4 == 0 {
		goto D
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kP {
		goto D
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kQ
	if kQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto E
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kT {
		goto F
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kU
	if kU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if a5 == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kV {
		goto G
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kW
	if kW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	kX = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kX {
		goto ao
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kY
	if kY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if c5 == 0 {
		goto H
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kZ {
		goto H
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k0
	if k0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	if c6 == 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k1 {
		b6 = a2
		b7 = ai
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k2
	if k2 != 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	b6 = a2
	b7 = ai
	goto i
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bT:
	lh = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	aH = al
	J = df
	K = lh
	goto ae
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bU:
	aj = b + 116
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	dd = lb
bV:
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	if al == 0 {
		goto bW
	}
	lc = m.G5
	if al != lc {
		goto bR
	}
bW:
	eC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if eC != 0 {
		dd = eC
		goto bV
	}
	de = 0
	aH = de
	J = de
	K = de
	goto ae
ab:
	switch l2 + -1 {
	case 0:
		db = 0
		goto ap
	case 1:
		goto bX
	default:
		goto bw
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ew {
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex
	if ex != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto h
ac:
	k5 = m.G1
	k6 = Fn1815(m, l3, l1+l2<<2, b+112, b+104, l2, c7, k5+77850)
	a = m.M
	if k6 < 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu != 0 {
		da = eu
		goto bY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ev {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	da = b8
bY:
	if l2 != 0 {
		i = da
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k7 != 0 {
		i = da
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 99017
	k8 = m.G26
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, b9+98397, b+80)
	a = m.M
	goto p
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	goto ac
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	goto ad
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ez {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ez + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	if db != 0 {
		i = db
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(er)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	i = cc
	goto k
bX:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ey {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ey + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	db = cb
	goto ap
bx:
	eD = aG + 7679
	goto by
bz:
	eE = 1
	goto bA
bB:
	eF = aG + 99017
	goto bC
g:
	if J == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e5 + 1
b5:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	j = m.Env.PyObject_VectorcallMethod(m, lx, b+112, int32(-2147483647), cf)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if j != 0 {
		goto b6
	}
	cw = u
	cx = cf
	cy = 251
L:
	d2 = cw
	d3 = 0
	d4 = b
	d5 = cx
	d6 = cy
ar:
	jG = 0
	l = d2
	n = d3
	o = d4
	p = d5
	q = jG
	r = jG
	s = d6
	goto a
as:
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	u = eX
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eR = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lm
	eS = b + 116
	ln = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[59])))
	lo = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	if ln != dg {
		goto b7
	}
	eT = 24
b8:
	lr = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(lr+eT)))
	if eU == 0 {
		goto at
	}
	ls = m.G15
	lt = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, ls, eS, -2147483646, 0)
	a = m.M
	a7 = lt
b9:
	if a7 != 0 {
		goto ca
	}
	d7 = 248
	goto bG
bF:
	eP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eP {
		u = i
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eQ
	if eQ == 0 {
		eX = i
		eY = ce
		goto as
	}
	u = i
	goto g
at:
	lu = m.G15
	lv = m.Env.PyObject_VectorcallDict(m, lu, eS, int32(-2147483646), int32(0))
	a = m.M
	a7 = lv
	goto b9
b7:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+85)))
	if lp&8 == 0 {
		goto at
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	eT = lq
	goto b8
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(eV <= 1073741823) {
		u = a7
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		u = a7
		goto g
	}
	eX = a7
	eY = i
	goto as
b6:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto au
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	fa = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[55])))
	dh = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[60])))
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dh, lz)
	a = m.M
	if a8 == 0 {
		goto cb
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		am = a8
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fb + 1
	am = a8
av:
	fe = 0
	ff = m.Env.PySequence_Contains(m, am, j)
	a = m.M
	if fe <= ff {
		goto cc
	}
	jA = am
	jB = 255
cd:
	jC = j
	jD = jA
	jE = fe
	jF = jB
ce:
	aY = 0
	cU = jC
	cV = jD
	cW = aY
	cX = b
	cY = jE
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = aY
	c3 = aY
	c4 = jF
	goto bP
aw:
	cw = j
	cx = cf
	cy = 255
	goto L
cb:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cf
	}
	lA = m.G8
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, fc, lB)
	a = m.M
	if lC == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fd = Fn1770(m, dh)
	a = m.M
	if fd == 0 {
		goto aw
	}
	am = fd
	goto av
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto ax
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	if ff != 1 {
		goto cg
	}
	fi = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[55])))
	di = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[60])))
	lE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lD, di, lE)
	a = m.M
	if a9 == 0 {
		goto ch
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		G = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
	G = a9
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if fo == 0 {
		goto az
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto az
	}
	lI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, j)
	a = m.M
	aI = lI
aA:
	if aI != 0 {
		goto ci
	}
	jA = G
	jB = 256
	goto cd
aB:
	cw = j
	cx = 0
	cy = 256
	goto L
e:
	js = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ap
	if cv == 0 {
		goto M
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jt {
		goto M
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ju
	if ju != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if w == 0 {
		goto N
	}
	jv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jv {
		goto N
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	jx = 0
	if v == jx {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bu = 0
	bC = j
	bD = aV
	bE = bu
	bF = b
	bG = aW
	bH = jx
	bI = bu
	bJ = bu
	bK = bu
	bL = bu
	bM = aX
	goto y
aC:
	aV = 0
	aW = I
	aX = jr
	goto e
aD:
	jr = 263
	goto aC
b:
	mu = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[61])))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if gF == 0 {
		goto cj
	}
	mw = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, c)
	a = m.M
	gG = mw
ck:
	dA = 0
	if dA <= gG {
		goto cl
	}
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 264
	goto ar
P:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dx
	e = dy
	goto b
cg:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(an)+92))
	dk = lM
cm:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto cn
	}
	lN = m.G5
	if ao != lN {
		goto co
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if fu != 0 {
		dk = fu
		goto cm
	}
	dl = 0
	ap = dl
	v = dl
	w = dl
cp:
	fx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[55])))
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[62])))
	lQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lP, dn, lQ)
	a = m.M
	if ba == 0 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		H = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy + 1
	H = ba
aE:
	lU = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[63])))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if fC == 0 {
		goto cr
	}
	lW = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, H, fB)
	a = m.M
	L = lW
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if L == 0 {
		goto ct
	}
	if 1073741823 < cg {
		goto aF
	}
	fD = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lZ = m.G32
	if lY == lZ {
		goto cu
	}
	bb = L
	fI = -2147483647
	aJ = 0
	fJ = aj
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	N = Fn1795(m, bb, fJ, fI)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fK {
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL
	if fL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	if N == 0 {
		goto c
	}
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[64])))
	l5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fP == 0 {
		goto cw
	}
	l6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, N, fO)
	a = m.M
	I = l6
cx:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == 0 {
		goto cy
	}
	if 1073741823 < ch {
		goto aH
	}
	fQ = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	fR = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[55])))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[60])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dq, l9)
	a = m.M
	if bc == 0 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fS {
		O = bc
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fS + 1
	O = bc
aI:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[65])))
	me = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto cA
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, O, fV)
	a = m.M
	P = mf
cB:
	fX = 263
	if P == 0 {
		aV = O
		aW = I
		aX = fX
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mi = m.G32
	if mh == mi {
		goto cC
	}
	f4 = -2147483646
	aK = 0
	bd = P
	f5 = aj
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	be = Fn1795(m, bd, f5, f4)
	a = m.M
	if aK == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if be == 0 {
		jr = fX
		goto aC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if w == 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if v == 0 {
		c = be
		e = I
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		c = be
		e = I
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh == 0 {
		dx = be
		dy = I
		dz = v
		goto P
	}
	c = be
	e = I
	goto b
ch:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cE
	}
	lF = m.G8
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, fk, lG)
	a = m.M
	if lH == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fl = Fn1770(m, di)
	a = m.M
	if fl == 0 {
		goto aB
	}
	G = fl
	goto ay
az:
	if fn == 0 {
		goto cF
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if lJ != 0 {
		lK = Fn1830(m, G, j)
		a = m.M
		aI = lK
		goto aA
	}
cF:
	lL = Fn1831(m, G, j)
	a = m.M
	aI = lL
	goto aA
ci:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		c = aI
		e = 0
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	dj = 0
	if ft == dj {
		dx = aI
		dy = dj
		dz = j
		goto P
	}
	c = aI
	e = dj
	goto b
co:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fw + 1
cH:
	lO = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	v = lO
	w = dm
	goto cp
c:
	bf = *(*int32)(unsafe.Add(a, uint32(an)+88))
	mj = m.G55
	ci = 259
	cj = 0
	if bf != 0 {
		goto cI
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cq:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cJ
	}
	lR = m.G8
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fz, lS)
	a = m.M
	if lT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fA = Fn1770(m, dn)
	a = m.M
	if fA == 0 {
		goto c
	}
	H = fA
	goto aE
cr:
	lX = m.Env.PyObject_GetAttr(m, H, fB)
	a = m.M
	L = lX
	goto cs
aN:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto c
cy:
	if 1073741823 < ch {
		goto c
	}
	gj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto c
	}
	gk = N
	goto aN
ct:
	if 1073741823 < cg {
		goto c
	}
	gi = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gi
	if gi == 0 {
		gk = H
		goto aN
	}
	goto c
cu:
	do = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fE + 1
cK:
	fF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fF + 1
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	bb = do
	fI = 2
	aJ = dp
	fJ = b + 112
	goto cv
cw:
	l7 = m.Env.PyObject_GetAttr(m, N, fO)
	a = m.M
	I = l7
	goto cx
cz:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cM
	}
	ma = m.G8
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fT, mb)
	a = m.M
	if mc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fU = Fn1770(m, dq)
	a = m.M
	if fU == 0 {
		goto aD
	}
	O = fU
	goto aI
cA:
	mg = m.Env.PyObject_GetAttr(m, O, fV)
	a = m.M
	P = mg
	goto cB
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < f0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = f0 + 1
cN:
	f1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	f4 = 3
	aK = ds
	bd = dr
	f5 = b + 112
	goto cD
cI:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	if aq != X {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cl = bf
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
U:
	gv = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	if cm == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gA = 0
	if v != 0 {
		goto cR
	}
	c = j
	e = gA
	goto b
cP:
	mk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if gl&67108864 == 0 {
		goto cS
	}
	ml = Fn1832(m, aq, X)
	a = m.M
	dw = ml
aQ:
	gr = 0
	if dw == gr {
		aV = cj
		aW = gr
		aX = ci
		goto e
	}
	mt = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ck = mt
aR:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = gs
	if ck == gs {
		goto U
	}
	cl = ck
	goto cQ
cS:
	mm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+84))
	if -1 < mn {
		goto l
	}
	if -1 < gl {
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if mo&1073741824 == 0 {
		goto l
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if mp&64 == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto cT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= gm {
		goto cU
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
l:
	ms = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = ms
	goto aQ
cT:
	dv = aq
cV:
	if dv == 0 {
		goto cW
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gq != X {
		dv = gq
		goto cV
	}
	ck = bf
	goto aR
cU:
	du = dt + 16
	gn = gm
cX:
	mq = *(*int32)(unsafe.Add(a, uint32(du)))
	if mq == X {
		ck = bf
		goto aR
	}
	gp = gn + -1
	if gp != 0 {
		du = du + 4
		gn = gp
		goto cX
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cW:
	mr = m.G30
	dw = base.B2i32(X == mr)
	goto aQ
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(gB <= 1073741823) {
		c = j
		e = gA
		goto b
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gC
	gD = 0
	if gC != 0 {
		c = j
		e = gD
		goto b
	}
	dx = j
	dy = gD
	dz = v
	goto P
cj:
	mx = m.Env.PyObject_SetAttr(m, d, gE, c)
	a = m.M
	gG = mx
	goto ck
cl:
	gH = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[55])))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[66])))
	mz = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, my, dB, mz)
	a = m.M
	if bg == 0 {
		goto cY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		Q = bg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI + 1
	Q = bg
aS:
	mD = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[65])))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gM == 0 {
		goto cZ
	}
	mF = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, Q, gL)
	a = m.M
	x = mF
c0:
	if x != 0 {
		goto c1
	}
	gN = 0
	jc = Q
	jd = gN
	je = gN
	jf = 268
c2:
	jg = jc
	jh = jd
	ji = je
	jj = 0
	jk = jf
c3:
	jl = jg
	jm = jh
	jn = ji
	jo = 0
	jp = jj
	jq = jk
c4:
	d1 = 0
	cJ = c
	a1 = jl
	cK = jm
	cL = d1
	cM = b
	cN = e
	cO = jn
	cP = d1
	cQ = jo
	cR = jp
	cS = d1
	cT = jq
	goto z
aT:
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 268
	goto ar
cY:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto c5
	}
	mA = m.G8
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gJ, mB)
	a = m.M
	if mC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gK = Fn1770(m, dB)
	a = m.M
	if gK == 0 {
		goto aT
	}
	Q = gK
	goto aS
cZ:
	mG = m.Env.PyObject_GetAttr(m, Q, gL)
	a = m.M
	x = mG
	goto c0
c1:
	gO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gO {
		goto aU
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gP
	if gP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	mH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[61])))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gR == 0 {
		goto c6
	}
	mJ = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	R = mJ
c7:
	if R != 0 {
		goto c8
	}
	jC = c
	jD = x
	jE = e
	jF = 268
	goto ce
c6:
	mK = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	R = mK
	goto c7
c8:
	gS = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[55])))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[67])))
	mM = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dC, mM)
	a = m.M
	if bh == 0 {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		bi = bh
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT + 1
	bi = bh
aV:
	gW = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[55])))
	dD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[68])))
	mR = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, dD, mR)
	a = m.M
	if bj == 0 {
		goto da
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		cn = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
	cn = bj
aW:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto db
	}
	jl = R
	jm = x
	jn = bi
	jo = cn
	jp = 0
	jq = 269
	goto c4
aX:
	jc = R
	jd = x
	je = 0
	jf = 269
	goto c2
c9:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dc
	}
	mN = m.G8
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gU, mO)
	a = m.M
	if mP == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gV = Fn1770(m, dC)
	a = m.M
	if gV == 0 {
		goto aX
	}
	bi = gV
	goto aV
aY:
	jg = R
	jh = x
	ji = bi
	jj = 0
	jk = 269
	goto c3
da:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dd
	}
	mS = m.G8
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, gY, mT)
	a = m.M
	if mU == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	gZ = Fn1770(m, dD)
	a = m.M
	if gZ == 0 {
		goto aY
	}
	cn = gZ
	goto aW
db:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	mV = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g0 {
		goto de
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = g0 + 1
de:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = m.G32
	if mY == mZ {
		goto df
	}
	bk = x
	g5 = -2147483646
	aL = 0
	g6 = aj
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	k = Fn1795(m, bk, g6, g5)
	a = m.M
	if aL == 0 {
		goto X
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto X
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto a0
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hc
	if hc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto a1
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	if k != 0 {
		goto dh
	}
	cw = c
	cx = e
	cy = 268
	goto L
df:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1 + 1
di:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g3 {
		goto a2
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g4
	if g4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	bk = dE
	g5 = 3
	aL = dF
	g6 = b + 112
	goto dg
dh:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m0 = m.G16
	if hf == m0 {
		goto dk
	}
	m1 = m.G22
	if hf != m1 {
		goto dl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hg != 3 {
		bl = hg
		goto a3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		dG = hh
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = m2
dm:
	cp = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hj {
		hk = dG
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hj + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = m3
dn:
	dH = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hl <= 1073741823 {
		dK = dH
		ht = hl
		hu = co
		hv = cp
		goto a4
	}
	bm = dH
	bn = co
	bo = cp
a5:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		t = bm
		f = bn
		g = bo
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx == 0 {
		hF = bm
		hG = bn
		hH = k
		hI = bo
		goto a6
	}
	t = bm
	f = bn
	g = bo
m:
	nh = m.G33
	if t == nh {
		goto a7
	}
	ni = m.G34
	if t == ni {
		goto a7
	}
	nj = m.G5
	if t != nj {
		goto do
	}
a7:
	nk = m.G33
	hK = base.B2i32(t == nk)
dp:
	if hK == 0 {
		goto dq
	}
	h = t
Y:
	np = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[69])))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if hQ == 0 {
		goto dr
	}
	nr = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, d, hP, f)
	a = m.M
	hR = nr
ds:
	if 0 <= hR {
		goto dt
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 273
	goto a
n:
	ja = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ja {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jb
	if jb != 0 {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	kG = c
	kH = aQ
	kI = b
	kJ = e
	kK = aR
	kL = aS
	kM = aT
	kN = aU
	goto bQ
Z:
	i9 = 0
	aQ = i9
	aR = k
	aS = dZ
	aT = i9
	aU = d0
	goto n
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i7 {
		goto a8
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i8
	if i8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	on = Fn1834(m)
	a = m.M
	if on != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	oo = m.G1
	op = m.G39
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+49410, b+64)
	a = m.M
du:
	cu = 0
	bC = c
	bD = aM
	bE = cu
	bF = b
	bG = e
	bH = 0
	bI = cu
	bJ = cu
	bK = dY
	bL = cu
	bM = 268
	goto y
a6:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	t = hF
	f = hG
	g = hI
	goto m
dv:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto a9
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	aM = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aM != 0 {
		goto dw
	}
	hA = 0
	dW = nb + 26280
	dX = hA
	dY = hA
	goto aa
ba:
	dZ = 0
	d0 = 268
	goto Z
dl:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dv
	}
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + 1
	bm = dK
	bn = hu
	bo = hv
	goto a5
dx:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hq + 1
dy:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hr + 1
dz:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= hs {
		bm = dJ
		bn = cq
		bo = cr
		goto a5
	}
	dK = dJ
	ht = hs
	hu = cq
	hv = cr
	goto a4
a3:
	if bl < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	m4 = m.G1
	m5 = m.G39
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+98481, b+32)
	a = m.M
	goto ba
dk:
	hm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hm == 3 {
		goto dx
	}
	bl = hm
	goto a3
dA:
	dI = 0
	hn = 268
	if bl < dI {
		dZ = dI
		d0 = hn
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	ho = m.G1
	if bl == 1 {
		goto dB
	}
	hp = 26280
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho + hp
	m8 = m.G39
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, ho+49410, b+48)
	a = m.M
	dZ = dI
	d0 = hn
	goto Z
dB:
	hp = 99017
	goto dC
dw:
	nd = m.G1
	aN = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aN == 0 {
		dW = nd + 99017
		dX = 1
		dY = 0
		goto aa
	}
	ne = m.G1
	bp = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bp == 0 {
		dW = ne + 26280
		dX = 2
		dY = aN
		goto aa
	}
	hB = 0
	nf = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ng = Fn1833(m, nf)
	a = m.M
	if !(hB <= ng) {
		hC = 0
		cA = c
		cB = bp
		cC = aM
		cD = e
		cE = hB
		cF = hC
		cG = hC
		a0 = y
		cH = aN
		cI = 268
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hF = bp
	hG = aM
	hH = y
	hI = aN
	goto a6
do:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto dp
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 270
	goto a
dq:
	nl = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[61])))
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hM == 0 {
		goto dD
	}
	nn = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, d, hL)
	a = m.M
	bq = nn
dE:
	if bq != 0 {
		goto dF
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 271
	goto a
dD:
	no = m.Env.PyObject_GetAttr(m, d, hL)
	a = m.M
	bq = no
	goto dE
dF:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		h = bq
		goto Y
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		h = bq
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = bq
	goto Y
dr:
	ns = m.Env.PyObject_SetAttr(m, d, hP, f)
	a = m.M
	hR = ns
	goto ds
dt:
	nt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[70])))
	nu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nu)+76))
	if hT == 0 {
		goto dG
	}
	nv = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, d, hS, g)
	a = m.M
	hU = nv
dH:
	if 0 <= hU {
		goto dI
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 274
	goto a
dG:
	nw = m.Env.PyObject_SetAttr(m, d, hS, g)
	a = m.M
	hU = nw
	goto dH
dI:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[60])))
	Z = Fn1763(m, ny)
	a = m.M
	if Z == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 275
		goto a
	}
	nz = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[65])))
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hW == 0 {
		goto dJ
	}
	nB = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, Z, hV)
	a = m.M
	S = nB
dK:
	if S != 0 {
		goto dL
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = Z
	b3 = g
	b4 = 275
	goto am
dJ:
	nC = m.Env.PyObject_GetAttr(m, Z, hV)
	a = m.M
	S = nC
	goto dK
dL:
	hX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bb:
	nD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nE = m.G32
	if nD == nE {
		goto dM
	}
	dN = 0
	br = S
	h3 = -2147483646
	h4 = aj
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	ar = Fn1795(m, br, h4, h3)
	a = m.M
	Fn1753(m, dN)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto bc
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bc:
	if ar != 0 {
		goto dO
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 275
	goto a
dM:
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hZ {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hZ + 1
dP:
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < h0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = h0 + 1
dQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h1 {
		goto bd
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h2
	if h2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	dN = dM
	br = dL
	h3 = 3
	h4 = b + 112
	goto dN
dO:
	nF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[71])))
	nG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if h8 == 0 {
		goto dR
	}
	nH = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, ar)
	a = m.M
	h9 = nH
dS:
	if 0 <= h9 {
		goto dT
	}
	aQ = f
	aR = ar
	aS = h
	aT = g
	aU = 275
	goto n
dR:
	nI = m.Env.PyObject_SetAttr(m, d, h7, ar)
	a = m.M
	h9 = nI
	goto dS
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ia {
		goto be
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ib
	if ib != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
be:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[72])))
	aa = Fn1763(m, nK)
	a = m.M
	if aa == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 278
		goto a
	}
	nL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[65])))
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if id == 0 {
		goto dU
	}
	nN = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aa, ic)
	a = m.M
	B = nN
dV:
	if B != 0 {
		goto dW
	}
	i5 = aa
	i6 = 278
dX:
	ct = 0
	cJ = c
	a1 = i5
	cK = ct
	cL = f
	cM = b
	cN = e
	cO = ct
	cP = h
	cQ = ct
	cR = ct
	cS = g
	cT = i6
	goto z
dU:
	nO = m.Env.PyObject_GetAttr(m, aa, ic)
	a = m.M
	B = nO
	goto dV
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	nP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[61])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ii == 0 {
		goto dY
	}
	nR = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	as = nR
dZ:
	if as != 0 {
		goto d0
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = B
	b3 = g
	b4 = 278
	goto am
dY:
	nS = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	as = nS
	goto dZ
d0:
	nT = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[61])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if ik == 0 {
		goto d1
	}
	nV = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, d, ij)
	a = m.M
	aO = nV
d2:
	if aO != 0 {
		goto d3
	}
	dO = 0
	cJ = c
	a1 = as
	cK = dO
	cL = f
	cM = b
	cN = e
	cO = dO
	cP = h
	cQ = dO
	cR = B
	cS = g
	cT = 279
	goto z
d1:
	nW = m.Env.PyObject_GetAttr(m, d, ij)
	a = m.M
	aO = nW
	goto d2
d3:
	nX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nY = m.G32
	if nX == nY {
		goto d4
	}
	ip = -2147483646
	bs = B
	iq = aj
	dR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = Fn1795(m, bs, iq, ip)
	a = m.M
	Fn1753(m, dR)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ir {
		goto bg
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = is
	if is != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	it = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < it {
		goto bh
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iu
	if iu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	iv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iv {
		goto bi
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iw
	if iw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	if at != 0 {
		goto d6
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 278
	goto a
d4:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
d7:
	im = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	ip = 3
	bs = dP
	iq = b + 112
	dR = dQ
	goto d5
d6:
	nZ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[73])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if iy == 0 {
		goto d9
	}
	n1 = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, d, ix, at)
	a = m.M
	iz = n1
ea:
	if 0 <= iz {
		goto eb
	}
	aQ = f
	aR = at
	aS = h
	aT = g
	aU = 278
	goto n
d9:
	n2 = m.Env.PyObject_SetAttr(m, d, ix, at)
	a = m.M
	iz = n2
	goto ea
eb:
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto bk
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[72])))
	ab = Fn1763(m, n4)
	a = m.M
	if ab == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 280
		goto a
	}
	n5 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[65])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if iD == 0 {
		goto ec
	}
	n7 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ab, iC)
	a = m.M
	C = n7
ed:
	if C != 0 {
		goto ee
	}
	dS = 0
	cA = c
	cB = dS
	cC = dS
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = ab
	cH = dS
	cI = 280
	goto x
ec:
	n8 = m.Env.PyObject_GetAttr(m, ab, iC)
	a = m.M
	C = n8
	goto ed
ee:
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bl:
	n9 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[71])))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if iH == 0 {
		goto ef
	}
	ob = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	au = ob
eg:
	if au != 0 {
		goto eh
	}
	i5 = C
	i6 = 280
	goto dX
ef:
	oc = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	au = oc
	goto eg
eh:
	od = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[71])))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if iJ == 0 {
		goto ei
	}
	of = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, d, iI)
	a = m.M
	aP = of
ej:
	if aP != 0 {
		goto ek
	}
	iK = 0
	cA = c
	cB = C
	cC = iK
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = au
	cH = iK
	cI = 281
	goto x
ei:
	og = m.Env.PyObject_GetAttr(m, d, iI)
	a = m.M
	aP = og
	goto ej
ek:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oi = m.G32
	if oh == oi {
		goto el
	}
	bt = C
	iP = -2147483646
	dV = 0
	iQ = aj
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = Fn1795(m, bt, iQ, iP)
	a = m.M
	Fn1753(m, dV)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bn:
	iV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iV {
		goto bo
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iW
	if iW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	if av != 0 {
		goto en
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 280
	goto a
el:
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iL {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iL + 1
eo:
	iM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bp:
	bt = dT
	iP = 3
	dV = dU
	iQ = b + 112
	goto em
en:
	oj = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[74])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ok)+76))
	if iY == 0 {
		goto eq
	}
	ol = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, d, iX, av)
	a = m.M
	iZ = ol
er:
	if 0 <= iZ {
		goto es
	}
	aQ = f
	aR = av
	aS = h
	aT = g
	aU = 280
	goto n
eq:
	om = m.Env.PyObject_SetAttr(m, d, iX, av)
	a = m.M
	iZ = om
	goto er
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto bq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	i2 = m.G5
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < i3 {
		b5 = c
		a2 = i2
		a3 = f
		ai = b
		a4 = e
		a5 = h
		a6 = g
		goto an
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3 + 1
	b5 = c
	a2 = i4
	a3 = f
	ai = b
	a4 = e
	a5 = h
	a6 = g
	goto an
j:
	ef = 0
	ad = ef
	ae = ef
	af = jI
	ag = ef
	ah = d7
	goto d
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto o
	}
	if -1 < jJ {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if ox&1073741824 == 0 {
		goto o
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if oy&64 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if d8 == 0 {
		goto et
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if jK < 1 {
		goto j
	}
	jL = jK
	d9 = d8 + 16
eu:
	oz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if oz == ac {
		goto r
	}
	jM = jL + -1
	if jM == 0 {
		goto j
	}
	jL = jM
	d9 = d9 + 4
	goto eu
o:
	oB = m.Env.PyErr_GivenExceptionMatches(m, aw, ac)
	a = m.M
	eb = oB
	goto ag
et:
	ea = aw
ev:
	if ea == 0 {
		goto ew
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if jN != ac {
		ea = jN
		goto ev
	}
	goto r
ew:
	oA = m.G30
	eb = base.B2i32(ac == oA)
	goto ag
bI:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jS + 1
ex:
	D = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	if D == 0 {
		goto br
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jT + 1
br:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jU + 1
ey:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jV + 1
ez:
	jW = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = z
	jX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jX {
		goto bs
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jY
	if jY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	if D == 0 {
		E = 0
		T = bv
		F = A
		goto f
	}
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jZ {
		E = D
		T = bv
		F = A
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j0
	if j0 != 0 {
		E = D
		T = bv
		F = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = D
	T = bv
	F = A
	goto f
bs:
	if D != 0 {
		goto eA
	}
	E = 0
	T = bv
	F = A
	goto f
bt:
	ad = z
	ae = E
	af = F
	ag = 0
	ah = 250
	goto d
bJ:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto eB
	}
	oF = m.G8
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, j5, oG)
	a = m.M
	if oH == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	j6 = Fn1770(m, ec)
	a = m.M
	if j6 == 0 {
		goto bt
	}
	U = j6
	goto ah
bK:
	oL = m.Env.PyObject_GetAttr(m, U, j7)
	a = m.M
	V = oL
	goto bL
bM:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kb + 1
eC:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = kc + 1
eD:
	kd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kd {
		goto bu
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ke
	if ke != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	by = ed
	kf = 2
	kg = b + 112
	aZ = ee
	goto bN
}
func Fn10650(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, c, i2, dL, i3, i4, i5, dM, dN, ck, cQ, dO, dP, dQ, dR, dS int32
	var dT, cR, i6, i7, i8, i9, cS, dU, cT, dV, ja, dW, cU, jb, dX, jc int32
	var dY, dZ, d0, d1, d2, d3, d4, cV, A, bm, d5, d6, cW, jd, je, aX int32
	var cl, aC, jf, jg, d7, d8, jh, d9, ea, cX, bn, ji, jj, cY, cm, cZ int32
	var c0, cn, co, c1, c2, cp, c3, jk, jl, eb, ec, cq, jm, cr, ed, ee int32
	var jn, ef, eg, c4, cs, eh, jo, ei, ej, c5, c6, ek, el, em, en, eo int32
	var c7, jp, jq, jr, ep, js, eq, bo, er, es, et, eu, jt, ju, ev, jv int32
	var jw, jx, jy, c8, jz, jA, jB, jC, c9, jD, jE, ew, jF, jG, jH, jI int32
	var ex, jJ, ey, jK, aY, jL, ct, jM, jN, aZ, ez, jO, jP, jQ, eA, eB int32
	var eC, jR, jS, aD, eD, jT, eE, a0, eF, jU, jV, jW, eG, eH, eI, eJ int32
	var bp, jX, jY, jZ, j0, j1, B, cu, eK, eL, eM, bq, eN, a1, eO, j2 int32
	var j3, j4, eP, eQ, a2, eR, j5, j6, j7, eS, eT, a3, eU, j8, j9, ka int32
	var eV, eW, a4, eX, kb, kc, kd, eY, eZ, e0, e1, e2, ke, kf, br, kg int32
	var kh, a5, e3, e4, cv, e5, ki, kj, kk, e6, e7, kl, km, a6, e8, r int32
	var e9, fa, fb, e, bs, fc, fd, f, da, fe, ff, fg, kn, b, cw, fh int32
	var ko, kp, fi, fj, cx, W, db, fk, kq, kr, ks, bt, kt, ku, kv, kw int32
	var X, kx, bu, ky, kz, kA, fl, kB, kC, fm, fn, fo, fp, bv, L, fq int32
	var fr, kD, kE, kF, dc, fs, kG, kH, kI, bw, kJ, kK, kL, kM, Y, kN int32
	var bx, kO, kP, kQ, ft, kR, kS, fu, fv, fw, fx, by, N, fy, fz, kT int32
	var kU, kV, dd, fA, kW, kX, kY, bz, kZ, k0, k1, k2, Z, k3, bA, k4 int32
	var k5, k6, fB, k7, k8, fC, fD, fE, fF, cy, aa, de, fG, k9, la, lb int32
	var bB, lc, ld, le, lf, ab, lg, bC, lh, li, lj, fH, lk, ll, fI, fJ int32
	var fK, fL, df, au, lm, ln, Q, C, fM, fN, lo, lp, lq, fO, fP, lr int32
	var ls, lt, dg, fQ, lu, lv, lw, bD, lx, ly, lz, lA, av, lB, lC, dh int32
	var fR, bE, aE, fS, fT, fU, fV, lD, lE, lF, fW, lG, lH, fX, fY, fZ int32
	var f0, f1, aw, lI, lJ, R, f2, D, f3, f4, lK, lL, lM, f5, f6, lN int32
	var lO, lP, di, f7, lQ, lR, lS, bF, lT, lU, lV, lW, aF, lX, bG, aG int32
	var f8, f9, ga, gb, lY, lZ, l1, gc, l2, l3, gd, ge, gf, gg, dj, ax int32
	var l4, l5, S, E, gh, gi, l6, l7, l8, gj, gk, l9, ma, mb, dk, gl int32
	var mc, md, me, bH, mf, mg, mh, mi, ay, mj, mk, dl, gm, bI, aH, gn int32
	var gp, gq, gr, ml, mm, mn, gs, mo, mp, gt, gu, gv, gw, dm, bJ, mq int32
	var mr, aI, T, gx, gy, ms, mt, mu, gz, gA, mv, mw, mx, dn, gB, my int32
	var mz, mA, bK, mB, mC, mD, mE, aJ, mF, bL, aK, gC, gD, gE, gF, mG int32
	var mH, mI, gG, mJ, mK, gH, gI, gJ, gK, bM, ac, do, gL, mL, mM, mN int32
	var bN, mO, mP, mQ, mR, aL, mS, bO, gM, mT, mU, aM, gN, gO, mV, mW int32
	var mX, gP, mY, mZ, gQ, gR, gS, gT, m0, m1, aN, dp, m2, gU, gV, m3 int32
	var m4, m5, gW, gX, gY, gZ, g0, g1, g2, g3, m6, m7, a7, s, cz, g4 int32
	var g5, g6, cA, g, a8, g7, g8, g9, h, dq, dr, ha, m8, m9, d, hb int32
	var na, nb, hc, hd, O, he, hf, ds, hg, nc, nd, ne, dt, hh, nf, ng int32
	var nh, bP, ni, nj, nk, nl, ad, nm, bQ, nn, no, np, hi, nq, nr, hj int32
	var hk, hl, hm, cB, P, hn, ho, ns, nt, nu, du, hp, nv, nw, nx, bR int32
	var ny, nz, nA, nB, ae, nC, bS, nD, nE, nF, hq, nG, nH, hr, hs, ht int32
	var hu, cC, af, dv, hv, nI, nJ, nK, bT, nL, nM, nN, nO, aO, nP, bU int32
	var hw, nQ, nR, aP, hx, hy, nS, nT, nU, hz, nV, nW, hA, hB, hC, hD int32
	var ag, hE, dw, hF, hG, nX, nY, nZ, bV, n0, n1, n2, n3, U, n4, n5 int32
	var dx, hH, bW, n6, n7, n8, hI, n9, oa, hJ, hK, hL, hM, dy, ah, dz int32
	var hN, ob, oc, od, bX, oe, of, og, oh, ai, oi, bY, oj, ok, ol, hO int32
	var om, on, hP, hQ, hR, hS, aj, hT, dA, hU, hV, oo, op, oq, bZ, or int32
	var os, ot, ou, ak, ov, b0, ow, ox, oy, hW, oz, oA, hX, hY, hZ, h0 int32
	var h1, oB, oC, aQ, oD, h2, h3, oE, oF, oG, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, a9, id, ie, oH, oI, oJ, dB, ig, ih, cD, cE, cF, ii int32
	var cG, ij, F, G, H, I, J, K, ik, cH, il, im, in, dC, dD, dE int32
	var b1, b2, b3, b4, b5, io, az, aA, aB, ba, bb, bc, bd, ip, al, dF int32
	var t, u, v, w, x, y, z, iq, ir, is, k, l, n, o, p, q int32
	var dG, b6, b7, b8, b9, ca, cb, cc, cd, cI, it, iu, iv, iw, ix, iy int32
	var iz, iA, am, V, an, ao, ap, aq, ar, as, at, iB, iC, be, bf, bg int32
	var bh, bi, bj, bk, bl, iD, iE, ce, cf, cg, ch, aR, ci, cj, iF, iG int32
	var cJ, cK, cL, cM, cN, cO, iH, iI, aS, aT, aU, aV, aW, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, oK, oL, oM, dH, dI, iS, iT, iU, iV, i int32
	var j, oN, iW, oO, oP, dJ, iX, cP, oQ, iY, iZ, oR, oS, oT, oU, oV int32
	var oW, i0, dK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, kx, kN, k3, lg, lB, lX, mj, mF, mS, m2, nm, nC, nP, n4, oi
	_, _ = ov, oD
	i1 = m.G0
	c = i1 - 256
	m.G0 = c
	i2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[75])))
	if dL == 0 {
		goto aV
	}
	if dL != l0 {
		goto aW
	}
	dK = 0
P:
	m.G0 = c + 256
	return dK
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
aX:
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[76]))) = ck
	cQ = 0
	if ck != 0 {
		goto aY
	}
	i = cQ
	j = 1
a:
	oN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[75])))
	if iW == 0 {
		goto aZ
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[76])))
	if i^1|base.B2i32(oP == 0) != 0 {
		cP = iW
		goto a0
	}
	dJ = m.G1
	Fn10664(m, dJ+71457, j, dJ+3242)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[75])))
	if iX == 0 {
		goto f
	}
	cP = iX
a0:
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[75]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto f
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
f:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[75])))
	if oW != 0 {
		goto a1
	}
	i0 = -1
a2:
	dK = i0
	goto P
aW:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+97996)
	a = m.M
	dK = -1
	goto P
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dO + 1
a3:
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[77]))) = dQ
	if dQ == 0 {
		i = cQ
		j = 1
		goto a
	}
	dR = m.G1
	dS = m.Env.PyImport_AddModuleRef(m, dR+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[78]))) = dS
	if dS == 0 {
		i = cQ
		j = 1
		goto a
	}
	dT = 0
	cR = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[75])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[77])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cR+79331, i7)
	a = m.M
	if !(dT <= i8) {
		i = dT
		j = 1
		goto a
	}
	i9 = m.G7
	cS = *(*int32)(unsafe.Add(a, uint32(i9)))
	if cS&-65536 == 51314688 {
		goto a4
	}
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cS)>>(uint(dU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT + 71462
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cT + 50919
	dV = c + 48
	ja = m.Env.PyOS_snprintf(m, dV, int32(200), cT+70480, c+dU)
	a = m.M
	dW = 1
	cU = 0
	jb = m.Env.PyErr_WarnEx(m, cU, dV, dW)
	a = m.M
	if jb < cU {
		i = cU
		j = dW
		goto a
	}
a4:
	dX = 0
	jc = m.G1
	dY = m.Env.PyTuple_New(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[79]))) = dY
	if dY == 0 {
		i = dX
		j = 1
		goto a
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyBytes_FromStringAndSize(m, d0+99017, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[80]))) = d1
	if d1 == 0 {
		i = dZ
		j = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyUnicode_FromStringAndSize(m, d3+99017, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[81]))) = d4
	if d4 == 0 {
		i = d2
		j = 1
		goto a
	}
	cV = 0
	A = m.Env.PyBytes_FromStringAndSize(m, cV, int32(1066))
	a = m.M
	if A == cV {
		i = cV
		j = 1
		goto a
	}
	bm = A + 16
	d5 = 0
	d6 = d5
	cW = d5
a5:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+574720+cW))))
	aX = d6
	cl = je | 65280
	aC = cW + 1
a6:
	if cl&1 == 0 {
		goto a7
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+574720+aC))))
	*(*uint8)(unsafe.Add(a, uint32(bm+aX))) = uint8(jg)
	d7 = 1
	cn = aX + d7
	co = aC + d7
a8:
	if 1066 <= uint32(cn) {
		goto a9
	}
	if cl&512 == 0 {
		d6 = cn
		cW = co
		goto a5
	}
	aX = cn
	cl = int32(uint32(cl) >> 1)
	aC = co
	goto a6
a9:
	if co != 748 {
		goto ba
	}
	c1 = 0
	c2 = c1
	cp = c1
	c3 = c1
bb:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+574320+cp))))
	eb = jl & 127
	ec = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bm+c2, eb, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	if cq == ec {
		cr = cq
		goto Q
	}
	if uint32(c3) < 11 {
		cr = cq
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = jm
Q:
	if cr != 0 {
		goto bc
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	i = 0
	j = 1
	goto a
a7:
	d8 = aC + 2
	jh = m.G1
	d9 = jh + 574720 + aC
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	cX = ea & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d9+1))))
	if ea <= -1 {
		goto bd
	}
	cY = d8
	cm = bn
	cZ = cX
R:
	c0 = cm + 3
	if c0 == 0 {
		goto be
	}
	base.MemoryCopy(m, bm+aX, bm+(aX-(cZ+cm))+-3, c0)
be:
	cn = c0 + aX
	co = cY
	goto a8
bd:
	if !(base.I32_extend8_s(bn) < 0) {
		cY = d8
		cm = bn & 31
		cZ = bn<<2&384 + cX
		goto R
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+574720+aC+2))))
	cY = aC + 3
	cm = jj
	cZ = bn<<7&16256 + cX
	goto R
S:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = iU
	j = iV
	goto a
ba:
	oK = m.G1
	oL = m.G6
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	m.Env.PyErr_SetString(m, oM, oK+69012)
	a = m.M
	dH = 0
	dI = 1
	iS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iS {
		i = dH
		j = dI
		goto a
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iT
	if iT != 0 {
		i = dH
		j = dI
		goto a
	}
	iU = dH
	iV = dI
	goto S
bf:
	c4 = ef
	cs = -52
bg:
	eh = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eh+574656+cs+52))))
	ei = jo & 15
	ej = m.Env.PyBytes_FromStringAndSize(m, bm+c4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh+984724+cs+528))) = ej
	if ej != 0 {
		goto bh
	}
	c5 = 0
	c6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		i = c5
		j = c6
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el == 0 {
		iU = c5
		iV = c6
		goto S
	}
	i = c5
	j = c6
	goto a
bc:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+984724+cp+148))) = cr
	ef = c2 + eb
	eg = c3 + 1
	if eg != 82 {
		c2 = ef
		cp = cp + 4
		c3 = eg
		goto bb
	}
	goto bf
bi:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c7 = 148
bj:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+984724+c7)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto q
	}
	ep = c7 + 4
	if ep != 528 {
		c7 = ep
		goto bj
	}
	js = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	eq = 1
	bo = m.Env.PyTuple_Pack(m, eq, c)
	a = m.M
	if bo == 0 {
		goto bk
	}
	er = m.G1
	es = Fn10651(m, 0, er+853264, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[82]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		ev = es
		goto bl
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[82])))
	ev = ju
bl:
	if ev != 0 {
		goto U
	}
bk:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto U
	}
	i = 1
	j = eq
	goto a
bh:
	em = cs + 4
	if em != 0 {
		c4 = c4 + ei
		cs = em
		goto bg
	}
	goto bi
U:
	jw = m.Env.PyErr_Occurred(m)
	a = m.M
	if jw != 0 {
		goto h
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[83])))
	if jy == 0 {
		goto bn
	}
	c8 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[75])))
	jA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[84])))
	jB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[85])))
	jC = m.Env.PyObject_SetAttr(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		goto h
	}
bn:
	c9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c9 == 0 {
		goto h
	}
	jD = m.G1
	jE = m.Env.PyDict_GetItemString(m, c9, jD+71462)
	a = m.M
	if jE != 0 {
		goto bo
	}
	ew = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[75])))
	jG = m.Env.PyDict_SetItemString(m, c9, ew+71462, jF)
	a = m.M
	if jG < 0 {
		goto h
	}
bo:
	jH = Fn10652(m)
	a = m.M
	if jH < 0 {
		goto h
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	ex = 1
	jJ = m.G1
	ey = m.Env.PyTuple_FromArray(m, c+48, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[86]))) = ey
	if ey != 0 {
		goto bp
	}
	i = 1
	j = ex
	goto a
h:
	iR = 1
	i = iR
	j = iR
	goto a
bp:
	jK = Fn10653(m)
	a = m.M
	if jK < 0 {
		goto h
	}
	aY = 1
	jL = Fn10654(m)
	a = m.M
	if !(0 <= jL) {
		i = aY
		j = 1
		goto a
	}
	ct = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[87])))
	aZ = Fn10655(m, jN, ct, ct)
	a = m.M
	if aZ == 0 {
		i = aY
		j = 3
		goto a
	}
	ez = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[76])))
	jP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[87])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aZ)
	a = m.M
	if 0 <= jQ {
		goto bq
	}
	cb = 3
	cc = aZ
	cd = ct
m:
	cI = 0
	it = cb
	iu = cc
	iv = cI
	iw = cI
	ix = cd
	iy = cI
	iz = cI
br:
	iA = 0
	am = it
	V = iu
	an = iv
	ao = iA
	ap = iw
	aq = ix
	ar = iA
	as = iy
	at = iz
i:
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iB {
		goto V
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iC
	if iC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if ao == 0 {
		ce = am
		cf = an
		cg = ap
		ch = aq
		aR = ar
		ci = as
		cj = at
		goto r
	}
	be = am
	bf = an
	bg = ao
	bh = ap
	bi = aq
	bj = ar
	bk = as
	bl = at
s:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iE
	if iE != 0 {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ce = be
	cf = bf
	cg = bh
	ch = bi
	aR = bj
	ci = bk
	cj = bl
r:
	if aR == 0 {
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto t
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if cg == 0 {
		aS = ce
		aT = cf
		aU = ch
		aV = ci
		aW = cj
		goto u
	}
	cJ = ce
	cK = cf
	cL = cg
	cM = ch
	cN = ci
	cO = cj
bs:
	iH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iH {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iI
	if iI != 0 {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	aS = cJ
	aT = cK
	aU = cM
	aV = cN
	aW = cO
u:
	if aV == 0 {
		goto v
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iJ {
		goto v
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iK
	if iK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iL {
		goto w
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iM
	if iM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aT == 0 {
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iN {
		goto x
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iO
	if iO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if aU == 0 {
		i = aY
		j = aS
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iP {
		i = aY
		j = aS
		goto a
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iQ
	if iQ != 0 {
		i = aY
		j = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	i = aY
	j = aS
	goto a
bq:
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
W:
	eC = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[89])))
	aD = Fn10655(m, jS, c+48, 1)
	a = m.M
	if aD == 0 {
		i = 1
		j = 4
		goto a
	}
	eD = 4
	jT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[88])))
	a0 = Fn10656(m, aD, eE)
	a = m.M
	if a0 == 0 {
		cb = eD
		cc = aD
		cd = ct
		goto m
	}
	eF = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[76])))
	jW = m.Env.PyDict_SetItem(m, jV, eE, a0)
	a = m.M
	if jW < eF {
		b6 = eD
		b7 = aD
		b8 = a0
		b9 = eF
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	bp = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[94])))
	B = Fn10655(m, j1, c+48, 4)
	a = m.M
	if B != 0 {
		goto bt
	}
	i = 1
	j = 5
	goto a
n:
	cb = bq
	cc = B
	cd = 0
	goto m
k:
	ca = 0
	am = b6
	V = b7
	an = ca
	ao = b8
	ap = ca
	aq = b9
	ar = ca
	as = ca
	at = ca
	goto i
bt:
	cu = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[93])))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[92])))
	eM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[91])))
	bq = 5
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	a1 = Fn10656(m, B, eN)
	a = m.M
	if a1 == 0 {
		goto n
	}
	eO = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[76])))
	j4 = m.Env.PyDict_SetItem(m, j3, eN, a1)
	a = m.M
	if j4 < eO {
		b6 = bq
		b7 = B
		b8 = a1
		b9 = eO
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	a2 = Fn10656(m, B, eM)
	a = m.M
	if a2 == 0 {
		goto n
	}
	eR = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[76])))
	j7 = m.Env.PyDict_SetItem(m, j6, eM, a2)
	a = m.M
	if j7 < eR {
		b6 = bq
		b7 = B
		b8 = a2
		b9 = eR
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eS {
		goto aa
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eT
	if eT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	a3 = Fn10656(m, B, eL)
	a = m.M
	if a3 == 0 {
		goto n
	}
	eU = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[76])))
	ka = m.Env.PyDict_SetItem(m, j9, eL, a3)
	a = m.M
	if ka < eU {
		b6 = bq
		b7 = B
		b8 = a3
		b9 = eU
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto ab
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	a4 = Fn10656(m, B, eK)
	a = m.M
	if a4 == 0 {
		goto n
	}
	eX = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[76])))
	kd = m.Env.PyDict_SetItem(m, kc, eK, a4)
	a = m.M
	if kd < eX {
		b6 = bq
		b7 = B
		b8 = a4
		b9 = eX
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	e2 = 12
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[92])))
	br = Fn10657(m, kf)
	a = m.M
	if br == 0 {
		i = 1
		j = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	a5 = Fn10658(m, br, c+52, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if a5 == 0 {
		i = 1
		j = e2
		goto a
	}
	cv = 0
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[76])))
	kj = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[95])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, a5)
	a = m.M
	if !(cv <= kk) {
		cb = 12
		cc = a5
		cd = cv
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e6 {
		goto af
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e7
	if e7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[91])))
	a6 = Fn10657(m, km)
	a = m.M
	if a6 == 0 {
		i = 1
		j = 15
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	e8 = 15
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		cb = e8
		cc = a6
		cd = cv
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e9 {
		goto ag
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fa
	if fa != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ag:
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fb + 1
bu:
	e = Fn10659(m, r)
	a = m.M
	if e == 0 {
		bs = 0
		am = e8
		V = r
		an = bs
		ao = bs
		ap = bs
		aq = cv
		ar = r
		as = bs
		at = bs
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	f = Fn10660(m, e)
	a = m.M
	if f != 0 {
		goto bv
	}
	da = 0
	F = 15
	G = e
	H = da
	I = r
	J = da
	K = da
d:
	ik = 0
	be = F
	bf = ik
	bg = G
	bh = H
	bi = ik
	bj = I
	bk = J
	bl = K
	goto s
b:
	dG = 0
	am = k
	V = l
	an = dG
	ao = n
	ap = o
	aq = p
	ar = q
	as = dG
	at = dG
	goto i
ai:
	k = 15
	l = f
	n = e
	o = b
	p = ir
	q = is
	goto b
c:
	iq = 0
	am = t
	V = u
	an = v
	ao = w
	ap = x
	aq = y
	ar = iq
	as = iq
	at = z
	goto i
e:
	dF = 0
	t = al
	u = f
	v = dF
	w = e
	x = b
	y = dF
	z = dF
	goto c
j:
	ip = 0
	am = ba
	V = f
	an = bb
	ao = e
	ap = b
	aq = bc
	ar = ip
	as = bd
	at = ip
	goto i
g:
	ba = az
	bb = 0
	bc = aA
	bd = aB
	goto j
l:
	io = 0
	t = b1
	u = b2
	v = io
	w = b3
	x = b4
	y = b5
	z = io
	goto c
y:
	t = dC
	u = f
	v = 0
	w = e
	x = b
	y = dD
	z = dE
	goto c
aj:
	t = il
	u = f
	v = im
	w = e
	x = b
	y = in
	z = 0
	goto c
o:
	ba = bJ
	bb = cH
	bc = T
	bd = aI
	goto j
bv:
	fe = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[96])))
	kn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[97])))
	b = Fn10661(m, f, e, fg, fg, kn, fe)
	a = m.M
	if b == 0 {
		cw = 0
		am = 15
		V = f
		an = cw
		ao = e
		ap = cw
		aq = fe
		ar = r
		as = cw
		at = cw
		goto i
	}
	if e == r {
		goto bw
	}
	fh = 0
	ko = m.G1
	kp = m.Env.PyDict_SetItemString(m, b, ko+79663, r)
	a = m.M
	if kp < fh {
		ir = fh
		is = r
		goto ai
	}
bw:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cx = 16
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		al = cx
		goto e
	}
	db = 0
	fk = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[98])))
	kr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[99])))
	ks = m.Env.PyDict_SetItem(m, W, kq, kr)
	a = m.M
	if ks < db {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	bt = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[100])))
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	kv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[76])))
	kw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	X = Fn10662(m, bt+853024, kt, ku, kv, kw)
	a = m.M
	if X == 0 {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = m.G23
	kA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[102])))
	if ky != kz {
		goto bx
	}
	kB = m.Env.PyDict_SetItem(m, b, fl, X)
	a = m.M
	fm = kB
by:
	fn = 0
	if fm < fn {
		az = cx
		aA = fn
		aB = X
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto al
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	bv = 18
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		al = bv
		goto e
	}
	fq = 0
	fr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[103])))
	kE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[104])))
	kF = m.Env.PyDict_SetItem(m, L, kD, kE)
	a = m.M
	if kF < fq {
		az = bv
		aA = fq
		aB = L
		goto g
	}
	dc = 0
	fs = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[98])))
	kH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[105])))
	kI = m.Env.PyDict_SetItem(m, L, kG, kH)
	a = m.M
	if kI < dc {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	bw = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	kK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	kL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[76])))
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107])))
	Y = Fn10662(m, bw+853040, kJ, kK, kL, kM)
	a = m.M
	if Y == 0 {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = L
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	if bx == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kP = m.G23
	kQ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[108])))
	if kO != kP {
		goto bz
	}
	kR = m.Env.PyDict_SetItem(m, b, ft, Y)
	a = m.M
	fu = kR
bA:
	fv = 0
	if fu < fv {
		k = bv
		l = f
		n = e
		o = b
		p = fv
		q = Y
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	by = 20
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		al = by
		goto e
	}
	fy = 0
	fz = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[109])))
	kU = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[104])))
	kV = m.Env.PyDict_SetItem(m, N, kT, kU)
	a = m.M
	if kV < fy {
		k = by
		l = f
		n = e
		o = b
		p = fy
		q = N
		goto b
	}
	dd = 0
	fA = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[98])))
	kX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[104])))
	kY = m.Env.PyDict_SetItem(m, N, kW, kX)
	a = m.M
	if kY < dd {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	bz = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[110])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[76])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[111])))
	Z = Fn10662(m, bz+853056, kZ, k0, k1, k2)
	a = m.M
	if Z == 0 {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	k3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = N
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k5 = m.G23
	k6 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[112])))
	if k4 != k5 {
		goto bB
	}
	k7 = m.Env.PyDict_SetItem(m, b, fB, Z)
	a = m.M
	fC = k7
bC:
	fD = 0
	if fC < fD {
		az = by
		aA = fD
		aB = Z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	cy = 22
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		al = cy
		goto e
	}
	de = 0
	fG = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[98])))
	la = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[113])))
	lb = m.Env.PyDict_SetItem(m, aa, k9, la)
	a = m.M
	if lb < de {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	bB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[114])))
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[76])))
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[115])))
	ab = Fn10662(m, bB+853072, lc, ld, le, lf)
	a = m.M
	if ab == 0 {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	lg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	li = m.G23
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[116])))
	if lh != li {
		goto bD
	}
	lk = m.Env.PyDict_SetItem(m, b, fH, ab)
	a = m.M
	fI = lk
bE:
	fJ = 0
	if fI < fJ {
		k = cy
		l = f
		n = e
		o = b
		p = fJ
		q = ab
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto ao
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	df = 0
	au = 24
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[93])))
	Q = Fn10657(m, ln)
	a = m.M
	if Q == df {
		b1 = au
		b2 = f
		b3 = e
		b4 = b
		b5 = df
		goto l
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		dC = au
		dD = df
		dE = Q
		goto y
	}
	fM = 0
	fN = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[117])))
	lp = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[104])))
	lq = m.Env.PyDict_SetItem(m, C, lo, lp)
	a = m.M
	if lq < fM {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fM
		z = Q
		goto c
	}
	fO = 0
	fP = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[118])))
	ls = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[119])))
	lt = m.Env.PyDict_SetItem(m, C, lr, ls)
	a = m.M
	if lt < fO {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fO
		z = Q
		goto c
	}
	dg = 0
	fQ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[98])))
	lv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[120])))
	lw = m.Env.PyDict_SetItem(m, C, lu, lv)
	a = m.M
	if lw < dg {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	bD = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	ly = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
	lz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[76])))
	lA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[122])))
	av = Fn10662(m, bD+853088, lx, ly, lz, lA)
	a = m.M
	if av == 0 {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	lC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = dh
	fR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fR {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fR + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	if bE == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	aE = Fn10658(m, Q, c+52, -2147483647)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto aq
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if aE == 0 {
		al = au
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G23
	lF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[123])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, fW, aE)
	a = m.M
	fX = lG
bH:
	fY = 0
	if fX < fY {
		k = au
		l = f
		n = e
		o = b
		p = fY
		q = aE
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	f1 = 0
	aw = 29
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[93])))
	R = Fn10657(m, lJ)
	a = m.M
	if R != 0 {
		goto bI
	}
	f2 = 0
	t = aw
	u = f
	v = f1
	w = e
	x = b
	y = f2
	z = f2
	goto c
bx:
	kC = m.Env.PyObject_SetItem(m, b, fl, X)
	a = m.M
	fm = kC
	goto by
bz:
	kS = m.Env.PyObject_SetItem(m, b, ft, Y)
	a = m.M
	fu = kS
	goto bA
bB:
	k8 = m.Env.PyObject_SetItem(m, b, fB, Z)
	a = m.M
	fC = k8
	goto bC
bD:
	ll = m.Env.PyObject_SetItem(m, b, fH, ab)
	a = m.M
	fI = ll
	goto bE
bG:
	lH = m.Env.PyObject_SetItem(m, b, fW, aE)
	a = m.M
	fX = lH
	goto bH
bI:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		il = aw
		im = f1
		in = R
		goto aj
	}
	f3 = 0
	f4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[117])))
	lL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[104])))
	lM = m.Env.PyDict_SetItem(m, D, lK, lL)
	a = m.M
	if lM < f3 {
		ba = aw
		bb = f3
		bc = R
		bd = D
		goto j
	}
	f5 = 0
	f6 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[118])))
	lO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[95])))
	lP = m.Env.PyDict_SetItem(m, D, lN, lO)
	a = m.M
	if lP < f5 {
		ba = aw
		bb = f5
		bc = R
		bd = D
		goto j
	}
	di = 0
	f7 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[98])))
	lR = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[124])))
	lS = m.Env.PyDict_SetItem(m, D, lQ, lR)
	a = m.M
	if lS < di {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	bF = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121])))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[97])))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[125])))
	aF = Fn10662(m, bF+853104, lT, lU, lV, lW)
	a = m.M
	if aF == 0 {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
	if bG == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	aG = Fn10658(m, R, c+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	if aG == 0 {
		al = aw
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lZ = m.G23
	l1 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[123])))
	if lY != lZ {
		goto bJ
	}
	l2 = m.Env.PyDict_SetItem(m, b, gc, aG)
	a = m.M
	gd = l2
bK:
	ge = 0
	if gd < ge {
		k = aw
		l = f
		n = e
		o = b
		p = ge
		q = aG
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	dj = 0
	ax = 33
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[93])))
	S = Fn10657(m, l5)
	a = m.M
	if S == dj {
		b1 = ax
		b2 = f
		b3 = e
		b4 = b
		b5 = dj
		goto l
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		il = ax
		im = S
		in = dj
		goto aj
	}
	gh = 0
	gi = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[117])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[104])))
	l8 = m.Env.PyDict_SetItem(m, E, l6, l7)
	a = m.M
	if l8 < gh {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gh
		z = E
		goto c
	}
	gj = 0
	gk = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[118])))
	ma = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[119])))
	mb = m.Env.PyDict_SetItem(m, E, l9, ma)
	a = m.M
	if mb < gj {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gj
		z = E
		goto c
	}
	dk = 0
	gl = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[98])))
	md = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[126])))
	me = m.Env.PyDict_SetItem(m, E, mc, md)
	a = m.M
	if me < dk {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	bH = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[127])))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[97])))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[76])))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[128])))
	ay = Fn10662(m, bH+853120, mf, mg, mh, mi)
	a = m.M
	if ay == 0 {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dl
	gm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gm + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = E
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI + 1
	if bI == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	aH = Fn10658(m, S, c+52, -2147483647)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gn {
		goto av
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gp
	if gp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto aw
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if aH == 0 {
		al = ax
		goto e
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mm = m.G23
	mn = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[129])))
	if ml != mm {
		goto bM
	}
	mo = m.Env.PyDict_SetItem(m, b, gs, aH)
	a = m.M
	gt = mo
bN:
	gu = 0
	if gt < gu {
		k = ax
		l = f
		n = e
		o = b
		p = gu
		q = aH
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto ax
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	dm = 0
	bJ = 38
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[93])))
	aI = Fn10657(m, mr)
	a = m.M
	if aI == dm {
		b1 = bJ
		b2 = f
		b3 = e
		b4 = b
		b5 = dm
		goto l
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		az = bJ
		aA = dm
		aB = aI
		goto g
	}
	gx = 0
	gy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[117])))
	mt = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[104])))
	mu = m.Env.PyDict_SetItem(m, T, ms, mt)
	a = m.M
	if mu < gx {
		cH = gx
		goto o
	}
	gz = 0
	gA = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[118])))
	mw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[95])))
	mx = m.Env.PyDict_SetItem(m, T, mv, mw)
	a = m.M
	if mx < gz {
		cH = gz
		goto o
	}
	dn = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[98])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[130])))
	mA = m.Env.PyDict_SetItem(m, T, my, mz)
	a = m.M
	if mA < dn {
		cH = dn
		goto o
	}
	bK = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
	mC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	mD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[76])))
	mE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[131])))
	aJ = Fn10662(m, bK+853136, mB, mC, mD, mE)
	a = m.M
	if aJ == 0 {
		cH = dn
		goto o
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = T
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL + 1
	if bL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn10658(m, aI, c+52, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gC {
		goto ay
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gD
	if gD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gE {
		goto az
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF
	if gF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if aK == 0 {
		al = bJ
		goto e
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G23
	mI = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[129])))
	if mG != mH {
		goto bO
	}
	mJ = m.Env.PyDict_SetItem(m, b, gG, aK)
	a = m.M
	gH = mJ
bP:
	gI = 0
	if gH < gI {
		k = bJ
		l = f
		n = e
		o = b
		p = gI
		q = aK
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	bM = 44
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		al = bM
		goto e
	}
	do = 0
	gL = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[98])))
	mM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[132])))
	mN = m.Env.PyDict_SetItem(m, ac, mL, mM)
	a = m.M
	if mN < do {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	bN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[133])))
	mP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[97])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[76])))
	mR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[134])))
	aL = Fn10662(m, bN+853152, mO, mP, mQ, mR)
	a = m.M
	if aL == 0 {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn10658(m, mU, c+52, -2147483647)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	if aM == 0 {
		b1 = bM
		b2 = f
		b3 = e
		b4 = b
		b5 = gM
		goto l
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G23
	mX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[136])))
	if mV != mW {
		goto bQ
	}
	mY = m.Env.PyDict_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mY
bR:
	gR = 0
	if gQ < gR {
		k = bM
		l = f
		n = e
		o = b
		p = gR
		q = aM
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto aC
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[96])))
	aN = Fn10663(m, f, m1, e, b)
	a = m.M
	if aN != 0 {
		goto bS
	}
	dp = 0
	t = 15
	u = f
	v = dp
	w = e
	x = b
	y = dp
	z = dp
	goto c
bJ:
	l3 = m.Env.PyObject_SetItem(m, b, gc, aG)
	a = m.M
	gd = l3
	goto bK
bM:
	mp = m.Env.PyObject_SetItem(m, b, gs, aH)
	a = m.M
	gt = mp
	goto bN
bO:
	mK = m.Env.PyObject_SetItem(m, b, gG, aK)
	a = m.M
	gH = mK
	goto bP
bQ:
	mZ = m.Env.PyObject_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mZ
	goto bR
bS:
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	gU = 0
	gV = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[76])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[96])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, aN)
	a = m.M
	if m5 < gU {
		ir = gU
		is = aN
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gW {
		goto aD
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gX
	if gX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	gY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gY {
		goto aE
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	if gZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aE:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto aG
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	if g3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[91])))
	a7 = Fn10657(m, m7)
	a = m.M
	if a7 == 0 {
		i = 1
		j = 51
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	s = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if s == 0 {
		cz = 0
		F = 51
		G = a7
		H = cz
		I = cz
		J = cz
		K = cz
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g4 {
		goto aH
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g5
	if g5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g6 + 1
bT:
	cA = 51
	g = Fn10659(m, s)
	a = m.M
	if g == 0 {
		a8 = 0
		am = cA
		V = s
		an = a8
		ao = s
		ap = a8
		aq = a8
		ar = a8
		as = a8
		at = a8
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto aI
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	g9 = 0
	h = Fn10660(m, g)
	a = m.M
	if h == 0 {
		dq = 0
		it = cA
		iu = s
		iv = dq
		iw = g
		ix = g9
		iy = dq
		iz = dq
		goto br
	}
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[137])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[97])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[138])))
	d = Fn10661(m, h, g, ha, ha, m8, m9)
	a = m.M
	if d == 0 {
		b1 = cA
		b2 = s
		b3 = h
		b4 = g
		b5 = g9
		goto l
	}
	if g == s {
		goto bU
	}
	hb = 0
	na = m.G1
	nb = m.Env.PyDict_SetItemString(m, d, na+79663, s)
	a = m.M
	if nb < hb {
		k = cA
		l = s
		n = h
		o = g
		p = hb
		q = d
		goto b
	}
bU:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto aJ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		he = 0
		F = 56
		G = h
		H = g
		I = d
		J = he
		K = he
		goto d
	}
	hf = 0
	ds = 56
	hg = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[139])))
	nd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[140])))
	ne = m.Env.PyDict_SetItem(m, O, nc, nd)
	a = m.M
	if ne < hf {
		k = ds
		l = O
		n = h
		o = g
		p = hf
		q = d
		goto b
	}
	dt = 0
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[98])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[137])))
	nh = m.Env.PyDict_SetItem(m, O, nf, ng)
	a = m.M
	if nh < dt {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	bP = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[141])))
	nj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	nk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	nl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[142])))
	ad = Fn10662(m, bP+853168, ni, nj, nk, nl)
	a = m.M
	if ad == 0 {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	nn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G23
	np = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[143])))
	if nn != no {
		goto bV
	}
	nq = m.Env.PyDict_SetItem(m, d, hi, ad)
	a = m.M
	hj = nq
bW:
	hk = 0
	if hk <= hj {
		goto bX
	}
	cD = 56
	cE = ad
	cF = hk
J:
	ii = 0
	be = cD
	bf = cE
	bg = h
	bh = g
	bi = ii
	bj = d
	bk = cF
	bl = ii
	goto s
bV:
	nr = m.Env.PyObject_SetItem(m, d, hi, ad)
	a = m.M
	hj = nr
	goto bW
p:
	ij = 0
	F = cG
	G = h
	H = g
	I = d
	J = ij
	K = ij
	goto d
bX:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		goto aK
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	cB = 60
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		cG = cB
		goto p
	}
	hn = 0
	ho = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[139])))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[140])))
	nu = m.Env.PyDict_SetItem(m, P, ns, nt)
	a = m.M
	if nu < hn {
		cD = cB
		cE = P
		cF = hn
		goto J
	}
	du = 0
	hp = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[98])))
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[137])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < du {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	bR = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[144])))
	nz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	nA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[76])))
	nB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[145])))
	ae = Fn10662(m, bR+853184, ny, nz, nA, nB)
	a = m.M
	if ae == 0 {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nE = m.G23
	nF = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[146])))
	if nD != nE {
		goto bY
	}
	nG = m.Env.PyDict_SetItem(m, d, hq, ae)
	a = m.M
	hr = nG
bZ:
	hs = 0
	if hs <= hr {
		goto b0
	}
	k = 60
	l = ae
	n = h
	o = g
	p = hs
	q = d
	goto b
bY:
	nH = m.Env.PyObject_SetItem(m, d, hq, ae)
	a = m.M
	hr = nH
	goto bZ
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ht {
		goto aL
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hu
	if hu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	cC = 64
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		cG = cC
		goto p
	}
	dv = 0
	hv = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[98])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[137])))
	nK = m.Env.PyDict_SetItem(m, af, nI, nJ)
	a = m.M
	if nK < dv {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	bT = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[147])))
	nM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[97])))
	nN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76])))
	nO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[148])))
	aO = Fn10662(m, bT+853200, nL, nM, nN, nO)
	a = m.M
	if aO == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = af
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	if bU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hw
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = Fn10658(m, nR, c+52, -2147483647)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aM:
	if aP == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = hw
		K = 0
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nT = m.G23
	nU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[149])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, d, hz, aP)
	a = m.M
	hA = nV
b2:
	hB = 0
	if hB <= hA {
		goto b3
	}
	k = 64
	l = aP
	n = h
	o = g
	p = hB
	q = d
	goto b
b1:
	nW = m.Env.PyObject_SetItem(m, d, hz, aP)
	a = m.M
	hA = nW
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hC {
		goto aN
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hE = 0
		F = 67
		G = h
		H = g
		I = d
		J = hE
		K = hE
		goto d
	}
	dw = 0
	hF = 67
	hG = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[98])))
	nY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[104])))
	nZ = m.Env.PyDict_SetItem(m, ag, nX, nY)
	a = m.M
	if nZ < dw {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	bV = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[150])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[97])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[76])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[151])))
	U = Fn10662(m, bV+853216, n0, n1, n2, n3)
	a = m.M
	if U == 0 {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	n5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = dx
	hH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = ag
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
	if bW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n7 = m.G23
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[152])))
	if n6 != n7 {
		goto b5
	}
	n9 = m.Env.PyDict_SetItem(m, d, hI, U)
	a = m.M
	hJ = n9
b6:
	hK = 0
	if hK <= hJ {
		goto b7
	}
	F = 67
	G = h
	H = g
	I = d
	J = hK
	K = U
	goto d
b5:
	oa = m.Env.PyObject_SetItem(m, d, hI, U)
	a = m.M
	hJ = oa
	goto b6
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	dy = 69
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cG = dy
		goto p
	}
	dz = 0
	hN = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[98])))
	oc = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[153])))
	od = m.Env.PyDict_SetItem(m, ah, ob, oc)
	a = m.M
	if od < dz {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	bX = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[154])))
	of = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[97])))
	og = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	oh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[155])))
	ai = Fn10662(m, bX+853232, oe, of, og, oh)
	a = m.M
	if ai == 0 {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY + 1
	if bY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G23
	ol = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[156])))
	if oj != ok {
		goto b8
	}
	om = m.Env.PyDict_SetItem(m, d, hO, ai)
	a = m.M
	hP = om
b9:
	hQ = 0
	if hQ <= hP {
		goto ca
	}
	k = 69
	l = ai
	n = h
	o = g
	p = hQ
	q = d
	goto b
b8:
	on = m.Env.PyObject_SetItem(m, d, hO, ai)
	a = m.M
	hP = on
	goto b9
ca:
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		hT = 0
		F = 71
		G = h
		H = g
		I = d
		J = hT
		K = hT
		goto d
	}
	dA = 0
	hU = 71
	hV = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[98])))
	op = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[105])))
	oq = m.Env.PyDict_SetItem(m, aj, oo, op)
	a = m.M
	if oq < dA {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	bZ = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[157])))
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[76])))
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[158])))
	ak = Fn10662(m, bZ+853248, or, os, ot, ou)
	a = m.M
	if ak == 0 {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aj
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0 + 1
	if b0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ox = m.G23
	oy = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[159])))
	if ow != ox {
		goto cb
	}
	oz = m.Env.PyDict_SetItem(m, d, hW, ak)
	a = m.M
	hX = oz
cc:
	hY = 0
	if hY <= hX {
		goto cd
	}
	F = 71
	G = h
	H = g
	I = d
	J = hY
	K = ak
	goto d
cb:
	oA = m.Env.PyObject_SetItem(m, d, hW, ak)
	a = m.M
	hX = oA
	goto cc
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	h1 = 51
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[137])))
	aQ = Fn10663(m, h, oC, g, d)
	a = m.M
	if aQ == 0 {
		cG = h1
		goto p
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h2 = 0
	h3 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[76])))
	oF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[137])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, aQ)
	a = m.M
	if !(h2 <= oG) {
		h4 = 0
		be = h1
		bf = h4
		bg = h
		bh = g
		bi = h2
		bj = d
		bk = h4
		bl = aQ
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto h
	}
	id = 0
	ie = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[76])))
	oI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[160])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, a9)
	a = m.M
	if !(id <= oJ) {
		dB = 0
		cJ = 1
		cK = dB
		cL = a9
		cM = dB
		cN = id
		cO = dB
		goto bs
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ig {
		goto f
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ih
	if ih != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
aZ:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR != 0 {
		goto f
	}
	oS = m.G1
	oT = m.G3
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	m.Env.PyErr_SetString(m, oU, oS+71457)
	a = m.M
	goto f
a1:
	i0 = 0
	goto a2
}
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kD, b, ck, kE, cl, cm, dw, cn, dx, co, dy, cp, dz, kF, kG, dA int32
	var kH, dB, kI, dC, cq, dD, kJ, dE, kK, dF, cr, dG, kL, dH, kM, dI int32
	var cs, kN, bw, kO, kP, kQ, bx, dJ, dK, ar, by, dL, dM, bz, dN, dO int32
	var dP, bA, dQ, ct, cu, cv, cw, dR, kR, dS, kS, dT, cx, kT, dU, kU int32
	var dV, cy, kV, dW, kW, dX, B, V, bB, dY, C, kX, cz, kY, a0, dZ int32
	var as, kZ, d0, d1, d2, k0, k1, k2, bC, d3, d4, bD, d5, d6, bE, d7 int32
	var d8, d9, ea, k3, k4, k5, eb, L, k6, k7, cA, cB, ec, ed, ee, ef int32
	var a1, at, eg, eh, ei, i, ej, ek, el, em, k8, k9, la, cC, lb, en int32
	var eo, ep, eq, lc, a2, ld, le, lf, lg, er, es, et, eu, cD, ev, ew int32
	var cE, ex, ey, ez, eA, lh, N, eB, eC, eD, eE, li, lj, lk, ll, d int32
	var eF, eG, eH, lm, eI, eJ, ln, lo, lp, lq, eK, lr, eL, cF, cG, ls int32
	var lt, bF, lu, lv, a3, au, eM, eN, eO, lw, cH, lx, a4, eP, eQ, ly int32
	var lz, lA, eR, G, lB, lC, lD, eS, lE, lF, cI, cJ, D, cK, lG, eT int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, bG, eU, z, eV, cL int32
	var a5, a6, a7, bH, lS, eW, eX, eY, eZ, cM, lT, A, Y, e0, e1, lU int32
	var bI, bJ, cN, O, cO, e2, lV, e3, e4, cP, lW, a8, cQ, e5, lX, e6 int32
	var e7, lY, e8, bK, bL, cR, e9, lZ, fa, fb, l4, fc, l5, l6, l7, fd int32
	var fe, ff, fg, av, fh, fi, fj, fk, l8, l9, cS, cT, fl, fm, fn, fo int32
	var aw, Z, fp, fq, ma, mb, aa, fr, ab, fs, ft, fu, fv, fw, fx, fy int32
	var fz, cU, fA, fB, fC, fD, a9, fE, fF, fG, fH, bM, mc, md, ax, ba int32
	var me, mf, w, bb, fI, fJ, fK, fL, mg, mh, mi, mj, fM, fN, fO, cV int32
	var mk, fP, fQ, fR, ml, bc, mm, mn, mo, mp, fS, fT, fU, fV, cW, fW int32
	var fX, cX, fY, fZ, f0, f1, mq, P, f2, f3, f4, f5, mr, ms, mt, mu int32
	var j, f6, f7, f8, mv, mw, H, mx, my, mz, mA, f9, ga, gb, gc, gd int32
	var mB, bd, mC, mD, mE, mF, ge, gf, gg, cY, gh, gi, cZ, gj, gk, c0 int32
	var gl, gm, gn, gp, mG, Q, gq, gr, gs, gt, mH, mI, mJ, mK, v, gu int32
	var gv, gw, mL, mM, I, mN, mO, mP, mQ, gx, gy, gz, gA, gB, mR, be int32
	var mS, mT, mU, mV, gC, gD, gE, gF, gG, gH, c1, gI, gJ, c2, gK, gL int32
	var gM, gN, mW, R, gO, gP, gQ, gR, mX, mY, mZ, m0, k, gS, gT, m1 int32
	var m2, m3, m4, gU, gV, gW, m5, m6, m7, m8, gX, gY, m9, gZ, g0, g1 int32
	var c3, g2, y, na, g3, nb, g4, nc, nd, ne, bf, c4, g5, g6, nf, g7 int32
	var ng, nh, ni, nj, nk, g8, nl, g9, nm, bg, ha, hb, nn, hc, bN, hd int32
	var he, hf, hg, hh, no, np, nq, nr, ns, nt, nu, hi, hj, hk, S, nv int32
	var nw, nx, ny, hl, hm, hn, nz, bh, nA, nB, nC, nD, ho, hp, hq, hr int32
	var c5, hs, ht, c6, hu, hv, hw, hx, nE, ac, hy, ay, hz, hA, hB, bO int32
	var hC, hD, hE, hF, hG, hH, nF, bi, nG, nH, nI, nJ, hI, hJ, hK, hL int32
	var c7, hM, hN, c8, hO, hP, hQ, hR, nK, ad, hS, az, hT, hU, hV, bP int32
	var hW, hX, hY, hZ, bQ, h0, h1, h2, h3, h4, h5, f, c, g, h, nL int32
	var nM, J, nN, nO, nP, nQ, h6, h7, h8, h9, ia, nR, bj, nS, nT, nU int32
	var nV, ib, ic, id, ie, ig, c9, ih, ii, da, ij, ik, il, im, nW, T int32
	var in, io, ip, iq, nX, nY, nZ, n0, e, ir, is, it, n1, n2, K, n3 int32
	var n4, n5, n6, iu, iv, iw, ix, n7, bk, n8, n9, oa, ob, iy, iz, iA int32
	var iB, db, iC, iD, dc, iE, iF, iG, iH, oc, U, iI, iJ, iK, iL, od int32
	var oe, of, og, u, iM, iN, oh, iO, iP, oi, oj, ok, ol, iQ, dd, om int32
	var on, aA, oo, op, bR, iR, iS, iT, iU, oq, iV, iW, or, os, ot, ou int32
	var ov, iX, de, bS, iY, iZ, ow, i0, i1, ox, oy, oz, oA, oB, i2, df int32
	var bT, i3, i4, oC, oD, i5, i6, i7, oE, oF, bU, i8, i9, ja, jb, oG int32
	var oH, jc, jd, je, oI, oJ, bV, jf, jg, jh, ji, bW, jj, jk, aB, x int32
	var oK, jl, oL, jm, oM, oN, E, oO, jn, oP, jo, dg, oQ, oR, dh, jp int32
	var oS, oT, oU, oV, di, jq, W, jr, js, oW, jt, oX, ju, oY, oZ, F int32
	var jv, jw, o0, jx, o1, jy, dj, o2, o3, dk, jz, o4, o5, o6, o7, dl int32
	var jA, bX, jB, jC, jD, jE, jF, jG, aC, aD, aE, jH, jI, dm, dn, do int32
	var dp, dq, dr, aF, aG, aH, aI, aJ, aK, aL, jJ, ds, dt, du, dv, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, bY, bZ, b0, b1, b2, b3, b4, b5, aM int32
	var jS, jT, jU, b6, aN, aO, aP, aQ, aR, aS, aT, aU, jV, jW, bl, bm int32
	var bn, bo, bp, bq, br, ae, af, ag, ah, aV, aW, b7, b8, b9, ca, cb int32
	var cc, ai, cd, ce, cf, jX, jY, jZ, j0, j1, bs, j2, j3, j4, j5, bt int32
	var j6, j7, j8, j9, ka, kb, aX, aY, bu, kc, aZ, l, n, o, p, q int32
	var r, s, t, kd, aj, ak, al, am, an, ao, ap, aq, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, X, cg, ku, kv int32
	var ch, kw, kx, ci, ky, kz, cj, kA, kB, bv int32
	var kC, o8, o9 int64
	var pa, pb, pc, pd float64
	_, _, _, _ = kQ, kZ, k2, ns
	kD = m.G0
	b = kD - 128
	m.G0 = b
	kC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kC
	ck = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kE
	o8 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o9
	if l3 == 0 {
		goto Y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cl < 0 {
		goto s
	}
	if cl == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto b2
	default:
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 4760
	kZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b4
	}
	d0 = as + 7019
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d0
	if l2 < 1 {
		goto b6
	}
	d1 = 4
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d1
	if l2 < 1 {
		goto b8
	}
	d2 = as + 26280
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	k0 = m.G26
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_Format(m, k1, as+98397, b)
	a = m.M
k:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bC == 0 {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d3 {
		goto t
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = d4
	if d4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD == 0 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d5 {
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = d6
	if d6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bE == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	d9 = m.G1
	Fn11639(m, d9+4753, 255, d9+3007)
	a = m.M
	bv = 0
l:
	m.G0 = b + 128
	return bv
f:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg == 0 {
		goto w
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ku {
		goto w
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kv
	if kv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ch == 0 {
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kw {
		goto x
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kx
	if kx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ci == 0 {
		goto y
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ky {
		goto y
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kz
	if kz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
y:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cj == 0 {
		bv = X
		goto l
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kA {
		bv = X
		goto l
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kB
	if kB != 0 {
		bv = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bv = X
	goto l
m:
	ke = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ke {
		goto ad
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	if ak == 0 {
		goto z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kg {
		goto z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kh
	if kh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if an == 0 {
		goto A
	}
	ki = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ki {
		goto A
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kj
	if kj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto B
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kl
	if kl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	km = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < km {
		goto C
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kn
	if kn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kq {
		goto E
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kr
	if kr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if ao == 0 {
		X = aj
		goto f
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ks {
		X = aj
		goto f
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kt
	if kt != 0 {
		X = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	X = aj
	goto f
a:
	kd = m.G1
	Fn11639(m, kd+4753, r, kd+3007)
	a = m.M
	aj = 0
	ak = l
	al = n
	am = o
	an = p
	ao = q
	ap = s
	aq = t
	goto m
ae:
	aZ = 0
	l = aZ
	n = aZ
	o = aZ
	p = aZ
	q = kc
	r = 261
	s = aZ
	t = aZ
	goto a
af:
	if eq == 0 {
		goto ag
	}
	lc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[166])))
	ld = m.G33
	if a2 == ld {
		goto ah
	}
	le = m.G34
	if a2 == le {
		goto ah
	}
	lf = m.G5
	if a2 != lf {
		goto ca
	}
ah:
	lg = m.G33
	et = base.B2i32(a2 == lg)
cb:
	if et == 0 {
		goto ag
	}
	eu = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[166])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= ev {
		N = cD
		goto ai
	}
	ey = ev
	ez = cD
	eA = eu + 997352
cc:
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	lh = *(*int32)(unsafe.Add(a, uint32(eA)))
	N = lh
ai:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+52))
	eD = *(*int32)(unsafe.Add(a, uint32(eB)+56))
	if eD == 0 {
		goto aj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if eE == 0 {
		goto aj
	}
	li = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	d = li
ak:
	if d != 0 {
		goto cd
	}
	eF = 0
	fD = eF
	a9 = N
	fE = eF
	fF = 261
ce:
	if a9 == 0 {
		goto F
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fG {
		goto F
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fH
	if fH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
F:
	bM = 0
	bY = fD
	bZ = fE
	b0 = bM
	b1 = bM
	b2 = 0
	b3 = fF
	b4 = bM
	b5 = bM
al:
	aM = 0
	if bY == aM {
		j1 = aM
		bs = bZ
		j2 = b0
		j3 = b1
		j4 = b2
		j5 = b3
		bt = aM
		j6 = b4
		j7 = b5
		goto cf
	}
	aW = bY
	b7 = bZ
	b8 = b0
	b9 = b1
	ca = b2
	cb = aM
	cc = b3
	ai = aM
	cd = aM
	ce = b4
	cf = b5
G:
	jX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jX {
		goto am
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jY
	if jY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	if ai == 0 {
		goto H
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto H
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	j1 = cb
	bs = b7
	j2 = b8
	j3 = b9
	j4 = ca
	j5 = cc
	bt = cd
	j6 = ce
	j7 = cf
cf:
	if bs == 0 {
		goto I
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < j8 {
		goto I
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j9
	if j9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	if bt == 0 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
J:
	l = d
	n = j2
	o = j3
	p = j4
	q = j1
	r = j5
	s = j6
	t = j7
	goto a
K:
	ep = m.G1
	Fn11639(m, ep+4753, 258, ep+3007)
	a = m.M
	X = 0
	goto f
L:
	k6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	k7 = m.G32
	if k6 == k7 {
		goto cg
	}
	a1 = L
	at = 0
	eg = -2147483648
	eh = b + 84
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	i = Fn11643(m, a1, eh, eg)
	a = m.M
	if at == ei {
		goto M
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ej {
		goto M
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ek
	if ek != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	el = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if i == 0 {
		goto K
	}
	k8 = m.G5
	k9 = m.G34
	la = m.G33
	cC = base.B2i32(B == la) | (base.B2i32(B == k9) | base.B2i32(B == k8))
	if cC != 1 {
		goto ci
	}
	lb = m.G33
	eq = base.B2i32(B == lb)
	goto af
cj:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ck
	}
	k3 = m.G8
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, ea, k4)
	a = m.M
	if k5 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eb = Fn11659(m, cz)
	a = m.M
	if eb == 0 {
		goto K
	}
	L = eb
	goto L
n:
	dY = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[164])))
	cz = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[165])))
	kY = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kX, cz, kY)
	a = m.M
	if a0 == 0 {
		goto cj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dZ {
		L = a0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ + 1
	L = a0
	goto L
Y:
	ar = 0
	switch l2 + -1 {
	case 0:
		ct = ar
		cu = ar
		cv = ar
		goto ao
	case 1:
		dO = ar
		dP = ar
		goto ap
	case 2:
		dM = ar
		goto aq
	case 3:
		goto cl
	default:
		goto b3
	}
s:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto k
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto k
Z:
	kF = m.G1
	kG = Fn11735(m, l3, l1+l2<<2, b+80, b+112, l2, cl, kF+4760)
	a = m.M
	if kG < 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dA != 0 {
		cq = dA
		goto cm
	}
	kH = m.G33
	dB = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < dB {
		goto cn
	}
	kI = m.G33
	*(*int32)(unsafe.Add(a, uint32(kI))) = dB + 1
cn:
	dC = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	cq = dC
cm:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dD != 0 {
		cr = dD
		goto co
	}
	kJ = m.G34
	dE = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < dE {
		goto cp
	}
	kK = m.G34
	*(*int32)(unsafe.Add(a, uint32(kK))) = dE + 1
cp:
	dF = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	cr = dF
co:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dG != 0 {
		cs = dG
		goto cq
	}
	kL = m.G34
	dH = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < dH {
		goto cr
	}
	kM = m.G34
	*(*int32)(unsafe.Add(a, uint32(kM))) = dH + 1
cr:
	dI = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	cs = dI
cq:
	if l2 != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kN != 0 {
		B = cs
		V = cq
		bB = cr
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw + 4760
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw + 99017
	kO = m.G26
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, bw+98397, b+48)
	a = m.M
	goto s
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dz + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	goto Z
ab:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dy + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	goto aa
ac:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dx {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dx + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	goto ab
b2:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	goto ac
ao:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dR + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	if cu != 0 {
		cx = cu
		goto cx
	}
	kR = m.G33
	dS = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < dS {
		goto cy
	}
	kS = m.G33
	*(*int32)(unsafe.Add(a, uint32(kS))) = dS + 1
cy:
	dT = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	cx = dT
cx:
	if cv != 0 {
		cy = cv
		goto cz
	}
	kT = m.G34
	dU = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < dU {
		goto cA
	}
	kU = m.G34
	*(*int32)(unsafe.Add(a, uint32(kU))) = dU + 1
cA:
	dV = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	cy = dV
cz:
	if ct != 0 {
		B = ct
		V = cx
		bB = cy
		goto n
	}
	kV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < dW {
		goto cB
	}
	kW = m.G34
	*(*int32)(unsafe.Add(a, uint32(kW))) = dW + 1
cB:
	dX = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	B = dX
	V = cx
	bB = cy
	goto n
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	ct = dP
	cu = bA
	cv = dO
	goto ao
aq:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dN {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	dO = bz
	dP = dM
	goto ap
cl:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dL {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dL + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = by
	dM = by
	goto aq
b4:
	d0 = as + 7679
	goto b5
b6:
	d1 = 1
	goto b7
b8:
	d2 = as + 99017
	goto b9
cg:
	cA = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ec {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ec + 1
cF:
	ed = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ed {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ed + 1
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	a1 = cA
	at = cB
	eg = 1
	eh = b + 80
	goto ch
ci:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if en <= eo {
		eq = eo
		goto af
	}
	kc = en
	goto ae
ag:
	ew = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[167])))
	ex = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ex {
		N = cE
		goto ai
	}
	ey = ex
	ez = cE
	eA = ew + 996960
	goto cc
ca:
	er = 0
	es = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if es < er {
		kc = er
		goto ae
	}
	et = es
	goto cb
aj:
	if eC == 0 {
		goto cH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	if lj != 0 {
		lk = Fn11765(m, i, N)
		a = m.M
		d = lk
		goto ak
	}
cH:
	ll = Fn11766(m, i, N)
	a = m.M
	d = ll
	goto ak
d:
	bu = 0
	l = d
	n = bu
	o = bu
	p = bu
	q = aX
	r = aY
	s = bu
	t = bu
	goto a
as:
	aX = 0
	aY = 266
	goto d
c:
	aV = 0
	aW = G
	b7 = ae
	b8 = aV
	b9 = aV
	ca = aV
	cb = aV
	cc = af
	ai = ag
	cd = ah
	ce = aV
	cf = aV
	goto G
g:
	l = d
	n = bl
	o = bm
	p = bn
	q = bo
	r = bp
	s = bq
	t = br
	goto a
o:
	jV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jV {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jW
	if jW != 0 {
		bl = aO
		bm = aP
		bn = aQ
		bo = aR
		bp = aS
		bq = aT
		br = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bl = aO
	bm = aP
	bn = aQ
	bo = aR
	bp = aS
	bq = aT
	br = aU
	goto g
at:
	b6 = 0
	l = d
	n = b6
	o = b6
	p = w
	q = jT
	r = jU
	s = b6
	t = b6
	goto a
au:
	jT = jS
	jU = 271
	goto at
cI:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[168])))
	ax = m.Env.PyNumber_Add(m, md, ab)
	a = m.M
	if ax != 0 {
		goto cJ
	}
	ba = 0
	l = d
	n = ba
	o = ba
	p = ab
	q = ba
	r = 268
	s = ba
	t = ba
	goto a
cd:
	eG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	lm = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[169])))
	if d == eI {
		goto cK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ln = m.G11
	if eJ != ln {
		goto cL
	}
	lo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lo&-6 != 8 {
		goto aw
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cF = base.B2i32(lp == 127)
ax:
	if cF == 0 {
		goto aw
	}
cK:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cG
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lt
	bF = 263
	lu = m.G39
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	a3 = Fn11643(m, lv, b+84, -2147483647)
	a = m.M
	if a3 == cG {
		aX = cG
		aY = bF
		goto d
	}
	au = 0
	Fn11684(m, a3, au, au, au)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		aX = au
		aY = bF
		goto d
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		aX = au
		aY = bF
		goto d
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aX = au
	aY = bF
	goto d
aw:
	eO = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[164])))
	cH = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[171])))
	lx = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cH, lx)
	a = m.M
	if a4 == 0 {
		goto cM
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eP {
		G = a4
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP + 1
	G = a4
ay:
	lB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lC = m.G11
	if lB != lC {
		goto cN
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if lD&2 != 0 {
		goto cO
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		D = C
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eS + 1
	D = C
az:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lG = m.G15
	if cK != lG {
		goto cP
	}
	eT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eT {
		z = d
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eT + 1
	z = d
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[172])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[173])))
	a7 = 266
	bH = 0
	lS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eW = 2
	eX = lS + eW
	eY = eV<<25>>31 + int32(uint32(eV)>>(uint(eW)%32))&7
	eZ = 4
	if eY < eZ {
		goto cQ
	}
	cM = eZ
cR:
	lT = *(*int32)(unsafe.Add(a, uint32(cL+659840+cM<<2)))
	A = m.Env.PyUnicode_New(m, eX, lT)
	a = m.M
	if A == 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	Y = cM >> 1
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if e0&32 == 0 {
		goto cS
	}
	if e0&64 != 0 {
		goto cT
	}
	e1 = 28
cU:
	bI = A + e1
cV:
	bJ = int32(base.Ui32(int32(2147483647)) >> (uint(Y) % 32))
	if bJ < eX {
		goto p
	}
	cN = int32(1) << (uint(Y) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if O == 0 {
		goto N
	}
	if bJ < O {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if cO&32 == 0 {
		goto cW
	}
	if cO&64 != 0 {
		goto cX
	}
	e2 = 28
cY:
	e3 = a6 + e2
cZ:
	if int32(uint32(cO)>>2)&7 != cN {
		goto c0
	}
	e4 = O << (uint(Y) % 32)
	if e4 == 0 {
		goto N
	}
	base.MemoryCopy(m, bI, e3, e4)
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a8 == 0 {
		bK = O
		goto aB
	}
	if bJ-a8 < O {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cQ&32 == 0 {
		goto c1
	}
	if cQ&64 != 0 {
		goto c2
	}
	e5 = 28
c3:
	e6 = z + e5
c4:
	if int32(uint32(cQ)>>2)&7 == cN {
		goto c5
	}
	e7 = 0
	lY = m.Env.PyUnicode_CopyCharacters(m, A, O, z, e7, a8)
	a = m.M
	if e7 <= lY {
		goto O
	}
P:
	fd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fd {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fe
	if fe != 0 {
		ae = z
		af = a7
		ag = D
		ah = bH
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = z
	af = a7
	ag = D
	ah = bH
	goto c
cL:
	lq = m.G12
	if eJ == lq {
		pa = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cF = base.F64_eq(pa, float64(127))
		goto ax
	}
	eK = 0
	lr = m.Env.PyObject_RichCompare(m, d, eI, int32(2))
	a = m.M
	eL = Fn11752(m, lr)
	a = m.M
	if eK <= eL {
		cF = eL
		goto ax
	}
	aX = eK
	aY = 262
	goto d
cM:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto c6
	}
	ly = m.G8
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, eQ, lz)
	a = m.M
	if lA == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	eR = Fn11659(m, cH)
	a = m.M
	if eR == 0 {
		goto as
	}
	G = eR
	goto ay
aC:
	if cI != 0 {
		D = cI
		goto az
	}
	cJ = 0
	ae = cJ
	af = 266
	ag = cJ
	ah = cJ
	goto c
cN:
	lF = m.Env.PyNumber_Absolute(m, C)
	a = m.M
	cI = lF
	goto aC
cO:
	lE = Fn11780(m, C)
	a = m.M
	cI = lE
	goto aC
cP:
	lH = m.G11
	if cK != lH {
		goto c7
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+44))
	lK = m.T0[lJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bG = lK
aD:
	if bG != 0 {
		z = bG
		goto aA
	}
	eU = 0
	ae = eU
	af = 266
	ag = D
	ah = eU
	goto c
c7:
	lL = m.G12
	if cK == lL {
		lM = m.G12
		lN = *(*int32)(unsafe.Add(a, uint32(lM)+44))
		lO = m.T0[lN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bG = lO
		goto aD
	}
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[174])))
	lR = m.Env.PyObject_Format(m, d, lQ)
	a = m.M
	bG = lR
	goto aD
cQ:
	cM = eY
	goto cR
cS:
	lU = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bI = lU
	goto cV
cT:
	e1 = 20
	goto cU
q:
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ff {
		goto aE
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	av = m.Env.PyObject_Format(m, D, A)
	a = m.M
	if av != 0 {
		goto c8
	}
	ae = 0
	af = a7
	ag = D
	ah = A
	goto c
p:
	l5 = m.G1
	l6 = m.G35
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	m.Env.PyErr_SetString(m, l7, l5+51833)
	a = m.M
	goto P
cW:
	lV = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	e3 = lV
	goto cZ
cX:
	e2 = 20
	goto cY
c0:
	cP = 0
	lW = m.Env.PyUnicode_CopyCharacters(m, A, cP, a6, cP, O)
	a = m.M
	if lW < cP {
		goto P
	}
	goto N
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if bL == 0 {
		goto q
	}
	if bJ-bL < bK {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if cR&32 == 0 {
		goto c9
	}
	if cR&64 != 0 {
		goto da
	}
	e9 = 28
db:
	fa = a5 + e9
dc:
	if int32(uint32(cR)>>2)&7 == cN {
		goto dd
	}
	fb = 0
	l4 = m.Env.PyUnicode_CopyCharacters(m, A, bK, a5, fb, bL)
	a = m.M
	if l4 < fb {
		goto P
	}
	goto q
c1:
	lX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	e6 = lX
	goto c4
c2:
	e5 = 20
	goto c3
O:
	bK = a8 + O
	goto aB
c5:
	e8 = a8 << (uint(Y) % 32)
	if e8 == 0 {
		goto O
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(O<<(uint(Y)%32))), e6, e8)
	goto O
c9:
	lZ = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fa = lZ
	goto dc
da:
	e9 = 20
	goto db
dd:
	fc = bL << (uint(Y) % 32)
	if fc == 0 {
		goto q
	}
	base.MemoryCopy(m, int32(int64(bI)+int64(bK<<(uint(Y)%32))), fa, fc)
	goto q
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aF:
	fj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fj {
		goto aG
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fk
	if fk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l9 = m.G32
	if l8 == l9 {
		goto de
	}
	aw = G
	Z = 0
	fp = -2147483646
	fq = b + 80 | 4
df:
	ma = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	mb = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[175])))
	if aa == 0 {
		fA = aw
		fB = Z
		fC = av
		goto dg
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fr + 1
dh:
	ab = m.Env.PyObject_Vectorcall(m, aw, fq, fp, aa)
	a = m.M
	if Z == 0 {
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto Q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ft
	if ft != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aH
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	if ab != 0 {
		goto cI
	}
	cU = 0
	fA = cU
	fB = cU
	fC = cU
dg:
	fD = fA
	a9 = fB
	fE = fC
	fF = 266
	goto ce
de:
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fl {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fl + 1
di:
	fm = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fm {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fm + 1
dj:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	aw = cS
	Z = cT
	fp = 3
	fq = b + 80
	goto df
cJ:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[176])))
	w = m.Env.PyNumber_Add(m, ax, mf)
	a = m.M
	if w == 0 {
		bb = 0
		aN = ax
		aO = bb
		aP = bb
		aQ = ab
		aR = bb
		aS = 268
		aT = bb
		aU = bb
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aL
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aM:
	mg = m.G33
	if V == mg {
		goto aN
	}
	mh = m.G34
	if V == mh {
		goto aN
	}
	mi = m.G5
	if V != mi {
		goto dk
	}
aN:
	mj = m.G33
	fO = base.B2i32(V == mj)
dl:
	if fO != 0 {
		goto dm
	}
	cV = 0
	f = cV
	c = w
	g = cV
	h = cV
h:
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[177])))
	J = Fn11781(m, C, nM)
	a = m.M
	if J != 0 {
		goto dn
	}
	id = 0
do:
	l = d
	n = 0
	o = f
	p = c
	q = id
	r = 282
	s = g
	t = h
	goto a
dk:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if fM <= fN {
		fO = fN
		goto dl
	}
	jT = fM
	jU = 270
	goto at
aO:
	bY = jL
	bZ = 0
	b0 = jM
	b1 = jN
	b2 = jO
	b3 = jP
	b4 = jQ
	b5 = jR
	goto al
R:
	jK = 0
	jL = ds
	jM = jK
	jN = dt
	jO = w
	jP = du
	jQ = jK
	jR = dv
	goto aO
i:
	jJ = 0
	if aF != 0 {
		aN = aF
		aO = aG
		aP = aH
		aQ = aI
		aR = jJ
		aS = aJ
		aT = aK
		aU = aL
		goto o
	}
	bl = aG
	bm = aH
	bn = aI
	bo = jJ
	bp = aJ
	bq = aK
	br = aL
	goto g
S:
	aF = dm
	aG = 0
	aH = dn
	aI = do
	aJ = dp
	aK = dq
	aL = dr
	goto i
aP:
	l = d
	n = 0
	o = v
	p = w
	q = jI
	r = 276
	s = k
	t = j
	goto a
dm:
	if cC == 0 {
		goto dp
	}
	mk = m.G33
	fR = base.B2i32(B == mk)
dq:
	if fR == 0 {
		goto aQ
	}
	ml = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[178])))
	mm = m.G33
	if bc == mm {
		goto aR
	}
	mn = m.G34
	if bc == mn {
		goto aR
	}
	mo = m.G5
	if bc != mo {
		goto dr
	}
aR:
	mp = m.G33
	fU = base.B2i32(bc == mp)
ds:
	if fU == 0 {
		goto aQ
	}
	fV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[178])))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741824 <= fW {
		P = cW
		goto aS
	}
	fZ = cW
	f0 = fW
	f1 = fV + 997348
dt:
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0 + 1
	mq = *(*int32)(unsafe.Add(a, uint32(f1)))
	P = mq
aS:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+52))
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+56))
	if f4 == 0 {
		goto aT
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if f5 == 0 {
		goto aT
	}
	mr = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, i, P)
	a = m.M
	j = mr
aU:
	if j != 0 {
		goto du
	}
	f6 = 0
	ds = P
	dt = f6
	du = 271
	dv = f6
	goto R
dp:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fQ < fP {
		jS = fP
		goto au
	}
	fR = fQ
	goto dq
aQ:
	fX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[179])))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		P = cX
		goto aS
	}
	fZ = cX
	f0 = fY
	f1 = fX + 996152
	goto dt
dr:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if fT < fS {
		jS = fS
		goto au
	}
	fU = fT
	goto ds
aT:
	if f3 == 0 {
		goto dv
	}
	ms = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	if ms != 0 {
		mt = Fn11765(m, i, P)
		a = m.M
		j = mt
		goto aU
	}
dv:
	mu = Fn11766(m, i, P)
	a = m.M
	j = mu
	goto aU
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f7 {
		goto aV
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f8
	if f8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[177])))
	H = Fn11781(m, C, mw)
	a = m.M
	if H != 0 {
		goto dw
	}
	gg = 0
dx:
	cY = 0
	l = d
	n = cY
	o = cY
	p = w
	q = gg
	r = 272
	s = cY
	t = j
	goto a
T:
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+52))
	gs = *(*int32)(unsafe.Add(a, uint32(gq)+56))
	if gs == 0 {
		goto aW
	}
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	if gt == 0 {
		goto aW
	}
	mH = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, i, Q)
	a = m.M
	v = mH
aX:
	if v != 0 {
		goto dy
	}
	gu = 0
	dm = Q
	dn = gu
	do = w
	dp = 272
	dq = gu
	dr = j
	goto S
aY:
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	mG = *(*int32)(unsafe.Add(a, uint32(gp)))
	Q = mG
	goto T
aZ:
	gk = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[180])))
	gl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gl {
		Q = c0
		goto T
	}
	gm = gl
	gn = c0
	gp = gk + 998272
	goto aY
a0:
	if gh == 0 {
		goto aZ
	}
	gi = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[181])))
	gj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741824 <= gj {
		Q = cZ
		goto T
	}
	gm = gj
	gn = cZ
	gp = gi + 998044
	goto aY
dw:
	mx = m.G33
	if H == mx {
		goto a1
	}
	my = m.G34
	if H == my {
		goto a1
	}
	mz = m.G5
	if H != mz {
		goto dz
	}
a1:
	mA = m.G33
	gb = base.B2i32(H == mA)
dA:
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gc {
		goto a2
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gd
	if gd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	if gb == 0 {
		goto aZ
	}
	mB = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[181])))
	mC = m.G33
	if bd == mC {
		goto a3
	}
	mD = m.G34
	if bd == mD {
		goto a3
	}
	mE = m.G5
	if bd != mE {
		goto dB
	}
a3:
	mF = m.G33
	gh = base.B2i32(bd == mF)
	goto a0
dz:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if f9 <= ga {
		gb = ga
		goto dA
	}
	ds = H
	dt = f9
	du = 272
	dv = j
	goto R
dB:
	ge = 0
	gf = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if ge <= gf {
		gh = gf
		goto a0
	}
	gg = ge
	goto dx
aW:
	if gr == 0 {
		goto dC
	}
	mI = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	if mI != 0 {
		mJ = Fn11765(m, i, Q)
		a = m.M
		v = mJ
		goto aX
	}
dC:
	mK = Fn11766(m, i, Q)
	a = m.M
	v = mK
	goto aX
dy:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a4:
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[177])))
	I = Fn11781(m, C, mM)
	a = m.M
	if I != 0 {
		goto dD
	}
	gE = 0
dE:
	gF = 0
	l = d
	n = gF
	o = v
	p = w
	q = gE
	r = 273
	s = gF
	t = j
	goto a
U:
	gO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+52))
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+56))
	if gQ == 0 {
		goto a5
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	if gR == 0 {
		goto a5
	}
	mX = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	k = mX
a6:
	if k != 0 {
		goto dF
	}
	ds = R
	dt = v
	du = 273
	dv = j
	goto R
a7:
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM + 1
	mW = *(*int32)(unsafe.Add(a, uint32(gN)))
	R = mW
	goto U
a8:
	gJ = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[182])))
	gK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gK {
		R = c2
		goto U
	}
	gL = c2
	gM = gK
	gN = gJ + 998276
	goto a7
a9:
	if gG == 0 {
		goto a8
	}
	gH = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[183])))
	gI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gI {
		R = c1
		goto U
	}
	gL = c1
	gM = gI
	gN = gH + 998048
	goto a7
dD:
	mN = m.G33
	if I == mN {
		goto ba
	}
	mO = m.G34
	if I == mO {
		goto ba
	}
	mP = m.G5
	if I != mP {
		goto dG
	}
ba:
	mQ = m.G33
	gz = base.B2i32(I == mQ)
dH:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	if gz == 0 {
		goto a8
	}
	mR = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[183])))
	mS = m.G33
	if be == mS {
		goto bc
	}
	mT = m.G34
	if be == mT {
		goto bc
	}
	mU = m.G5
	if be != mU {
		goto dI
	}
bc:
	mV = m.G33
	gG = base.B2i32(be == mV)
	goto a9
dG:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if gx <= gy {
		gz = gy
		goto dH
	}
	dm = I
	dn = v
	do = w
	dp = 273
	dq = gx
	dr = j
	goto S
dI:
	gC = 0
	gD = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	if gC <= gD {
		gG = gD
		goto a9
	}
	gE = gC
	goto dE
a5:
	if gP == 0 {
		goto dJ
	}
	mY = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	if mY != 0 {
		mZ = Fn11765(m, i, R)
		a = m.M
		k = mZ
		goto a6
	}
dJ:
	m0 = Fn11766(m, i, R)
	a = m.M
	k = m0
	goto a6
dF:
	gS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gS {
		goto bd
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gT
	if gT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bd:
	m1 = m.G33
	if v == m1 {
		goto be
	}
	m2 = m.G34
	if v == m2 {
		goto be
	}
	m3 = m.G5
	if v != m3 {
		goto dK
	}
be:
	m4 = m.G33
	gW = base.B2i32(v == m4)
dL:
	if gW == 0 {
		goto dM
	}
	m5 = m.G33
	if k == m5 {
		goto bf
	}
	m6 = m.G34
	if k == m6 {
		goto bf
	}
	m7 = m.G5
	if k != m7 {
		goto dN
	}
bf:
	m8 = m.G33
	hH = base.B2i32(k == m8)
dO:
	if hH == 0 {
		goto bg
	}
	nF = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[184])))
	nG = m.G33
	if bi == nG {
		goto bh
	}
	nH = m.G34
	if bi == nH {
		goto bh
	}
	nI = m.G5
	if bi != nI {
		goto dP
	}
bh:
	nJ = m.G33
	hK = base.B2i32(bi == nJ)
dQ:
	if hK == 0 {
		goto bg
	}
	hL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[184])))
	hM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= hM {
		ad = c7
		goto bi
	}
	hP = hM
	hQ = c7
	hR = hL + 993212
dR:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hP + 1
	nK = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = nK
bi:
	hS = 0
	az = Fn11768(m, j, ad, hS)
	a = m.M
	if az != 0 {
		goto dS
	}
	aF = ad
	aG = hS
	aH = v
	aI = w
	aJ = 276
	aK = k
	aL = j
	goto i
dK:
	gU = 0
	gV = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gU <= gV {
		gW = gV
		goto dL
	}
	l = d
	n = 0
	o = v
	p = w
	q = gU
	r = 275
	s = k
	t = j
	goto a
bj:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = v
	c = h4
	g = k
	h = h5
	goto h
dT:
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h0 {
		goto bk
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h1
	if h1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bk:
	h2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h2 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h3
	if h3 != 0 {
		f = v
		c = bP
		g = k
		h = j
		goto h
	}
	h4 = bP
	h5 = j
	goto bj
bl:
	bQ = 0
	aW = hW
	b7 = hX
	b8 = bQ
	b9 = v
	ca = w
	cb = bQ
	cc = hY
	ai = bQ
	cd = bQ
	ce = k
	cf = hZ
	goto G
dM:
	if cC == 0 {
		goto dU
	}
	m9 = m.G33
	g1 = base.B2i32(B == m9)
dV:
	if g1 == 0 {
		S = j
		goto V
	}
	c3 = 0
	g2 = 1
	y = Fn11767(m, j, -1, g2)
	a = m.M
	if y == c3 {
		g4 = c3
		goto bm
	}
	na = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[184])))
	if y == g3 {
		bN = g2
		goto W
	}
	nb = m.G5
	if y != nb {
		goto dW
	}
	bN = 0
W:
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto bn
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bn:
	if bN == 0 {
		S = j
		goto V
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+56))
	if hg == 0 {
		goto dX
	}
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if hh != 0 {
		goto dY
	}
dX:
	no = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = no
	np = m.G1
	nq = m.G26
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+62991, b+32)
	a = m.M
dZ:
	l = d
	n = 0
	o = v
	p = w
	q = c3
	r = 279
	s = k
	t = j
	goto a
dN:
	gX = 0
	gY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gX <= gY {
		hH = gY
		goto dO
	}
	jI = gX
	goto aP
V:
	nv = m.G33
	if k == nv {
		goto bo
	}
	nw = m.G34
	if k == nw {
		goto bo
	}
	nx = m.G5
	if k != nx {
		goto d0
	}
bo:
	ny = m.G33
	hn = base.B2i32(k == ny)
d1:
	if hn == 0 {
		goto bp
	}
	nz = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[184])))
	nA = m.G33
	if bh == nA {
		goto bq
	}
	nB = m.G34
	if bh == nB {
		goto bq
	}
	nC = m.G5
	if bh != nC {
		goto d2
	}
bq:
	nD = m.G33
	hq = base.B2i32(bh == nD)
d3:
	if hq == 0 {
		goto bp
	}
	hr = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[184])))
	hs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= hs {
		ac = c5
		goto br
	}
	hv = hs
	hw = c5
	hx = hr + 993212
d4:
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv + 1
	nE = *(*int32)(unsafe.Add(a, uint32(hx)))
	ac = nE
br:
	hy = 0
	ay = Fn11768(m, w, ac, hy)
	a = m.M
	if ay != 0 {
		goto d5
	}
	aF = ac
	aG = hy
	aH = v
	aI = w
	aJ = 280
	aK = k
	aL = S
	goto i
dW:
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nd = m.G15
	if nc != nd {
		goto d6
	}
	ne = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ne != 1 {
		goto d7
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c4 = bf & 32
	g5 = int32(uint32(bf)>>2) & 7
	if g5 == 1 {
		goto d8
	}
	if g5 != 2 {
		goto d9
	}
	if c4 == 0 {
		goto ea
	}
	if bf&64 != 0 {
		goto eb
	}
	g6 = 28
ec:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(y+g6))))
	bg = nf
r:
	if bg == 32 {
		ha = 2
		goto ed
	}
d7:
	ha = 3
ed:
	bN = base.B2i32(2 == ha)
	goto W
bm:
	l = d
	n = 0
	o = v
	p = w
	q = g4
	r = 278
	s = k
	t = j
	goto a
dU:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g0 < gZ {
		g4 = gZ
		goto bm
	}
	g1 = g0
	goto dV
d6:
	hb = 0
	nn = m.Env.PyObject_RichCompare(m, y, g3, int32(2))
	a = m.M
	hc = Fn11752(m, nn)
	a = m.M
	if hb <= hc {
		bN = hc
		goto W
	}
	aF = y
	aG = hb
	aH = v
	aI = w
	aJ = 278
	aK = k
	aL = j
	goto i
d9:
	if c4 == 0 {
		goto ee
	}
	if bf&64 != 0 {
		goto ef
	}
	g8 = 28
eg:
	g9 = y + g8
eh:
	nm = *(*int32)(unsafe.Add(a, uint32(g9)))
	bg = nm
	goto r
ea:
	nj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	nk = int32(*(*uint16)(unsafe.Add(a, uint32(nj))))
	bg = nk
	goto r
d8:
	if c4 == 0 {
		goto ei
	}
	if bf&64 != 0 {
		goto ej
	}
	g7 = 28
ek:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(y+g7))))
	bg = ng
	goto r
eb:
	g6 = 20
	goto ec
ei:
	nh = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh))))
	bg = ni
	goto r
ej:
	g7 = 20
	goto ek
ee:
	nl = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g9 = nl
	goto eh
ef:
	g8 = 20
	goto eg
el:
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto bs
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bs:
	S = hi
	goto V
dY:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[185])))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, j, nu)
	a = m.M
	if hi != 0 {
		goto el
	}
	goto dZ
bt:
	l = d
	n = 0
	o = v
	p = w
	q = hG
	r = 280
	s = k
	t = S
	goto a
d0:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hm < hl {
		hG = hl
		goto bt
	}
	hn = hm
	goto d1
bp:
	ht = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[186])))
	hu = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hu {
		ac = c6
		goto br
	}
	hv = hu
	hw = c6
	hx = ht + 993208
	goto d4
d2:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, bh)
	a = m.M
	if hp < ho {
		hG = ho
		goto bt
	}
	hq = hp
	goto d3
d5:
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hz {
		goto bu
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hA
	if hA != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bu:
	hB = 0
	bO = Fn11768(m, ay, S, hB)
	a = m.M
	if bO == 0 {
		hW = ay
		hX = hB
		hY = 280
		hZ = S
		goto bl
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hC {
		goto bv
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hD
	if hD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bv:
	hE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hE {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hF
	if hF != 0 {
		f = v
		c = bO
		g = k
		h = S
		goto h
	}
	h4 = bO
	h5 = S
	goto bj
bg:
	hN = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[186])))
	hO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hO {
		ad = c8
		goto bi
	}
	hP = hO
	hQ = c8
	hR = hN + 993208
	goto dR
dP:
	hI = 0
	hJ = m.Env.PyObject_IsTrue(m, bi)
	a = m.M
	if hJ < hI {
		jI = hI
		goto aP
	}
	hK = hJ
	goto dQ
dS:
	hT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bw:
	hV = 0
	bP = Fn11768(m, az, w, hV)
	a = m.M
	if bP != 0 {
		goto dT
	}
	hW = az
	hX = hV
	hY = 276
	hZ = j
	goto bl
X:
	in = *(*int32)(unsafe.Add(a, uint32(i)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+56))
	if ip == 0 {
		goto bx
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if iq == 0 {
		goto bx
	}
	nX = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	e = nX
by:
	if e != 0 {
		goto em
	}
	dm = T
	dn = f
	do = c
	dp = 282
	dq = g
	dr = h
	goto S
bz:
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	nW = *(*int32)(unsafe.Add(a, uint32(im)))
	T = nW
	goto X
bA:
	ii = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[187])))
	ij = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ij {
		T = da
		goto X
	}
	ik = ij
	il = da
	im = ii + 998280
	goto bz
bB:
	if ie == 0 {
		goto bA
	}
	ig = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[188])))
	ih = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741824 <= ih {
		T = c9
		goto X
	}
	ik = ih
	il = c9
	im = ig + 998052
	goto bz
dn:
	nN = m.G33
	if J == nN {
		goto bC
	}
	nO = m.G34
	if J == nO {
		goto bC
	}
	nP = m.G5
	if J != nP {
		goto en
	}
bC:
	nQ = m.G33
	h8 = base.B2i32(J == nQ)
eo:
	h9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h9 {
		goto bD
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ia
	if ia != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	if h8 == 0 {
		goto bA
	}
	nR = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[188])))
	nS = m.G33
	if bj == nS {
		goto bE
	}
	nT = m.G34
	if bj == nT {
		goto bE
	}
	nU = m.G5
	if bj != nU {
		goto ep
	}
bE:
	nV = m.G33
	ie = base.B2i32(bj == nV)
	goto bB
en:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h6 <= h7 {
		h8 = h7
		goto eo
	}
	jL = J
	jM = h6
	jN = f
	jO = c
	jP = 282
	jQ = g
	jR = h
	goto aO
ep:
	ib = 0
	ic = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if ib <= ic {
		ie = ic
		goto bB
	}
	id = ib
	goto do
bx:
	if io == 0 {
		goto eq
	}
	nY = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if nY != 0 {
		nZ = Fn11765(m, i, T)
		a = m.M
		e = nZ
		goto by
	}
eq:
	n0 = Fn11766(m, i, T)
	a = m.M
	e = n0
	goto by
em:
	ir = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ir {
		goto bF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = is
	if is != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bF:
	it = 283
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[177])))
	K = Fn11781(m, C, n2)
	a = m.M
	if K == 0 {
		l = d
		n = e
		o = f
		p = c
		q = 0
		r = it
		s = g
		t = h
		goto a
	}
	n3 = m.G33
	if K == n3 {
		goto bG
	}
	n4 = m.G34
	if K == n4 {
		goto bG
	}
	n5 = m.G5
	if K != n5 {
		goto er
	}
bG:
	n6 = m.G33
	iv = base.B2i32(K == n6)
es:
	iw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iw {
		goto bH
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ix
	if ix != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	if iv == 0 {
		goto bI
	}
	n7 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[189])))
	n8 = m.G33
	if bk == n8 {
		goto bJ
	}
	n9 = m.G34
	if bk == n9 {
		goto bJ
	}
	oa = m.G5
	if bk != oa {
		goto et
	}
bJ:
	ob = m.G33
	iA = base.B2i32(bk == ob)
eu:
	if iA == 0 {
		goto bI
	}
	iB = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[189])))
	iC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741824 <= iC {
		U = db
		goto bK
	}
	iF = db
	iG = iC
	iH = iB + 998100
ev:
	*(*int32)(unsafe.Add(a, uint32(iF))) = iG + 1
	oc = *(*int32)(unsafe.Add(a, uint32(iH)))
	U = oc
bK:
	iI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+52))
	iK = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iK == 0 {
		goto bL
	}
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	if iL == 0 {
		goto bL
	}
	od = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	u = od
bM:
	if u != 0 {
		goto ew
	}
	bY = U
	bZ = 0
	b0 = e
	b1 = f
	b2 = c
	b3 = 283
	b4 = g
	b5 = h
	goto al
er:
	iu = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= iu {
		iv = iu
		goto es
	}
	aF = K
	aG = e
	aH = f
	aI = c
	aJ = 283
	aK = g
	aL = h
	goto i
bI:
	iD = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[190])))
	iE = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iE {
		U = dc
		goto bK
	}
	iF = dc
	iG = iE
	iH = iD + 998384
	goto ev
et:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, bk)
	a = m.M
	if iz < iy {
		bl = e
		bm = f
		bn = c
		bo = iy
		bp = it
		bq = g
		br = h
		goto g
	}
	iA = iz
	goto eu
bL:
	if iJ == 0 {
		goto ex
	}
	oe = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	if oe != 0 {
		of = Fn11765(m, i, U)
		a = m.M
		u = of
		goto bM
	}
ex:
	og = Fn11766(m, i, U)
	a = m.M
	u = og
	goto bM
ew:
	iM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iM {
		goto bN
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iN
	if iN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bN:
	oh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[177])))
	if e == iO {
		goto ey
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = m.G11
	if iP != oi {
		goto ez
	}
	oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dd = oj & 1
bO:
	if dd == 0 {
		goto eA
	}
ey:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[191])))
	aA = m.Env.PyNumber_Add(m, on, c)
	a = m.M
	if aA != 0 {
		goto eB
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 286
	s = g
	t = h
	goto a
b:
	oK = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[192])))
	oL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if jm == 0 {
		goto eC
	}
	oM = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, x, jl)
	a = m.M
	E = oM
eD:
	if E != 0 {
		goto eE
	}
	l = d
	n = e
	o = f
	p = x
	q = u
	r = 300
	s = g
	t = h
	goto a
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = aB
	goto b
eA:
	oq = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[193])))
	if e == iV {
		goto eF
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	or = m.G11
	if iW != or {
		goto eG
	}
	os = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if os&-6 != 8 {
		goto bP
	}
	ot = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = base.B2i32(ot == 1)
bQ:
	if de == 0 {
		goto bP
	}
eF:
	bS = Fn11768(m, u, c, 0)
	a = m.M
	if bS != 0 {
		goto eH
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 288
	s = g
	t = h
	goto a
ez:
	ok = m.G12
	if iP == ok {
		pb = *(*float64)(unsafe.Add(a, uint32(e)+8))
		dd = base.F64_eq(pb, float64(0))
		goto bO
	}
	ol = m.Env.PyObject_RichCompare(m, e, iO, int32(2))
	a = m.M
	iQ = Fn11752(m, ol)
	a = m.M
	if 0 <= iQ {
		dd = iQ
		goto bO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 285
	s = g
	t = h
	goto a
eB:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[194])))
	bR = m.Env.PyNumber_Add(m, aA, op)
	a = m.M
	if bR == 0 {
		aN = aA
		aO = e
		aP = f
		aQ = c
		aR = u
		aS = 286
		aT = g
		aU = h
		goto o
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iR {
		goto bR
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iS
	if iS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iT {
		x = bR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iU
	if iU == 0 {
		aB = bR
		goto e
	}
	x = bR
	goto b
bP:
	ow = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[195])))
	if e == i0 {
		goto eI
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ox = m.G11
	if i1 != ox {
		goto eJ
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oy&-6 != 8 {
		goto bS
	}
	oz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	df = base.B2i32(oz == 2)
bT:
	if df == 0 {
		goto bS
	}
eI:
	bT = Fn11768(m, c, u, 0)
	a = m.M
	if bT != 0 {
		goto eK
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 290
	s = g
	t = h
	goto a
eG:
	ou = m.G12
	if iW == ou {
		pc = *(*float64)(unsafe.Add(a, uint32(e)+8))
		de = base.F64_eq(pc, float64(1))
		goto bQ
	}
	ov = m.Env.PyObject_RichCompare(m, e, iV, int32(2))
	a = m.M
	iX = Fn11752(m, ov)
	a = m.M
	if 0 <= iX {
		de = iX
		goto bQ
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 287
	s = g
	t = h
	goto a
eH:
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		x = bS
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ == 0 {
		aB = bS
		goto e
	}
	x = bS
	goto b
bS:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[196])))
	i5 = Fn11763(m, e, oD, 3)
	a = m.M
	if 0 <= i5 {
		goto eL
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 291
	s = g
	t = h
	goto a
eJ:
	oA = m.G12
	if i1 == oA {
		pd = *(*float64)(unsafe.Add(a, uint32(e)+8))
		df = base.F64_eq(pd, float64(2))
		goto bT
	}
	oB = m.Env.PyObject_RichCompare(m, e, i0, int32(2))
	a = m.M
	i2 = Fn11752(m, oB)
	a = m.M
	if 0 <= i2 {
		df = i2
		goto bT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 289
	s = g
	t = h
	goto a
eK:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		x = bT
		goto b
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i4
	if i4 == 0 {
		aB = bT
		goto e
	}
	x = bT
	goto b
eL:
	if i5 == 0 {
		goto eM
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i6 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	i7 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bU = m.Env.PyObject_VectorcallMethod(m, oF, b+80, int32(-2147483645), int32(0))
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto bU
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bU:
	if bU != 0 {
		goto eO
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 292
	s = g
	t = h
	goto a
eM:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[197])))
	jc = Fn11763(m, e, oH, 4)
	a = m.M
	if 0 <= jc {
		goto eP
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 293
	s = g
	t = h
	goto a
eO:
	ja = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ja {
		x = bU
		goto b
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jb
	if jb == 0 {
		aB = bU
		goto e
	}
	x = bU
	goto b
eP:
	if jc == 0 {
		goto eQ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	je = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, oJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jf {
		goto bV
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jg
	if jg != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bV:
	if bV != 0 {
		goto eS
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 294
	s = g
	t = h
	goto a
eQ:
	bW = Fn11768(m, u, c, 0)
	a = m.M
	if bW != 0 {
		goto eT
	}
	l = d
	n = e
	o = f
	p = c
	q = u
	r = 298
	s = g
	t = h
	goto a
eS:
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		x = bV
		goto b
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ji
	if ji == 0 {
		aB = bV
		goto e
	}
	x = bV
	goto b
eT:
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jj {
		x = bW
		goto b
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jk
	if jk != 0 {
		x = bW
		goto b
	}
	aB = bW
	goto e
eC:
	oN = m.Env.PyObject_GetAttr(m, x, jl)
	a = m.M
	E = oN
	goto eD
eE:
	oO = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[198])))
	oP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(oP)+64))
	if jo == 0 {
		goto eU
	}
	dg = 300
	oQ = m.G1
	oR = m.Env.Py_EnterRecursiveCall(m, oQ+12836)
	a = m.M
	if oR != 0 {
		jF = E
		jG = dg
		goto bW
	}
	dh = 0
	jp = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, E, jn, dh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jp != 0 {
		W = jp
		goto bX
	}
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS != 0 {
		aC = E
		aD = dh
		aE = dg
		goto j
	}
	oT = m.G1
	oU = m.G28
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.Env.PyErr_SetString(m, oV, oT+47128)
	a = m.M
	aC = E
	aD = dh
	aE = dg
j:
	jH = 0
	aW = aC
	b7 = aD
	b8 = e
	b9 = f
	ca = x
	cb = u
	cc = aE
	ai = jH
	cd = jH
	ce = g
	cf = h
	goto G
bW:
	aC = jF
	aD = 0
	aE = jG
	goto j
bY:
	aC = jD
	aD = jE
	aE = 300
	goto j
bX:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bZ:
	oW = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[192])))
	oX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if ju == 0 {
		goto eV
	}
	oY = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, W, jt)
	a = m.M
	F = oY
eW:
	if F != 0 {
		goto eX
	}
	aN = W
	aO = e
	aP = f
	aQ = x
	aR = u
	aS = 300
	aT = g
	aU = h
	goto o
eU:
	di = 0
	jq = m.Env.PyObject_Call(m, E, jn, di)
	a = m.M
	if jq == di {
		jD = E
		jE = di
		goto bY
	}
	W = jq
	goto bX
eV:
	oZ = m.Env.PyObject_GetAttr(m, W, jt)
	a = m.M
	F = oZ
	goto eW
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jv {
		goto b0
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jw
	if jw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b0:
	o0 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[199])))
	o1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(o1)+64))
	if jy == 0 {
		goto eY
	}
	dj = 300
	o2 = m.G1
	o3 = m.Env.Py_EnterRecursiveCall(m, o2+12836)
	a = m.M
	if o3 != 0 {
		jF = F
		jG = dj
		goto bW
	}
	dk = 0
	jz = m.T0[jy].(func(*base.Module, int32, int32, int32) int32)(m, F, jx, dk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jz != 0 {
		bX = jz
		goto b1
	}
	o4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o4 != 0 {
		aC = F
		aD = dk
		aE = dj
		goto j
	}
	o5 = m.G1
	o6 = m.G28
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	m.Env.PyErr_SetString(m, o7, o5+47128)
	a = m.M
	aC = F
	aD = dk
	aE = dj
	goto j
b1:
	jB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jB {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jC
	if jC != 0 {
		aj = bX
		ak = d
		al = e
		am = f
		an = x
		ao = u
		ap = g
		aq = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aj = bX
	ak = d
	al = e
	am = f
	an = x
	ao = u
	ap = g
	aq = h
	goto m
eY:
	dl = 0
	jA = m.Env.PyObject_Call(m, F, jx, dl)
	a = m.M
	if jA == dl {
		jD = F
		jE = dl
		goto bY
	}
	bX = jA
	goto b1
}
