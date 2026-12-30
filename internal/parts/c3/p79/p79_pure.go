//go:build !arm64 && !amd64

package p79

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p78"
	"unsafe"
)

func Fn554(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+96938)
	return b
}
func Fn679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, dC, b, g, Q, aQ, aR, a4, dD, dE, a5, dF, a6, dG, a7, n int32
	var a8, dH, a9, dI, ba, o, bb, dJ, bc, dK, bd, r, be, dL, bf, dM int32
	var bg, t, bh, dN, bi, dO, bj, u, bk, dP, bl, dQ, bm, v, dR, aS int32
	var aT, aU, dS, dT, dU, dV, ae, dW, dX, dY, af, dZ, d0, d1, bn, s int32
	var d2, aV, d3, R, bo, bp, d4, d5, d6, bq, w, br, e, bs, bt, d7 int32
	var d8, d9, bu, ea, eb, ec, bv, ed, ee, ef, bw, eg, eh, ei, bx, ej int32
	var ek, el, by, em, en, eo, bz, ep, eq, er, bA, es, et, eu, aW, ev int32
	var ew, ex, ey, ez, eA, bB, aX, eB, eC, p, bC, bD, bE, bF, eD, eE int32
	var x, eF, eG, eH, bG, eI, bH, bI, bJ, ag, bK, bL, h, eJ, eK, eL int32
	var bM, eM, bN, bO, eN, eO, K, ah, bP, bQ, bR, bS, i, eP, bT, bU int32
	var eQ, bV, bW, eR, eS, ai, bX, bY, y, f, bZ, b0, eT, eU, eV, eW int32
	var b1, b2, eX, b3, eY, b4, eZ, e0, A, aY, e1, e2, b5, b6, b7, b8 int32
	var e3, e4, q, b9, ca, cb, cc, cd, e5, e6, L, ce, aZ, cf, cg, ch int32
	var ci, cj, ck, e7, e8, N, aj, cl, cm, cn, co, j, e9, fa, fb, fc int32
	var cp, cq, ak, cr, cs, k, fd, fe, ff, fg, ct, cu, fh, fi, O, al int32
	var cv, cw, cx, cy, cz, l, fj, fk, fl, fm, cA, cB, fn, fo, P, am int32
	var cC, cD, cE, cF, B, cG, c, d, cH, a0, a1, a2, cI, z, cJ, an int32
	var ao, S, ap, aq, ar, cK, cL, C, D, E, F, G, cM, cN, T, U int32
	var V, W, as, at, au, av, cO, cP, X, aw, Y, cQ, a3, Z, aa, ab int32
	var cR, cS, H, I, cT, cU, J, ax, cV, cW, ay, cX, cY, az, cZ, c0 int32
	var aA, c1, c2, aB, c3, c4, aC, c5, c6, aD, c7, c8, aE, c9, da, aF int32
	var db, dc, dd, de, df, dg, fp, fq, fr, fs, ft, aG, dh, di, aH, dj int32
	var dk, aI, dl, dm, aJ, dn, do, aK, dp, dq, aL, dr, ds, aM, dt, du int32
	var aN, dv, dw, aO, dx, dy, dz, dA, dB, ac int32
	var aP, fu, fv, fw, fx, fy int64
	_, _, _, _ = dV, dY, d1, ft
	ad = 0
	dC = m.G0
	b = dC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aP
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ad {
		ac = ad
		goto d
	}
	Q = m.G1
	fu = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fy
	if l3 == 0 {
		goto J
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto c
	}
	if aQ == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae + 65996
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae + 104833
	dW = m.G12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, ae+104287, b+16)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aH == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aK == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aM == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dt {
		goto n
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = du
	if du != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aN == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aO == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dz {
		goto L
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	dB = m.G1
	Fn543(m, dB+65968, 214, dB+1637)
	a = m.M
	ac = ad
d:
	m.G0 = b + 192
	return ac
c:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto e
M:
	dg = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(df)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg + 65996
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	fr = m.G12
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, dg+96090, b+80)
	a = m.M
	goto c
an:
	bn = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	aV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aV, d3)
	a = m.M
	if R == 0 {
		goto ao
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		w = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	w = R
N:
	br = 229
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ap
	}
	bs = 0
	a0 = bs
	a1 = br
	a2 = bs
O:
	cI = 0
	an = a0
	ao = cI
	S = w
	ap = a1
	aq = a2
	ar = cI
P:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto Q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if aq == 0 {
		T = an
		U = ao
		V = ap
		W = ar
		goto q
	}
	C = an
	D = ao
	E = ap
	F = aq
	G = ar
f:
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cN
	if cN != 0 {
		T = C
		U = D
		V = E
		W = G
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = C
	U = D
	V = E
	W = G
q:
	if T == 0 {
		X = U
		aw = V
		Y = W
		goto r
	}
	as = T
	at = U
	au = V
	av = W
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		X = at
		aw = au
		Y = av
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		X = at
		aw = au
		Y = av
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = at
	aw = au
	Y = av
r:
	cQ = m.G1
	Fn543(m, cQ+65968, aw, cQ+1637)
	a = m.M
	a3 = 0
	if Y == a3 {
		H = X
		I = a3
		goto s
	}
	Z = X
	aa = a3
	ab = Y
R:
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		H = Z
		I = aa
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		H = Z
		I = aa
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = Z
	I = aa
s:
	if H == 0 {
		J = I
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		J = I
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		J = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = I
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c7 {
		goto z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8
	if c8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= dd {
		ac = J
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		ac = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = J
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af + 65996
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af + 104833
	dZ = m.G12
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+104287, b+48)
	a = m.M
	goto c
J:
	if l2 != 1 {
		goto am
	}
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 65996
	dS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	dT = m.G12
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, aU+96090, b)
	a = m.M
	goto c
K:
	dD = m.G1
	dE = Fn672(m, l3, l1+l2<<2, b+96, g, b+144, l2, aQ, dD+65996, 1)
	a = m.M
	if dE < 0 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a5 != 0 {
		n = a5
		goto as
	}
	dF = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < a6 {
		goto at
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	n = a7
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a8 != 0 {
		o = a8
		goto au
	}
	dH = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < a9 {
		goto av
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = a9 + 1
av:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	o = ba
au:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bb != 0 {
		r = bb
		goto aw
	}
	dJ = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bc {
		goto ax
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bc + 1
ax:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	r = bd
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if be != 0 {
		t = be
		goto ay
	}
	dL = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bf {
		goto az
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bf + 1
az:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	t = bg
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bh != 0 {
		u = bh
		goto aA
	}
	dN = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < bi {
		goto aB
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = bi + 1
aB:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	u = bj
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bk != 0 {
		v = bk
		goto aC
	}
	dP = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bl {
		goto aD
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bl + 1
aD:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	v = bm
aC:
	if l2 != 0 {
		goto aE
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR == 0 {
		goto ar
	}
aE:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS != 0 {
		goto aF
	}
	df = b + 96 | 4
	goto M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto K
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aT != 0 {
		goto an
	}
	df = b + 96 | 8
	goto M
b:
	cJ = 0
	an = e
	ao = z
	S = w
	ap = br
	aq = cJ
	ar = cJ
	goto P
a:
	cH = m.G1
	Fn543(m, cH+65968, d, cH+1637)
	a = m.M
	Z = c
	aa = 0
	ab = p
	goto R
S:
	if bJ != 0 {
		goto aH
	}
	h = x
C:
	eJ = m.G5
	eK = m.G10
	eL = m.G9
	bM = base.B2i32(o == eL) | (base.B2i32(o == eK) | base.B2i32(o == eJ))
	if bM != 1 {
		goto aI
	}
	eM = m.G9
	bO = base.B2i32(o == eM)
aJ:
	if bO != 0 {
		goto aK
	}
	i = h
D:
	if bG == 0 {
		goto aL
	}
	eP = m.G9
	bU = base.B2i32(n == eP)
aM:
	if bU != 0 {
		goto T
	}
	if bM == 0 {
		goto aN
	}
	eQ = m.G9
	bW = base.B2i32(o == eQ)
aO:
	if bW != 0 {
		goto T
	}
	y = i
E:
	f = Fn682(m, y, aT, 1)
	a = m.M
	if f != 0 {
		goto aP
	}
	c = y
	d = 247
	goto a
U:
	bI = m.G1
	Fn543(m, bI+65968, 228, bI+1637)
	a = m.M
	J = 0
	goto g
ao:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aQ
	}
	d4 = m.G16
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bp, d5)
	a = m.M
	if d6 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bq = Fn546(m, aV)
	a = m.M
	if bq == 0 {
		goto U
	}
	w = bq
	goto N
ap:
	bt = 0
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[5])))
	d9 = m.Env.PyDict_SetItem(m, e, d8, aS)
	a = m.M
	if d9 < bt {
		z = bt
		goto b
	}
	bu = 0
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[8])))
	ec = m.Env.PyDict_SetItem(m, e, eb, n)
	a = m.M
	if ec < bu {
		z = bu
		goto b
	}
	bv = 0
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[9])))
	ef = m.Env.PyDict_SetItem(m, e, ee, o)
	a = m.M
	if ef < bv {
		z = bv
		goto b
	}
	bw = 0
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[10])))
	ei = m.Env.PyDict_SetItem(m, e, eh, aT)
	a = m.M
	if ei < bw {
		z = bw
		goto b
	}
	bx = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[11])))
	el = m.Env.PyDict_SetItem(m, e, ek, r)
	a = m.M
	if el < bx {
		z = bx
		goto b
	}
	by = 0
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[12])))
	eo = m.Env.PyDict_SetItem(m, e, en, t)
	a = m.M
	if eo < by {
		z = by
		goto b
	}
	bz = 0
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[13])))
	er = m.Env.PyDict_SetItem(m, e, eq, u)
	a = m.M
	if er < bz {
		z = bz
		goto b
	}
	bA = 0
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[14])))
	eu = m.Env.PyDict_SetItem(m, e, et, v)
	a = m.M
	if eu < bA {
		z = bA
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	ew = m.G33
	if aW == ew {
		goto V
	}
	if ev&536870912 != 0 {
		goto V
	}
	ex = m.G33
	ey = m.Env.PyType_IsSubtype(m, aW, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
V:
	ez = Fn680(m, e, g)
	a = m.M
	bB = ez
aS:
	aX = 0
	if aX <= bB {
		goto aT
	}
	a0 = aX
	a1 = 237
	a2 = e
	goto O
aR:
	eA = Fn681(m, e, g)
	a = m.M
	bB = eA
	goto aS
aT:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[15])))
	p = Fn579(m, w, eC, e)
	a = m.M
	if p == 0 {
		a0 = aX
		a1 = 228
		a2 = e
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[16])))
	x = m.Env.PyNumber_Add(m, aS, eE)
	a = m.M
	if x == 0 {
		c = 0
		d = 240
		goto a
	}
	eF = m.G5
	eG = m.G10
	eH = m.G9
	bG = base.B2i32(n == eH) | (base.B2i32(n == eG) | base.B2i32(n == eF))
	if bG == 1 {
		eI = m.G9
		bJ = base.B2i32(n == eI)
		goto S
	}
	bH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bH {
		bJ = bH
		goto S
	}
	c = x
	d = 241
	goto a
aH:
	ag = Fn682(m, x, n, 1)
	a = m.M
	if ag == 0 {
		c = x
		d = 242
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		h = ag
		goto C
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		h = ag
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = ag
	goto C
aI:
	bN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bN {
		bO = bN
		goto aJ
	}
	c = h
	d = 243
	goto a
aK:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[17])))
	K = m.Env.PyNumber_Add(m, eO, o)
	a = m.M
	if K == 0 {
		c = h
		d = 244
		goto a
	}
	ah = Fn682(m, h, K, 1)
	a = m.M
	if ah == 0 {
		as = K
		at = h
		au = 244
		av = p
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		i = ah
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		i = ah
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = ah
	goto D
aL:
	bT = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bT {
		bU = bT
		goto aM
	}
	c = i
	d = 245
	goto a
T:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[18])))
	ai = m.Env.PyNumber_InPlaceAdd(m, i, eS)
	a = m.M
	if ai != 0 {
		goto aU
	}
	c = i
	d = 246
	goto a
aN:
	bV = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	c = i
	d = 245
	goto a
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		y = ai
		goto E
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		y = ai
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = ai
	goto E
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	eT = m.G9
	if r == eT {
		goto aa
	}
	eU = m.G10
	if r == eU {
		goto aa
	}
	eV = m.G5
	if r != eV {
		goto aV
	}
aa:
	eW = m.G9
	b2 = base.B2i32(r == eW)
aW:
	if b2 != 0 {
		goto aX
	}
	j = f
h:
	e9 = m.G9
	if t == e9 {
		goto ab
	}
	fa = m.G10
	if t == fa {
		goto ab
	}
	fb = m.G5
	if t != fb {
		goto aY
	}
ab:
	fc = m.G9
	cq = base.B2i32(t == fc)
aZ:
	if cq != 0 {
		goto a0
	}
	k = j
F:
	fd = m.G9
	if u == fd {
		goto ac
	}
	fe = m.G10
	if u == fe {
		goto ac
	}
	ff = m.G5
	if u != ff {
		goto a1
	}
ac:
	fg = m.G9
	cu = base.B2i32(u == fg)
a2:
	if cu != 0 {
		goto a3
	}
	l = k
G:
	fj = m.G9
	if v == fj {
		goto ad
	}
	fk = m.G10
	if v == fk {
		goto ad
	}
	fl = m.G5
	if v != fl {
		goto a4
	}
ad:
	fm = m.G9
	cB = base.B2i32(v == fm)
a5:
	if cB != 0 {
		goto a6
	}
	B = l
H:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cG + 1
a7:
	Z = B
	aa = B
	ab = p
	goto R
aV:
	b1 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aW
	}
	c = f
	d = 248
	goto a
aX:
	eX = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[19])))
	eY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b4 == 0 {
		goto a8
	}
	eZ = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	A = eZ
a9:
	if A != 0 {
		goto ba
	}
	c = f
	d = 248
	goto a
a8:
	e0 = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	A = e0
	goto a9
ba:
	aY = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[11])))
	b5 = m.Env.PySequence_Contains(m, A, e2)
	a = m.M
	if !(aY <= b5) {
		C = aY
		D = f
		E = 248
		F = A
		G = p
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto ae
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if b5 == 0 {
		goto af
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	q = m.Env.PyObject_VectorcallMethod(m, e4, b+96, int32(-2147483646), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	cb = 248
	if q == 0 {
		c = f
		d = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cc + 1
bc:
	cd = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	L = m.Env.PyObject_VectorcallMethod(m, e6, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		goto I
	}
	aZ = ce + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		cg = aZ
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto I
	}
	cg = cf
bd:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if L == 0 {
		c = f
		d = cb
		goto a
	}
	ci = Fn683(m, L, r)
	a = m.M
	if 0 <= ci {
		goto be
	}
	C = 0
	D = f
	E = 248
	F = L
	G = p
	goto f
af:
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[17])))
	N = m.Env.PyNumber_Add(m, e8, r)
	a = m.M
	if N != 0 {
		goto bf
	}
	c = f
	d = 249
	goto a
be:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	if ci != 0 {
		goto af
	}
	j = f
	goto h
bf:
	aj = Fn682(m, f, N, 1)
	a = m.M
	if aj == 0 {
		C = aY
		D = f
		E = 249
		F = N
		G = p
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		j = aj
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		j = aj
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = aj
	goto h
aY:
	cp = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto aZ
	}
	c = j
	d = 250
	goto a
a0:
	ak = Fn682(m, j, t, 1)
	a = m.M
	if ak == 0 {
		c = j
		d = 251
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		k = ak
		goto F
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		k = ak
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = ak
	goto F
a1:
	ct = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto a2
	}
	c = k
	d = 252
	goto a
a3:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[22])))
	O = m.Env.PyNumber_Add(m, fi, u)
	a = m.M
	if O == 0 {
		c = k
		d = 253
		goto a
	}
	al = Fn682(m, k, O, 1)
	a = m.M
	if al == 0 {
		cv = 0
		an = cv
		ao = k
		S = O
		ap = 253
		aq = cv
		ar = p
		goto P
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		l = al
		goto G
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		l = al
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = al
	goto G
a4:
	cA = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto a5
	}
	c = l
	d = 254
	goto a
a6:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23])))
	P = m.Env.PyNumber_Add(m, fo, v)
	a = m.M
	if P == 0 {
		c = l
		d = 255
		goto a
	}
	am = Fn682(m, l, P, 1)
	a = m.M
	if am == 0 {
		C = 0
		D = l
		E = 255
		F = P
		G = p
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		B = am
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		B = am
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = am
	goto H
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, at, dH, au, av, aU, aw, aV, ax, aW, ay, aX, dI, dJ, aY int32
	var dK, aZ, dL, a0, Q, dM, az, dN, aA, dO, ac, a1, aB, aC, a2, aD int32
	var a3, aE, a4, dP, a5, dQ, a6, R, dR, a7, a8, dS, dT, dU, p, B int32
	var f, a9, ba, t, bb, dV, dW, d, bc, bd, be, bf, i, bg, dX, dY int32
	var dZ, d0, bh, bi, bj, bk, d1, aF, d2, S, bl, bm, d3, d4, d5, bn int32
	var s, d6, d7, aG, aH, bo, bp, bq, br, T, O, bs, bt, g, bu, bv int32
	var bw, bx, aI, by, bz, d8, d9, bA, bB, ad, bC, ea, bD, aJ, bE, bF int32
	var U, eb, ec, ed, ee, bG, bH, ef, eg, eh, ae, bI, aK, bJ, bK, bL int32
	var aL, V, W, bM, bN, j, bO, bP, ei, aM, u, C, bQ, ej, ek, bR int32
	var bS, bT, bU, bV, X, Y, bW, bX, bY, bZ, h, c, el, em, en, eo int32
	var b0, b1, b2, b3, b4, b5, b6, ep, eq, b7, af, b8, b9, ca, cb, cc int32
	var er, ag, es, et, eu, cd, ev, ce, cf, ew, ex, ey, ez, cg, ch, eA int32
	var ci, cj, eB, ck, eC, cl, eD, cm, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, aN, eO, cn, co, eP, cp, cq, eQ, eR, eS, cr, eT, cs, ct int32
	var eU, eV, cu, eW, eX, eY, cv, cw, eZ, cx, e0, cy, e1, cz, e2, e3 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, q, aO, e, fc, fd, fe, ff, cA int32
	var cB, aP, fg, cC, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, ah int32
	var cD, r, fs, ft, v, aQ, fu, fv, fw, cE, fx, fy, cF, cG, cH, cI int32
	var cJ, Z, cK, cL, cM, cN, fz, fA, aa, cO, cP, ai, cQ, cR, cS, w int32
	var x, y, z, cT, cU, cV, cW, fB, cX, cY, fC, fD, fE, aj, cZ, D int32
	var E, F, G, H, P, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, k, l, n, o, dd, I, J, K, L, de, df, dg, dh, di int32
	var dj, N, A, dk, dl, ak, dm, dn, al, do, dp, am, dq, dr, an, ds int32
	var dt, aR, ao, fF, fG, fH, ap, du, dv, aq, dw, dx, ar, dy, dz, as int32
	var dA, dB, dC, ab int32
	var dD, fI, fJ int64
	var fK, fL, dE, aS, fM, dF, aT, fN float64
	_, _, _, _, _, _, _, _ = dR, dU, ee, eh, eM, fa, fE, fH
	dG = m.G0
	b = dG - 208
	m.G0 = b
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	at = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dH
	fI = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	if l3 == 0 {
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto p
	}
	if au == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 36665
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 21920
	dR = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aq
	}
	a7 = R + 5130
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 3 {
		goto as
	}
	a8 = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	dS = m.G12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, R+104287, b)
	a = m.M
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ar == 0 {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dy {
		goto r
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dz
	if dz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if as == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto s
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dB
	if dB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	dC = m.G1
	Fn868(m, dC+36646, 1001, dC+2649)
	a = m.M
	ab = 0
g:
	m.G0 = b + 208
	return ab
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ap == 0 {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao + 36665
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao + 21920
	fF = m.G12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ao+104287, b+112)
	a = m.M
	goto p
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a9 + 1
au:
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ba + 1
av:
	t = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	d = m.Env.PyObject_VectorcallMethod(m, dW, b+176, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if d != 0 {
		goto aw
	}
	be = m.G1
	Fn868(m, be+36646, 1012, be+2649)
	a = m.M
	N = f
	A = 0
h:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ak == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if al == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if am == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if an == 0 {
		ab = A
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		ab = A
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		ab = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ab = A
	goto g
E:
	switch l2 + -3 {
	case 0:
		aB = 0
		goto L
	case 1:
		goto ax
	default:
		goto ap
	}
F:
	dI = m.G1
	dJ = Fn1009(m, l3, l1+l2<<2, b+176, b+144, l2, au, dI+36665)
	a = m.M
	if dJ < 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aY != 0 {
		Q = aY
		goto ay
	}
	dK = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < aZ {
		goto az
	}
	dL = m.G10
	*(*int32)(unsafe.Add(a, uint32(dL))) = aZ + 1
az:
	a0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	Q = a0
ay:
	if 2 < uint32(l2) {
		p = Q
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dM != 0 {
		goto aA
	}
	aR = l2
	goto t
G:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	goto F
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	goto G
I:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	goto H
ao:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	goto I
aA:
	az = l2 + 1
	if az == 3 {
		p = Q
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+144+az<<2)))
	if dN == 0 {
		aR = az
		goto t
	}
	aA = l2 + 2
	if aA == 3 {
		p = Q
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b+144+aA<<2)))
	if dO == 0 {
		aR = aA
		goto t
	}
	p = Q
	goto d
L:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	if aB != 0 {
		p = aB
		goto d
	}
	dP = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a5 {
		goto aI
	}
	dQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a5 + 1
aI:
	a6 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	p = a6
	goto d
ax:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	aB = ac
	goto L
aq:
	a7 = R + 5883
	goto ar
as:
	a8 = 3
	goto at
aw:
	bf = 0
	i = m.Env.PySet_New(m, bf)
	a = m.M
	if i != 0 {
		goto aK
	}
	bg = 0
	w = 1013
	x = f
	y = bg
	z = bg
c:
	cT = m.G1
	Fn868(m, cT+36646, w, cT+2649)
	a = m.M
	I = x
	J = y
	K = z
	L = bf
x:
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if J == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if K == 0 {
		N = I
		A = L
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		N = I
		A = L
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		N = I
		A = L
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	N = I
	A = L
	goto h
a:
	dd = m.G1
	Fn868(m, dd+36646, o, dd+2649)
	a = m.M
	I = k
	J = l
	K = n
	L = 0
	goto x
N:
	k = f
	l = i
	n = 0
	o = 1015
	goto a
O:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	k = c9
	l = da
	n = db
	o = dc
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c4 {
		k = f
		l = i
		n = aI
		o = by
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c5
	c6 = 0
	c7 = 1015
	if c5 != 0 {
		k = f
		l = i
		n = c6
		o = c7
		goto a
	}
	c8 = g
	c9 = f
	da = i
	db = c6
	dc = c7
	goto O
j:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	if D == 0 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c2 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	if c3 != 0 {
		k = E
		l = F
		n = G
		o = H
		goto a
	}
	c8 = D
	c9 = E
	da = F
	db = G
	dc = H
	goto O
Q:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto R
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	fB = Fn1018(m)
	a = m.M
	if fB != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU
	cX = m.G1
	if u != 0 {
		goto aM
	}
	cY = 21920
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX + cY
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, cX+45284, b+96)
	a = m.M
aL:
	aj = 0
	cZ = 1015
	if u == aj {
		k = f
		l = i
		n = aj
		o = cZ
		goto a
	}
	D = aj
	E = f
	F = i
	G = aj
	H = cZ
	P = u
	goto j
aK:
	dX = m.G9
	if d == dX {
		goto S
	}
	dY = m.G10
	if d == dY {
		goto S
	}
	dZ = m.G5
	if d != dZ {
		goto aO
	}
S:
	d0 = m.G9
	bj = base.B2i32(d == d0)
aP:
	if bj == 0 {
		h = f
		c = i
		goto aQ
	}
	bk = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[33])))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[34])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aF, d2)
	a = m.M
	if S == 0 {
		goto aR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		s = S
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
	s = S
T:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d7 = m.G21
	if d6 == d7 {
		goto aS
	}
	T = s
	O = 0
	bs = b + 180
	bt = -2147483646
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	g = Fn878(m, T, bs, bt)
	a = m.M
	if O == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto U
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	aI = 0
	by = 1015
	if g == aI {
		k = f
		l = i
		n = aI
		o = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = m.G31
	if bz == d8 {
		goto aU
	}
	d9 = m.G32
	if bz != d9 {
		goto aV
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bA != 2 {
		U = bA
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bC {
		bD = bB
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bC + 1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bD = ea
aW:
	aJ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bE <= 1073741823 {
		bK = bE
		bL = ad
		aL = aJ
		goto W
	}
	V = ad
	W = aJ
X:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		X = V
		Y = W
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN == 0 {
		bT = g
		bU = V
		bV = W
		goto Y
	}
	X = V
	Y = W
k:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto Z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	h = X
	c = Y
aQ:
	el = m.G9
	if p == el {
		goto ab
	}
	em = m.G10
	if p == em {
		goto ab
	}
	en = m.G5
	if p != en {
		goto aX
	}
ab:
	eo = m.G9
	b4 = base.B2i32(p == eo)
aY:
	if b4 == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
aZ:
	b6 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	b7 = 0
	af = m.Env.PyObject_VectorcallMethod(m, eq, b+176, int32(-2147483646), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto ac
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if af != 0 {
		goto a0
	}
	k = h
	l = c
	n = b7
	o = 1017
	goto a
aO:
	bh = 0
	bi = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bh <= bi {
		bj = bi
		goto aP
	}
	k = f
	l = i
	n = bh
	o = 1014
	goto a
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	D = j
	E = f
	F = i
	G = bQ
	H = 1015
	P = u
	goto j
aR:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto a2
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bm, d4)
	a = m.M
	if d5 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bn = Fn871(m, aF)
	a = m.M
	if bn == 0 {
		goto N
	}
	s = bn
	goto T
aS:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bo {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bo + 1
a3:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
a4:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto ae
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	T = aG
	O = aH
	bs = b + 176
	bt = 3
	goto aT
Y:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	X = bU
	Y = bV
	goto k
aV:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto af
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ei)+112))
	u = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u != 0 {
		goto a5
	}
	cU = 0
	goto Q
W:
	*(*int32)(unsafe.Add(a, uint32(aL))) = bK + 1
	V = bL
	W = aL
	goto X
a6:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741824 <= bJ {
		V = ae
		W = aK
		goto X
	}
	bK = bJ
	bL = ae
	aL = aK
	goto W
V:
	if U < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eb = m.G1
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+104371, b+64)
	a = m.M
	goto i
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bF == 2 {
		goto a6
	}
	U = bF
	goto V
a8:
	if U < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bG = m.G1
	if U == 1 {
		goto a9
	}
	bH = 21920
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG + bH
	ef = m.G22
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, bG+45284, b+80)
	a = m.M
	goto i
a9:
	bH = 104833
	goto ba
a5:
	C = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if C == 0 {
		cU = 1
		goto Q
	}
	bQ = 0
	ej = m.T0[aM].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ek = Fn1016(m, ej, 2)
	a = m.M
	if ek < bQ {
		goto a1
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		X = u
		Y = C
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		X = u
		Y = C
		goto k
	}
	bT = j
	bU = u
	bV = C
	goto Y
aX:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if b0 <= b1 {
		b4 = b1
		goto aY
	}
	k = h
	l = c
	n = b0
	o = 1016
	goto a
l:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = m.G29
	if cc != er {
		goto bb
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G29
	if ag != es {
		goto bc
	}
	fK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fL = *(*float64)(unsafe.Add(a, uint32(c)+8))
	et = m.Env.PyFloat_FromDouble(m, base.F64_sub(fK, fL))
	a = m.M
	q = et
b:
	if q == 0 {
		goto e
	}
	e = q
m:
	fc = m.G9
	if e == fc {
		goto ag
	}
	fd = m.G10
	if e == fd {
		goto ag
	}
	fe = m.G5
	if e != fe {
		goto bd
	}
ag:
	ff = m.G9
	cB = base.B2i32(e == ff)
be:
	if cB == 0 {
		goto bf
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fg = m.G27
	if aP != fg {
		goto bg
	}
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		r = t
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
	r = t
ah:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[29])))
	v = m.Env.PyUnicode_Join(m, ft, e)
	a = m.M
	if v != 0 {
		goto bh
	}
	D = 0
	E = h
	F = c
	G = e
	H = 1023
	P = r
	goto j
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto l
e:
	w = 1019
	x = h
	y = c
	z = 0
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	e = d
	goto m
bb:
	eN = m.G28
	if cc != eN {
		goto bi
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = m.G28
	if aN != eO {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cn) {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(co) {
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = eP * (1 - co&3)
	if cp != 0 {
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cq {
		e = d
		goto m
	}
	aO = cq
	goto A
bc:
	eu = m.G28
	if ag != eu {
		goto bm
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cd) {
		goto bn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = ev * (1 - cd&3)
	if ce != 0 {
		goto bo
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if cf < 1073741824 {
		aO = cf
		goto A
	}
	e = d
	goto m
bm:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ey&1 == 0 {
		goto B
	}
	ez = m.G29
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+48))
	if cg == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto B
	}
	eA = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	q = eA
	goto b
C:
	fM = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ex = m.Env.PyFloat_FromDouble(m, base.F64_sub(fM, aS))
	a = m.M
	q = ex
	goto b
bo:
	aS = base.F64_convert_i32_s(ce)
	goto C
bn:
	dE = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dE, float64(-1)) != 0 {
		aS = dE
		goto C
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		aS = float64(-1)
		goto C
	}
	goto e
B:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if ci == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if cj == 0 {
		goto n
	}
	eB = m.G37
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if eB != ck {
		q = ck
		goto b
	}
	eC = m.G37
	cl = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < cl {
		goto n
	}
	eD = m.G37
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = cm
	if cm != 0 {
		goto n
	}
	eE = m.G37
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 45
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eG
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 176
	eK = m.G12
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, eJ+104678, b+32)
	a = m.M
	goto e
bi:
	fb = m.Env.PyNumber_Subtract(m, d, c)
	a = m.M
	q = fb
	goto b
D:
	cv = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if cv == 0 {
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if cw == 0 {
		goto o
	}
	eZ = m.G37
	cx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if eZ != cx {
		q = cx
		goto b
	}
	e0 = m.G37
	cy = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < cy {
		goto o
	}
	e1 = m.G37
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = cz
	if cz != 0 {
		goto o
	}
	e2 = m.G37
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 45
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 176
	e8 = m.G12
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, e7+104678, b+48)
	a = m.M
	goto e
bj:
	eV = m.G29
	if aN != eV {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cu) {
		goto bp
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = base.F64_convert_i32_s(eW * (1 - cu&3))
aj:
	fN = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eY = m.Env.PyFloat_FromDouble(m, base.F64_sub(aT, fN))
	a = m.M
	q = eY
	goto b
ai:
	eT = m.G28
	cs = *(*int32)(unsafe.Add(a, uint32(eT)+48))
	if cs == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto D
	}
	eU = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	q = eU
	goto b
bk:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eS&1 == 0 {
		goto ai
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr < 1073741824 {
		aO = cr
		goto A
	}
	e = d
	goto m
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eR = m.Env.PyLong_FromSsize_t(m, eQ*(1-cn&3)-cp)
	a = m.M
	q = eR
	goto b
bp:
	dF = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(dF, float64(-1)) != 0 {
		aT = dF
		goto aj
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX != 0 {
		goto e
	}
	aT = float64(-1)
	goto aj
bd:
	cA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto be
	}
	w = 1020
	x = h
	y = c
	z = e
	goto c
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if cD <= 1073741823 {
		goto bq
	}
	I = h
	J = c
	K = e
	L = h
	goto x
bg:
	fh = m.G28
	if aP != fh {
		goto br
	}
	fi = m.G28
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	ah = fk
ak:
	if ah != 0 {
		r = ah
		goto ah
	}
	w = 1022
	x = h
	y = c
	z = e
	goto c
br:
	fl = m.G29
	if aP == fl {
		fm = m.G29
		fn = *(*int32)(unsafe.Add(a, uint32(fm)+44))
		fo = m.T0[fn].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		ah = fo
		goto ak
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[28])))
	fr = m.Env.PyObject_Format(m, t, fq)
	a = m.M
	ah = fr
	goto ak
bq:
	*(*int32)(unsafe.Add(a, uint32(h))) = cD + 1
	I = h
	J = c
	K = e
	L = h
	goto x
bh:
	aQ = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	fx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cF = 25
	cG = 31
	cH = 2
	cI = 7
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Z = Fn1036(m, b+176, 5, fx+fy+162, cE<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(cE)>>(uint(cH)%32))&cI|(cJ<<(uint(cF)%32)>>(uint(cG)%32)+int32(uint32(cJ)>>(uint(cH)%32))&cI))
	a = m.M
	if Z == 0 {
		D = v
		E = h
		F = c
		G = e
		H = 1022
		P = r
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto al
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Z
	fz = m.G22
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	aa = Fn878(m, fA, b+172, -2147483647)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto an
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	ai = 1021
	if aa == 0 {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	cQ = 0
	Fn905(m, aa, cQ, cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		w = ai
		x = h
		y = c
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = ai
	x = h
	y = c
	z = e
	goto c
aM:
	cY = 104833
	goto aN
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 29111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 21920
	dh = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+104287, b)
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
	Fn1222(m, dc+29078, 503, dc+1806)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 29111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 21920
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+104287, b+32)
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
	dl = Fn1434(m, l3, a0, b+56, b+72, l2, ae, dk+29111)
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
	dg = Fn1434(m, l3, a0, b+56, b+72, l2, ae, df+29111)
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
	Fn1222(m, c2+29078, f, c2+1806)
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
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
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
	dz = m.G21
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
	c = Fn1211(m, D, bl, bm, bn)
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
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn1225(m, aB)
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
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[41])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[41])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[42])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[42])))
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
	bD = Fn1479(m, p, q)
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
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[43])))
	l = Fn1209(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 512
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[44])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[41])))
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
	dU = m.G21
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
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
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
	Fn1174(m, bV)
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
	Fn1263(m, G, b5, b5)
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
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[45])))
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
	cj = Fn1471(m, s, t)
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
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43])))
	n = Fn1209(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 515
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[46])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[42])))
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
	eh = m.G21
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
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[45])))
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
	Fn1263(m, H, cK, cK)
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
	Fn1174(m, ah)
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
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dD, b, dE, ao, ap, a3, dF, dG, t, Y, dH, dI, dJ, Z, a4 int32
	var g, a5, a6, a7, dK, aq, dL, E, a8, aa, dM, dN, dO, a9, ba, bb int32
	var dP, dQ, dR, ar, bc, F, bd, be, bf, bg, bh, dS, as, dT, G, bi int32
	var bj, dU, dV, dW, at, H, bk, bl, bm, bn, bo, dX, dY, bp, bq, dZ int32
	var d0, ab, br, bs, c, bt, d1, au, d2, ac, bu, bv, d3, d4, d5, bw int32
	var bx, by, d6, av, d7, I, bz, bA, d8, d9, ea, bB, n, eb, ec, aw int32
	var ax, bC, bD, bE, bF, A, J, bG, bH, ed, bI, bJ, bK, bL, ay, K int32
	var u, ee, ef, ad, az, bM, bN, bO, bP, bQ, B, L, bR, k, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, eg, eh, ei, ej, b0, b1, b2, b3, b4, b5 int32
	var ek, b6, el, aA, em, N, b7, b8, en, eo, ep, aB, b9, ca, eq, aC int32
	var er, O, cb, cc, es, et, eu, cd, aD, ev, aE, ew, P, ce, cf, ex int32
	var ey, ez, cg, aF, ch, ci, aG, cj, ck, cl, eA, eB, cm, aH, s, eC int32
	var aI, v, eD, cn, aJ, co, aK, cp, eE, C, o, p, eF, cq, eG, cr int32
	var eH, eI, D, eJ, Q, eK, eL, eM, eN, cs, ae, ct, cu, cv, cw, cx int32
	var cy, cz, cA, eO, eP, cB, cC, w, cD, eQ, eR, cE, cF, cG, aL, cH int32
	var cI, aM, cJ, cK, aN, cL, cM, cN, cO, eS, eT, aO, aP, cP, cQ, cR int32
	var R, af, aQ, S, cS, cT, q, aR, eU, aS, eV, cU, eW, eX, cV, aT int32
	var eY, eZ, e0, e1, cW, aU, T, cX, cY, e2, e3, h, cZ, c0, c1, aV int32
	var U, V, e4, c2, c3, c4, c5, aW, e5, i, x, c6, c7, e6, ag, ah int32
	var aX, r, aY, c8, e7, c9, da, aZ, e8, W, a0, db, e9, dc, dd, fa int32
	var de, ai, aj, a1, df, fb, dg, dh, fc, di, fd, fe, ff, dj, dk, dl int32
	var dm, dn, do, dp, d, e, f, ak, dq, dr, ds, dt, y, z, al, du int32
	var dv, am, dw, dx, dy, l, j, dz, dA, an, dB, dC, X int32
	var fg int64
	_, _ = dJ, dO
	a2 = 0
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	dE = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	if l3 == a2 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto e
	}
	if ao == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 56513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 104833
	dM = m.G12
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, aa+104287, b)
	a = m.M
e:
	bc = m.G1
	Fn1622(m, bc+56494, 379, bc+2331)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
b:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto y
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		X = j
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		X = j
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	X = j
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dy = m.G1
	Fn1622(m, dy+56494, z, dy+2331)
	a = m.M
	l = y
	j = 0
	goto b
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if d == 0 {
		y = e
		z = f
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		y = e
		z = f
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		y = e
		z = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = e
	z = f
	goto c
z:
	d = 0
	e = g
	f = 380
	goto a
g:
	y = g
	z = 380
	goto c
A:
	bd = m.Env.PyObject_IsInstance(m, g, F)
	a = m.M
	if bd == -1 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	if bd == bg {
		goto ak
	}
	c = g
m:
	bt = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[48])))
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[49])))
	d2 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, d1, au, d2)
	a = m.M
	if ac == 0 {
		goto al
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
an:
	by = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48])))
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[50])))
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d6, av, d7)
	a = m.M
	if I == 0 {
		goto ao
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		n = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	n = I
C:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = m.G21
	if eb == ec {
		goto ap
	}
	A = 0
	J = n
	bG = b + 76
	bH = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	ed = Fn1628(m, J, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if A == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	ay = 383
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K != 0 {
		goto ar
	}
	d = 0
	e = c
	f = ay
	goto a
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto E
	}
	dP = m.G16
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bb, dQ)
	a = m.M
	if dR != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
au:
	if t == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
o:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	a7 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[51])))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dK, aq, dL)
	a = m.M
	if E == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = E
	goto A
w:
	if l2 != 1 {
		goto aj
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	g = Z
	goto o
x:
	dF = m.G1
	dG = Fn1721(m, l3, l1+l2<<2, b+72, b+56, l2, ao, dF+56513)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dG < 0 {
		goto au
	}
	if l2 != 0 {
		g = t
		goto o
	}
	if t != 0 {
		g = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 56513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 104833
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, Y+104287, b+32)
	a = m.M
	goto e
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto x
E:
	ar = Fn1634(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		F = ar
		goto A
	}
	goto g
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ak:
	bh = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[52])))
	dT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, as, dT)
	a = m.M
	if G == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = G
aB:
	bk = m.Env.PyObject_IsInstance(m, g, H)
	a = m.M
	if bk == -1 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	if bk == bn {
		goto aC
	}
	c = g
	goto m
az:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dU = m.G16
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bj, dV)
	a = m.M
	if dW != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
G:
	at = Fn1634(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	if at == 0 {
		goto g
	}
	H = at
	goto aB
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	if !(0 <= dX) {
		c = g
		goto m
	}
	dY = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[53])))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if bq == 0 {
		goto aE
	}
	dZ = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	ab = dZ
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	if ab != 0 {
		goto aG
	}
	y = g
	z = 381
	goto c
aE:
	d0 = m.Env.PyObject_GetAttr(m, g, bp)
	a = m.M
	ab = d0
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = ab
	goto m
I:
	d = dp
	e = c
	f = 383
	goto a
p:
	dp = 0
	goto I
al:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto J
	}
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bv, d4)
	a = m.M
	if d5 != 0 {
		goto aH
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	dp = bw
	goto I
J:
	bx = Fn1634(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	if bx == 0 {
		goto p
	}
	goto an
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aI
	}
	d8 = m.G16
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bA, d9)
	a = m.M
	if ea == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bB = Fn1634(m, av)
	a = m.M
	if bB == 0 {
		goto p
	}
	n = bB
	goto C
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	A = ax
	J = aw
	bG = b + 72
	bH = 2
	goto aq
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ef = m.G21
	if ee == ef {
		goto aL
	}
	bQ = b + 76
	B = 0
	L = u
	bR = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	k = Fn1628(m, L, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if B == 0 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	if k == bZ {
		d = bW
		e = c
		f = ay
		goto a
	}
	eg = m.G9
	if k == eg {
		goto N
	}
	eh = m.G10
	if k == eh {
		goto N
	}
	ei = m.G5
	if k != ei {
		goto aN
	}
N:
	ej = m.G9
	b2 = base.B2i32(k == ej)
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ek = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[48])))
	if b2 == b5 {
		goto aP
	}
	el = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[54])))
	em = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aA, em)
	a = m.M
	if N == 0 {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	b9 = N
aS:
	ca = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[48])))
	aC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[55])))
	er = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aC, er)
	a = m.M
	if O == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	R = O
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aQ = Fn1628(m, R, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	S = 384
	if aQ == af {
		d = af
		e = c
		f = S
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	if q == 0 {
		d = af
		e = c
		f = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b9
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	eU = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[56])))
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cU == aR {
		goto aW
	}
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+11065)
	a = m.M
	if eX != 0 {
		goto d
	}
	cV = 0
	aT = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, aS, q, cV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT == cV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	T = aT
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[57])))
	h = m.Env.PyUnicode_Join(m, e3, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h != 0 {
		goto aZ
	}
	d = 0
	e = c
	f = S
	goto a
aL:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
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
	bQ = b + 72
	B = az
	L = ad
	bR = 2
	goto aM
aN:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b1 < b0 {
		d = b0
		e = c
		f = ay
		goto a
	}
	b2 = b1
	goto aO
S:
	y = c
	z = 384
	goto c
aP:
	ev = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[52])))
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aE, ew)
	a = m.M
	if P == 0 {
		goto a2
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ch = P
a4:
	ci = m.Env.PyObject_IsInstance(m, c, ch)
	a = m.M
	if ci == -1 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	if ci == cl {
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	if eA != eB {
		goto a6
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	cN = c
a8:
	cO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[58])))
	eT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[59])))
	aO = m.Env.PyUnicode_Replace(m, cN, eS, eT, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aO == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cP {
		goto W
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ
	if cQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	l = c
	j = aO
	goto b
aQ:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b8, eo)
	a = m.M
	if ep != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
X:
	aB = Fn1634(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	if aB == 0 {
		goto S
	}
	b9 = aB
	goto aS
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto Y
	}
	es = m.G16
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cc, et)
	a = m.M
	if eu != 0 {
		goto ba
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	d = cd
	e = c
	f = 384
	goto a
Y:
	aD = Fn1634(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD != 0 {
		R = aD
		goto aV
	}
	d = 0
	e = c
	f = 384
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
V:
	d = 0
	e = c
	f = 388
	goto a
a5:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aI = eC
bb:
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	if v == 0 {
		goto bc
	}
	eD = m.G5
	if v != eD {
		goto bd
	}
bc:
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cn != 0 {
		aI = cn
		goto bb
	}
	aJ = 0
	C = aJ
	o = aJ
	p = aJ
be:
	eF = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[60])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cr == 0 {
		goto bf
	}
	eH = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	D = eH
bg:
	if D != 0 {
		goto bh
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1608(m, eJ)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn1608(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	eL = m.G4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = Fn1621(m, s, eM)
	a = m.M
	if eN != 0 {
		goto bi
	}
	Fn1624(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 391
	goto a
a6:
	aH = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if aH != 0 {
		cN = aH
		goto a8
	}
	goto V
T:
	d = 0
	e = c
	f = 386
	goto a
a2:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto Z
	}
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cf, ey)
	a = m.M
	if ez != 0 {
		goto bj
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	d = cg
	e = c
	f = 386
	goto a
Z:
	aF = Fn1634(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if aF == 0 {
		goto T
	}
	ch = aF
	goto a4
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bd:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = co + 1
bk:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cp + 1
bl:
	eE = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	C = v
	o = aK
	p = eE
	goto be
bf:
	eI = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	D = eI
	goto bg
bi:
	cA = m.G1
	Fn1622(m, cA+56494, 391, cA+2331)
	a = m.M
	Fn1623(m, s, b+64, b+60, b+68)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = m.G27
	if eO != eP {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		w = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
	w = c
aa:
	cD = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	eR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[59])))
	cE = m.Env.PyUnicode_Replace(m, w, eQ, eR, int32(-1))
	a = m.M
	if cE != 0 {
		goto bn
	}
	Fn1624(m, s, o, C, p)
	a = m.M
	d = w
	e = c
	f = 394
	goto a
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = C
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ae == ct {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if o == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if p == 0 {
		l = c
		j = D
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		l = c
		j = D
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		l = c
		j = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = c
	j = D
	goto b
bm:
	cC = m.Env.PyObject_Str(m, c)
	a = m.M
	if cC != 0 {
		w = cC
		goto aa
	}
	Fn1624(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 394
	goto a
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn1624(m, s, o, C, p)
	a = m.M
	l = c
	j = cE
	goto b
d:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	d = do
	e = c
	f = S
	goto a
aW:
	cW = 0
	aU = m.Env.PyObject_Call(m, aS, q, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if aU == cW {
		d = aR
		e = c
		f = S
		goto a
	}
	T = aU
	goto aY
aX:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G19
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+43629)
	a = m.M
	goto d
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[61])))
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[62])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = 7
	c3 = e4 + c2
	c4 = c1<<25>>31 + int32(uint32(c1)>>2)&c2
	c5 = 4
	if c4 < c5 {
		goto bo
	}
	aW = c5
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(aV+166272+aW<<2)))
	i = m.Env.PyUnicode_New(m, c3, e5)
	a = m.M
	if i == 0 {
		goto d
	}
	x = aW >> 1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c6&32 == 0 {
		goto bq
	}
	if c6&64 != 0 {
		goto br
	}
	c7 = 28
bs:
	ag = i + c7
bt:
	ah = int32(base.Ui32(int32(2147483647)) >> (uint(x) % 32))
	if ah < c3 {
		goto h
	}
	aX = int32(1) << (uint(x) % 32)
	r = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if r == 0 {
		goto t
	}
	if ah < r {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aY&32 == 0 {
		goto bu
	}
	if aY&64 != 0 {
		goto bv
	}
	c8 = 28
bw:
	c9 = V + c8
bx:
	if int32(uint32(aY)>>2)&7 != aX {
		goto by
	}
	da = r << (uint(x) % 32)
	if da == 0 {
		goto t
	}
	base.MemoryCopy(m, ag, c9, da)
t:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		ai = r
		goto ag
	}
	if ah-W < r {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a0&32 == 0 {
		goto bz
	}
	if a0&64 != 0 {
		goto bA
	}
	db = 28
bB:
	dc = h + db
bC:
	if int32(uint32(a0)>>2)&7 == aX {
		goto bD
	}
	dd = 0
	fa = m.Env.PyUnicode_CopyCharacters(m, i, r, h, dd, W)
	a = m.M
	if dd <= fa {
		goto u
	}
v:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
bo:
	aW = c4
	goto bp
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ag = e6
	goto bt
br:
	c7 = 20
	goto bs
i:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	l = c
	j = i
	goto b
h:
	fd = m.G1
	fe = m.G30
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+47128)
	a = m.M
	goto v
bu:
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	c9 = e7
	goto bx
bv:
	c8 = 20
	goto bw
by:
	aZ = 0
	e8 = m.Env.PyUnicode_CopyCharacters(m, i, aZ, V, aZ, r)
	a = m.M
	if e8 < aZ {
		goto v
	}
	goto t
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aj == 0 {
		goto i
	}
	if ah-aj < ai {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if a1&32 == 0 {
		goto bE
	}
	if a1&64 != 0 {
		goto bF
	}
	df = 28
bG:
	dg = U + df
bH:
	if int32(uint32(a1)>>2)&7 == aX {
		goto bI
	}
	dh = 0
	fc = m.Env.PyUnicode_CopyCharacters(m, i, ai, U, dh, aj)
	a = m.M
	if fc < dh {
		goto v
	}
	goto i
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dc = e9
	goto bC
bA:
	db = 20
	goto bB
u:
	ai = W + r
	goto ag
bD:
	de = W << (uint(x) % 32)
	if de == 0 {
		goto u
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(r<<(uint(x)%32))), dc, de)
	goto u
bE:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+28))
	dg = fb
	goto bH
bF:
	df = 20
	goto bG
bI:
	di = aj << (uint(x) % 32)
	if di == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(ai<<(uint(x)%32))), dg, di)
	goto i
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, el, b, em, aT, aU, bx, en, eo, J, aA, ep, eq, er, aB, by int32
	var F, bz, es, aV, et, ae, bA, aC, eu, ev, ew, bB, bC, bD, ex, ey int32
	var ez, bE, w, eA, eB, aW, aX, bF, bG, bH, bI, U, af, bJ, bK, c int32
	var bL, bM, bN, bO, bP, eC, aY, eD, ag, bQ, bR, bS, eE, eF, eG, aZ int32
	var eH, a0, ah, bT, bU, eI, a1, eJ, ai, bV, bW, eK, eL, eM, bX, j int32
	var bY, eN, a2, eO, aj, bZ, b0, eP, eQ, eR, b1, x, eS, eT, a3, a4 int32
	var b2, b3, b4, b5, V, ak, b6, b7, W, b8, b9, ca, cb, a5, al, cc int32
	var cd, eU, eV, a6, a7, ce, cf, cg, ch, ci, X, cj, am, ck, cl, cm int32
	var cn, co, cp, cq, aD, cr, cs, ct, cu, cv, eW, a8, eX, an, cw, cx int32
	var eY, eZ, e0, cy, y, e1, e2, a9, ba, cz, cA, cB, cC, cD, ao, Y int32
	var cE, t, cF, cG, cH, cI, e3, e4, e5, e6, cJ, cK, cL, cM, cN, d int32
	var cO, e7, bb, e8, ap, cP, cQ, e9, fa, fb, cR, z, fc, fd, bc, bd int32
	var cS, cT, cU, cV, aq, Z, cW, cX, k, cY, cZ, c0, c1, K, be, c2 int32
	var c3, fe, ff, c4, c5, c6, aE, fg, c7, fh, bf, aF, aG, aH, c8, e int32
	var aI, ar, c9, l, h, A, fi, fj, da, fk, bg, db, bh, dc, dd, bi int32
	var bj, de, df, fl, fm, fn, dg, dh, di, dj, dk, dl, aJ, o, dm, dn int32
	var do, fo, bk, fp, as, dp, dq, fq, fr, fs, dr, B, ft, fu, bl, bm int32
	var ds, dt, du, dv, aa, at, dw, dx, n, dy, dz, dA, dB, dC, fv, fw int32
	var dD, dE, dF, aK, fx, dG, fy, aL, bn, aM, aN, dH, aO, i, au, G int32
	var u, fz, fA, dI, fB, bo, dJ, bp, dK, bq, dL, br, dM, dN, fC, fD int32
	var fE, dO, dP, bs, H, dQ, dR, fF, bt, dS, fG, fH, bu, dT, fI, dU int32
	var aP, aQ, aR, bv, L, N, O, P, dV, dW, Q, R, S, dX, dY, dZ int32
	var d0, d1, d2, p, v, q, r, s, d3, d4, d5, d6, d7, d8, d9, ea int32
	var C, D, E, eb, ec, ed, ee, f, g, ef, ab, ac, ad, av, aw, ax int32
	var eg, eh, T, I, aS, ei, ej, ek, ay, az int32
	var fJ int64
	_, _ = er, ew
	bw = 0
	el = m.G0
	b = el - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	em = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
	if l3 == bw {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 19895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 104833
	eu = m.G12
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, aC+104287, b)
	a = m.M
c:
	ek = m.G1
	Fn1622(m, ek+19876, 616, ek+2331)
	a = m.M
	ay = 0
	az = b
g:
	m.G0 = az + 64
	return ay
h:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if aS == 0 {
		ay = T
		az = I
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		ay = T
		az = I
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		ay = T
		az = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ay = T
	az = I
	goto g
l:
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		T = av
		I = aw
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		T = av
		I = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	T = av
	I = aw
	goto h
e:
	if ad == 0 {
		T = ab
		I = ac
		goto h
	}
	av = ab
	aw = ac
	ax = ad
	goto l
a:
	ef = m.G1
	Fn1622(m, ef+19876, g, ef+2331)
	a = m.M
	ab = 0
	ac = b
	ad = f
	goto e
m:
	f = 0
	g = 621
	goto a
n:
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eB = m.G21
	if eA == eB {
		goto ay
	}
	U = 0
	af = w
	bJ = b + 60
	bK = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = Fn1628(m, af, bJ, bK)
	a = m.M
	if U == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	if c == 0 {
		goto m
	}
	bP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[48])))
	aY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aY, eD)
	a = m.M
	if ag == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bQ < 1073741824 {
		goto aB
	}
	if c == ag {
		goto p
	}
I:
	cv = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[48])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[49])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a8, eX)
	a = m.M
	if an == 0 {
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		y = an
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	y = an
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e2 = m.G21
	if e1 == e2 {
		goto aD
	}
	cD = b + 60
	ao = y
	Y = 0
	cE = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn1628(m, ao, cD, cE)
	a = m.M
	if Y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	if t != 0 {
		goto aF
	}
	f = c
	g = 624
	goto a
aG:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aH
	}
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bD, ey)
	a = m.M
	if ez == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bE = Fn1634(m, aV)
	a = m.M
	if bE == 0 {
		goto m
	}
	w = bE
	goto n
aI:
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
r:
	bz = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[48])))
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[50])))
	et = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, es, aV, et)
	a = m.M
	if ae == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		w = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
	w = ae
	goto n
F:
	if l2 != 1 {
		goto ax
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	F = aB
	goto r
G:
	en = m.G1
	eo = Fn1721(m, l3, l1+l2<<2, b+56, b+52, l2, aT, en+19895)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eo < 0 {
		goto aI
	}
	if l2 != 0 {
		F = J
		goto r
	}
	if J != 0 {
		F = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 19895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 104833
	ep = m.G12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, aA+104287, b+32)
	a = m.M
	goto c
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	goto G
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bG + 1
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	U = aX
	af = aW
	bJ = b + 56
	bK = 2
	goto az
d:
	if D == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		f = c
		g = E
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		f = c
		g = E
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		f = c
		g = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = c
	g = E
	goto a
M:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	C = d7
	D = d8
	E = d9
	goto d
p:
	bU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[48])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[65])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eI, a1, eJ)
	a = m.M
	if ai == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		j = ai
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV + 1
	j = ai
N:
	bY = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[48])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[55])))
	eO = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a2, eO)
	a = m.M
	if aj == 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		x = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	x = aj
O:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eT = m.G21
	if eS == eT {
		goto aP
	}
	V = 0
	ak = x
	b6 = b + 60
	b7 = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = Fn1628(m, ak, b6, b7)
	a = m.M
	if V == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if W == 0 {
		goto u
	}
	a5 = 0
	al = Fn1731(m, W, a5, a5)
	a = m.M
	if al == a5 {
		aD = W
		goto Q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G21
	if eU == eV {
		goto aR
	}
	ci = b + 60
	X = 0
	cj = -2147483647
	am = j
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	ck = Fn1628(m, am, ci, cj)
	a = m.M
	if X == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	if ck != 0 {
		av = ck
		aw = b
		ax = c
		goto l
	}
	f = c
	g = 623
	goto a
U:
	if 1073741823 < a0 {
		goto V
	}
	bT = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto I
	}
	goto p
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	eE = m.G16
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bS, eF)
	a = m.M
	if eG != 0 {
		goto aT
	}
	f = c
	g = 622
	goto a
aB:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR
	a0 = bR
	ah = ag
	goto U
W:
	aZ = Fn1634(m, aY)
	a = m.M
	if aZ != 0 {
		goto aU
	}
	f = c
	g = 622
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = eH
	ah = aZ
	goto U
V:
	if c != ah {
		goto I
	}
	goto p
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto X
	}
	eK = m.G16
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bW, eL)
	a = m.M
	if eM != 0 {
		goto aV
	}
	f = c
	g = 623
	goto a
X:
	bX = Fn1634(m, a1)
	a = m.M
	if bX != 0 {
		j = bX
		goto N
	}
	f = c
	g = 623
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto aW
	}
	C = 0
	D = aD
	E = 623
	goto d
u:
	aD = 0
	goto Q
aO:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eP = m.G16
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, b0, eQ)
	a = m.M
	if eR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn1634(m, a2)
	a = m.M
	if b1 == 0 {
		goto u
	}
	x = b1
	goto O
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	V = a4
	ak = a3
	b6 = b + 56
	b7 = 2
	goto aQ
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ci = b + 56
	X = a7
	cj = 2
	am = a6
	goto aS
aW:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 623
	cu = 0
	if cs != 0 {
		C = cu
		D = aD
		E = ct
		goto d
	}
	d7 = cu
	d8 = aD
	d9 = ct
	ea = j
	goto M
aC:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aa
	}
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto a2
	}
	f = c
	g = 624
	goto a
aa:
	cy = Fn1634(m, a8)
	a = m.M
	if cy != 0 {
		y = cy
		goto J
	}
	f = c
	g = 624
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
a3:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
a4:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cD = b + 56
	ao = a9
	Y = ba
	cE = 2
	goto aE
aF:
	e3 = m.G9
	if t == e3 {
		goto ac
	}
	e4 = m.G10
	if t == e4 {
		goto ac
	}
	e5 = m.G5
	if t != e5 {
		goto a5
	}
ac:
	e6 = m.G9
	cL = base.B2i32(t == e6)
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	if cL == 0 {
		goto a7
	}
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto a8
	}
	f = c
	g = 625
	goto a
b:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto ae
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if s == 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		C = p
		D = q
		E = r
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d7 = p
	d8 = q
	d9 = r
	ea = s
	goto M
af:
	d2 = 0
	p = d2
	v = dZ
	q = d2
	r = d0
	s = d1
	goto b
a5:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a6
	}
	dZ = t
	d0 = 624
	d1 = cJ
	goto af
ag:
	dZ = d
	d0 = 625
	d1 = 0
	goto af
i:
	if S == 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = Q
	v = d
	q = R
	r = K
	s = e
	goto b
f:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		Q = L
		R = O
		S = P
		goto i
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	if dW != 0 {
		Q = L
		R = O
		S = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = L
	R = O
	S = P
	goto i
w:
	bv = 0
	if aP == bv {
		Q = bv
		R = aQ
		S = aR
		goto i
	}
	L = bv
	N = aP
	O = aQ
	P = aR
	goto f
ah:
	dU = 0
	L = dU
	N = o
	O = dU
	P = h
	goto f
a7:
	bu = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bu != 0 {
		goto a9
	}
	f = c
	g = 627
	goto a
a8:
	cO = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[48])))
	bb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[55])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bb, e8)
	a = m.M
	if ap == 0 {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cP {
		z = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP + 1
	z = ap
ai:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fd = m.G21
	if fc == fd {
		goto bb
	}
	aq = z
	Z = 0
	cW = b + 60
	cX = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	k = Fn1628(m, aq, cW, cX)
	a = m.M
	if Z == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	K = 625
	be = 0
	if k != 0 {
		goto bd
	}
	c2 = 0
	p = c2
	v = d
	q = be
	r = K
	s = c2
	goto b
ba:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto be
	}
	e9 = m.G16
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cQ, fa)
	a = m.M
	if fb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cR = Fn1634(m, bb)
	a = m.M
	if cR == 0 {
		goto ag
	}
	z = cR
	goto ai
bb:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS + 1
bf:
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	aq = bc
	Z = bd
	cW = b + 56
	cX = 2
	goto bc
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fe = m.G32
	if c3 == fe {
		goto bh
	}
	ff = m.G31
	if c3 != ff {
		goto bi
	}
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c4 <= 1073741823 {
		goto bj
	}
	e = k
	aI = 0
	ar = 0
y:
	c9 = 0
	l = c9
	h = c9
	A = aI
z:
	if ar != 0 {
		goto bk
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = m.G32
	da = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != fj {
		goto bl
	}
	if da <= A {
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(fk+A<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if db < 1073741824 {
		dd = db
		bi = bg
		goto al
	}
	bj = bg
am:
	aJ = A + 1
	o = bj
bm:
	if l == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	do = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[48])))
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[65])))
	fp = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bk, fp)
	a = m.M
	if as == 0 {
		goto bn
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		B = as
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dp + 1
	B = as
an:
	ft = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fu = m.G21
	if ft == fu {
		goto bo
	}
	aa = 0
	at = B
	dw = -2147483647
	dx = b + 60
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	n = Fn1628(m, at, dx, dw)
	a = m.M
	if aa == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if n != 0 {
		goto bq
	}
	L = 0
	N = o
	O = 0
	P = h
	goto f
ap:
	if 1073741823 < bf {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	c8 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = aF
	aI = aG
	ar = aH
	goto y
bi:
	aE = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aE != 0 {
		goto br
	}
	p = k
	v = d
	q = be
	r = K
	s = 0
	goto b
bj:
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	c6 = 0
	bf = c5
	aF = k
	aG = c6
	aH = c6
	goto ap
br:
	fg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if c7 == 0 {
		p = k
		v = d
		q = be
		r = K
		s = aE
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = fh
	aF = aE
	aG = -1
	aH = c7
	goto ap
bs:
	aP = o
	aQ = i
	aR = H
	goto w
j:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if l == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if h == 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ab = d
	ac = b
	ad = c
	goto e
bk:
	de = m.T0[ar].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if de != 0 {
		aJ = A
		o = de
		goto bm
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto j
	}
	fl = m.G23
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn1655(m, df, fm)
	a = m.M
	if fn != 0 {
		goto bt
	}
	aP = l
	aQ = 0
	aR = h
	goto w
al:
	*(*int32)(unsafe.Add(a, uint32(bi))) = dd + 1
	bj = bi
	goto am
bl:
	if da <= A {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16+A<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dc {
		bj = bh
		goto am
	}
	dd = dc
	bi = bh
	goto al
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bn:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bu
	}
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, dq, fr)
	a = m.M
	if fs == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dr = Fn1634(m, bk)
	a = m.M
	if dr == 0 {
		goto ah
	}
	B = dr
	goto an
bo:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ds {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ds + 1
bv:
	dt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dt + 1
bw:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	aa = bm
	at = bl
	dw = 2
	dx = b + 56
	goto bp
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fv = m.G32
	if dC == fv {
		goto bx
	}
	fw = m.G31
	if dC != fw {
		goto by
	}
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if dD <= 1073741823 {
		goto bz
	}
	aO = 0
	i = n
	au = 0
D:
	G = aO
	u = h
as:
	if au != 0 {
		goto bA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G32
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fz != fA {
		goto bB
	}
	if dI <= G {
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fB+G<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dJ < 1073741824 {
		bq = bo
		dL = dJ
		goto at
	}
	br = bo
au:
	bs = G + 1
	H = br
bC:
	if u == 0 {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fF <= bt {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fG+bt<<2))) = H
	G = bs
	u = H
	goto as
av:
	if 1073741823 < bn {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	dH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aL
	i = aM
	au = aN
	goto D
by:
	aK = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aK != 0 {
		goto bF
	}
	L = n
	N = o
	O = 0
	P = h
	goto f
bz:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	dF = 0
	aL = dF
	bn = dE
	aM = n
	aN = dF
	goto av
bF:
	fx = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if dG == 0 {
		L = n
		N = o
		O = aK
		P = h
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = -1
	bn = fy
	aM = aK
	aN = dG
	goto av
k:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		l = o
		h = u
		A = aJ
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		l = o
		h = u
		A = aJ
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = o
	h = u
	A = aJ
	goto z
bA:
	dM = m.T0[au].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dM != 0 {
		bs = G
		H = dM
		goto bC
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto k
	}
	fC = m.G23
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = Fn1655(m, dN, fD)
	a = m.M
	if fE != 0 {
		goto bG
	}
	aP = o
	aQ = i
	aR = u
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dL + 1
	br = bq
	goto au
bB:
	if dI <= G {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dK {
		br = bp
		goto au
	}
	bq = bp
	dL = dK
	goto at
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bD:
	fH = m.Env.PyList_Append(m, d, H)
	a = m.M
	if fH == 0 {
		G = bs
		u = H
		goto as
	}
	goto bs
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
bH:
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(fI))) = F
	av = bu
	aw = b
	ax = c
	goto l
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aO, eb, bo, aP, aQ, bp, aR, bq, aS, br, aT, bs, ec, ed int32
	var bt, ai, bu, O, ee, aU, ef, aV, eg, aj, bv, aW, aX, bw, aY, bx int32
	var aZ, by, ak, bz, P, eh, bA, bB, ei, ej, ek, J, K, bC, el, em int32
	var bD, en, eo, f, bE, bF, bG, ep, eq, er, es, k, bH, et, bI, eu int32
	var bJ, ev, ew, h, al, bK, ex, ey, ez, Q, bL, eA, eB, a0, a1, bM int32
	var bN, bO, bP, R, a2, bQ, bR, i, bS, bT, bU, bV, bW, eC, bX, bY int32
	var bZ, eD, eE, b0, am, b1, a3, b2, b3, b4, eF, b5, b6, b7, an, eG int32
	var eH, eI, eJ, S, eK, T, b8, eL, b9, eM, eN, ao, ap, ca, eO, a4 int32
	var eP, U, cb, cc, eQ, eR, eS, cd, l, eT, eU, a5, a6, ce, cf, cg int32
	var ch, ci, V, L, cj, ck, c, cl, cm, cn, co, cp, cq, cr, eV, eW int32
	var cs, ct, aq, cu, eX, cv, a7, cw, cx, W, eY, eZ, e0, e1, cy, cz int32
	var e2, e3, e4, ar, cA, a8, cB, cC, a9, cD, X, Y, cE, cF, g, cG int32
	var cH, e5, ba, y, Z, cI, e6, e7, cJ, cK, cL, cM, cN, d, e, cO int32
	var cP, cQ, cR, e8, e9, r, cS, cT, cU, cV, fa, fb, z, cW, cX, cY int32
	var cZ, c0, fc, bb, fd, aa, c1, c2, fe, ff, fg, c3, c4, c5, bc, fh int32
	var n, fi, fj, bd, be, c6, c7, c8, c9, da, db, N, A, fk, B, dc int32
	var ab, dd, de, df, dg, dh, di, dj, dk, dl, dm, s, t, u, v, dn int32
	var do, dp, dq, fl, dr, ds, fm, fn, fo, dt, bf, bg, bh, bi, bj, bk int32
	var bl, as, at, au, av, aw, ax, ay, du, dv, ac, ad, ae, af, ag, C int32
	var dw, dx, az, aA, aB, aC, aD, dy, dz, dA, dB, dC, aE, dD, dE, dF int32
	var dG, dH, dI, o, w, p, q, dJ, bm, D, E, F, G, dK, dL, j int32
	var H, I, dM, dN, dO, dP, dQ, dR, x, aF, dS, dT, aG, dU, dV, aH int32
	var dW, dX, aI, dY, dZ, bn, aJ, fp, fq, fr, aK, d0, d1, aL, d2, d3 int32
	var aM, d4, d5, aN, d6, d7, d8, ah int32
	var d9, fs, ft int64
	_, _, _, _, _, _ = eh, ek, e1, e4, fo, fr
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	aO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eb
	fs = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ft
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto k
	}
	if aP == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 32158
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21920
	eh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto an
	}
	bA = P + 5130
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	if l2 < 3 {
		goto ap
	}
	bB = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	ei = m.G12
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, P+104287, b)
	a = m.M
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d2 {
		goto l
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d3
	if d3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	d8 = m.G1
	Fn3081(m, d8+32131, 2146, d8+843)
	a = m.M
	ah = 0
e:
	m.G0 = b + 160
	return ah
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 32158
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 21920
	fp = m.G12
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aJ+104287, b+80)
	a = m.M
	goto k
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
ar:
	el = *(*int32)(unsafe.Add(a, uint32(b)+120))
	em = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bD = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	f = m.Env.PyObject_VectorcallMethod(m, eo, b+128, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if f != 0 {
		goto as
	}
	bG = m.G1
	Fn3081(m, bG+32131, 2164, bG+843)
	a = m.M
	x = 0
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aH == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI == 0 {
		ah = x
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		ah = x
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		ah = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ah = x
	goto e
B:
	switch l2 + -3 {
	case 0:
		aW = 0
		goto H
	case 1:
		goto at
	default:
		goto am
	}
C:
	ec = m.G1
	ed = Fn3189(m, l3, l1+l2<<2, b+128, b+112, l2, aP, ec+32158)
	a = m.M
	if ed < 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt != 0 {
		O = bt
		goto au
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	O = ai
au:
	if 2 < uint32(l2) {
		J = O
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ee != 0 {
		goto aw
	}
	bn = l2
	goto o
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto C
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto E
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto F
aw:
	aU = l2 + 1
	if aU == 3 {
		J = O
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b+112+aU<<2)))
	if ef == 0 {
		bn = aU
		goto o
	}
	aV = l2 + 2
	if aV == 3 {
		J = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if eg == 0 {
		bn = aV
		goto o
	}
	J = O
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bw + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = by + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	if aW != 0 {
		J = aW
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	J = ak
	goto c
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	aW = aj
	goto H
an:
	bA = P + 5883
	goto ao
ap:
	bB = 3
	goto aq
as:
	ep = m.G5
	if f != ep {
		goto aG
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	es = m.G5
	k = Fn3063(m, er)
	a = m.M
	if k != 0 {
		goto aH
	}
	bH = 0
	s = es
	t = 2166
	u = bH
	v = bH
b:
	dn = m.G1
	Fn3081(m, dn+32131, t, dn+843)
	a = m.M
	D = s
	E = 0
	F = u
	G = v
g:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		j = E
		H = F
		I = G
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		j = E
		H = F
		I = G
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = E
	H = F
	I = G
s:
	if H == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto t
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if I == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if j != 0 {
		goto aI
	}
	x = 0
	goto f
a:
	dJ = m.G1
	Fn3081(m, dJ+32131, w, dJ+843)
	a = m.M
	bm = 0
	if o == bm {
		j = bm
		H = p
		I = q
		goto s
	}
	D = o
	E = bm
	F = p
	G = q
	goto g
I:
	dI = 0
	o = f
	w = 2171
	p = dI
	q = dI
	goto a
J:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	o = dE
	w = dF
	p = dH
	q = dG
	goto a
h:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA <= 1073741823 {
		goto aJ
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		o = aA
		w = aB
		p = aC
		q = aD
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz == 0 {
		dD = az
		dE = aA
		dF = aB
		dG = aD
		dH = aC
		goto J
	}
	o = aA
	w = aB
	p = aC
	q = aD
	goto a
i:
	if C == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if ac == 0 {
		o = ad
		w = ae
		p = af
		q = ag
		goto a
	}
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
	goto K
L:
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv
	if dv != 0 {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = as
	ad = at
	ae = au
	af = av
	ag = ax
	C = ay
	goto i
M:
	bl = 0
	if bi == bl {
		ac = bl
		ad = bf
		ae = bg
		af = bh
		ag = bj
		C = bk
		goto i
	}
	as = bl
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	goto L
N:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	fl = Fn3204(m)
	a = m.M
	if fl != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if y != 0 {
		goto aL
	}
	ds = 21920
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dr+45284, b+64)
	a = m.M
aK:
	dt = 0
	bf = f
	bg = 2171
	bh = 0
	bi = y
	bj = dt
	bk = dt
	goto M
w:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = m.G21
	if fi == fj {
		goto aN
	}
	da = -2147483645
	db = b + 128 | 4
	N = n
	A = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	fk = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[77])))
	if B == 0 {
		dk = N
		dl = A
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dc + 1
aQ:
	ab = m.Env.PyObject_Vectorcall(m, N, db, da, B)
	a = m.M
	if A == 0 {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dh {
		goto Q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if ab != 0 {
		goto aR
	}
	dj = 0
	dk = dj
	dl = dj
aP:
	bf = z
	bg = 2178
	bh = d
	bi = dk
	bj = r
	bk = dl
	goto M
aS:
	if 1073741823 < al {
		goto R
	}
	c4 = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	c5 = m.G1
	Fn3081(m, c5+32131, 2166, c5+843)
	a = m.M
	bc = 0
	fh = m.G5
	D = fh
	E = bc
	F = bc
	G = bc
	goto g
aG:
	ca = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[71])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[72])))
	eP = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eO, a4, eP)
	a = m.M
	if U == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		l = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	l = U
S:
	eT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eU = m.G21
	if eT == eU {
		goto aU
	}
	ci = b + 132
	V = l
	L = 0
	cj = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	ck = 0
	c = Fn3071(m, V, ci, cj, ck)
	a = m.M
	if L == ck {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	cp = 2171
	cq = 0
	if c != 0 {
		goto aW
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
aH:
	et = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[79])))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bJ == 0 {
		goto aX
	}
	ev = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, k, bI)
	a = m.M
	h = ev
aY:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto aS
	}
	if 1073741823 < al {
		goto U
	}
	bK = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[80])))
	ez = m.G5
	Q = Fn3063(m, ey)
	a = m.M
	if Q != 0 {
		goto aZ
	}
	bL = 0
	az = h
	aA = ez
	aB = 2166
	aC = bL
	aD = bL
	goto K
aX:
	ew = m.Env.PyObject_GetAttr(m, k, bI)
	a = m.M
	h = ew
	goto aY
aZ:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eB = m.G21
	if eA == eB {
		goto a0
	}
	R = h
	a2 = 0
	bQ = -2147483647
	bR = b + 132
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	i = Fn3071(m, R, bR, bQ, 0)
	a = m.M
	Fn3049(m, a2)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	bW = 2166
	eC = m.G5
	if i != 0 {
		goto a2
	}
	bX = 0
	s = eC
	t = bW
	u = bX
	v = bX
	goto b
a0:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bM + 1
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	R = a0
	a2 = a1
	bQ = 2
	bR = b + 128
	goto a1
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bY + 1
a5:
	bZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	b0 = 0
	am = m.Env.PyObject_VectorcallMethod(m, eE, b+128, int32(-2147483646), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto z
	}
	a3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		b3 = a3
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2
a6:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	eF = m.G5
	b5 = 0
	if am == b5 {
		s = eF
		t = bW
		u = b0
		v = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	S = Fn3071(m, eJ, b+132, -2147483647, an)
	a = m.M
	eK = m.G5
	if S == an {
		ao = eK
		ap = an
		goto A
	}
	T = 0
	Fn3118(m, S, T, T)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	eL = m.G5
	if 1073741823 < b8 {
		ao = eL
		ap = T
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	eM = m.G5
	if b9 != 0 {
		ao = eM
		ap = T
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	eN = m.G5
	ao = eN
	ap = T
A:
	s = ao
	t = 2167
	u = ap
	v = 0
	goto b
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a7
	}
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cc, eR)
	a = m.M
	if eS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cd = Fn3084(m, a4)
	a = m.M
	if cd == 0 {
		goto I
	}
	l = cd
	goto S
aU:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ci = b + 128
	V = a5
	L = a6
	cj = 2
	goto aV
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G31
	if cr == eV {
		goto ba
	}
	eW = m.G32
	if cr != eW {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs != 2 {
		W = cs
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cu {
		cv = ct
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cu + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = eX
bc:
	a7 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cw <= 1073741823 {
		cC = cw
		a9 = a7
		cD = aq
		goto ab
	}
	X = a7
	Y = aq
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		d = X
		e = Y
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF == 0 {
		cL = c
		cM = X
		cN = Y
		goto ad
	}
	d = X
	e = Y
j:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bd:
	cR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	r = m.Env.PyObject_VectorcallMethod(m, e9, b+128, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if r != 0 {
		goto be
	}
	s = e
	t = 2172
	u = d
	v = 0
	goto b
ad:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	d = cM
	e = cN
	goto j
bb:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	y = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if y != 0 {
		goto bf
	}
	do = 0
	goto N
ab:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC + 1
	X = a9
	Y = cD
	goto ac
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bh:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= cB {
		X = a8
		Y = ar
		goto ac
	}
	cC = cB
	a9 = a8
	cD = ar
	goto ab
aa:
	if W < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eY = m.G1
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+104371, b+32)
	a = m.M
	goto h
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cx == 2 {
		goto bg
	}
	W = cx
	goto aa
bi:
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	cy = m.G1
	if W == 1 {
		goto bj
	}
	cz = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e2 = m.G22
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cy+45284, b+48)
	a = m.M
	goto h
bj:
	cz = 104833
	goto bk
bf:
	Z = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Z == 0 {
		do = 1
		goto N
	}
	cI = 0
	e6 = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e7 = Fn3202(m, e6, 2)
	a = m.M
	if !(cI <= e7) {
		as = g
		at = f
		au = 2171
		av = 0
		aw = y
		ax = cI
		ay = Z
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		d = Z
		e = y
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		d = Z
		e = y
		goto j
	}
	cL = g
	cM = Z
	cN = y
	goto ad
be:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bl:
	cV = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	z = m.Env.PyObject_VectorcallMethod(m, fb, b+128, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if z == 0 {
		s = e
		t = 2175
		u = d
		v = r
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	c0 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[71])))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[76])))
	fd = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bb, fd)
	a = m.M
	if aa == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		n = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1 + 1
	n = aa
	goto w
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aj
	}
	fe = m.G16
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, c2, ff)
	a = m.M
	if fg != 0 {
		goto bn
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
aj:
	c3 = Fn3084(m, bb)
	a = m.M
	if c3 != 0 {
		n = c3
		goto w
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c6 + 1
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	da = 4
	db = b + 128
	N = bd
	A = be
	goto aO
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		D = z
		E = ab
		F = d
		G = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm + 1
	D = z
	E = ab
	F = d
	G = r
	goto g
aL:
	ds = 104833
	goto aM
aJ:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	dC = 2171
	aE = 0
	if dB != 0 {
		o = f
		w = dC
		p = aE
		q = aE
		goto a
	}
	dD = c
	dE = f
	dF = dC
	dG = aE
	dH = aE
	goto J
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		x = j
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	goto f
}
func Fn4039(m *base.Module) int32 {
	a := m.M
	var aY, b, aa, c, A, aZ, a0, a1, a2, a3, a4, ab, B, a5, a6, a7 int32
	var a8, a9, ba, ac, F, bb, bc, bd, be, bf, ad, p, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ae, q, bo, bp, bq, br, bs, bt, bu, bv, af, G int32
	var bw, bx, by, bz, bA, ag, r, bB, bC, bD, bE, bF, bG, bH, bI, ah int32
	var C, bJ, bK, bL, bM, bN, bO, ai, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, aj, D, bX, bY, bZ, b0, b1, b2, ak, H, b3, b4, b5, b6, b7 int32
	var al, u, b8, b9, ca, cb, cc, cd, ce, am, I, cf, cg, ch, ci, cj int32
	var an, J, ck, cl, cm, cn, co, ao, E, cp, cq, cr, cs, ct, cu, ap int32
	var K, cv, cw, cx, cy, cz, aq, v, cA, cB, cC, cD, cE, cF, cG, ar int32
	var l, cH, cI, cJ, cK, cL, cM, cN, cO, cP, as, w, cQ, cR, cS, cT int32
	var cU, cV, cW, at, n, cX, cY, cZ, c0, c1, c2, c3, c4, c5, au, L int32
	var c6, c7, c8, c9, da, av, N, db, dc, dd, de, df, aw, O, dg, dh int32
	var di, dj, dk, ax, o, dl, dm, dn, do, dp, dq, dr, ds, dt, ay, x int32
	var du, dv, dw, dx, dy, dz, dA, az, i, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, aA, d, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, aB, P, d0, d1, d2, d3, d4, aC, j, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, aD, y, ef, eg, eh, ei, ej, ek, el int32
	var aE, h, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aF, f, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aG, Q, eK, eL int32
	var eM, eN, eO, aH, g, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, aI, R, e1, e2, e3, e4, e5, aJ, S, e6, e7, e8, e9, fa, aK int32
	var T, fb, fc, fd, fe, ff, aL, U, fg, fh, fi, fj, fk, aM, V, fl int32
	var fm, fn, fo, fp, aN, k, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var aO, t, fA, fB, fC, fD, fE, fF, fG, fH, aP, e, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, W, fX, fY, fZ int32
	var f0, f1, aR, z, f2, f3, f4, f5, f6, f7, f8, aS, aT, aU, Y, aV int32
	var Z, aW, aX, X int32
	var f9 int64
	aY = m.G0
	b = aY - 224
	m.G0 = b
	aa = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		X = aa
		goto b
	}
	A = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	ab = Fn4054(m, b+172, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[90]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	ac = Fn4054(m, b+168, b+176, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	ad = Fn4054(m, b+164, b+176, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	ae = Fn4054(m, b+160, b+176, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105]))) = ae
	if ae == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	af = Fn4054(m, b+156, b+176, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110]))) = af
	if af == 0 {
		goto a
	}
	G = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[87])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[112])))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	ag = Fn4054(m, b+152, b+176, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114]))) = ag
	if ag == 0 {
		goto a
	}
	r = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	ah = Fn4054(m, b+148, b+176, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = ah
	if ah == 0 {
		goto a
	}
	C = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	ai = Fn4054(m, b+144, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124]))) = ai
	if ai == 0 {
		goto a
	}
	s = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	aj = Fn4054(m, b+140, b+176, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128]))) = aj
	if aj == 0 {
		goto a
	}
	D = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	ak = Fn4054(m, b+136, b+176, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[136])))
	al = Fn4054(m, b+132, b+176, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[137]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	am = Fn4054(m, b+128, b+176, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	an = Fn4054(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	ao = Fn4054(m, b+120, b+176, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150]))) = ao
	if ao == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	ap = Fn4054(m, b+116, b+176, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155]))) = ap
	if ap == 0 {
		goto a
	}
	K = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	aq = Fn4054(m, b+112, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[158]))) = aq
	if aq == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	ar = Fn4054(m, b+108, b+176, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162]))) = ar
	if ar == 0 {
		goto a
	}
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	as = Fn4054(m, b+104, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = as
	if as == 0 {
		goto a
	}
	w = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	at = Fn4054(m, b+100, b+176, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[168]))) = at
	if at == 0 {
		goto a
	}
	n = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	au = Fn4054(m, b+96, b+176, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171]))) = au
	if au == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[135])))
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	av = Fn4054(m, b+92, b+176, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174]))) = av
	if av == 0 {
		goto a
	}
	N = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87])))
	de = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[176])))
	aw = Fn4054(m, b+88, b+176, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177]))) = aw
	if aw == 0 {
		goto a
	}
	O = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[179])))
	ax = Fn4054(m, b+84, b+176, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[180]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	ay = Fn4054(m, b+80, b+176, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183]))) = ay
	if ay == 0 {
		goto a
	}
	x = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	az = Fn4054(m, b+76, b+176, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186]))) = az
	if az == 0 {
		goto a
	}
	i = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	aA = Fn4054(m, b+72, b+176, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	aB = Fn4054(m, b+68, b+176, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))) = aB
	if aB == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[94])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[202])))
	aC = Fn4054(m, b+64, b+176, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	aD = Fn4054(m, b+60, b+176, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	aE = Fn4054(m, b+56, b+176, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[210]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	aF = Fn4054(m, b+52, b+176, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215]))) = aF
	if aF == 0 {
		goto a
	}
	f = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	aG = Fn4054(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220]))) = aG
	if aG == 0 {
		goto a
	}
	Q = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	aH = Fn4054(m, b+44, b+176, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[224]))) = aH
	if aH == 0 {
		goto a
	}
	g = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eS
	f9 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f9
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	aI = Fn4054(m, b+40, b+176, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228]))) = aI
	if aI == 0 {
		goto a
	}
	R = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[87])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[230])))
	aJ = Fn4054(m, b+36, b+176, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[231]))) = aJ
	if aJ == 0 {
		goto a
	}
	S = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87])))
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[222])))
	fa = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[223])))
	aK = Fn4054(m, b+32, b+176, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[233]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	fe = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[230])))
	aL = Fn4054(m, b+28, b+176, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[235]))) = aL
	if aL == 0 {
		goto a
	}
	U = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[94])))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[237])))
	aM = Fn4054(m, b+24, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238]))) = aM
	if aM == 0 {
		goto a
	}
	V = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[87])))
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[222])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[223])))
	aN = Fn4054(m, b+20, b+176, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[240]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	aO = Fn4054(m, b+16, b+176, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	fH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	aP = Fn4054(m, b+12, b+176, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	aQ = Fn4054(m, b+8, b+176, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[135])))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[230])))
	aR = Fn4054(m, b+4, b+176, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[254]))) = aR
	if aR == 0 {
		goto a
	}
	z = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	aS = Fn4054(m, b, b+176, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260]))) = aS
	if aS == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		X = 0
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	Y = 0
	if aU == Y {
		aX = Y
		goto c
	}
	X = Y
b:
	m.G0 = b + 224
	return X
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = aX
	goto b
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		X = aa
		goto b
	}
	Z = -1
	aW = aV + Z
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		X = Z
		goto b
	}
	aX = Z
	goto c
}
func Fn4152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, av, dC, aw, ax, a6, ay, a7, az, a8, aA, a9, dD, dE, ba int32
	var dF, bb, dG, bc, I, dH, aB, dI, aC, dJ, V, bd, aD, aE, be, aF int32
	var bf, aG, bg, dK, bh, dL, bi, J, dM, bj, bk, dN, dO, dP, C, aH int32
	var bl, g, aI, u, dQ, dR, dS, bm, bn, bo, W, aJ, dT, dU, dV, bp int32
	var bq, dW, dX, f, br, bs, bt, bu, bv, bw, bx, by, dY, dZ, bz, h int32
	var bA, aK, bB, bC, bD, X, bE, bF, d0, aL, d1, K, bG, bH, d2, d3 int32
	var d4, aM, aN, L, aO, c, bI, bJ, d5, d6, d7, d8, bK, bL, bM, x int32
	var bN, d9, bO, ea, bP, eb, ec, i, N, aP, l, bQ, ed, aQ, ee, O int32
	var bR, bS, ef, eg, eh, aR, aS, P, e, Y, bT, bU, ei, ej, ek, el int32
	var bV, bW, bX, y, bY, em, bZ, en, b0, eo, ep, n, Q, aT, j, r int32
	var b1, b2, b3, b4, aU, eq, aV, z, er, b5, aW, b6, aX, b7, es, D int32
	var s, t, et, b8, eu, b9, ev, ew, d, ca, ex, cb, ey, cc, ez, eA int32
	var E, eB, eC, R, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, aY, cv, cw, cx, Z, cy, cz, cA, cB, A int32
	var eD, eE, eF, cC, cD, cE, aa, aZ, eG, eH, eI, cF, cG, eJ, eK, k int32
	var cH, cI, cJ, cK, eL, eM, ab, cL, a0, cM, cN, cO, cP, cQ, cR, F int32
	var ac, ad, eN, eO, ae, cS, cT, cU, cV, cW, cX, a1, B, cY, af, cZ int32
	var c0, c1, c2, S, c3, c4, c5, G, c6, o, p, q, H, T, ag, a2 int32
	var ah, c7, c8, c9, da, ai, db, dc, aj, dd, de, df, eP, ak, a3, al int32
	var a4, dg, v, w, dh, di, am, dj, dk, an, dl, dm, ao, dn, do, ap int32
	var dp, dq, a5, aq, eQ, eR, eS, ar, dr, ds, as, dt, du, at, dv, dw int32
	var au, dx, dy, dz, U int32
	var dA, eT, eU int64
	_, _, _, _ = dM, dP, eO, eS
	dB = m.G0
	b = dB - 128
	m.G0 = b
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	av = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	eT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	dM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ao
	}
	bj = J + 5130
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 3 {
		goto aq
	}
	bk = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	dN = m.G12
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, J+104287, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dz = m.G1
	Fn4053(m, dz+31524, 340, dz+1180)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 31589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 21920
	eQ = m.G12
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aq+104287, b+32)
	a = m.M
	goto j
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if u != 0 {
		goto as
	}
	dQ = m.G1
	dR = m.G6
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+43478)
	a = m.M
	bv = aI
	bw = 341
at:
	bx = 0
	H = bv
	T = bx
	ag = bx
	a2 = bw
M:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if H == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == 0 {
		goto r
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	df = m.G1
	Fn4053(m, df+31524, a2, df+1180)
	a = m.M
	if T != 0 {
		goto au
	}
	v = 0
	w = ag
i:
	if w == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dh {
		goto s
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = di
	if di != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap == 0 {
		U = v
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dp {
		U = v
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dq
	if dq != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = v
	goto h
H:
	switch l2 + -3 {
	case 0:
		aD = 0
		goto N
	case 1:
		goto av
	default:
		goto an
	}
I:
	dD = m.G1
	dE = Fn4093(m, l3, l1+l2<<2, b+64, b+96, l2, aw, dD+31589)
	a = m.M
	if dE < 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba != 0 {
		I = ba
		goto aw
	}
	dF = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bb {
		goto ax
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = bb + 1
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	I = bc
aw:
	if 2 < uint32(l2) {
		C = I
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if dH != 0 {
		goto ay
	}
	a5 = l2
	goto n
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	goto J
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	goto K
am:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto L
ay:
	aB = l2 + 1
	if aB == 3 {
		C = I
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dI == 0 {
		a5 = aB
		goto n
	}
	aC = l2 + 2
	if aC == 3 {
		C = I
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dJ == 0 {
		a5 = aC
		goto n
	}
	C = I
	goto c
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aD != 0 {
		C = aD
		goto c
	}
	dK = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bh {
		goto aG
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	C = bi
	goto c
av:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aD = V
	goto N
ao:
	bj = J + 5883
	goto ap
aq:
	bk = 3
	goto ar
O:
	if 1073741823 < a4 {
		v = ak
		w = al
		goto i
	}
	dg = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		v = ak
		w = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	v = ak
	w = al
	goto i
aI:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483644), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto w
	}
	aK = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		bC = aK
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB
aK:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if h == X {
		H = bz
		T = X
		ag = X
		a2 = bu
		goto M
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[264])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[265])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aL, d1)
	a = m.M
	if K == bE {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = K
aN:
	aO = 342
	c = Fn4133(m, aH, L)
	a = m.M
	if c == 0 {
		G = aO
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d5 = m.G9
	if c == d5 {
		goto Q
	}
	d6 = m.G10
	if c == d6 {
		goto Q
	}
	d7 = m.G5
	if c != d7 {
		goto aO
	}
Q:
	d8 = m.G9
	bM = base.B2i32(c == d8)
aP:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM == 0 {
		goto aQ
	}
	if 1073741823 < x {
		goto R
	}
	bN = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	d9 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[266])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bP == 0 {
		goto aR
	}
	eb = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	i = eb
aS:
	if i == 0 {
		G = aO
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	l = i
e:
	bQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[264])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[267])))
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aQ, ee)
	a = m.M
	if O == 0 {
		goto aU
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	P = O
aW:
	e = Fn4133(m, aH, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	Y = 343
	if e == 0 {
		G = Y
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ei = m.G9
	if e == ei {
		goto T
	}
	ej = m.G10
	if e == ej {
		goto T
	}
	ek = m.G5
	if e != ek {
		goto aX
	}
T:
	el = m.G9
	bX = base.B2i32(e == el)
aY:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if bX == 0 {
		goto aZ
	}
	if 1073741823 < y {
		goto U
	}
	bY = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	em = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[268])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b0 == 0 {
		goto a0
	}
	eo = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	n = eo
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		G = Y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	if Q == 1073741823 {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q == 0 {
		aT = n
		goto V
	}
	j = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	r = Fn4132(m, l, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r != 0 {
		goto a2
	}
	o = j
	p = 0
	q = Y
a:
	H = o
	T = h
	ag = p
	a2 = q
	goto M
as:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = b + 68
	bo = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[269])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[270])))
	if aJ != dT {
		goto a4
	}
	bp = 24
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(W+bp)))
	if bq == 0 {
		goto W
	}
	dW = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, bn, -2147483646, 0)
	a = m.M
	f = dW
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	bu = 341
	if f != 0 {
		goto aI
	}
	bv = bt
	bw = bu
	goto at
W:
	dX = m.Env.PyObject_VectorcallDict(m, W, bn, int32(-2147483646), int32(0))
	a = m.M
	f = dX
	goto a6
a4:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dU&8 == 0 {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bp = dV
	goto a5
d:
	c6 = 0
	o = c6
	p = c6
	q = G
	goto a
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Y
	}
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bH, d3)
	a = m.M
	if d4 != 0 {
		goto a7
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	o = aM
	p = aM
	q = 342
	goto a
Y:
	aN = Fn4059(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if aN != 0 {
		L = aN
		goto aN
	}
	G = 342
	goto d
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aO:
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bL < bK {
		o = c
		p = bK
		q = aO
		goto a
	}
	bM = bL
	goto aP
Z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	l = aP
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if N == 1073741823 {
		l = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		l = i
		goto e
	}
	aP = i
	goto Z
aQ:
	if x < 1073741824 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	l = c
	goto e
aR:
	ec = m.Env.PyObject_GetAttr(m, g, bO)
	a = m.M
	i = ec
	goto aS
a8:
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if x == 1073741823 {
		l = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		aP = c
		goto Z
	}
	l = c
	goto e
aU:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aa
	}
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bS, eg)
	a = m.M
	if eh != 0 {
		goto a9
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	o = aR
	p = aR
	q = 343
	goto a
aa:
	aS = Fn4059(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	if aS != 0 {
		P = aS
		goto aW
	}
	G = 343
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aX:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aY
	}
	o = 0
	p = bV
	q = Y
	goto a
V:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = aT
	goto f
aZ:
	if 1073741823 < y {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		j = e
		goto f
	}
	aT = e
	goto V
a0:
	ep = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	n = ep
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto ab
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	aV = eq
ba:
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if z == 0 {
		goto bb
	}
	er = m.G5
	if z != er {
		goto bc
	}
bb:
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if b5 != 0 {
		aV = b5
		goto ba
	}
	aW = 0
	D = aW
	s = aW
	t = aW
bd:
	et = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[271])))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b9 == 0 {
		goto be
	}
	ev = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, g, b8)
	a = m.M
	d = ev
bf:
	if d == 0 {
		goto bg
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
bh:
	ex = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[85])))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cc == 0 {
		goto bi
	}
	ez = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	E = ez
bj:
	if E == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	R = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if R == cj {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if s == cm {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct <= 1073741823 {
		goto bl
	}
	v = h
	w = r
	goto i
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b6 + 1
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7 + 1
bn:
	es = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	D = z
	s = aX
	t = es
	goto bd
be:
	ew = m.Env.PyObject_GetAttr(m, g, b8)
	a = m.M
	d = ew
	goto bf
bl:
	c5 = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	ak = h
	a3 = h
	al = r
	a4 = c5
	goto O
b:
	cB = m.G1
	Fn4053(m, cB+31524, 345, cB+1180)
	a = m.M
	Fn4096(m, aU, b+116, b+124, b+120)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto bo
	}
	eD = m.G1
	eE = m.G6
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+43478)
	a = m.M
	B = 347
A:
	cY = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = D
	if af == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	S = 0
	if t == S {
		o = S
		p = r
		q = B
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		o = S
		p = r
		q = B
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		o = S
		p = r
		q = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = S
	p = r
	q = B
	goto a
ah:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto b
bg:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto b
	}
	cA = Z
	goto ah
bi:
	eA = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	E = eA
	goto bj
bk:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto b
	}
	aY = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = aY
bq:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx == 0 {
		cA = d
		goto ah
	}
	goto b
bp:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv
	goto bq
bo:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cD = b + 68
	cE = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[269])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[270])))
	if aZ != eG {
		goto bs
	}
	cF = 24
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(aa+cF)))
	if cG == 0 {
		goto ai
	}
	eJ = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, cD, -2147483646, 0)
	a = m.M
	k = eJ
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	cJ = 347
	if k == 0 {
		B = cJ
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ab = m.Env.PyObject_VectorcallMethod(m, eM, b+64, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto D
	}
	a0 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		cN = a0
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM
bw:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if ab == 0 {
		B = cJ
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	cR = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if eN == F {
		goto al
	}
	eO = m.Env.PyException_SetTraceback(m, ad, F)
	a = m.M
al:
	ae = *(*int32)(unsafe.Add(a, uint32(cR)+88))
	*(*int32)(unsafe.Add(a, uint32(cR)+88)) = ad
	if ae == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if ac == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	B = 348
	goto A
ai:
	eK = m.Env.PyObject_VectorcallDict(m, aa, cD, int32(-2147483646), int32(0))
	a = m.M
	k = eK
	goto bu
bs:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+85)))
	if eH&8 == 0 {
		goto ai
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	cF = eI
	goto bt
au:
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	ak = 0
	a3 = T
	al = ag
	a4 = eP
	goto O
}
func Fn4924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ec, b, bj, ed, Z, bk, aC, bl, aD, bm, ee, ef, aE, bn, aF, bo int32
	var aa, eg, eh, ei, ej, ek, bp, aG, aH, bq, el, br, bs, aI, A, B int32
	var em, en, eo, ep, bt, eq, c, v, bu, bv, er, es, K, bw, bx, by int32
	var bz, bA, bB, et, eu, L, bC, bD, bE, bF, ev, bG, ew, bH, ex, ey int32
	var n, ez, eA, eB, eC, bI, bJ, bK, bL, bM, bN, eD, eE, eF, eG, N int32
	var bO, bP, bQ, i, eH, aJ, y, eI, bR, aK, bS, aL, bT, eJ, ab, j int32
	var k, eK, bU, eL, bV, eM, eN, o, bW, eO, eP, O, bX, aM, bY, bZ int32
	var b0, b1, ac, b2, b3, b4, b5, b6, b7, w, aN, b8, C, b9, D, ca int32
	var s, d, cb, eQ, aO, eR, P, cc, cd, eS, eT, eU, ce, f, eV, eW int32
	var eX, eY, cf, eZ, cg, aP, ch, aQ, aR, ci, cj, aS, ck, e0, Q, cl int32
	var aT, aU, cm, e1, cn, aV, E, e2, e3, e4, ad, aW, co, aX, cp, e5 int32
	var cq, aY, cr, e6, cs, R, aZ, e7, ae, ct, cu, e8, e9, af, cv, cw int32
	var cx, cy, cz, cA, cB, a0, cC, fa, cD, fb, fc, fd, fe, cE, cF, F int32
	var ag, ah, ff, fg, ai, cG, cH, cI, cJ, cK, cL, a1, x, cM, cN, G int32
	var cO, H, cP, t, e, cQ, fh, a2, fi, S, cR, cS, fj, fk, fl, cT int32
	var g, fm, fn, fo, fp, cU, fq, cV, a3, cW, a4, a5, cX, cY, a6, cZ int32
	var fr, T, c0, a7, a8, c1, fs, c2, a9, I, ft, fu, fv, aj, ba, c3 int32
	var bb, c4, fw, c5, bc, c6, fx, c7, U, bd, fy, ak, c8, c9, fz, fA int32
	var al, da, db, dc, dd, de, df, be, dg, h, dh, fB, di, fC, dj, fD int32
	var fE, u, am, dk, fF, bf, fG, V, dl, dm, fH, fI, fJ, dn, z, do int32
	var dp, dq, dr, ds, fK, dt, fL, bg, du, dv, bh, dw, dx, dy, bi, dz int32
	var dA, dB, dC, an, dD, dE, dF, dG, fM, dH, fN, dI, fO, fP, fQ, fR int32
	var fS, ao, dJ, dK, ap, aq, ar, as, J, dL, dM, fT, fU, fV, fW, fX int32
	var fY, p, dN, at, dO, dP, dQ, dR, dS, dT, q, au, dU, dV, dW, dX int32
	var r, av, dY, dZ, W, aw, d0, d1, d2, l, ax, d3, d4, ay, d5, d6 int32
	var X, az, fZ, f0, f1, aA, d7, d8, aB, d9, ea, eb, Y int32
	var f2 int64
	_, _, _, _, _ = ei, e9, fg, fA, f1
	ec = m.G0
	b = ec - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bj = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	f2 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f2
	if l3 == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto l
	}
	if Z == 0 {
		goto R
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto S
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 35840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	eg = m.G12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aa+104287, b)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d9 {
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ea
	if ea != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	eb = m.G1
	Fn4766(m, eb+35824, 725, eb+922)
	a = m.M
	Y = 0
n:
	m.G0 = b + 128
	return Y
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 35840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 21920
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, az+104287, b+32)
	a = m.M
	goto l
ay:
	X = A + 2
	goto e
az:
	X = A + 3
	goto e
o:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
aA:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if K != 0 {
		goto aB
	}
	q = 733
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		r = q
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		r = q
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		r = q
		goto d
	}
	dW = q
	dX = au
aC:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	r = dW
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		W = r
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		W = r
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		W = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	W = r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	d2 = m.G1
	Fn4766(m, d2+35824, W, d2+922)
	a = m.M
	l = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d3 {
		goto s
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d4
	if d4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		Y = l
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d5 {
		Y = l
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d6
	if d6 != 0 {
		Y = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Y = l
	goto n
U:
	bp = (2 - l2) & 3
	if bp == 0 {
		aI = l2
		goto aD
	}
	aG = l2
	aH = b + 80 + l2<<2
	bq = bp
aE:
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if el == 0 {
		X = aG
		goto e
	}
	br = aG + 1
	bs = bq + -1
	if bs != 0 {
		aG = br
		aH = aH + 4
		bq = bs
		goto aE
	}
	aI = br
aD:
	if uint32(l2+1) < 3 {
		goto o
	}
	A = aI
	B = b + 80 + aI<<2
aF:
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if em == 0 {
		X = A
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if en != 0 {
		goto aG
	}
	X = A + 1
	goto e
av:
	ej = m.G1
	ek = Fn4845(m, l3, bk, b+64, b+80, l2, Z, ej+35840)
	a = m.M
	if ek < 0 {
		goto l
	}
	goto U
R:
	if l2 != 2 {
		goto ax
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	goto o
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	ee = m.G1
	ef = Fn4845(m, l3, bk, b+64, b+80, l2, Z, ee+35840)
	a = m.M
	if ef < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto U
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto S
aG:
	eo = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eo == 0 {
		goto ay
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ep == 0 {
		goto az
	}
	bt = A + 4
	if bt != 2 {
		A = bt
		B = B + 16
		goto aF
	}
	goto o
aB:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aL:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if L == 0 {
		q = 734
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[276])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bH == 0 {
		goto aM
	}
	ex = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = ex
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto aO
	}
	r = 735
	goto d
aM:
	ey = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = ey
	goto aN
aO:
	ez = m.G9
	if n == ez {
		goto Y
	}
	eA = m.G10
	if n == eA {
		goto Y
	}
	eB = m.G5
	if n != eB {
		goto aP
	}
Y:
	eC = m.G9
	bJ = base.B2i32(n == eC)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto Z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	if bJ == bM {
		goto aR
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	eF = m.G55
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	N = Fn4772(m, eG, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	if N != 0 {
		goto aS
	}
	W = 736
	goto p
aP:
	bI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto aQ
	}
	q = 735
	goto c
aR:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aJ = eH
aT:
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto aU
	}
	eI = m.G5
	if y != eI {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bR != 0 {
		aJ = bR
		goto aT
	}
	aK = 0
	ab = aK
	j = aK
	k = aK
aW:
	eK = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[278])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bV == 0 {
		goto aX
	}
	eM = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	o = eM
aY:
	if o == 0 {
		goto aa
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	O = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto t
	}
	aM = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bZ = aM
a1:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if O == 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ab
	if ac == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		l = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		l = O
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		l = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = O
	goto a
aS:
	Fn4865(m, N, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(bO <= 1073741823) {
		r = 736
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	bQ = 736
	if bP == 0 {
		dW = bQ
		dX = N
		goto aC
	}
	r = bQ
	goto d
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bS + 1
a2:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bT + 1
a3:
	eJ = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ab = y
	j = aL
	k = eJ
	goto aW
aX:
	eN = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	o = eN
	goto aY
aa:
	w = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto a4
	}
	b8 = 0
	s = b8
	d = b8
w:
	cb = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[280])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[281])))
	eR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aO, eR)
	a = m.M
	if P == 0 {
		goto a5
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		f = P
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cc + 1
	f = P
ab:
	if d == f {
		ae = 1
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto y
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eX&64 == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+84))
	if -1 < cf {
		goto ac
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eZ&64 == 0 {
		goto ac
	}
	cg = 1
	if d == f {
		Q = cg
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aP == 0 {
		goto a6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if 1 <= ch {
		goto a7
	}
	cl = 0
a8:
	ae = cl
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if w == 0 {
		goto ae
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if e8 == s {
		goto ae
	}
	e9 = m.Env.PyException_SetTraceback(m, w, s)
	a = m.M
ae:
	af = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = w
	if af == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto B
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	if ae == cB {
		goto a9
	}
	a0 = m.G1
	Fn4766(m, a0+35824, 738, a0+922)
	a = m.M
	Fn4767(m, i, b+120, b+116, b+124)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[276])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cD == 0 {
		goto ba
	}
	fb = m.G9
	fc = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, fb)
	a = m.M
	cE = fc
bb:
	if 0 <= cE {
		goto bc
	}
	p = 740
b:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ab
	if at == 0 {
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = p
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		q = p
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = p
	goto c
a0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY
	goto a1
a4:
	C = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
bd:
	D = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		s = 0
		d = C
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		s = D
		d = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ca + 1
	s = D
	d = C
	goto w
a5:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto af
	}
	eS = m.G16
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU != 0 {
		goto be
	}
	p = 739
	goto b
af:
	ce = Fn4790(m, aO)
	a = m.M
	if ce != 0 {
		f = ce
		goto ab
	}
	p = 739
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
y:
	e7 = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ae = e7
	goto x
ac:
	if cf&67108864 == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aT {
		goto bf
	}
	aZ = 0
ag:
	ae = aZ
	goto x
f:
	cl = Q
	goto a8
a6:
	aS = d
bg:
	if aS == 0 {
		goto bh
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if ck != f {
		aS = ck
		goto bg
	}
	Q = cg
	goto f
a7:
	aQ = aP + 16
	aR = ch + -1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = base.B2i32(ci == f)
	if ci == f {
		Q = cj
		goto f
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto bi
	}
	Q = cj
	goto f
bh:
	e0 = m.G18
	Q = base.B2i32(f == e0)
	goto f
bf:
	aU = f + 16
	cm = aT
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d == e1 {
		goto bk
	}
	cn = cm + -1
	if cn != 0 {
		aU = aU + 4
		cm = cn
		goto bj
	}
	aV = 0
bl:
	E = *(*int32)(unsafe.Add(a, uint32(f+16+aV<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < e3 {
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if e4&64 == 0 {
		goto g
	}
	ad = 1
	if d == E {
		R = ad
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aW == 0 {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if co < 1 {
		goto g
	}
	aX = aW + 16
	cp = co
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e5 == E {
		R = ad
		goto h
	}
	cq = cp + -1
	if cq == 0 {
		goto g
	}
	aX = aX + 4
	cp = cq
	goto bn
bk:
	aZ = 1
	goto ag
h:
	aZ = R
	goto ag
bo:
	R = 0
	goto h
g:
	cs = aV + 1
	if cs != aT {
		aV = cs
		goto bl
	}
	goto bo
bm:
	aY = d
bp:
	if aY == 0 {
		goto bq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cr != E {
		aY = cr
		goto bp
	}
	R = ad
	goto h
bq:
	e6 = m.G18
	if E == e6 {
		R = ad
		goto h
	}
	goto g
a9:
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x != 0 {
		goto br
	}
	cN = 0
	t = cN
	e = cN
E:
	cQ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[280])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[282])))
	fi = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a2, fi)
	a = m.M
	if S == 0 {
		goto bs
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		g = S
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cR + 1
	g = S
ah:
	if e == g {
		ak = 1
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto G
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fo&64 == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+84))
	if -1 < cU {
		goto ai
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fq&64 == 0 {
		goto ai
	}
	cV = 1
	if e == g {
		T = cV
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto bt
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cW {
		goto bu
	}
	c0 = 0
bv:
	ak = c0
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if x == 0 {
		goto ak
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if fz == t {
		goto ak
	}
	fA = m.Env.PyException_SetTraceback(m, x, t)
	a = m.M
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = x
	if al == 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto I
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if t == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if ak != 0 {
		goto bw
	}
	p = 738
	goto b
ba:
	fd = m.G9
	fe = m.Env.PyObject_SetAttr(m, c, cC, fd)
	a = m.M
	cE = fe
	goto bb
bc:
	cF = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ff == F {
		goto al
	}
	fg = m.Env.PyException_SetTraceback(m, ah, F)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(cF)+88))
	*(*int32)(unsafe.Add(a, uint32(cF)+88)) = ah
	if ai == 0 {
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto K
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ag == 0 {
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto L
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	p = 741
	goto b
br:
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + 1
bx:
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		t = 0
		e = G
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		t = H
		e = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cP + 1
	t = H
	e = G
	goto E
bs:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto am
	}
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto by
	}
	p = 742
	goto b
am:
	cT = Fn4790(m, a2)
	a = m.M
	if cT != 0 {
		g = cT
		goto ah
	}
	p = 742
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
G:
	fy = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ak = fy
	goto F
ai:
	if cU&67108864 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a7 {
		goto bz
	}
	bd = 0
an:
	ak = bd
	goto F
i:
	c0 = T
	goto bv
bt:
	a6 = e
bA:
	if a6 == 0 {
		goto bB
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cZ != g {
		a6 = cZ
		goto bA
	}
	T = cV
	goto i
bu:
	a4 = a3 + 16
	a5 = cW + -1
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(a4)))
	cY = base.B2i32(cX == g)
	if cX == g {
		T = cY
		goto i
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bC
	}
	T = cY
	goto i
bB:
	fr = m.G18
	T = base.B2i32(g == fr)
	goto i
bz:
	a8 = g + 16
	c1 = a7
bD:
	fs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e == fs {
		goto bE
	}
	c2 = c1 + -1
	if c2 != 0 {
		a8 = a8 + 4
		c1 = c2
		goto bD
	}
	a9 = 0
bF:
	I = *(*int32)(unsafe.Add(a, uint32(g+16+a9<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if -1 < fu {
		goto j
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if fv&64 == 0 {
		goto j
	}
	aj = 1
	if e == I {
		U = aj
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ba == 0 {
		goto bG
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if c3 < 1 {
		goto j
	}
	bb = ba + 16
	c4 = c3
bH:
	fw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fw == I {
		U = aj
		goto k
	}
	c5 = c4 + -1
	if c5 == 0 {
		goto j
	}
	bb = bb + 4
	c4 = c5
	goto bH
bE:
	bd = 1
	goto an
k:
	bd = U
	goto an
bI:
	U = 0
	goto k
j:
	c7 = a9 + 1
	if c7 != a7 {
		a9 = c7
		goto bF
	}
	goto bI
bG:
	bc = e
bJ:
	if bc == 0 {
		goto bK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if c6 != I {
		bc = c6
		goto bJ
	}
	U = aj
	goto k
bK:
	fx = m.G18
	if I == fx {
		U = aj
		goto k
	}
	goto j
bw:
	dg = m.G1
	Fn4766(m, dg+35824, 738, dg+922)
	a = m.M
	Fn4767(m, i, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dh + 1
bL:
	fB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[283])))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if dj == 0 {
		goto bM
	}
	fD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	u = fD
bN:
	am = 743
	if u != 0 {
		goto bO
	}
	dJ = am
	dK = 0
bP:
	ap = dJ
	aq = dK
	ar = 0
N:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	Fn4752(m, aq)
	a = m.M
	Fn4752(m, ar)
	a = m.M
	Fn4879(m, as, b+100, b+96, b+92)
	a = m.M
	Fn4767(m, as, b+112, b+108, b+104)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4768(m, as, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4843(m, as, fW, fX, fY)
	a = m.M
	p = ap
	goto b
bM:
	fE = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	u = fE
	goto bN
bO:
	dk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[280])))
	bf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[284])))
	fG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bf, fG)
	a = m.M
	if V == 0 {
		goto bQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		z = V
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dl + 1
	z = V
ap:
	do = m.Env.PySequence_Contains(m, z, u)
	a = m.M
	if do < 0 {
		ap = am
		aq = z
		ar = u
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto aq
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	if do != 1 {
		goto bR
	}
	fK = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < dt {
		goto bS
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = dt + 1
bS:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	du = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
at:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	bi = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		dA = bi
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz
bT:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ab
	if an == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	fM = m.G5
	if k == 0 {
		l = fM
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	fN = m.G5
	if 1073741823 < dH {
		l = fN
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	fO = m.G5
	if dI != 0 {
		l = fO
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fP = m.G5
	l = fP
	goto a
bQ:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto au
	}
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dm, fI)
	a = m.M
	if fJ != 0 {
		goto bU
	}
	ap = am
	aq = 0
	ar = u
	goto N
au:
	dn = Fn4790(m, bf)
	a = m.M
	if dn != 0 {
		z = dn
		goto ap
	}
	ap = am
	aq = 0
	ar = u
	goto N
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bR:
	fQ = m.Env.PyThreadState_Get(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4843(m, fQ, fR, h, fS)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	dJ = 745
	dK = ao
	goto bP
}
func Fn8072(m *base.Module) int32 {
	a := m.M
	var aO, b, T, c, K, aP, aQ, aR, aS, U, v, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, V, y, a1, a2, a3, a4, a5, a6, a7, W, z, a8, a9 int32
	var ba, bb, bc, X, o, bd, be, bf, bg, bh, bi, Y, bj, bk, bl, bm int32
	var Z, L, bn, bo, bp, bq, br, aa, d, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ab, bK, bL, bM, bN int32
	var ac, ad, P, bO, bP, bQ, bR, ae, w, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, af, s, b0, b1, b2, b3, b4, b5, b6, b7, ag, l, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ah, g, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, ai, A, cv, cw, cx, cy, cz, cA, aj, B int32
	var cB, cC, cD, cE, cF, cG, ak, C, cH, cI, cJ, cK, cL, cM, al, D int32
	var cN, cO, cP, cQ, cR, cS, am, p, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, an, E, c3, c4, c5, c6, c7, c8, ao, h, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, ap, N, dl, dm, dn, do, dp, aq int32
	var e, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var ar, n, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, as, F int32
	var at, dR, dS, dT, dU, au, q, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, av, G, d5, d6, d7, d8, d9, ea, aw, t, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ax, r, ek, el, em, en, eo, ep, eq, er, es, et int32
	var ay, H, eu, ev, ew, ex, ey, ez, az, I, eA, eB, eC, eD, eE, eF int32
	var aA, x, eG, eH, eI, eJ, eK, eL, eM, eN, aB, i, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, aC, u, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, aD, J, e9, fa, fb, fc, fd, fe, aE, f, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, Q, fq, fr, fs, ft, aF, j, fu int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, aG, k, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, aH, fP, fQ, fR, fS, aI, aJ, aK, R, aL int32
	var S, aM, aN, O int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	aO = m.G0
	b = aO - 240
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		O = T
		goto b
	}
	K = m.G1
	fT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[287])))
	aR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[288])))
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[289])))
	U = Fn8106(m, b+140, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[290]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[297])))
	V = Fn8106(m, b+136, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298]))) = V
	if V == 0 {
		goto a
	}
	y = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[287])))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	W = Fn8106(m, b+132, b+144, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[302]))) = W
	if W == 0 {
		goto a
	}
	z = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fU
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[287])))
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[305])))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[306])))
	X = Fn8106(m, b+128, b+144, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[307]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[287])))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	Z = Fn8106(m, b+124, b+144, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312]))) = Z
	if Z == 0 {
		goto a
	}
	L = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[287])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[315])))
	aa = Fn8106(m, b+120, b+144, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[316]))) = aa
	if aa == 0 {
		goto a
	}
	d = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bw
	fV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = by
	fW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_rotl(fW, int64(32))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	ac = Fn8106(m, b+116, b+144, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333]))) = ac
	if ac == 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	P = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[287])))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[331])))
	bR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[335])))
	ae = Fn8106(m, b+112, b+144, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[336]))) = ae
	if ae == ad {
		goto a
	}
	w = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[339])))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340])))
	af = Fn8106(m, b+108, b+144, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[341]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	fX = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fX
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[344])))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[345])))
	ag = Fn8106(m, b+104, b+144, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fY
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	ch = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	ci = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	ah = Fn8106(m, b+100, b+144, ch, cg, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351]))) = ah
	if ah == 0 {
		goto a
	}
	g = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fZ
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cn
	f0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = f0
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[357])))
	ai = Fn8106(m, b+96, b+144, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358]))) = ai
	if ai == 0 {
		goto a
	}
	A = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287])))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[361])))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[362])))
	aj = Fn8106(m, b+92, b+144, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[363]))) = aj
	if aj == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[287])))
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[361])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[365])))
	ak = Fn8106(m, b+88, b+144, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[366]))) = ak
	if ak == 0 {
		goto a
	}
	C = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[287])))
	cL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[361])))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[368])))
	al = Fn8106(m, b+84, b+144, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[369]))) = al
	if al == 0 {
		goto a
	}
	D = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[287])))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[371])))
	cS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[372])))
	am = Fn8106(m, b+80, b+144, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[373]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[287])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[379])))
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[380])))
	an = Fn8106(m, b+76, b+144, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[381]))) = an
	if an == 0 {
		goto a
	}
	E = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[383])))
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[384])))
	ao = Fn8106(m, b+72, b+144, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[385]))) = ao
	if ao == 0 {
		goto a
	}
	h = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	db = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = db
	f1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = f1
	dc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	f2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = f2
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = de
	df = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	ap = Fn8106(m, b+68, b+144, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396]))) = ap
	if ap == 0 {
		goto a
	}
	N = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[287])))
	do = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[319])))
	dp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[398])))
	aq = Fn8106(m, b+64, b+144, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[399]))) = aq
	if aq == 0 {
		goto a
	}
	e = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	f3 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = f3
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[412])))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[413])))
	ar = Fn8106(m, b+60, b+144, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[414]))) = ar
	if ar == 0 {
		goto a
	}
	n = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415])))
	dP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[416])))
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	as = Fn8106(m, b+56, b+144, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[418]))) = as
	if as == 0 {
		goto a
	}
	F = m.G1
	f4 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f4
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287])))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[420])))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[421])))
	au = Fn8106(m, b+52, b+144, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[422]))) = au
	if au == 0 {
		goto a
	}
	q = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	d3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[379])))
	d4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[424])))
	av = Fn8106(m, b+48, b+144, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[425]))) = av
	if av == 0 {
		goto a
	}
	G = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[287])))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[383])))
	ea = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[427])))
	aw = Fn8106(m, b+44, b+144, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[428]))) = aw
	if aw == 0 {
		goto a
	}
	t = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[379])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[431])))
	ax = Fn8106(m, b+40, b+144, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[432]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	em = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	en = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	es = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[379])))
	et = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[434])))
	ay = Fn8106(m, b+36, b+144, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[435]))) = ay
	if ay == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[287])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[379])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[437])))
	az = Fn8106(m, b+32, b+144, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[438]))) = az
	if az == 0 {
		goto a
	}
	I = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287])))
	eE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[379])))
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[441])))
	aA = Fn8106(m, b+28, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[442]))) = aA
	if aA == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[287])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[445])))
	eN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[446])))
	aB = Fn8106(m, b+24, b+144, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[447]))) = aB
	if aB == 0 {
		goto a
	}
	i = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX
	f5 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = base.I64_rotl(f5, int64(32))
	eY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[379])))
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[452])))
	aC = Fn8106(m, b+20, b+144, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[453]))) = aC
	if aC == 0 {
		goto a
	}
	u = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e5
	f6 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(f6, int64(32))
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[287])))
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[457])))
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[458])))
	aD = Fn8106(m, b+16, b+144, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[459]))) = aD
	if aD == 0 {
		goto a
	}
	J = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[287])))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[461])))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[462])))
	aE = Fn8106(m, b+12, b+144, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[463]))) = aE
	if aE == 0 {
		goto a
	}
	f = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fp
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Q
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[472])))
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[473])))
	aF = Fn8106(m, b+8, b+144, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[474]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[479])))
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[480])))
	aG = Fn8106(m, b+4, b+144, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[481]))) = aG
	if aG == 0 {
		goto a
	}
	k = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fO
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	fR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[486])))
	fS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[487])))
	aI = Fn8106(m, b, b+144, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[488]))) = aI
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		O = 0
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	R = 0
	if aK == R {
		aN = R
		goto c
	}
	O = R
b:
	m.G0 = b + 240
	return O
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = aN
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		O = T
		goto b
	}
	S = -1
	aM = aL + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		O = S
		goto b
	}
	aN = S
	goto c
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, dt, c, e, du, dv, aU, dw, dx, dy, dz, aV, at, dA, aW, dB int32
	var dC, g, aX, dD, au, dE, J, aY, aZ, dF, dG, dH, a0, h, dI, a1 int32
	var dJ, a2, dK, dL, v, a3, a4, a5, a6, a7, a8, a9, ba, bb, i, bc int32
	var bd, dM, dN, K, be, bf, bg, bh, bi, bj, dO, al, bk, bl, bm, x int32
	var bn, dP, dQ, bo, dR, dS, dT, j, dU, L, dV, dW, av, dX, dY, dZ int32
	var d0, d1, bp, d2, bq, d3, d4, f, br, d5, aw, d6, N, bs, bt, d7 int32
	var d8, d9, bu, bv, k, ea, bw, eb, bx, ec, ed, w, by, bz, bA, bB int32
	var bC, bD, bE, bF, y, bG, bH, ee, ef, O, bI, bJ, bK, bL, bM, bN int32
	var eg, am, bO, bP, z, bQ, eh, ei, bR, ej, ek, el, A, bS, em, d int32
	var en, P, eo, ep, ax, eq, er, es, et, Q, eu, ev, s, ew, ex, ay int32
	var az, bT, bU, bV, bW, R, bX, aA, bY, ey, ez, S, bZ, b0, b1, b2 int32
	var b3, l, eA, eB, eC, eD, eE, aB, b4, b5, b6, eF, T, eG, eH, aC int32
	var eI, eJ, eK, eL, n, eM, eN, eO, eP, eQ, aD, b7, b8, U, b9, ca int32
	var eR, cb, eS, an, eT, eU, eV, cc, B, eW, eX, V, cd, ce, eY, eZ int32
	var W, cf, cg, ao, ch, ci, cj, ck, cl, cm, e0, X, e1, C, e2, aE int32
	var e3, e4, e5, e6, cn, o, e7, e8, e9, fa, fb, aF, co, cp, cq, cr int32
	var fc, aG, fd, Y, cs, ct, fe, ff, fg, cu, p, fh, cv, fi, cw, fj int32
	var fk, t, cx, cy, fl, cz, aH, fm, cA, fn, fo, cB, cC, cD, cE, ap int32
	var aI, cF, fp, cG, cH, cI, cJ, q, fq, fr, fs, ft, fu, aJ, cK, cL int32
	var cM, fv, cN, fw, aq, fx, fy, fz, cO, D, fA, fB, Z, cP, cQ, cR int32
	var fC, fD, aa, cS, cT, ar, cU, cV, cW, cX, fE, aK, fF, ab, cY, cZ int32
	var fG, fH, fI, c0, r, fJ, c1, fK, c2, fL, fM, u, c3, c4, fN, c5 int32
	var aL, fO, c6, fP, fQ, c7, c8, c9, aM, da, fR, db, aN, aO, dc, dd int32
	var de, df, dg, dh, di, as, aP, aQ, aR, aS, dj, dk, ac, ad, ae, af int32
	var dl, dm, ag, ah, ai, E, F, G, dn, do, aj, ak, H, I, dp, dq int32
	var b, fS, dr, fT, ds int32
	aT = 0
	dt = m.G0
	c = dt - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch du {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		ds = aT
	}
as:
	m.G0 = c + 16
	return ds
q:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = fT
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto q
a:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto b
	}
	Fn9294(m, 0)
	a = m.M
	dr = m.G1
	Fn9085(m, dr+49381, b, dr+1075)
	a = m.M
	goto b
c:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		b = H
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = H
	goto a
d:
	if ak == 0 {
		b = aj
		goto a
	}
	H = aj
	I = ak
	goto c
e:
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		aj = F
		ak = G
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		aj = F
		ak = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aj = F
	ak = G
	goto d
f:
	if ag == 0 {
		aj = ah
		ak = ai
		goto d
	}
	E = ag
	F = ah
	G = ai
	goto e
r:
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = ac
	ah = ad
	ai = af
	goto f
z:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto A
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if aR == 0 {
		ag = aP
		ah = aQ
		ai = aS
		goto f
	}
	ac = aP
	ad = aQ
	ae = aR
	af = aS
	goto r
B:
	as = df
	aP = dg
	aQ = dh
	aR = di
	aS = 0
	goto z
C:
	df = dc
	dg = 0
	dh = dd
	di = de
	goto B
s:
	dc = aN
	dd = aO
	de = 0
	goto C
D:
	aN = g
	aO = 45
	goto s
g:
	cX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[490])))
	aK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[491])))
	fF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fE, aK, fF)
	a = m.M
	if ab == 0 {
		goto at
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		r = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	r = ab
E:
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[493])))
	fK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c2 == 0 {
		goto au
	}
	fL = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, r, c1)
	a = m.M
	u = fL
av:
	if u != 0 {
		goto aw
	}
	E = r
	F = 50
	G = 0
	goto e
F:
	if cM == 0 {
		goto g
	}
	fv = m.G1
	cN = 49
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = m.Env.PyObject_Repr(m, fw)
	a = m.M
	if aq == 0 {
		b = cN
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[494])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fz = m.G27
	if fy == fz {
		D = aq
		goto ax
	}
	cO = Fn9293(m, aq, fx)
	a = m.M
	if cO == 0 {
		b = cN
		goto a
	}
	D = cO
ax:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[495])))
	Z = m.Env.PyUnicode_Concat(m, fB, D)
	a = m.M
	if Z != 0 {
		goto ay
	}
	cP = 0
	ac = cP
	ad = 49
	ae = D
	af = cP
	goto r
h:
	cJ = 48
	q = m.Env.PyObject_RichCompare(m, j, L, int32(3))
	a = m.M
	if q == 0 {
		b = cJ
		goto a
	}
	fq = m.G9
	if q == fq {
		goto G
	}
	fr = m.G10
	if q == fr {
		goto G
	}
	fs = m.G5
	if q != fs {
		goto az
	}
G:
	ft = m.G9
	aJ = base.B2i32(q == ft)
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if aJ < 0 {
		b = cJ
		goto a
	}
	cM = aJ
	goto F
i:
	e0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[496])))
	e1 = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != e1 {
		goto aB
	}
	e2 = m.G5
	if C != e2 {
		goto j
	}
t:
	cr = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[490])))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[491])))
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aG, fd)
	a = m.M
	if Y == 0 {
		goto aC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		p = Y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
	p = Y
I:
	fh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[497])))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cw == 0 {
		goto aD
	}
	fj = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, p, cv)
	a = m.M
	t = fj
aE:
	if t != 0 {
		goto aF
	}
	aN = p
	aO = 60
	goto s
k:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
l:
	ck = 55
	if d == 0 {
		b = ck
		goto a
	}
	aN = d
	aO = ck
	goto s
J:
	if b6 == 0 {
		goto k
	}
	eF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[496])))
	eG = m.G5
	if T != eG {
		goto aG
	}
	eH = m.G5
	if d != eH {
		goto m
	}
	U = 0
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if U == 0 {
		goto i
	}
	eR = m.G1
	cb = 57
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = m.Env.PyObject_Repr(m, eS)
	a = m.M
	if an == 0 {
		b = cb
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[494])))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eV = m.G27
	if eU == eV {
		B = an
		goto aH
	}
	cc = Fn9293(m, an, eT)
	a = m.M
	if cc == 0 {
		b = cb
		goto a
	}
	B = cc
aH:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[498])))
	V = m.Env.PyUnicode_Concat(m, eX, B)
	a = m.M
	if V != 0 {
		goto aI
	}
	E = B
	F = 57
	G = 0
	goto e
o:
	l = m.Env.PyObject_RichCompare(m, d, P, int32(3))
	a = m.M
	if l == 0 {
		goto l
	}
	eA = m.G9
	if l == eA {
		goto L
	}
	eB = m.G10
	if l == eB {
		goto L
	}
	eC = m.G5
	if l != eC {
		goto aJ
	}
L:
	eD = m.G9
	aB = base.B2i32(l == eD)
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if aB < 0 {
		goto l
	}
	b6 = aB
	goto J
aL:
	Q = 63
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[499])))
	s = Fn9077(m, ev)
	a = m.M
	if s == 0 {
		b = Q
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G21
	if ew == ex {
		goto aM
	}
	R = s
	bX = c + 8
	aA = 0
	bY = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	S = Fn9089(m, R, bX, bY)
	a = m.M
	Fn9053(m, aA)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if S == 0 {
		b = Q
		goto a
	}
	b1 = 0
	Fn9122(m, S, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		b = Q
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b = Q
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = m.G11
	ei = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[501])))
	if bQ == eh {
		goto aO
	}
	ej = m.G33
	if bQ != ej {
		goto aP
	}
aO:
	ek = Fn9286(m, z, bR)
	a = m.M
	A = ek
aQ:
	if A != 0 {
		goto aR
	}
	b = 54
	goto a
v:
	ea = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[493])))
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bx == 0 {
		goto aS
	}
	ec = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	w = ec
aT:
	if w != 0 {
		goto aU
	}
	E = k
	F = 52
	G = f
	goto e
ar:
	if l2 != 0 {
		goto aV
	}
	b = 53
	goto a
aW:
	d1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[489])))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bq == 0 {
		goto aX
	}
	d3 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	f = d3
aY:
	if f != 0 {
		goto aZ
	}
	b = 52
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = m.G11
	dQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[501])))
	if bn == dP {
		goto a0
	}
	dR = m.G33
	if bn != dR {
		goto a1
	}
a0:
	dS = Fn9286(m, x, bo)
	a = m.M
	j = dS
a2:
	if j != 0 {
		goto a3
	}
	b = 47
	goto a
aq:
	if l2 != 0 {
		goto a4
	}
	b = 46
	goto a
ap:
	dv = m.G5
	if l2 == dv {
		goto a5
	}
	aU = 41
	if l2 == 0 {
		b = aU
		goto a
	}
	dw = m.G1
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+57674)
	a = m.M
	b = aU
	goto a
a5:
	dz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[489])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if aW == 0 {
		goto a6
	}
	dB = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, at, aV)
	a = m.M
	g = dB
a7:
	if g != 0 {
		goto a8
	}
	b = 45
	goto a
a6:
	dC = m.Env.PyObject_GetAttr(m, at, aV)
	a = m.M
	g = dC
	goto a7
a8:
	aX = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[490])))
	au = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[491])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dD, au, dE)
	a = m.M
	if J == 0 {
		goto a9
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		h = J
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aY + 1
	h = J
O:
	dI = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[492])))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if a2 == 0 {
		goto ba
	}
	dK = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	v = dK
bb:
	a3 = 45
	if v == 0 {
		dc = g
		dd = a3
		de = h
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	a6 = 0
	a7 = Fn9291(m, g, v)
	a = m.M
	if a7 < a6 {
		df = g
		dg = v
		dh = a3
		di = a6
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto R
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a7 == 0 {
		goto aW
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
bc:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	K = m.Env.PyObject_VectorcallMethod(m, dN, c+4, int32(-2147483647), bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto S
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bg = 46
	if K == 0 {
		b = bg
		goto a
	}
	bh = Fn9292(m, l0, K, c+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if bh == 1 {
		goto bd
	}
	if bh != 0 {
		b = bg
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = dO
	goto w
a9:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto be
	}
	dF = m.G16
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	a0 = Fn9088(m, au)
	a = m.M
	if a0 == 0 {
		goto D
	}
	h = a0
	goto O
ba:
	dL = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	v = dL
	goto bb
bd:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		x = l2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
	x = l2
	goto w
a1:
	dT = m.Env.PyObject_GetItem(m, x, bo)
	a = m.M
	j = dT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	dU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[503])))
	dV = m.G5
	if L != dV {
		goto bf
	}
	dW = m.G5
	if j != dW {
		goto h
	}
	goto g
bf:
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = m.G29
	if av == dX {
		goto h
	}
	dY = m.G28
	if av != dY {
		goto bg
	}
	if j == L {
		goto g
	}
	goto h
bg:
	dZ = m.G27
	if av != dZ {
		goto h
	}
	if j == L {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, j, L)
	a = m.M
	cM = base.B2i32(d0 == 0)
	goto F
aX:
	d4 = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	f = d4
	goto aY
aZ:
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[490])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[491])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aw, d6)
	a = m.M
	if N == 0 {
		goto bh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		k = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	k = N
	goto v
bh:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto U
	}
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 != 0 {
		goto bi
	}
	H = 52
	I = f
	goto c
U:
	bu = Fn9088(m, aw)
	a = m.M
	if bu != 0 {
		k = bu
		goto v
	}
	H = 52
	I = f
	goto c
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		z = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
	z = l2
	goto u
aS:
	ed = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	w = ed
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bA = 0
	bB = Fn9291(m, f, w)
	a = m.M
	if !(bA <= bB) {
		as = w
		aP = 0
		aQ = 52
		aR = bA
		aS = f
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if bB == 0 {
		goto aL
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
bj:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	O = m.Env.PyObject_VectorcallMethod(m, ef, c+4, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	bK = 53
	if O == 0 {
		b = bK
		goto a
	}
	bL = Fn9292(m, l0, O, c+12)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	if bL == 1 {
		goto bk
	}
	if bL != 0 {
		b = bK
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = eg
	goto u
bk:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto q
aP:
	el = m.Env.PyObject_GetItem(m, z, bR)
	a = m.M
	A = el
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		d = A
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS + 1
	em = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = em
bl:
	en = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[504])))
	eo = m.G5
	if P != eo {
		goto bm
	}
	ep = m.G5
	if d != ep {
		goto o
	}
	goto k
bm:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G29
	if ax == eq {
		goto o
	}
	er = m.G28
	if ax != er {
		goto bn
	}
	if d == P {
		goto k
	}
	goto o
bn:
	es = m.G27
	if ax != es {
		goto o
	}
	if d == P {
		goto k
	}
	et = m.Env.PyUnicode_Equal(m, d, P)
	a = m.M
	b6 = base.B2i32(et == 0)
	goto J
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bo:
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
bp:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aa
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	R = ay
	bX = c + 4
	aA = az
	bY = 2
	goto aN
aJ:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = eE
	goto aK
m:
	n = m.Env.PyObject_RichCompare(m, d, T, int32(3))
	a = m.M
	if n == 0 {
		goto l
	}
	eM = m.G9
	if n == eM {
		goto ab
	}
	eN = m.G10
	if n == eN {
		goto ab
	}
	eO = m.G5
	if n != eO {
		goto bq
	}
ab:
	eP = m.G9
	aD = base.B2i32(n == eP)
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if aD < 0 {
		goto l
	}
	U = aD
	goto n
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G29
	if aC == eI {
		goto m
	}
	eJ = m.G28
	if aC != eJ {
		goto bs
	}
	if d != T {
		goto m
	}
	U = 0
	goto n
bs:
	eK = m.G27
	if aC != eK {
		goto m
	}
	if d == T {
		U = 0
		goto n
	}
	eL = m.Env.PyUnicode_Equal(m, d, T)
	a = m.M
	U = base.B2i32(eL == 0)
	goto n
bq:
	eQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aD = eQ
	goto br
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	eY = m.G6
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	W = Fn9089(m, eZ, c+8, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	ao = 56
	if W == 0 {
		b = ao
		goto a
	}
	ch = 0
	Fn9122(m, W, ch, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		b = ao
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = ao
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cF {
		cG = aI
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cF + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = fp
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG
	if ap == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
af:
	if cq == 0 {
		goto p
	}
	goto t
j:
	cn = 59
	o = m.Env.PyObject_RichCompare(m, C, X, int32(2))
	a = m.M
	if o == 0 {
		b = cn
		goto a
	}
	e7 = m.G9
	if o == e7 {
		goto ag
	}
	e8 = m.G10
	if o == e8 {
		goto ag
	}
	e9 = m.G5
	if o != e9 {
		goto bu
	}
ag:
	fa = m.G9
	aF = base.B2i32(o == fa)
bv:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if aF < 0 {
		b = cn
		goto a
	}
	cq = aF
	goto af
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e3 = m.G29
	if aE == e3 {
		goto j
	}
	e4 = m.G28
	if aE != e4 {
		goto bw
	}
	if C == X {
		goto t
	}
	goto j
bw:
	e5 = m.G27
	if aE != e5 {
		goto j
	}
	if C == X {
		goto t
	}
	e6 = m.Env.PyUnicode_Equal(m, C, X)
	a = m.M
	cq = base.B2i32(e6 != 0)
	goto af
bu:
	fb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = fb
	goto bv
aC:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto ai
	}
	fe = m.G16
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, ct, ff)
	a = m.M
	if fg != 0 {
		goto bx
	}
	b = 60
	goto a
ai:
	cu = Fn9088(m, aG)
	a = m.M
	if cu != 0 {
		p = cu
		goto I
	}
	b = 60
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aD:
	fk = m.Env.PyObject_GetAttr(m, p, cv)
	a = m.M
	t = fk
	goto aE
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[489])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if cA == 0 {
		goto by
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, aH, cz, t)
	a = m.M
	cB = fn
bz:
	cC = 0
	if cC <= cB {
		goto bA
	}
	ac = 0
	ad = 60
	ae = t
	af = cC
	goto r
by:
	fo = m.Env.PyObject_SetAttr(m, aH, cz, t)
	a = m.M
	cB = fo
	goto bz
bA:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto p
az:
	fu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aJ = fu
	goto aA
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	fC = m.G6
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aa = Fn9089(m, fD, c+8, -2147483647)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto al
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	ar = 49
	if aa == 0 {
		b = ar
		goto a
	}
	cU = 0
	Fn9122(m, aa, cU, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		b = ar
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = ar
	goto a
at:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto am
	}
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cZ, fH)
	a = m.M
	if fI != 0 {
		goto bB
	}
	b = 50
	goto a
am:
	c0 = Fn9088(m, aK)
	a = m.M
	if c0 != 0 {
		r = c0
		goto E
	}
	b = 50
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
au:
	fM = m.Env.PyObject_GetAttr(m, r, c1)
	a = m.M
	u = fM
	goto av
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[489])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bC
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, aL, c5, u)
	a = m.M
	c7 = fP
bD:
	if 0 <= c7 {
		goto bE
	}
	H = 50
	I = u
	goto c
bC:
	fQ = m.Env.PyObject_SetAttr(m, aL, c5, u)
	a = m.M
	c7 = fQ
	goto bD
bE:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		db = aM
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = da + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	db = fR
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = db
	goto b
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, b, bn, fd, az, cg, bo, ch, bp, ci, bq, cj, br, ck, bs, fe int32
	var ff, bt, cl, bu, cm, bv, cn, bw, co, aA, fg, fh, fi, bx, fj, fk int32
	var cp, cq, by, cr, bz, fl, cs, ct, bA, F, G, fm, fn, fo, fp, cu int32
	var cv, cw, fq, fr, fs, H, ft, bB, fu, L, cx, cy, fv, fw, fx, cz int32
	var r, fy, cA, fz, cB, fA, fB, s, w, cC, cD, fC, fD, bC, bD, cE int32
	var cF, cG, cH, N, I, cI, cJ, e, cK, cL, cM, cN, cO, fE, fF, cP int32
	var cQ, aB, cR, fG, cS, bE, cT, cU, O, fH, fI, fJ, fK, bF, cV, cW int32
	var cX, fL, fM, fN, aC, cY, bG, cZ, c0, c1, bH, P, Q, c2, c3, n int32
	var c4, c5, fO, bI, x, R, c6, fP, fQ, S, c7, c8, c9, da, db, f int32
	var d, dc, fR, fS, aD, dd, de, df, fT, fU, dg, dh, di, aE, fV, dj int32
	var dk, bJ, aF, l, dl, q, i, j, c, fW, fX, dm, fY, bK, dn, bL int32
	var do, bM, dp, bN, dq, dr, fZ, f0, f1, ds, dt, aG, du, dv, g, J int32
	var dw, f2, f3, dx, dy, aH, dz, f4, dA, bO, dB, dC, T, f5, f6, f7 int32
	var f8, bP, dD, dE, dF, f9, ga, gb, aI, dG, bQ, dH, bR, dI, dJ, U int32
	var V, dK, dL, bS, o, dM, dN, gc, bT, y, W, gd, ge, dO, dP, dQ int32
	var dR, dS, h, k, dT, dU, dV, dW, gf, gg, gh, gi, dX, dY, dZ, gj int32
	var gk, gl, d0, gm, gn, X, d1, d2, d3, d4, d5, d6, gp, gq, gr, gs int32
	var K, d7, d8, d9, bU, bV, ea, eb, ec, gt, ed, ee, gu, gv, gw, ef int32
	var aJ, aK, eg, eh, ei, ej, ek, el, bW, em, en, eo, gx, ep, eq, gy int32
	var gz, gA, Y, bX, bY, bZ, er, es, et, eu, ev, ew, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ex, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var Z, aU, ey, ez, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, eA, eB int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, eC, eD, aj, ak, al, am, an, ao, t, u, eE, eF, eG, eH int32
	var ca, cb, cc, eI, cd, ce, eJ, cf, ap, aq, ar, as, at, au, av, eK int32
	var eL, z, A, B, C, D, E, eM, eN, eO, eP, eQ, eR, eS, eT, v int32
	var p, be, eU, eV, bf, eW, eX, bg, eY, eZ, bh, e0, e1, aw, bi, gB int32
	var gC, gD, bj, e2, e3, bk, e4, e5, bl, e6, e7, bm, e8, e9, fa, ax int32
	var ay int32
	var fb, gE, gF int64
	_, _, _, _, _, _, _, _ = fi, fK, fN, f8, gb, gw, gA, gD
	fc = m.G0
	b = fc - 208
	m.G0 = b
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fb
	bn = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	gE = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto H
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA + 66079
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA + 21920
	fg = m.G12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aA+104287, b+96)
	a = m.M
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bl == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	fa = m.G1
	Fn9364(m, fa+66062, 307, fa+2775)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 208
	return ax
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bj == 0 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e2 {
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e3
	if e3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi + 66079
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 21920
	gB = m.G12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bi+104287, b+128)
	a = m.M
	goto c
ax:
	aw = G + 2
	goto a
ay:
	aw = G + 3
	goto a
f:
	cw = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ft = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[508])))
	bB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[509])))
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bB, fu)
	a = m.M
	if L == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		r = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
	r = L
L:
	fy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[510])))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cB == 0 {
		goto aA
	}
	fA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, r, cA)
	a = m.M
	s = fA
aB:
	if s != 0 {
		goto aC
	}
	w = 0
	a5 = w
	a6 = w
	a7 = w
	a8 = w
	a9 = r
	ba = 314
	bb = w
	bc = w
	bd = w
aD:
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eC {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eD
	if eD != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = ba
	ao = bb
	t = bc
	u = bd
g:
	if t == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ca = am
	cb = ak
	cc = al
	eI = an
	cd = aj
	ce = ao
aE:
	eJ = m.G1
	Fn9364(m, eJ+66062, eI, eJ+2775)
	a = m.M
	cf = 0
	if cd == cf {
		z = cf
		A = ca
		B = b
		C = cb
		D = cc
		E = ce
		goto s
	}
	ap = cf
	aq = ca
	ar = b
	as = cb
	at = cc
	au = cd
	av = ce
M:
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	if eL != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	D = at
	E = av
s:
	if E == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if D == 0 {
		v = z
		p = B
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		v = z
		p = B
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		v = z
		p = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = z
	p = B
h:
	be = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if be == 0 {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eU {
		goto w
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eV
	if eV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+196))
	if bf == 0 {
		goto x
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto x
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eX
	if eX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+200))
	if bg == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+204))
	if bh == 0 {
		ax = v
		ay = p
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e0 {
		ax = v
		ay = p
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e1
	if e1 != 0 {
		ax = v
		ay = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ax = v
	ay = p
	goto e
N:
	cp = 0
	cq = (cp - l2) & 3
	if cq == cp {
		bA = l2
		goto aF
	}
	by = b + 192 + l2<<2
	cr = cq
	bz = l2
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(by)))
	if fl == 0 {
		aw = bz
		goto a
	}
	cs = bz + 1
	ct = cr + -1
	if ct != 0 {
		by = by + 4
		cr = ct
		bz = cs
		goto aG
	}
	bA = cs
aF:
	if uint32(l2+-1) < 3 {
		goto f
	}
	F = b + 192 + bA<<2
	G = bA
aH:
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	if fm == 0 {
		aw = G
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if fn != 0 {
		goto aI
	}
	aw = G + 1
	goto a
au:
	bx = 0
	fj = m.G1
	fk = Fn9426(m, l3, cg, b+160, bx, b+192, l2, az, fj+66079, bx)
	a = m.M
	if fk < bx {
		goto c
	}
	goto N
H:
	if l2 != 4 {
		goto aw
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < co {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = co + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	goto f
I:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ck + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = 0
	fe = m.G1
	ff = Fn9426(m, l3, cg, b+160, bs, b+192, l2, az, fe+66079, bs)
	a = m.M
	if ff < bs {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto N
J:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	goto I
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ci {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ci + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	goto J
av:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	goto K
aI:
	fo = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if fo == 0 {
		goto ax
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if fp == 0 {
		goto ay
	}
	cu = 4
	cv = G + cu
	if cv != cu {
		F = F + 16
		G = cv
		goto aH
	}
	goto f
i:
	if ae == 0 {
		aj = aa
		ak = ab
		al = ac
		am = ad
		an = af
		ao = ag
		t = ah
		u = ai
		goto g
	}
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	goto aD
O:
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eA {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eB
	if eB != 0 {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	ae = aZ
	af = a0
	ag = a1
	ah = a2
	ai = a3
	goto i
z:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	if aU == 0 {
		aa = aL
		ab = aM
		ac = aN
		ad = aO
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		goto i
	}
	aV = aL
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
	a4 = aU
	goto O
A:
	ex = 0
	aL = b1
	aM = b2
	aN = b3
	aO = b4
	aP = b5
	aQ = b6
	aR = b7
	aS = ex
	aT = ex
	Z = b8
	aU = b9
	goto z
Q:
	b0 = 0
	b1 = er
	b2 = es
	b3 = b0
	b4 = et
	b5 = b0
	b6 = eu
	b7 = ev
	b8 = ew
	b9 = b0
	goto A
B:
	bZ = 0
	er = bX
	es = bZ
	et = bZ
	eu = bY
	ev = bZ
	ew = e
	goto Q
R:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	gx = Fn9462(m)
	a = m.M
	if gx != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = em
	ep = m.G1
	if x != 0 {
		goto aS
	}
	eq = 21920
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep + eq
	gy = m.G22
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, ep+45284, b+80)
	a = m.M
aR:
	Y = 0
	aj = 0
	ak = Y
	al = Y
	am = Y
	an = 314
	ao = Y
	t = x
	u = Y
	goto g
T:
	el = m.G1
	Fn9364(m, el+66062, ek, el+2775)
	a = m.M
	bW = 0
	ap = bW
	aq = aD
	ar = b
	as = bW
	at = bW
	au = f
	av = d
	goto M
C:
	dl = 0
	q = bJ
	i = dl
	j = dl
	c = aD
b:
	if aF != 0 {
		goto aU
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fX = m.G32
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW != fX {
		goto aV
	}
	if dm <= q {
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fY+q<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dn < 1073741824 {
		bM = bK
		dp = dn
		goto U
	}
	bN = bK
V:
	g = bN
	J = q + 1
aW:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G31
	if dw == f2 {
		goto aX
	}
	f3 = m.G32
	if dw != f3 {
		goto aY
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dx != 2 {
		T = dx
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		dA = dy
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dA = f4
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dB <= 1073741823 {
		bR = bO
		dI = aH
		dJ = dB
		goto X
	}
	U = bO
	V = aH
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		h = U
		k = V
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL == 0 {
		dQ = g
		dR = U
		dS = V
		goto Z
	}
	h = U
	k = V
k:
	if i == 0 {
		goto D
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto D
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	if dU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	gf = m.G9
	if k == gf {
		goto aa
	}
	gg = m.G10
	if k == gg {
		goto aa
	}
	gh = m.G5
	if k != gh {
		goto a0
	}
aa:
	gi = m.G9
	dZ = base.B2i32(k == gi)
a1:
	if dZ == 0 {
		goto a2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+87)))
	if gk&16 == 0 {
		goto ab
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if d0 == 0 {
		goto ab
	}
	gm = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	X = gm
a3:
	if X != 0 {
		goto a4
	}
	bU = 0
	bV = 320
ac:
	eg = k
	eh = h
	ei = bU
	ej = bV
a5:
	b1 = f
	b2 = eg
	b3 = eh
	b4 = c
	b5 = ei
	b6 = ej
	b7 = d
	b8 = l
	b9 = 0
	goto A
F:
	dk = m.G1
	Fn9364(m, dk+66062, 314, dk+2775)
	a = m.M
	v = 0
	p = b
	goto h
az:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto a6
	}
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cy, fw)
	a = m.M
	if fx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cz = Fn9367(m, bB)
	a = m.M
	if cz == 0 {
		goto F
	}
	r = cz
	goto L
aA:
	fB = m.Env.PyObject_GetAttr(m, r, cA)
	a = m.M
	s = fB
	goto aB
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	fC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fD = m.G21
	if fC == fD {
		goto a7
	}
	N = s
	I = 0
	cI = b + 164
	cJ = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	e = Fn9359(m, N, cI, cJ)
	a = m.M
	if I == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	if e == 0 {
		goto F
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fE = m.G31
	if cO == fE {
		goto a9
	}
	fF = m.G32
	if cO != fF {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 2 {
		O = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cR {
		cS = cQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cR + 1
	fG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = fG
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cT <= 1073741823 {
		c0 = cT
		c1 = aB
		bH = bE
		goto ag
	}
	P = aB
	Q = bE
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		f = P
		d = Q
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 == 0 {
		c9 = P
		da = e
		db = Q
		goto ai
	}
	f = P
	d = Q
l:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	aD = m.Env.PyObject_VectorcallMethod(m, fS, b+160, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if aD != 0 {
		goto bd
	}
	ek = 315
	goto T
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
be:
	cF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cF + 1
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	N = bC
	I = bD
	cI = b + 160
	cJ = 2
	goto a8
ai:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	f = c9
	d = db
	goto l
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	x = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if x != 0 {
		goto bh
	}
	em = 0
	goto R
am:
	bX = 0
	bY = 314
	goto B
ba:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bg
	}
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c0 + 1
	P = c1
	Q = bH
	goto ah
bi:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cY + 1
bj:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= cZ {
		P = aC
		Q = bG
		goto ah
	}
	c0 = cZ
	c1 = aC
	bH = bG
	goto ag
af:
	if O < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fH = m.G1
	fI = m.G22
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, fH+104371, b+48)
	a = m.M
	goto am
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 2 {
		goto bi
	}
	O = cU
	goto af
bk:
	bF = 0
	cV = 314
	if O < bF {
		bX = bF
		bY = cV
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	cW = m.G1
	if O == 1 {
		goto bl
	}
	cX = 21920
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW + cX
	fL = m.G22
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, cW+45284, b+64)
	a = m.M
	bX = bF
	bY = cV
	goto B
bl:
	cX = 104833
	goto bm
bh:
	R = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if R == 0 {
		em = 1
		goto R
	}
	c6 = 0
	fP = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fQ = Fn9461(m, fP, 2)
	a = m.M
	if !(c6 <= fQ) {
		S = 0
		aV = S
		aW = S
		aX = S
		aY = S
		aZ = n
		a0 = 314
		a1 = S
		a2 = x
		a3 = c6
		a4 = R
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		f = x
		d = R
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		f = x
		d = R
		goto l
	}
	c9 = x
	da = n
	db = R
	goto ai
bd:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G32
	if df == fT {
		goto bn
	}
	fU = m.G31
	if df != fU {
		goto bo
	}
bn:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		bJ = dg
		aF = dg
		l = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
	di = 0
	bJ = di
	aF = di
	l = d
	goto C
bo:
	aE = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aE == 0 {
		ek = 318
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+112))
	if dj != 0 {
		bJ = -1
		aF = dj
		l = aE
		goto C
	}
	er = f
	es = 0
	et = aD
	eu = 318
	ev = d
	ew = aE
	goto Q
m:
	b1 = f
	b2 = i
	b3 = j
	b4 = c
	b5 = aJ
	b6 = aK
	b7 = d
	b8 = l
	b9 = g
	goto A
an:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto ao
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	gt = Fn9462(m)
	a = m.M
	if gt != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ea
	ed = m.G1
	if y != 0 {
		goto bq
	}
	ee = 21920
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed + ee
	gu = m.G22
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ed+45284, b+32)
	a = m.M
bp:
	ef = 0
	aL = f
	aM = i
	aN = j
	aO = c
	aP = 0
	aQ = bS
	aR = d
	aS = y
	aT = ef
	Z = l
	aU = ef
	goto z
j:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto bs
	}
	ca = c
	cb = i
	cc = j
	eI = 323
	cd = f
	ce = d
	goto aE
aU:
	dq = m.T0[aF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dq != 0 {
		g = dq
		J = q
		goto aW
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto j
	}
	fZ = m.G23
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn9456(m, dr, f0)
	a = m.M
	if f1 != 0 {
		goto bt
	}
	eg = i
	eh = j
	ei = 0
	ej = 318
	goto a5
U:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dp + 1
	bN = bM
	goto V
aV:
	if dm <= q {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l+16+q<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < do {
		bN = bL
		goto V
	}
	bM = bL
	dp = do
	goto U
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bs:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = c
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = f
	ap = aG
	aq = c
	ar = b
	as = i
	at = j
	au = f
	av = d
	goto M
Z:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	h = dR
	k = dS
	goto k
aY:
	bS = 318
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bw
	}
	aJ = 0
	aK = bS
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
	U = bR
	V = dI
	goto Y
bx:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dG + 1
by:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= dH {
		U = bQ
		V = aI
		goto Y
	}
	bR = bQ
	dI = aI
	dJ = dH
	goto X
W:
	if T < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+104371, b)
	a = m.M
	aJ = 0
	aK = 318
	goto m
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC == 2 {
		goto bx
	}
	T = dC
	goto W
bz:
	bP = 0
	dD = 318
	if T < bP {
		aJ = bP
		aK = dD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	dE = m.G1
	if T == 1 {
		goto bA
	}
	dF = 21920
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE + dF
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dE+45284, b+16)
	a = m.M
	aJ = bP
	aK = dD
	goto m
bA:
	dF = 104833
	goto bB
bw:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	y = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y == 0 {
		ea = 0
		goto an
	}
	W = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if W == 0 {
		ea = 1
		goto an
	}
	gd = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ge = Fn9461(m, gd, 2)
	a = m.M
	if !(0 <= ge) {
		aL = f
		aM = i
		aN = j
		aO = c
		aP = W
		aQ = bS
		aR = d
		aS = y
		aT = o
		Z = l
		aU = 0
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		h = W
		k = y
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		h = W
		k = y
		goto k
	}
	dQ = o
	dR = W
	dS = y
	goto Z
a0:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto a1
	}
	bU = dX
	bV = 319
	goto ac
ar:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = J
	i = k
	j = h
	c = d9
	goto b
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d5 == 0 {
		goto as
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto as
	}
	gp = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	K = gp
at:
	if K != 0 {
		goto bC
	}
	bU = 0
	bV = 322
	goto ac
ab:
	gn = m.Env.PyObject_GetAttr(m, c, h)
	a = m.M
	X = gn
	goto a3
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d9 = X
	goto ar
as:
	if d4 == 0 {
		goto bD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if gq != 0 {
		gr = Fn9443(m, c, h)
		a = m.M
		K = gr
		goto at
	}
bD:
	gs = Fn9444(m, c, h)
	a = m.M
	K = gs
	goto at
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d9 = K
	goto ar
bq:
	ee = 104833
	goto br
aS:
	eq = 104833
	goto aT
}
