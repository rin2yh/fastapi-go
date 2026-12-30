//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p79"
	"unsafe"
)

func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, W, dI, aw, ax, a2, ay, dJ, dK, t, dL, a3, dM, a4, az int32
	var a5, dN, a6, dO, a7, aA, a8, dP, a9, dQ, ba, aB, bb, dR, bc, dS int32
	var bd, aC, be, dT, bf, dU, bg, aD, bh, dV, bi, dW, bj, aE, bk, dX int32
	var dY, dZ, bl, bm, bn, bo, X, aF, d0, aG, d1, d2, u, d3, bp, bq int32
	var d4, br, d5, d6, bs, aH, d7, d8, G, d9, v, ea, bt, bu, eb, ec int32
	var ed, bv, bw, Y, bx, by, Z, bz, bA, aa, bB, bC, ab, bD, bE, ac int32
	var bF, bG, bH, w, aI, aJ, aK, aL, aM, bI, ee, ad, ef, aN, n, eg int32
	var bJ, aO, bK, aP, bL, eh, x, y, z, bM, ei, aQ, ej, H, bN, bO int32
	var ek, el, em, bP, o, aR, en, eo, bQ, bR, bS, bT, ep, ae, eq, f int32
	var bU, bV, er, es, et, bW, j, eu, bX, ev, bY, ew, ex, g, bZ, b0 int32
	var b1, ey, b2, ez, b3, eA, eB, I, b4, b5, eC, b6, eD, b7, b8, b9 int32
	var ca, eE, eF, eG, cb, h, eH, cc, eI, cd, eJ, eK, J, ce, cf, eL int32
	var cg, eM, ch, ci, cj, ck, eN, K, L, cl, cm, cn, co, cp, cq, cr int32
	var d, eO, cs, eP, ct, eQ, eR, e, aS, eS, eT, eU, eV, cu, cv, cw int32
	var cx, cy, cz, eW, cA, eX, cB, eY, eZ, af, cC, cD, c, cE, cF, e0 int32
	var aT, e1, N, cG, cH, e2, e3, e4, cI, aU, k, e5, cJ, e6, cK, e7 int32
	var e8, i, O, e9, cL, fa, cM, fb, fc, l, cN, cO, fd, cP, fe, cQ int32
	var ff, fg, p, fh, fi, ag, ah, cR, cS, cT, cU, P, cV, A, cW, fj int32
	var q, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ai, aV, c9 int32
	var da, db, dc, dd, aW, aX, aY, de, Q, B, R, aj, fk, fl, fm, aZ int32
	var a0, fn, ak, fo, fp, S, df, fq, dg, dh, T, fr, C, D, E, r int32
	var al, s, am, an, di, dj, ao, dk, dl, ap, dm, dn, do, dp, dq, dr int32
	var ds, U, F, dt, du, aq, dv, dw, ar, dx, dy, as, dz, dA, at, dB int32
	var dC, au, dD, dE, av, dF, dG, V int32
	var a1, fs, ft, fu int64
	_ = ed
	dH = m.G0
	b = dH - 112
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	W = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dI
	fs = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	if l3 == 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw <= -1 {
		goto a
	}
	if aw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 71216
	ea = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	if -1 < l2 {
		goto ai
	}
	bt = v + 7679
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	if -1 < l2 {
		goto ak
	}
	bu = v + 26280
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	eb = m.G26
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, v+98397, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	bH = m.G1
	Fn508(m, bH+71212, 140, bH+2099)
	a = m.M
	V = 0
d:
	m.G0 = b + 112
	return V
l:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
am:
	ee = m.G5
	if w != ee {
		c = w
		goto G
	}
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aN = ef
an:
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	if n == 0 {
		goto ao
	}
	eg = m.G5
	if n != eg {
		goto ap
	}
ao:
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bJ != 0 {
		aN = bJ
		goto an
	}
	aO = 0
	x = aO
	y = aO
	z = aO
aq:
	bM = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[5])))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aQ, ej)
	a = m.M
	if H == 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		o = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bN + 1
	o = H
H:
	aR = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[6])))
	bQ = m.Env.PyObject_HasAttrWithError(m, o, eo)
	a = m.M
	if bQ != -1 {
		goto as
	}
	Q = o
	B = 144
	R = aR
e:
	Fn467(m, Q)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	Fn467(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fk = m.G4
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn649(m, ad, fl)
	a = m.M
	if fm == aj {
		T = B
		goto f
	}
	aZ = m.G1
	Fn508(m, aZ+71212, B, aZ+2099)
	a = m.M
	Fn653(m, ad, b+104, b+108, b+100)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	ak = 149
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	S = Fn492(m, fp, b+68, -2147483647, a0)
	a = m.M
	if S == a0 {
		T = ak
		goto f
	}
	df = 0
	fq = m.G5
	Fn496(m, S, df, df, fq)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dg {
		T = ak
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dh
	if dh != 0 {
		T = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = ak
f:
	Fn650(m, ad, y, x, z)
	a = m.M
	fr = m.G5
	C = aj
	D = fr
	E = T
b:
	r = C
	al = D
	s = 0
	am = E
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	ds = m.G1
	Fn508(m, ds+71212, am, ds+2099)
	a = m.M
	U = al
	F = 0
I:
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == 0 {
		V = F
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		V = F
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		V = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	V = F
	goto d
at:
	if t == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
E:
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	default:
		goto ah
	}
F:
	ay = 0
	dJ = m.G1
	dK = Fn641(m, l3, l1+l2<<2, b+64, ay, b+32, l2, aw, dJ+71216, ay)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dK < ay {
		goto at
	}
	if t != 0 {
		az = t
		goto aw
	}
	dL = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a3 {
		goto ax
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a3 + 1
ax:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	az = a4
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a5 != 0 {
		aA = a5
		goto ay
	}
	dN = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a6 {
		goto az
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a6 + 1
az:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	aA = a7
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 != 0 {
		aB = a8
		goto aA
	}
	dP = m.G34
	a9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a9 {
		goto aB
	}
	dQ = m.G34
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a9 + 1
aB:
	ba = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	aB = ba
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb != 0 {
		aC = bb
		goto aC
	}
	dR = m.G34
	bc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bc {
		goto aD
	}
	dS = m.G34
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc + 1
aD:
	bd = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	aC = bd
aC:
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be != 0 {
		aD = be
		goto aE
	}
	dT = m.G34
	bf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bf {
		goto aF
	}
	dU = m.G34
	*(*int32)(unsafe.Add(a, uint32(dU))) = bf + 1
aF:
	bg = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	aD = bg
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh != 0 {
		w = az
		aI = bh
		aJ = aA
		aK = aB
		aL = aC
		aM = aD
		goto l
	}
	dV = m.G34
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bi {
		goto aG
	}
	dW = m.G34
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi + 1
aG:
	bj = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	w = az
	aI = bj
	aJ = aA
	aK = aB
	aL = aC
	aM = aD
	goto l
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	goto F
x:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = m.G34
	u = *(*int32)(unsafe.Add(a, uint32(d2)))
	if u < 1073741824 {
		goto aI
	}
	d3 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
aJ:
	bq = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	d4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aH = d4
aK:
	d7 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	if 1073741823 < aH {
		goto K
	}
	d8 = m.G34
	*(*int32)(unsafe.Add(a, uint32(d8))) = aH + 1
K:
	G = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d9 = m.G5
	w = aG
	aI = G
	aJ = d9
	aK = G
	aL = G
	aM = G
	goto l
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	if 1073741823 < aF {
		aG = X
		goto x
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = aF + 1
	aG = X
	goto x
au:
	dZ = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bl < 1073741824 {
		goto aL
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	aG = bm
	goto x
av:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bk + 1
aM:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	X = aE
	aF = dY
	goto L
aL:
	bn = m.G5
	bo = bl + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	X = bn
	aF = bo
	goto L
aN:
	br = m.G34
	*(*int32)(unsafe.Add(a, uint32(br))) = u + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if u < 1073741822 {
		goto aO
	}
	d5 = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	goto K
aI:
	bp = m.G34
	*(*int32)(unsafe.Add(a, uint32(bp))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	if u != 1073741823 {
		goto aN
	}
	goto aJ
aO:
	d6 = m.G34
	bs = u + 3
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	aH = bs
	goto aK
ai:
	bt = v + 7019
	goto aj
ak:
	bu = v + 99017
	goto al
y:
	de = 0
	Q = de
	B = aY
	R = de
	goto e
M:
	aY = 144
	goto y
N:
	aY = 145
	goto y
O:
	aY = 147
	goto y
z:
	C = 0
	D = aW
	E = aX
	goto b
G:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[8])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aT, e1)
	a = m.M
	if N == cE {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cG + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	k = N
aR:
	e5 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[9])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cK == 0 {
		goto aS
	}
	e7 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	i = e7
aT:
	O = 151
	if i == 0 {
		aW = c
		aX = O
		goto z
	}
	e9 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[10])))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cM == 0 {
		goto aU
	}
	fb = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, i, cL)
	a = m.M
	l = fb
aV:
	if l != 0 {
		goto aW
	}
	r = 0
	al = c
	s = i
	am = O
	goto m
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bK + 1
aX:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL + 1
aY:
	eh = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	x = n
	y = aP
	z = eh
	goto aq
ar:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aZ
	}
	ek = m.G8
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bO, el)
	a = m.M
	if em == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bP = Fn509(m, aQ)
	a = m.M
	if bP == 0 {
		goto M
	}
	o = bP
	goto H
as:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bT = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	ae = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[5])))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ep, ae, eq)
	a = m.M
	if bQ == 0 {
		goto a0
	}
	if f == 0 {
		goto a1
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	j = f
a3:
	eu = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[6])))
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bY == 0 {
		goto a4
	}
	ew = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, j, bX)
	a = m.M
	g = ew
a5:
	bZ = 145
	if g == 0 {
		Q = j
		B = bZ
		R = aR
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	ey = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[11])))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b3 == 0 {
		goto a6
	}
	eA = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, g, b2)
	a = m.M
	I = eA
a7:
	if I != 0 {
		goto a8
	}
	Q = 0
	B = bZ
	R = g
	goto e
c:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if y == cl {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if z == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	d = K
a9:
	eO = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[12])))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if ct == 0 {
		goto ba
	}
	eQ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	e = eQ
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aS = 150
	if e == 0 {
		aW = d
		aX = aS
		goto z
	}
	eS = m.G33
	if e == eS {
		goto R
	}
	eT = m.G34
	if e == eT {
		goto R
	}
	eU = m.G5
	if e != eU {
		goto bc
	}
R:
	eV = m.G33
	cw = base.B2i32(e == eV)
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	if cw == cz {
		c = d
		goto G
	}
	eW = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[12])))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cB == 0 {
		goto be
	}
	eY = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	af = eY
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	if af == 0 {
		aW = d
		aX = aS
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d = af
	goto a9
U:
	eN = m.G5
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	K = cj
	L = ck
	goto c
a0:
	if f == 0 {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		h = f
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	h = f
V:
	eH = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[13])))
	eI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cd == 0 {
		goto bh
	}
	eJ = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, cc)
	a = m.M
	J = eJ
bi:
	if J != 0 {
		goto bj
	}
	Q = h
	B = 147
	R = aR
	goto e
a1:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto bk
	}
	er = m.G8
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bV, es)
	a = m.M
	if et == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	bW = Fn509(m, ae)
	a = m.M
	if bW == 0 {
		goto N
	}
	j = bW
	goto a3
a4:
	ex = m.Env.PyObject_GetAttr(m, j, bX)
	a = m.M
	g = ex
	goto a5
a6:
	eB = m.Env.PyObject_GetAttr(m, g, b2)
	a = m.M
	I = eB
	goto a7
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eC = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if !(b6 <= 1073741823) {
		K = I
		L = b + 108
		goto c
	}
	eD = m.G5
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = b7
	b8 = b + 108
	if b7 == 0 {
		cj = I
		ck = b8
		goto U
	}
	K = I
	L = b8
	goto c
bg:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bl
	}
	eE = m.G8
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, ca, eF)
	a = m.M
	if eG == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cb = Fn509(m, ae)
	a = m.M
	if cb == 0 {
		goto O
	}
	h = cb
	goto V
bh:
	eK = m.Env.PyObject_GetAttr(m, h, cc)
	a = m.M
	J = eK
	goto bi
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eL = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if !(cg <= 1073741823) {
		K = J
		L = b + 104
		goto c
	}
	eM = m.G5
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ch
	ci = b + 104
	if ch != 0 {
		K = J
		L = ci
		goto c
	}
	cj = J
	ck = ci
	goto U
ba:
	eR = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	e = eR
	goto bb
bc:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cv < cu {
		C = cu
		D = d
		E = aS
		goto b
	}
	cw = cv
	goto bd
be:
	eZ = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	af = eZ
	goto bf
aP:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto Y
	}
	e2 = m.G8
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cH, e3)
	a = m.M
	if e4 != 0 {
		goto bm
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	C = cI
	D = c
	E = 151
	goto b
Y:
	aU = Fn509(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	if aU != 0 {
		k = aU
		goto aR
	}
	C = 0
	D = c
	E = 151
	goto b
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aS:
	e8 = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	i = e8
	goto aT
aU:
	fc = m.Env.PyObject_GetAttr(m, i, cL)
	a = m.M
	l = fc
	goto aV
aW:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	fd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[14])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cQ == 0 {
		goto bn
	}
	ff = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	p = ff
bo:
	if p == 0 {
		C = l
		D = c
		E = O
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fi = m.G32
	if fh == fi {
		goto bp
	}
	P = k
	cV = -2147483646
	A = 0
	cW = b + 64 | 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	fj = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[15])))
	if q == 0 {
		r = l
		al = c
		s = p
		am = O
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cX + 1
br:
	cY = m.Env.PyObject_Vectorcall(m, P, cW, cV, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	if A == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if cY == ai {
		r = ai
		al = c
		s = ai
		am = O
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	db = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		U = c
		F = db
		goto I
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	U = c
	F = dd
	goto I
bn:
	fg = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	p = fg
	goto bo
bp:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	P = ah
	cV = 3
	A = ag
	cW = b + 64
	goto bq
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, B, ax, s, t, C, u, ay, az, D, aA, E, aB, F, v int32
	var aC, k, aD, aE, aF, l, G, H, w, I, aG, J, aH, K, x, L int32
	var aI, aJ, y, aK, h, N, n, aL, aM, aN, o, O, P, Q, R, aO int32
	var aP, aQ, S, c, aR, aS, z, A, T, U, V, W, f, i, X, Y int32
	var Z, d, aa, ab, ac, ad, ae, aT, e, af, aU, aV, p, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, g, q, as, at, r, au, av int32
	var j int32
	var aW int64
	_, _ = aF, aN
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64998
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 99017
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+98397, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	Q = m.G1
	Fn508(m, Q+64994, 278, Q+2099)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		j = g
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		j = g
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = g
	goto c
a:
	ar = m.G1
	Fn508(m, ar+64994, 283, ar+2099)
	a = m.M
	g = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G32
	if aR == aS {
		goto t
	}
	f = 0
	i = c
	X = b + 68
	Y = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Z = 0
	d = Fn492(m, i, X, Y, Z)
	a = m.M
	if f == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aT = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[19])))
	if e == ae {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	p = m.Env.PyObject_Vectorcall(m, aV, b+68, int32(-2147483647), e)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		g = am
		goto f
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	g = ao
	goto f
x:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto y
	}
	aO = m.G8
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, R, aP)
	a = m.M
	if aQ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	S = Fn509(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto h
j:
	L = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, y, aK)
	a = m.M
	if h == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
	goto h
k:
	if l2 != 1 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aG = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < J {
		goto A
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = J + 1
A:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	x = K
	goto j
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	u = 0
	ay = m.G1
	az = Fn641(m, l3, l1+l2<<2, b+64, u, b+56, l2, s, ay+64998, u)
	a = m.M
	if az < u {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		v = D
		goto B
	}
	aA = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < E {
		goto C
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = E + 1
C:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	v = F
B:
	if l2 != 0 {
		x = v
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC != 0 {
		x = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64998
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aD = m.G26
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, k+98397, b+32)
	a = m.M
	goto d
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto l
t:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
E:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto q
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	f = A
	i = z
	X = b + 64
	Y = 2
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	en = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = en
	fF = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 18718
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 26280
	ev = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bw = T + 7019
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto ax
	}
	bx = 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	ew = m.G26
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, T+98397, b)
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
	Fn508(m, ej+18714, 925, ej+2099)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 18718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 26280
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aD+98397, b+32)
	a = m.M
	goto i
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eA = m.G22
	if by == eA {
		goto az
	}
	eB = m.G16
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
	eE = m.G22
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
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[24])))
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
	Fn508(m, dY+18714, L, dY+2099)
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
	ep = Fn641(m, l3, l1+l2<<2, b+64, aO, b+96, l2, aJ, eo+18718, aO)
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
	ao = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[25])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[25])))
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
	bw = T + 7679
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[26])))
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
	eG = m.G37
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn507(m, bM, eH)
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
	e = Fn739(m, g, u)
	a = m.M
	if e == 0 {
		dp = g
		dq = b1
		dr = c
		goto aK
	}
	eP = m.G33
	if e == eP {
		goto X
	}
	eQ = m.G34
	if e == eQ {
		goto X
	}
	eR = m.G5
	if e != eR {
		goto a5
	}
X:
	eS = m.G33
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[27])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[24])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[28])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[4])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[29])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[31])))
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
	e0 = m.G8
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b8, e1)
	a = m.M
	if e2 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b9 = Fn509(m, a0)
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
	e5 = m.G8
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cc, e6)
	a = m.M
	if e7 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cd = Fn509(m, a1)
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
	fa = m.G8
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cg, fb)
	a = m.M
	if fc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	ch = Fn509(m, a2)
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
	fi = m.G32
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
	s = Fn492(m, Y, cp, co, cq)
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
		fl = Fn660(m, k, s)
		a = m.M
		v = fl
		goto ak
	}
bq:
	fm = Fn661(m, k, s)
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
	fo = m.G32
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
	i = Fn492(m, Z, cL, cK, cM)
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
	fp = m.G11
	fq = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[32])))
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
	K = Fn680(m, h, t, c1)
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
	fw = m.G12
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
	fs = m.G11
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
	aw = Fn739(m, u, K)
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
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fd = *(*int64)(unsafe.Add(a, uint32(c9)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 6688
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 99017
	df = m.G26
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ae+98397, c)
	a = m.M
d:
	c5 = m.G1
	Fn1421(m, c5+6657, 246, c5+2539)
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
	Fn1421(m, c0+6657, f, c0+2539)
	a = m.M
	aa = 0
	goto v
e:
	di = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[34])))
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
	db = Fn1462(m, l3, l1+l2<<2, c+56, c+52, l2, ao, da+6688)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + 6688
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac + 3762
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ac + 99017
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, ac+98397, c+32)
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
	aD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[35])))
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
	aJ = Fn1491(m, p, L)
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
	aO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[35])))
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
	cS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[34])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[34])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[36])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[37])))
	as = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[38])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[34])))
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
		dA = Fn1503(m, i, u)
		a = m.M
		q = dA
		goto F
	}
aL:
	dB = Fn1504(m, i, u)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[39])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[40])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[35])))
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
	eE = m.G22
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
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[41])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[34])))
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
		dS = Fn1503(m, j, v)
		a = m.M
		w = dS
		goto Q
	}
a6:
	dT = Fn1504(m, j, v)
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
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[40])))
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
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[35])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[34])))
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
		d5 = Fn1503(m, k, x)
		a = m.M
		l = d5
		goto V
	}
bf:
	d6 = Fn1504(m, k, x)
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
	bG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[34])))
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
		eh = Fn1503(m, n, y)
		a = m.M
		d = eh
		goto aa
	}
bk:
	ei = Fn1504(m, n, y)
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
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[42])))
	if d == bR {
		ak = bQ
		goto m
	}
	ek = m.G5
	if d == ek {
		goto ad
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = m.G15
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
	bY = Fn1480(m, ew)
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
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[43])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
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
	eL = m.G8
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cl, eM)
	a = m.M
	if eN != 0 {
		goto bA
	}
	f = 258
	goto a
af:
	cm = Fn1427(m, as)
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
	eT = m.G32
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
	cz = Fn1428(m, X, cy, cx)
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
	eY = m.G11
	eZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[45])))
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
	e5 = m.G12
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
	e1 = m.G11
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
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	fS = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 58523
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 26280
	eB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aq
	}
	bV = Y + 7019
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	if l2 < 2 {
		goto as
	}
	bW = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, Y+98397, b)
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
	Fn2814(m, en+58501, 818, en+3024)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2 + 58523
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2 + 26280
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, a2+98397, b+96)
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
	eF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[50])))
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
	Fn2814(m, d5+58501, J, d5+3024)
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
	es = Fn2916(m, l3, l1+l2<<2, b+144, bd, b+128, l2, a8, er+58523, bd)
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
	au = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[51])))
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
	eu = m.G33
	bL = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < bL {
		goto aA
	}
	ev = m.G33
	*(*int32)(unsafe.Add(a, uint32(ev))) = bL + 1
aA:
	bM = m.G33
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
	az = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[51])))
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
	ez = m.G33
	bT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bT {
		goto aJ
	}
	eA = m.G33
	*(*int32)(unsafe.Add(a, uint32(eA))) = bT + 1
aJ:
	bU = m.G33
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
	bV = Y + 7679
	goto ar
as:
	bW = 2
	goto at
av:
	eH = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[52])))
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
	eN = m.G39
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	b7 = 0
	Fn2849(m, eO, b7, b7)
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
	Fn2814(m, dY+58501, aX, dY+3024)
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
	Fn2814(m, dz+58501, bw, dz+3024)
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
	fr = m.G22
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
	fw = m.G16
	if cV == fw {
		goto aS
	}
	fx = m.G22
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[53])))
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
	eI = m.G11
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
	eK = m.G12
	if b2 == eK {
		fU = *(*float64)(unsafe.Add(a, uint32(o)+8))
		Z = base.F64_eq(fU, float64(1))
		goto h
	}
	b3 = 0
	eL = m.Env.PyObject_RichCompare(m, o, b1, int32(2))
	a = m.M
	b4 = Fn2939(m, eL)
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
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[54])))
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
	aa = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[55])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[56])))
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
	eU = m.G12
	if bl == eU {
		goto p
	}
	eV = m.G11
	if bl != eV {
		goto a5
	}
	if k != aa {
		goto p
	}
	ab = 1
	goto q
a5:
	eW = m.G15
	if bl != eW {
		goto p
	}
	if k != aa {
		goto a3
	}
	ab = 1
	goto q
a4:
	eX = m.G33
	if q == eX {
		goto ag
	}
	eY = m.G34
	if q == eY {
		goto ag
	}
	eZ = m.G5
	if q != eZ {
		goto a6
	}
ag:
	e0 = m.G33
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
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[57])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[58])))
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
	B = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[59])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[60])))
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
	fh = m.G26
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, fg+62991, b+32)
	a = m.M
	goto U
bi:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[61])))
	l = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, g, fl)
	a = m.M
	if l == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fm = m.G22
	if cz == fm {
		goto bj
	}
	fn = m.G16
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
	fL = Fn2951(m)
	a = m.M
	if fL != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	dv = m.G1
	if C != 0 {
		goto bo
	}
	dw = 26280
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv + dw
	fM = m.G39
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, dv+49410, b+80)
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
	ft = m.G37
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = Fn2838(m, cO, fu)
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
	fA = m.G39
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+98481, b+48)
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
	c4 = 26280
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3 + c4
	fD = m.G39
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, c3+49410, b+64)
	a = m.M
	v = e
	w = h
	x = g
	y = c2
	z = i
	A = d
	goto c
bv:
	c4 = 99017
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
	fI = Fn2950(m, fH, 2)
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
	dw = 99017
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
func Fn4919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, dW, b, bj, aO, bk, dX, dY, D, E, s, aP, bl, dZ, d0, d1 int32
	var d2, d3, bm, bn, aQ, d4, d5, d6, d7, ak, t, d8, aR, F, d9, bo int32
	var aS, bp, aT, bq, ea, u, c, d, br, eb, aU, ec, U, bs, bt, ed int32
	var ee, ef, bu, i, eg, bv, eh, bw, ei, ej, l, al, bx, ek, el, V int32
	var W, by, bz, aV, aW, bA, bB, v, am, G, an, bC, w, bD, bE, bF int32
	var bG, em, bH, en, bI, eo, ep, e, bJ, bK, bL, bM, bN, bO, eq, er int32
	var es, et, j, ao, bP, eu, bQ, ev, bR, ew, ex, x, bS, bT, ey, ez int32
	var bU, bV, ap, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, aq, eA, eB, eC, cb, ar, cc, cd, aX, X, eD, H, y, eE int32
	var ce, eF, eG, eH, eI, eJ, aY, cf, aZ, cg, eK, ch, a0, ci, eL, eM int32
	var a1, eN, as, cj, at, ck, cl, eO, cm, eP, cn, au, co, cp, cq, cr int32
	var eQ, cs, eR, ct, cu, cv, av, cw, cx, cy, cz, cA, cB, cC, cD, f int32
	var cE, eS, a2, eT, Y, cF, cG, eU, eV, eW, cH, n, eX, eY, Z, aa int32
	var cI, cJ, a3, a4, cK, cL, aw, ax, z, I, cM, g, cN, cO, cP, cQ int32
	var a5, eZ, e0, ay, e1, cR, e2, cS, e3, e4, az, cT, k, cU, cV, cW int32
	var e5, a6, e6, ab, cX, cY, e7, e8, e9, cZ, o, fa, fb, ac, ad, c0 int32
	var c1, a7, a8, c2, c3, aA, J, aB, A, c4, p, c5, c6, c7, c8, fc int32
	var c9, fd, da, fe, ff, db, dc, fg, a9, fh, ae, dd, de, fi, fj, fk int32
	var df, q, fl, dg, fm, dh, fn, fo, r, di, dj, fp, fq, af, ag, dk int32
	var dl, ba, bb, dm, dn, aC, K, aD, B, do, dp, dq, dr, ds, dt, bc int32
	var bd, du, be, bf, bg, aE, dv, dw, aF, aG, aH, aI, dx, dy, bh, L int32
	var N, O, P, dz, dA, dB, dC, Q, R, ah, S, T, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, h, C, aJ, dL, dM, aK, dN, dO, aL, dP, dQ, aM int32
	var dR, dS, aN, dT, dU, dV, ai, aj int32
	var fr, fs int64
	_, _, _ = d3, d7, eC
	bi = 0
	dW = m.G0
	b = dW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bj = m.G1
	fr = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	if l3 == bi {
		goto M
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto M
	}
	if l2 != 0 {
		goto N
	}
	bk = 0
	dX = m.G1
	dY = Fn4873(m, l3, l1+l2<<2, b+64, b+80, bk, aO, dX+11188)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dY < bk {
		goto al
	}
	if D != 0 {
		goto am
	}
	aP = b + 64
O:
	bl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d0
	d1 = m.G26
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, bl+88246, b+48)
	a = m.M
al:
	if D == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
k:
	dV = m.G1
	Fn4607(m, dV+11161, 368, dV+1913)
	a = m.M
	ai = b
	aj = 0
f:
	m.G0 = ai + 96
	return aj
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if aJ == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if aK == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if aL == 0 {
		ai = h
		aj = C
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dP {
		ai = h
		aj = C
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dQ
	if dQ != 0 {
		ai = h
		aj = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	ai = h
	aj = C
	goto f
n:
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if R == 0 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dF {
		goto o
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dG
	if dG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if Q == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if T == 0 {
		h = b
		C = S
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		h = b
		C = S
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		h = b
		C = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	h = b
	C = S
	goto d
b:
	cE = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[64])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[65])))
	eT = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a2, eT)
	a = m.M
	if Y == 0 {
		goto an
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		n = Y
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF + 1
	n = Y
Q:
	eX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eY = m.G32
	if eX == eY {
		goto ao
	}
	aw = ak
	ax = -2147483647
	z = 0
	I = n
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	cM = 0
	g = Fn4603(m, I, aw, ax, cM)
	a = m.M
	if z == cM {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto R
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[66])))
	ay = Fn4603(m, e0, b+68, -2147483647, a5)
	a = m.M
	if ay != 0 {
		goto ap
	}
	L = 0
	N = g
	O = 381
	P = a5
e:
	dz = m.G1
	Fn4607(m, dz+11161, O, dz+1913)
	a = m.M
	dA = L
	dB = N
	dC = P
aq:
	Q = dA
	R = dB
	ah = f
	S = 0
	T = dC
	goto n
S:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = cD
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(t)+88))
	eD = m.G9
	if X == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = *(*int32)(unsafe.Add(a, uint32(eD)))
	if H != y {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	at = X
as:
	ck = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	eO = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < cm {
		goto at
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = cm + 1
at:
	cn = *(*int32)(unsafe.Add(a, uint32(t)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = u
	if au == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	eQ = m.G5
	if d == 0 {
		f = eQ
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	eR = m.G5
	if 1073741823 < cs {
		f = eR
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	cu = m.G5
	if ct == 0 {
		cD = cu
		goto S
	}
	f = cu
	goto b
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto a
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto a
	}
	aX = ar
	goto w
h:
	cb = 0
	Q = cb
	R = b0
	ah = x
	S = s
	T = cb
	goto n
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 11188
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 26280
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aq+98397, b+16)
	a = m.M
	goto c
au:
	ak = b + 68
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aR = d8
av:
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	if F == 0 {
		goto aw
	}
	d9 = m.G5
	if F != d9 {
		goto ax
	}
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bo != 0 {
		aR = bo
		goto av
	}
	aS = 0
	u = aS
	c = aS
	d = aS
ay:
	br = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[64])))
	aU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[67])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if U == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		i = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bs + 1
	i = U
U:
	eg = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[68])))
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bw == 0 {
		goto aA
	}
	ei = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, i, bv)
	a = m.M
	l = ei
aB:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 0 {
		goto aC
	}
	if 1073741823 < al {
		goto V
	}
	bx = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = m.G32
	if ek == el {
		goto aD
	}
	v = 0
	am = ak
	G = l
	an = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bC = 0
	w = Fn4603(m, G, am, an, bC)
	a = m.M
	if v == bC {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto W
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if w == 0 {
		goto a
	}
	em = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[69])))
	en = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bI == 0 {
		goto aE
	}
	eo = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, w, bH)
	a = m.M
	e = eo
aF:
	if e != 0 {
		goto aG
	}
	ar = w
	goto T
M:
	if l2 != 0 {
		goto N
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 11188
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G26
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aQ+88246, b)
	a = m.M
	goto c
am:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		aP = b + 64 | 4
		goto O
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s != 0 {
		goto au
	}
	aP = b + 64 | 8
	goto O
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
aH:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aI:
	ea = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	u = F
	c = aT
	d = ea
	goto ay
az:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aJ
	}
	ed = m.G8
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bt, ee)
	a = m.M
	if ef == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bu = Fn4614(m, aU)
	a = m.M
	if bu == 0 {
		goto a
	}
	i = bu
	goto U
aA:
	ej = m.Env.PyObject_GetAttr(m, i, bv)
	a = m.M
	l = ej
	goto aB
aK:
	if 1073741823 < ao {
		goto a
	}
	ca = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto a
	}
	aX = e
	goto w
aC:
	if 1073741823 < al {
		goto a
	}
	b9 = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 == 0 {
		aX = i
		goto w
	}
	goto a
aD:
	V = *(*int32)(unsafe.Add(a, uint32(l)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = by + 1
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aM:
	aV = 2
	aW = b + 64
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		v = W
		am = aW
		G = V
		an = aV
		goto x
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		v = W
		am = aW
		G = V
		an = aV
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = W
	am = aW
	G = V
	an = aV
	goto x
aE:
	ep = m.Env.PyObject_GetAttr(m, w, bH)
	a = m.M
	e = ep
	goto aF
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto X
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+56))
	if bN == 0 {
		goto Y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO == 0 {
		goto Y
	}
	eq = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	j = eq
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto aK
	}
	if 1073741823 < ao {
		goto aa
	}
	bP = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	eu = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[71])))
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bR == 0 {
		goto aN
	}
	ew = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, bQ)
	a = m.M
	x = ew
aO:
	if x != 0 {
		goto aP
	}
	ar = j
	goto T
Y:
	if bM == 0 {
		goto aQ
	}
	er = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if er != 0 {
		es = Fn4920(m, e, E)
		a = m.M
		j = es
		goto Z
	}
aQ:
	et = Fn4921(m, e, E)
	a = m.M
	j = et
	goto Z
aN:
	ex = m.Env.PyObject_GetAttr(m, j, bQ)
	a = m.M
	x = ex
	goto aO
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto ab
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+87)))
	if ez&16 != 0 {
		goto aR
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = u
	if ap == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bW {
		goto z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto A
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	b0 = 0
	if d == b0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
aR:
	if c == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto C
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if d == 0 {
		f = x
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		f = x
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		f = x
		goto b
	}
	cD = x
	goto S
g:
	cv = *(*int32)(unsafe.Add(a, uint32(t)+92))
	av = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = u
	if av == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
D:
	if c == 0 {
		goto E
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if d == 0 {
		goto F
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto F
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cC = m.G1
	Fn4607(m, cC+11161, 372, cC+1913)
	a = m.M
	h = b
	C = 0
	goto d
ar:
	eE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eE)+84))
	if ce&67108864 == 0 {
		goto aT
	}
	eF = Fn4868(m, H, y)
	a = m.M
	a1 = eF
ac:
	if a1 == 0 {
		goto g
	}
	eN = *(*int32)(unsafe.Add(a, uint32(t)+88))
	as = eN
ad:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = cj
	if as == cj {
		goto t
	}
	at = as
	goto as
aT:
	eG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+84))
	if -1 < eH {
		goto i
	}
	if -1 < ce {
		goto i
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if eI&1073741824 == 0 {
		goto i
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if eJ&64 == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if aY == 0 {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if cf < 1 {
		goto g
	}
	aZ = aY + 16
	cg = cf
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eK == y {
		as = X
		goto ad
	}
	ch = cg + -1
	if ch == 0 {
		goto g
	}
	aZ = aZ + 4
	cg = ch
	goto aV
i:
	eM = m.Env.PyErr_GivenExceptionMatches(m, H, y)
	a = m.M
	a1 = eM
	goto ac
aU:
	a0 = H
aW:
	if a0 == 0 {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if ci != y {
		a0 = ci
		goto aW
	}
	as = X
	goto ad
aX:
	eL = m.G30
	a1 = base.B2i32(y == eL)
	goto ac
s:
	bh = 0
	L = bh
	N = bh
	O = 380
	P = bh
	goto e
an:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto aY
	}
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cG, eV)
	a = m.M
	if eW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cH = Fn4614(m, a2)
	a = m.M
	if cH == 0 {
		goto s
	}
	n = cH
	goto Q
ao:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI + 1
aZ:
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ + 1
a0:
	a3 = 2
	a4 = b + 64
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		aw = a4
		ax = a3
		z = aa
		I = Z
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		aw = a4
		ax = a3
		z = aa
		I = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aw = a4
	ax = a3
	z = aa
	I = Z
	goto q
ap:
	e1 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[72])))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cS == 0 {
		goto a1
	}
	e3 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, s, cR)
	a = m.M
	az = e3
a2:
	if az != 0 {
		goto a3
	}
	cT = 0
	aF = cT
	aG = 381
	aH = ay
	aI = cT
a4:
	dx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dx {
		L = aF
		N = g
		O = aG
		P = aI
		goto e
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dy
	if dy != 0 {
		L = aF
		N = g
		O = aG
		P = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	L = aF
	N = g
	O = aG
	P = aI
	goto e
a1:
	e4 = m.Env.PyObject_GetAttr(m, s, cR)
	a = m.M
	az = e4
	goto a2
a3:
	k = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if k != 0 {
		goto a5
	}
	be = 381
	bf = ay
	bg = 0
	aE = az
a6:
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	if bf == 0 {
		L = k
		N = g
		O = be
		P = bg
		goto e
	}
	aF = k
	aG = be
	aH = bf
	aI = bg
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ay
	cU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cU + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = E
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = f
	cW = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[73])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e5, a6, e6)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		o = ab
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX + 1
	o = ab
af:
	fa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fb = m.G32
	if fa == fb {
		goto ba
	}
	aA = ak
	J = o
	aB = -2147483647
	A = 0
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	c4 = 0
	p = Fn4603(m, J, aA, aB, c4)
	a = m.M
	if A == c4 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	c7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	if p == 0 {
		goto I
	}
	fc = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[74])))
	fd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+76))
	if da == 0 {
		goto bb
	}
	fe = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, p, c9, g)
	a = m.M
	db = fe
bc:
	if 0 <= db {
		goto bd
	}
	bc = 385
	bd = p
ah:
	du = m.G1
	Fn4607(m, du+11161, bc, du+1913)
	a = m.M
	dA = k
	dB = g
	dC = bd
	goto aq
I:
	bc = 384
	bd = 0
	goto ah
a9:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto be
	}
	e7 = m.G8
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cY, e8)
	a = m.M
	if e9 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cZ = Fn4614(m, a6)
	a = m.M
	if cZ == 0 {
		goto I
	}
	o = cZ
	goto af
ba:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0 + 1
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1 + 1
bg:
	a7 = 2
	a8 = b + 64
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		aA = a8
		J = ac
		aB = a7
		A = ad
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		aA = a8
		J = ac
		aB = a7
		A = ad
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aA = a8
	J = ac
	aB = a7
	A = ad
	goto G
bb:
	ff = m.Env.PyObject_SetAttr(m, p, c9, g)
	a = m.M
	db = ff
	goto bc
bd:
	dc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[64])))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	fh = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fg, a9, fh)
	a = m.M
	if ae == 0 {
		goto bh
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		q = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd + 1
	q = ae
ai:
	fl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[76])))
	fm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if dh == 0 {
		goto bi
	}
	fn = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, q, dg)
	a = m.M
	r = fn
bj:
	if r != 0 {
		goto bk
	}
	be = 386
	bf = 0
	bg = p
	aE = q
	goto a6
J:
	bc = 386
	bd = p
	goto ah
bh:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bl
	}
	fi = m.G8
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, de, fj)
	a = m.M
	if fk == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	df = Fn4614(m, a9)
	a = m.M
	if df == 0 {
		goto J
	}
	q = df
	goto ai
bi:
	fo = m.Env.PyObject_GetAttr(m, q, dg)
	a = m.M
	r = fo
	goto bj
bk:
	di = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fq = m.G32
	if fp == fq {
		goto bm
	}
	aC = ak
	K = r
	aD = -2147483646
	B = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	do = 0
	dp = Fn4603(m, K, aC, aD, do)
	a = m.M
	if B == do {
		goto L
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	if dp != 0 {
		Q = k
		R = g
		ah = f
		S = dp
		T = p
		goto n
	}
	goto J
bm:
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
bo:
	ba = 3
	bb = b + 64
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		aC = bb
		K = af
		aD = ba
		B = ag
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		aC = bb
		K = af
		aD = ba
		B = ag
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aC = bb
	K = af
	aD = ba
	B = ag
	goto K
}
func Fn4967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, ek, b, el, aS, aT, bs, em, en, F, ax, eo, ep, eq, ay, bt int32
	var az, bu, er, aU, es, ad, bv, aA, et, eu, ev, bw, bx, by, ew, ex int32
	var ey, bz, v, ez, eA, aV, aW, bA, bB, bC, bD, P, ae, bE, bF, bG int32
	var s, bH, bI, bJ, bK, bL, eB, aX, eC, af, bM, bN, eD, eE, eF, bO int32
	var G, bP, aY, bQ, bR, bS, bT, eG, aZ, eH, ag, bU, bV, eI, eJ, eK int32
	var bW, H, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aB, c, b7, eL int32
	var a0, eM, ah, b8, b9, eN, eO, eP, ca, w, eQ, eR, a1, a2, cb, cc int32
	var cd, ce, Q, ai, cf, cg, ch, g, ci, cj, ck, cl, cm, eS, eT, cn int32
	var co, cp, cq, cr, aC, cs, eU, ct, eV, a3, aD, aE, aF, cu, aG, d int32
	var aj, a4, f, x, eW, eX, cv, eY, a5, cw, a6, cx, cy, a7, a8, cz int32
	var cA, eZ, e0, e1, cB, cC, cD, cE, cF, cG, cH, cI, h, aH, cJ, cK int32
	var e2, e3, cL, e4, a9, e5, ak, cM, cN, e6, e7, e8, cO, y, e9, fa int32
	var ba, bb, cP, cQ, cR, cS, R, al, cT, cU, cV, S, cW, cX, cY, cZ int32
	var aI, c0, fb, bc, fc, am, c1, c2, fd, fe, ff, c3, T, c4, c5, c6 int32
	var c7, c8, fg, bd, fh, an, c9, da, fi, fj, fk, db, z, fl, fm, be int32
	var bf, dc, dd, de, df, dg, U, ao, dh, di, V, dj, dk, dl, dm, dn int32
	var bg, aJ, do, dp, dq, dr, e, ds, fn, bh, fo, ap, dt, du, fp, fq int32
	var fr, dv, t, dw, fs, bi, ft, aq, dx, dy, fu, fv, fw, dz, W, fx int32
	var fy, bj, bk, dA, dB, dC, dD, dE, ar, X, dF, dG, u, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, fz, fA, fB, fC, dP, dQ, dR, dS, dT, aK, dU int32
	var dV, dW, aL, dX, fD, fE, dY, bl, bm, dZ, d0, aM, aN, aO, d1, Y int32
	var Z, I, aa, ab, ac, d2, d3, bn, l, n, o, p, q, r, d4, d5 int32
	var J, K, L, N, O, d6, d7, d8, d9, ea, i, j, k, eb, as, at int32
	var au, ec, ed, bo, fF, aP, bp, aQ, bq, ee, B, C, D, ef, eg, E int32
	var A, aR, eh, ei, ej, av, aw int32
	var fG int64
	_, _ = eq, ev
	br = 0
	ek = m.G0
	b = ek - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	el = m.G1
	fG = *(*int64)(unsafe.Add(a, uint32(el)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fG
	if l3 == br {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto c
	}
	if aS == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 20119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 99017
	et = m.G26
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, aA+98397, b)
	a = m.M
c:
	ej = m.G1
	Fn4607(m, ej+20092, 1107, ej+1913)
	a = m.M
	av = 0
	aw = b
g:
	m.G0 = aw + 80
	return av
d:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if aR == 0 {
		av = E
		aw = A
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		av = E
		aw = A
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		av = E
		aw = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	av = E
	aw = A
	goto g
e:
	if B == 0 {
		E = C
		A = D
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		E = C
		A = D
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		E = C
		A = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = C
	A = D
	goto d
C:
	if 1073741823 < bp {
		B = aP
		C = aQ
		D = b
		goto e
	}
	ee = bp + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ee
	if ee != 0 {
		B = aP
		C = aQ
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	B = aP
	C = aQ
	D = b
	goto e
D:
	fF = *(*int32)(unsafe.Add(a, uint32(bo)))
	aP = ec
	bp = fF
	aQ = ed
	bq = bo
	goto C
h:
	if au == 0 {
		B = as
		C = at
		D = b
		goto e
	}
	ec = as
	ed = at
	bo = au
	goto D
a:
	eb = m.G1
	Fn4607(m, eb+20092, k, eb+1913)
	a = m.M
	as = i
	at = 0
	au = j
	goto h
m:
	ea = 0
	i = ea
	j = ea
	k = 1108
	goto a
n:
	ez = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eA = m.G32
	if ez == eA {
		goto ax
	}
	P = 0
	ae = v
	bE = b + 68
	bF = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	bG = 0
	s = Fn4603(m, ae, bE, bF, bG)
	a = m.M
	if P == bG {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bJ {
		goto E
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bK
	if bK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if s == 0 {
		goto m
	}
	bL = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[64])))
	aX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[78])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if af == 0 {
		goto az
	}
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bM {
		G = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bM + 1
	G = af
F:
	bP = 0
	aY = 1108
	bQ = Fn4960(m, s, G)
	a = m.M
	if bQ < bP {
		aM = G
		aN = bP
		aO = aY
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto G
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if bQ == 0 {
		goto aA
	}
	bT = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[79])))
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aZ, eH)
	a = m.M
	if ag == 0 {
		goto aB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		H = ag
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
	H = ag
H:
	bX = 0
	bY = Fn4960(m, s, H)
	a = m.M
	if bY < bX {
		aM = H
		aN = bX
		aO = aY
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto I
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if bY == 0 {
		goto j
	}
	b3 = 0
	b4 = m.Env.PyList_New(m, b3)
	a = m.M
	if b4 != 0 {
		E = b4
		A = b
		goto d
	}
	i = b3
	j = 0
	k = 1109
	goto a
aC:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aD
	}
	ew = m.G8
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, by, ex)
	a = m.M
	if ey == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bz = Fn4614(m, aU)
	a = m.M
	if bz == 0 {
		goto m
	}
	v = bz
	goto n
aE:
	if F == 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
p:
	bu = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[64])))
	aU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80])))
	es = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, er, aU, es)
	a = m.M
	if ad == 0 {
		goto aC
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		v = ad
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
	v = ad
	goto n
A:
	if l2 != 1 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = ay
	goto p
B:
	em = m.G1
	en = Fn4873(m, l3, l1+l2<<2, b+64, b+60, l2, aS, em+20119)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en < 0 {
		goto aE
	}
	if l2 != 0 {
		az = F
		goto p
	}
	if F != 0 {
		az = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 20119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 99017
	eo = m.G26
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ax+98397, b+32)
	a = m.M
	goto c
av:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto B
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bB + 1
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	P = aW
	ae = aV
	bE = b + 64
	bF = 2
	goto ay
k:
	if K == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if O == 0 {
		i = J
		j = L
		k = N
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d8 {
		i = J
		j = L
		k = N
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d9
	if d9 != 0 {
		i = J
		j = L
		k = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = J
	j = L
	k = N
	goto a
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		J = l
		K = n
		L = p
		N = q
		O = r
		goto k
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		J = l
		K = n
		L = p
		N = q
		O = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = l
	K = n
	L = p
	N = q
	O = r
	goto k
f:
	d2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bn = 0
	if aa == bn {
		J = Y
		K = Z
		L = ab
		N = ac
		O = bn
		goto k
	}
	l = Y
	n = Z
	o = aa
	p = ab
	q = ac
	r = bn
	goto b
i:
	d1 = 0
	Y = d1
	Z = aM
	I = s
	aa = aN
	ab = d1
	ac = aO
	goto f
M:
	d0 = 0
	aM = d0
	aN = d0
	aO = 1108
	goto i
az:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aJ
	}
	eD = m.G8
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bN, eE)
	a = m.M
	if eF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bO = Fn4614(m, aX)
	a = m.M
	if bO == 0 {
		goto M
	}
	G = bO
	goto F
N:
	dZ = 0
	aM = dZ
	aN = dZ
	aO = aY
	goto i
j:
	aB = 0
	c = m.Env.PyList_New(m, aB)
	a = m.M
	if c != 0 {
		goto aK
	}
	i = aB
	j = 0
	k = 1110
	goto a
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto j
aB:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aL
	}
	eI = m.G8
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bV, eJ)
	a = m.M
	if eK == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bW = Fn4614(m, aZ)
	a = m.M
	if bW == 0 {
		goto N
	}
	H = bW
	goto H
aK:
	b7 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[64])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[81])))
	eM = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eL, a0, eM)
	a = m.M
	if ah == 0 {
		goto aM
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		w = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b8 + 1
	w = ah
O:
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eR = m.G32
	if eQ == eR {
		goto aN
	}
	Q = 0
	ai = w
	cf = b + 68
	cg = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ch = 0
	g = Fn4603(m, ai, cf, cg, ch)
	a = m.M
	if Q == ch {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto r
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	if g != 0 {
		goto aP
	}
	i = 0
	j = c
	k = 1111
	goto a
aM:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto Q
	}
	eN = m.G8
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, b9, eO)
	a = m.M
	if eP != 0 {
		goto aQ
	}
	i = aB
	j = c
	k = 1111
	goto a
Q:
	ca = Fn4614(m, a0)
	a = m.M
	if ca != 0 {
		w = ca
		goto O
	}
	i = aB
	j = c
	k = 1111
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cc + 1
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	Q = a2
	ai = a1
	cf = b + 64
	cg = 2
	goto aO
aP:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eS = m.G22
	if cm == eS {
		goto aT
	}
	eT = m.G16
	if cm != eT {
		goto aU
	}
aT:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn <= 1073741823 {
		goto aV
	}
	aG = 0
	d = g
	aj = 0
s:
	a4 = b + 68
	f = 0
	x = aG
t:
	if aj != 0 {
		goto aW
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eX = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eW != eX {
		goto aX
	}
	if cv <= x {
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eY+x<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cw < 1073741824 {
		cy = cw
		a7 = a5
		goto S
	}
	a8 = a5
T:
	h = a8
	aH = x + 1
aY:
	if f == 0 {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	e2 = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	if h == e3 {
		f = h
		x = aH
		goto t
	}
	cL = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[80])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a9, e5)
	a = m.M
	if ak == 0 {
		goto aZ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cM {
		y = ak
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cM + 1
	y = ak
U:
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fa = m.G32
	if e9 == fa {
		goto a0
	}
	R = 0
	al = y
	cT = -2147483647
	cU = a4
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	cV = 0
	S = Fn4603(m, al, cU, cT, cV)
	a = m.M
	if R == cV {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto v
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cY {
		goto V
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cZ
	if cZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	aI = 0
	if S == aI {
		dY = aI
		goto W
	}
	c0 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[64])))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[82])))
	fc = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fb, bc, fc)
	a = m.M
	if am == 0 {
		goto a2
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		T = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c1 + 1
	T = am
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c6 {
		goto Z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c7
	if c7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if S == T {
		goto a3
	}
	e = h
w:
	ds = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[64])))
	bh = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[83])))
	fo = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fn, bh, fo)
	a = m.M
	if ap == 0 {
		goto a4
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dt {
		t = ap
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dt + 1
	t = ap
aa:
	dw = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[64])))
	bi = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[84])))
	ft = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bi, ft)
	a = m.M
	if aq == 0 {
		goto a5
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dx {
		W = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx + 1
	W = aq
ab:
	fx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fy = m.G32
	if fx == fy {
		goto a6
	}
	dE = -2147483646
	ar = t
	X = 0
	dF = a4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	dG = 0
	u = Fn4603(m, ar, dF, dE, dG)
	a = m.M
	if X == dG {
		goto x
	}
	dH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dJ {
		goto ac
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dK
	if dK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	dN = 0
	dO = 1116
	if u != 0 {
		goto a8
	}
	l = e
	n = 0
	o = d
	p = c
	q = dO
	r = dN
	goto b
ae:
	if 1073741823 < a3 {
		aG = aD
		d = aE
		aj = aF
		goto s
	}
	cu = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		aG = aD
		d = aE
		aj = aF
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aG = aD
	d = aE
	aj = aF
	goto s
aU:
	cq = 0
	cr = 1111
	aC = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aC != 0 {
		goto a9
	}
	cs = 0
	Y = cs
	Z = cq
	I = g
	aa = cs
	ab = c
	ac = cr
	goto f
aV:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	cp = 0
	a3 = co
	aD = cp
	aE = g
	aF = cp
	goto ae
a9:
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eU)+112))
	if ct == 0 {
		Y = 0
		Z = cq
		I = g
		aa = aC
		ab = c
		ac = cr
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = eV
	aD = -1
	aE = aC
	aF = ct
	goto ae
y:
	l = h
	n = 0
	o = d
	p = c
	q = bl
	r = bm
	goto b
W:
	bl = 1114
	bm = dY
	goto y
af:
	dY = 0
	goto W
ag:
	Y = h
	Z = 0
	I = S
	aa = d
	ab = c
	ac = 1114
	goto f
ah:
	bl = 1115
	bm = aI
	goto y
ai:
	l = e
	n = 0
	o = d
	p = c
	q = 1116
	r = aI
	goto b
aj:
	Y = e
	Z = 0
	I = t
	aa = d
	ab = c
	ac = 1116
	goto f
ak:
	l = e
	n = 0
	o = d
	p = c
	q = 1118
	r = dN
	goto b
l:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cE = 1120
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cF == -1 {
		i = f
		j = c
		k = cE
		goto a
	}
	if cF < 2 {
		goto ba
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if cG <= 1073741823 {
		goto bb
	}
	B = f
	C = c
	D = b
	goto e
aW:
	cz = m.T0[aj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cz != 0 {
		h = cz
		aH = x
		goto aY
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto l
	}
	eZ = m.G37
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = Fn4642(m, cA, e0)
	a = m.M
	if e1 != 0 {
		goto bc
	}
	cB = 0
	l = f
	n = cB
	o = d
	p = c
	q = 1111
	r = cB
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
	a8 = a7
	goto T
aX:
	if cv <= x {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cx {
		a8 = a6
		goto T
	}
	cy = cx
	a7 = a6
	goto S
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ba:
	cI = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cI != 0 {
		ec = f
		ed = cI
		bo = c
		goto D
	}
	i = f
	j = c
	k = cE
	goto a
bb:
	cH = cG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	aP = f
	bp = cH
	aQ = c
	bq = c
	goto C
aZ:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bd
	}
	e6 = m.G8
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cN, e7)
	a = m.M
	if e8 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cO = Fn4614(m, a9)
	a = m.M
	if cO == 0 {
		goto af
	}
	y = cO
	goto U
a0:
	ba = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cP {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cP + 1
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cQ + 1
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	R = bb
	al = ba
	cT = 2
	cU = b + 64
	goto a1
a2:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bg
	}
	fd = m.G8
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_GivenExceptionMatches(m, c2, fe)
	a = m.M
	if ff == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	c3 = Fn4614(m, bc)
	a = m.M
	if c3 == 0 {
		goto ag
	}
	T = c3
	goto X
a3:
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[64])))
	bd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[81])))
	fh = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bd, fh)
	a = m.M
	if an == 0 {
		goto bh
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		z = an
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c9 + 1
	z = an
an:
	fl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fm = m.G32
	if fl == fm {
		goto bi
	}
	dg = -2147483647
	U = 0
	ao = z
	dh = a4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	di = 0
	V = Fn4603(m, ao, dh, dg, di)
	a = m.M
	if U == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	dn = 1115
	if V != 0 {
		goto bk
	}
	bl = dn
	bm = 0
	goto y
bh:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bl
	}
	fi = m.G8
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, da, fj)
	a = m.M
	if fk == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	db = Fn4614(m, bd)
	a = m.M
	if db == 0 {
		goto ah
	}
	z = db
	goto an
bi:
	be = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dc + 1
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dd {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dd + 1
bn:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	dg = 2
	U = bf
	ao = be
	dh = b + 64
	goto bj
bk:
	bg = 0
	aJ = Fn4912(m, V, bg, bg)
	a = m.M
	if aJ == 0 {
		l = h
		n = bg
		o = d
		p = c
		q = dn
		r = V
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto aq
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		e = aJ
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		e = aJ
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aJ
	goto w
a4:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bo
	}
	fp = m.G8
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, du, fq)
	a = m.M
	if fr == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dv = Fn4614(m, bh)
	a = m.M
	if dv == 0 {
		goto ai
	}
	t = dv
	goto aa
a5:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bp
	}
	fu = m.G8
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, dy, fv)
	a = m.M
	if fw == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	dz = Fn4614(m, bi)
	a = m.M
	if dz == 0 {
		goto aj
	}
	W = dz
	goto ab
a6:
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dA + 1
bq:
	dB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dB + 1
br:
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	dE = 3
	ar = bj
	X = bk
	dF = b + 64
	goto a7
a8:
	fz = m.G33
	if u == fz {
		goto as
	}
	fA = m.G34
	if u == fA {
		goto as
	}
	fB = m.G5
	if u != fB {
		goto bs
	}
as:
	fC = m.G33
	dQ = base.B2i32(u == fC)
bt:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if dQ != 0 {
		goto bu
	}
	dT = 0
	aK = m.Env.PyList_New(m, dT)
	a = m.M
	if aK != 0 {
		goto bv
	}
	l = e
	n = 0
	o = d
	p = c
	q = 1117
	r = dT
	goto b
bs:
	dP = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dP {
		dQ = dP
		goto bt
	}
	l = e
	n = u
	o = d
	p = c
	q = dO
	r = 0
	goto b
bu:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dW <= aL {
		goto au
	}
	if aL <= dW>>1 {
		goto au
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1
	fD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fD+aL<<2))) = e
	f = e
	x = aH
	goto t
bv:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		as = e
		at = aK
		au = c
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		as = e
		at = aK
		au = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = e
	at = aK
	au = c
	goto h
au:
	fE = m.Env.PyList_Append(m, c, e)
	a = m.M
	if fE != -1 {
		f = e
		x = aH
		goto t
	}
	goto ak
	goto ak
}
func Fn4983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bD, eu, b, c, ev, ew, bE, ex, ey, ez, bF, eA, a7, eB, W, bG int32
	var bH, eC, eD, eE, bI, u, v, K, X, bJ, Y, eF, bK, eG, eH, eI int32
	var eJ, eK, bL, o, eL, bM, a8, eM, bN, eN, eO, s, bO, bP, eP, bQ int32
	var eQ, bR, eR, eS, L, bS, bT, eT, eU, a9, ba, bU, bV, bW, bX, bY int32
	var Z, N, bZ, b0, O, b1, b2, b3, b4, b5, b6, b7, eV, eW, b8, b9 int32
	var ca, cb, aJ, bb, cc, eX, cd, ce, P, eY, eZ, cf, cg, ch, ci, w int32
	var cj, ck, e0, aa, e1, e2, e3, e4, e5, p, cl, cm, e6, e7, bc, ab int32
	var aK, cn, co, cp, bd, e8, e9, q, cq, cr, fa, fb, fc, fd, cs, ct int32
	var be, cu, cv, cw, aL, fe, ff, cx, fg, bf, fh, ac, cy, cz, fi, fj int32
	var fk, cA, cB, fl, bg, fm, ad, cC, cD, fn, fo, fp, cE, r, bh, fq int32
	var ae, aM, fr, fs, bi, bj, cF, cG, cH, cI, af, Q, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ag, cW, ft, bk, fu, ah, cX int32
	var cY, fv, fw, fx, cZ, t, fy, fz, bl, bm, c0, c1, c2, c3, c4, ai int32
	var R, c5, fA, fB, c6, n, c7, c8, c9, da, fC, bn, fD, db, dc, dd int32
	var de, fE, fF, fG, fH, fI, df, fJ, aN, bo, dg, aO, dh, f, g, d int32
	var bp, D, S, aj, di, dj, dk, fK, aP, dl, dm, dn, fL, fM, do, dp int32
	var aQ, dq, fN, bq, aR, dr, fO, ds, br, dt, du, ak, fP, dv, fQ, fR int32
	var fS, fT, fU, dw, al, fV, fW, fX, fY, dx, dy, fZ, f0, f1, aS, dz int32
	var aT, dA, bs, dB, dC, dD, dE, bt, am, an, ao, dF, dG, h, dH, dI int32
	var f2, f3, aU, E, dJ, f4, T, f5, ap, f6, f7, dK, dL, bu, dM, dN int32
	var dO, aq, ar, as, at, aV, dP, dQ, aW, dR, dS, aX, dT, dU, f8, f9 int32
	var ga, bv, bw, aY, dV, dW, gb, gc, gd, ge, gf, au, dX, av, aw, ax int32
	var ay, az, aA, aB, dY, dZ, aZ, U, d0, d1, gg, d2, bx, a0, d3, d4 int32
	var aC, aD, aE, aF, aG, aH, aI, d5, i, j, k, l, d6, d7, V, d8 int32
	var d9, ea, eb, ec, ed, ee, x, y, z, A, B, C, by, bz, bA, bB int32
	var ef, a1, a2, a3, a4, a5, a6, eg, eh, F, G, H, I, J, ei, ej int32
	var ek, el, em, en, eo, ep, e, gh, eq, bC, gi, er, es int32
	var et int64
	_, _, _, _, _, _ = eY, e9, fI, fY, f1, gf
	bD = 0
	eu = m.G0
	b = eu - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ev {
	case 0:
		goto al
	case 1:
		goto am
	default:
		er = b
		es = bD
	}
an:
	m.G0 = er + 80
	return es
B:
	gi = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	er = bC
	es = gi
	goto an
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4618(m, l0)
	a = m.M
	bC = b
	goto B
a:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto c
	}
	Fn4896(m, 0)
	a = m.M
	eq = m.G1
	Fn4607(m, eq+47519, e, eq+1913)
	a = m.M
	goto c
f:
	if H == 0 {
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ej
	if ej != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	if J == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < em {
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = en
	if en != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if I == 0 {
		e = G
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		e = G
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ep
	if ep != 0 {
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = G
	goto a
C:
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eg {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eh
	if eh != 0 {
		F = a1
		G = a2
		H = a4
		I = a5
		J = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	F = a1
	G = a2
	H = a4
	I = a5
	J = a6
	goto f
l:
	ef = 0
	a1 = ef
	a2 = by
	a3 = bz
	a4 = bA
	a5 = ef
	a6 = bB
	goto C
d:
	if z == 0 {
		F = x
		G = y
		H = A
		I = B
		J = C
		goto f
	}
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	goto C
D:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	x = ed
	y = d9
	z = ea
	A = eb
	B = ec
	C = ee
	goto d
ao:
	d7 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	V = 0
	if d7 != 0 {
		x = V
		y = aG
		z = aH
		A = aI
		B = V
		C = V
		goto d
	}
	d8 = aF
	d9 = aG
	ea = aH
	eb = aI
	ec = V
	ed = V
	ee = V
	goto D
b:
	d6 = 0
	x = d6
	y = i
	z = j
	A = k
	B = l
	C = d6
	goto d
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if d5 <= 1073741823 {
		goto ao
	}
	i = aG
	j = aH
	k = aI
	l = 0
	goto b
e:
	aF = aC
	aG = aD
	aH = aE
	aI = 0
	goto m
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	if a0 == 0 {
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d3 {
		goto c
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d4
	if d4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
o:
	d2 = 0
	by = 1296
	bz = ag
	bA = d2
	bB = d2
	goto l
g:
	m.Env.PyErr_Clear(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	Fn4564(m, gg)
	a = m.M
	goto c
p:
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if dY <= 1073741823 {
		goto ap
	}
	x = aB
	y = aw
	z = ax
	A = ay
	B = az
	C = aA
	goto d
F:
	d = l2
	bp = dh
G:
	switch bp {
	case 0:
		goto aq
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fL = m.G16
	if dn == fL {
		goto ar
	}
	fM = m.G22
	if dn != fM {
		goto as
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if do != 3 {
		al = do
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dq {
		bq = dp
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dq + 1
	fN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = fN
at:
	aR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dr {
		ds = bq
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr + 1
	fO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ds = fO
au:
	br = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	if dt <= 1073741823 {
		dC = aQ
		dD = dt
		dE = aR
		bt = br
		goto I
	}
	am = aQ
	an = aR
	ao = br
J:
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		aq = d
		ar = am
		as = an
		at = ao
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG == 0 {
		bu = d
		dM = am
		dN = an
		dO = ao
		goto K
	}
	aq = d
	ar = am
	as = an
	at = ao
h:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	if aV == 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dP {
		goto q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dQ
	if dQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	if aW == 0 {
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	if aX == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dT {
		goto s
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU
	if dU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = m.Env.PyDict_SetItem(m, f, f8, f9)
	a = m.M
	if ga == 0 {
		goto av
	}
	i = 1295
	j = f
	k = g
	l = 0
	goto b
t:
	eL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[85])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bN == 0 {
		goto aw
	}
	eN = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, a8, bM)
	a = m.M
	s = eN
ax:
	bO = 1288
	bP = 0
	if s != 0 {
		goto ay
	}
	by = bO
	bz = o
	bA = 0
	bB = bP
	goto l
am:
	u = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto az
	}
	K = 0
	X = 1296
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bJ == K {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if Y == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eF = m.G65
	bK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if Y == bK {
		aZ = v
		U = u
		goto g
	}
	eG = m.G37
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G48
	if Y == eH {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if Y == eJ {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	eK = Fn4642(m, Y, bK)
	a = m.M
	if eK == 0 {
		i = X
		j = v
		k = u
		l = K
		goto b
	}
	aZ = v
	U = u
	goto g
al:
	ew = m.G5
	if l2 == ew {
		goto aA
	}
	bE = 1283
	if l2 == 0 {
		e = bE
		goto a
	}
	ex = m.G1
	ey = m.G26
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+60006)
	a = m.M
	e = bE
	goto a
aA:
	bF = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[81])))
	eB = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eA, a7, eB)
	a = m.M
	if W == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		o = W
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
	o = W
	goto t
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto L
	}
	eC = m.G8
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bH, eD)
	a = m.M
	if eE != 0 {
		goto aC
	}
	e = 1288
	goto a
L:
	bI = Fn4614(m, a7)
	a = m.M
	if bI != 0 {
		o = bI
		goto t
	}
	e = 1288
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL + 1
aD:
	dh = 1
	f = v
	g = u
	goto F
aw:
	eO = m.Env.PyObject_GetAttr(m, a8, bM)
	a = m.M
	s = eO
	goto ax
ay:
	eP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[71])))
	eQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bR == 0 {
		goto aE
	}
	eR = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, s, bQ)
	a = m.M
	L = eR
aF:
	if L == 0 {
		by = bO
		bz = o
		bA = s
		bB = bP
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G32
	if eT == eU {
		goto aG
	}
	bY = b + 68
	Z = o
	N = 0
	bZ = -2147483647
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b0 = 0
	O = Fn4603(m, Z, bY, bZ, b0)
	a = m.M
	if N == b0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		goto N
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if O != 0 {
		goto aI
	}
	e = 1288
	goto a
aE:
	eS = m.Env.PyObject_GetAttr(m, s, bQ)
	a = m.M
	L = eS
	goto aF
aG:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bU {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU + 1
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
aK:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bY = b + 64
	Z = a9
	N = ba
	bZ = 2
	goto aH
aI:
	b7 = 0
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	b8 = m.Env.PySequence_Contains(m, O, eW)
	a = m.M
	if !(b7 <= b8) {
		aC = O
		aD = 1288
		aE = b7
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	if b8 != 1 {
		goto R
	}
	cb = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[87])))
	if cc < 1 {
		goto S
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if eX != 20 {
		goto S
	}
	cd = m.G1
	ce = cc + -1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[87]))) = ce
	P = *(*int32)(unsafe.Add(a, uint32(cd+914436+ce<<2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 0
	et = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(P))) = et
	eY = m.Env.PyObject_Init(m, P, aJ)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	w = P
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bb
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ck + 1
aN:
	e0 = m.G2
	aa = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[89])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[91])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[93])))
	p = Fn4890(m, e1, e0+2468, e2, w, e3, e4, e5)
	a = m.M
	if p == 0 {
		ab = w
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+60)))
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(e7)
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	if e6 == bc {
		goto aO
	}
	Fn4624(m, p)
	a = m.M
	aC = p
	aD = 1289
	aE = bc
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cV
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto aP
	}
	e = 1294
	goto a
aQ:
	cT = 0
	cU = m.Env.PyList_New(m, cT)
	a = m.M
	if cU == cT {
		e = aL
		goto a
	}
	cV = cU
	goto U
aR:
	cB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[64])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[94])))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bg, fm)
	a = m.M
	if ad == 0 {
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		r = ad
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC + 1
	r = ad
V:
	bh = 0
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ae = Fn4912(m, fq, bh, bh)
	a = m.M
	if ae != 0 {
		goto aT
	}
	aM = 0
	av = r
	aw = 1293
	ax = aM
	ay = aM
	az = bh
	aA = aM
	aB = aM
	goto p
aU:
	cx = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[64])))
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[95])))
	fh = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fg, bf, fh)
	a = m.M
	if ac == 0 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		bx = ac
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	bx = ac
	goto n
R:
	aL = 1293
	fe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ff = m.Env.PyObject_Size(m, fe)
	a = m.M
	switch ff + 1 {
	case 0:
		e = aL
		goto a
	default:
		goto aQ
	case 2:
		goto aR
	}
aO:
	bd = 0
	e8 = m.G5
	e9 = Fn4627(m, p, e8, b+64, bd)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(p)+60)) = uint8(bd)
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q != 0 {
		goto aW
	}
	aC = p
	aD = 1289
	aE = bd
	goto e
v:
	aK = 1289
	cn = m.G1
	Fn4607(m, cn+33076, aK, cn+1913)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		e = aK
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		e = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = aK
	goto a
S:
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+152))
	cf = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, aJ, 0)
	a = m.M
	if cf != 0 {
		w = cf
		goto aL
	}
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		ab = cg
		goto v
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	ab = ci
	goto v
aW:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	fa = m.G33
	if q == fa {
		goto X
	}
	fb = m.G34
	if q == fb {
		goto X
	}
	fc = m.G5
	if q != fc {
		goto aX
	}
X:
	fd = m.G33
	cu = base.B2i32(q == fd)
aY:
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
	if cu == 0 {
		goto aU
	}
	goto R
aX:
	cs = 0
	ct = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cs <= ct {
		cu = ct
		goto aY
	}
	be = 0
	x = be
	y = 1289
	z = q
	A = be
	B = cs
	C = be
	goto d
aV:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto Z
	}
	fi = m.G8
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cz, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	e = 1291
	goto a
Z:
	cA = Fn4614(m, bf)
	a = m.M
	if cA != 0 {
		bx = cA
		goto n
	}
	e = 1291
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aS:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto a0
	}
	fn = m.G8
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cD, fo)
	a = m.M
	if fp == 0 {
		e = aL
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cE = Fn4614(m, bg)
	a = m.M
	if cE == 0 {
		e = aL
		goto a
	}
	r = cE
	goto V
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = m.G32
	if fr == fs {
		goto a1
	}
	af = r
	Q = 0
	cJ = b + 68
	cK = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	cL = 0
	cM = Fn4603(m, af, cJ, cK, cL)
	a = m.M
	if Q == cL {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if cM != 0 {
		cV = cM
		goto U
	}
	e = 1293
	goto a
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cF + 1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cG {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG + 1
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	af = bi
	Q = bj
	cJ = b + 64
	cK = 2
	goto a2
aP:
	cW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	bk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[96])))
	fu = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bk, fu)
	a = m.M
	if ah == 0 {
		goto a5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		t = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX + 1
	t = ah
ad:
	fy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fz = m.G32
	if fy == fz {
		goto a6
	}
	c4 = b + 68
	ai = t
	R = 0
	c5 = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	fA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	c6 = 0
	n = Fn4603(m, ai, c4, c5, c6)
	a = m.M
	if R == c6 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if n == 0 {
		goto o
	}
	fC = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[97])))
	if bn != fD {
		goto a8
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db <= 1073741823 {
		goto a9
	}
	aO = n
y:
	dh = 0
	f = ag
	g = aO
	goto F
a5:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ba
	}
	fv = m.G8
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cY, fw)
	a = m.M
	if fx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cZ = Fn4614(m, bk)
	a = m.M
	if cZ == 0 {
		goto o
	}
	t = cZ
	goto ad
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c0 + 1
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bc:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	c4 = b + 64
	ai = bl
	R = bm
	c5 = 3
	goto a7
ag:
	if 1073741823 < bo {
		aO = aN
		goto y
	}
	dg = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		aO = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aN
	goto y
a8:
	dd = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	if dd == 0 {
		goto bd
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if de != 0 {
		goto be
	}
bd:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = m.G1
	fG = m.G26
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+26143, b+48)
	a = m.M
	aC = n
	aD = 1296
	aE = ag
	goto e
a9:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	aN = n
	bo = dc
	goto ag
be:
	df = m.T0[de].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if df == 0 {
		aC = n
		aD = 1296
		aE = ag
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = df
	bo = fJ
	goto ag
z:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	gb = Fn4878(m)
	a = m.M
	if gb != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	gc = m.G1
	gd = m.G39
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+49410, b+32)
	a = m.M
bf:
	au = 0
	dX = 1296
	if E == au {
		x = au
		y = dX
		z = f
		A = g
		B = au
		C = aY
		goto d
	}
	av = E
	aw = dX
	ax = f
	ay = g
	az = au
	aA = aY
	aB = au
	goto p
bg:
	d = fK
	bp = 1
	goto G
K:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aq = bu
	ar = dM
	as = dN
	at = dO
	goto h
bh:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(f3)+112))
	E = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E != 0 {
		goto bi
	}
	dJ = 0
	bv = f2 + 26280
	bw = dJ
	aY = dJ
	goto z
aj:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
as:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bh
	}
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD + 1
	am = dC
	an = dE
	ao = bt
	goto J
bj:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dz + 1
bk:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dA + 1
bl:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= dB {
		am = aS
		an = aT
		ao = bs
		goto J
	}
	dC = aS
	dD = dB
	dE = aT
	bt = bs
	goto I
H:
	if al < 4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fV = m.G1
	fW = m.G39
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+98481, b)
	a = m.M
	goto aj
ar:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw == 3 {
		goto bj
	}
	al = dw
	goto H
bn:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if du == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if ak == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fP = m.G65
	dv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ak == dv {
		aZ = f
		U = g
		goto g
	}
	fQ = m.G37
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.G48
	if ak == fR {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if ak == fT {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	fU = Fn4642(m, ak, dv)
	a = m.M
	if fU == 0 {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	aZ = f
	U = g
	goto g
aq:
	D = 0
	S = 1296
	aj = Fn4985(m, g)
	a = m.M
	if aj == D {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	di = Fn4941(m, l0, aj, b+76)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto ak
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	if di == 1 {
		goto bo
	}
	if di != 0 {
		goto bn
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bg
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bC = b
	goto B
bm:
	if al < 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	dx = m.G1
	if al == 1 {
		goto bq
	}
	dy = 26280
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	fZ = m.G39
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dx+49410, b+16)
	a = m.M
bp:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
bq:
	dy = 99017
	goto br
bi:
	f4 = m.G1
	T = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		bv = f4 + 99017
		bw = 1
		aY = 0
		goto z
	}
	f5 = m.G1
	ap = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		bv = f5 + 26280
		bw = 2
		aY = T
		goto z
	}
	f6 = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f7 = Fn4881(m, f6, 3)
	a = m.M
	if !(0 <= f7) {
		av = E
		aw = 1296
		ax = f
		ay = g
		az = h
		aA = T
		aB = ap
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		aq = d
		ar = E
		as = T
		at = ap
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dL
	if dL != 0 {
		aq = h
		ar = E
		as = T
		at = ap
		goto h
	}
	bu = h
	dM = E
	dN = T
	dO = ap
	goto K
av:
	d = aq
	bp = 0
	goto G
ap:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		x = aB
		y = aw
		z = ax
		A = ay
		B = az
		C = aA
		goto d
	}
	d8 = av
	d9 = aw
	ea = ax
	eb = ay
	ec = az
	ed = aB
	ee = aA
	goto D
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, ce, b, cf, c, v, w, aw, cg, ch, ci, x, ax, cj, y, ay int32
	var ck, z, az, cl, A, aA, cm, B, aB, cn, C, aC, co, cp, aD, cq int32
	var cr, cs, D, aE, ct, E, aF, cu, cv, aG, cw, cx, cy, cz, aH, cA int32
	var cB, cC, cD, aI, cE, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM, cN int32
	var cO, cP, aL, cQ, cR, cS, cT, aM, cU, cV, cW, cX, aN, cY, cZ, c0 int32
	var F, aO, c1, G, aP, c2, H, aQ, c3, I, aR, c4, J, aS, c5, K int32
	var aT, c6, L, aU, c7, N, aV, c8, O, aW, c9, P, aX, da, Q, aY int32
	var db, dc, aZ, dd, de, df, R, a0, dg, dh, a1, di, dj, a2, o, a3 int32
	var S, a4, T, a5, U, a6, V, dk, W, a7, dl, X, a8, dm, Y, a9 int32
	var dn, Z, ba, do, aa, bb, dp, dq, bc, dr, ds, dt, ab, bd, du, ac int32
	var be, dv, dw, bf, dx, dy, dz, dA, bg, dB, dC, dD, dE, bh, dF, dG int32
	var dH, dI, bi, dJ, dK, dL, dM, bj, dN, dO, dP, dQ, bk, dR, dS, dT int32
	var dU, bl, dV, dW, dX, dY, bm, dZ, d0, d1, ad, bn, d2, ae, bo, d3 int32
	var af, bp, d4, ag, bq, d5, ah, br, d6, ai, bs, d7, aj, bt, d8, ak int32
	var bu, d9, al, bv, ea, am, bw, eb, an, bx, ec, ed, by, ee, ef, eg int32
	var ao, bz, eh, ei, bA, ej, ek, bB, p, bC, i, el, bD, bE, em, en int32
	var eo, ap, q, bF, bG, bH, bI, j, aq, bJ, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, ar, eV, k, bK, bL, eW int32
	var eX, eY, bM, e, eZ, bN, e0, bO, e1, e2, g, r, bP, e3, e4, l int32
	var n, bQ, bR, as, at, bS, bT, f, d, s, t, e5, h, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, au, u, ca int32
	var cb, cc, cd int32
	_ = eo
	av = 0
	ce = m.G0
	b = ce - 304
	m.G0 = b
	base.MemoryFill(m, b+32, av, int32(128))
	cf = m.G1
	base.MemoryCopy(m, b+160, cf+778144, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == av {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 40231
	el = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	if -1 < l2 {
		goto u
	}
	bD = i + 7679
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if -1 < l2 {
		goto w
	}
	bE = i + 26280
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	em = m.G26
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, i+98397, b)
	a = m.M
k:
	ap = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ap)))
	if q == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bH = ap + 4
	if bH != 128 {
		ap = bH
		goto y
	}
	bI = m.G1
	Fn5825(m, bI+40207, 734, bI+1659)
	a = m.M
	cd = 0
z:
	m.G0 = b + 304
	return cd
d:
	bJ = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	er = *(*int32)(unsafe.Add(a, uint32(b)+144))
	es = *(*int32)(unsafe.Add(a, uint32(b)+140))
	et = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eU, ar, eV)
	a = m.M
	if k == 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bK + 1
	e = k
m:
	eZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[100])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if bO == 0 {
		goto B
	}
	e1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, e, bN)
	a = m.M
	g = e1
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bP = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e4 = m.G32
	if e3 == e4 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e5 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[101])))
	if h == 0 {
		goto F
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
G:
	bV = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto o
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bV == 0 {
		goto a
	}
	b9 = bV
H:
	au = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+au)))
	if u == 0 {
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cc = au + 4
	if cc != 128 {
		au = cc
		goto I
	}
	cd = b9
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	aq = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	cg = m.G1
	ch = Fn5880(m, l3, l1+l2<<2, b+160, b+32, l2, v, cg+40231)
	a = m.M
	if ch < 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ci != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cj != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ck != 0 {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cl != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cm != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if co != 0 {
		goto X
	}
	cp = m.G33
	aD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aD {
		goto Y
	}
	cq = m.G33
	*(*int32)(unsafe.Add(a, uint32(cq))) = aD + 1
Y:
	cr = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aF + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aG {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aG + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aH {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aH + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aI {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aJ {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aJ + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aK {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aK + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aL {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aL + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aM {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aM + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aN {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aN + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aS + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aU + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aZ {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = aZ + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G33
	a1 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a1 {
		goto aU
	}
	di = m.G33
	*(*int32)(unsafe.Add(a, uint32(di))) = a1 + 1
aU:
	dj = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a2 != 0 {
		aq = a2
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dm != 0 {
		goto a0
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dn != 0 {
		goto a2
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
a2:
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if do != 0 {
		goto a4
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dp != 0 {
		goto a6
	}
	dq = m.G33
	bc = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < bc {
		goto a7
	}
	dr = m.G33
	*(*int32)(unsafe.Add(a, uint32(dr))) = bc + 1
a7:
	ds = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
a6:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt != 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
a8:
	du = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if du != 0 {
		goto ba
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dv != 0 {
		goto bc
	}
	dw = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bf {
		goto bd
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bf + 1
bd:
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
bc:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dz != 0 {
		goto be
	}
	dA = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < bg {
		goto bf
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = bg + 1
bf:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dC
be:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dD != 0 {
		goto bg
	}
	dE = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < bh {
		goto bh
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = bh + 1
bh:
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dH != 0 {
		goto bi
	}
	dI = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < bi {
		goto bj
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bi + 1
bj:
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dL != 0 {
		goto bk
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto bl
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
bl:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
bk:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dP != 0 {
		goto bm
	}
	dQ = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < bk {
		goto bn
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = bk + 1
bn:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
bm:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dT != 0 {
		goto bo
	}
	dU = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bl {
		goto bp
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = bl + 1
bp:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
bo:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dX != 0 {
		goto bq
	}
	dY = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bm {
		goto br
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bm + 1
br:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
bq:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if d1 != 0 {
		goto bs
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d2 != 0 {
		goto bu
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
bu:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d3 != 0 {
		goto bw
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
bw:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d4 != 0 {
		goto by
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
by:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d5 != 0 {
		goto bA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
bA:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d6 != 0 {
		goto bC
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d7 != 0 {
		goto bE
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
bE:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d8 != 0 {
		goto bG
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
bG:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d9 != 0 {
		goto bI
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
bI:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ea != 0 {
		goto bK
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eb != 0 {
		goto bM
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
bM:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ec != 0 {
		goto bO
	}
	ed = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < by {
		goto bP
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = by + 1
bP:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ef
bO:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eg != 0 {
		goto bQ
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
bQ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eh != 0 {
		goto bS
	}
	ei = m.G33
	bA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bA {
		goto bT
	}
	ej = m.G33
	*(*int32)(unsafe.Add(a, uint32(ej))) = bA + 1
bT:
	ek = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
bS:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bB != 0 {
		aq = bB
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bC + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(U))) = a6 + 1
	V = U
	goto h
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		V = T
		goto h
	}
	U = T
	a6 = a5
	goto q
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a4 < 1073741824 {
		U = S
		a6 = a4
		goto q
	}
	V = S
	goto h
u:
	bD = i + 7019
	goto v
w:
	bE = i + 99017
	goto x
a:
	b8 = m.G1
	Fn5825(m, b8+40207, 1030, b8+1659)
	a = m.M
	b9 = 0
	goto H
A:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto bU
	}
	eW = m.G8
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, bL, eX)
	a = m.M
	if eY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bM = Fn5832(m, ar)
	a = m.M
	if bM == 0 {
		goto a
	}
	e = bM
	goto m
B:
	e2 = m.Env.PyObject_GetAttr(m, e, bN)
	a = m.M
	g = e2
	goto C
r:
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b6 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto a
	}
	b7 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ + 1
bV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
bW:
	as = 1
	at = b + 160
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		f = l
		d = n
		s = at
		t = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = at
	t = as
	goto e
F:
	if d == 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto i
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 == 0 {
		b7 = f
		goto r
	}
	goto a
	goto a
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+778560, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 45936
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 7679
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 26280
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+98397, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn5825(m, bK+45912, 1731, bK+1659)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[98])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[99])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[103])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G32
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[104])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn5880(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+45936)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[102])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G33
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G33
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[102])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G33
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G33
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7019
	goto v
w:
	bG = i + 99017
	goto x
a:
	ca = m.G1
	Fn5825(m, ca+45912, 2025, ca+1659)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5832(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, ch, c, v, w, ay, ci, cj, ck, x, az, cl, y, aA int32
	var cm, cn, z, aB, co, A, aC, cp, B, aD, cq, C, aE, cr, D, aF int32
	var cs, E, aG, ct, F, aH, cu, cv, aI, cw, cx, cy, cz, aJ, cA, cB int32
	var cC, cD, aK, cE, cF, cG, cH, aL, cI, cJ, cK, cL, aM, cM, cN, cO int32
	var cP, aN, cQ, cR, cS, cT, aO, cU, cV, cW, cX, aP, cY, cZ, c0, G int32
	var aQ, c1, H, aR, c2, I, aS, c3, J, aT, c4, K, aU, c5, L, aV int32
	var c6, N, aW, c7, O, aX, c8, P, aY, c9, Q, aZ, da, R, a0, db int32
	var dc, a1, dd, de, df, S, a2, dg, dh, a3, di, dj, a4, o, a5, T int32
	var a6, U, a7, V, a8, W, dk, X, a9, dl, dm, Y, ba, dn, Z, bb int32
	var do, aa, bc, dp, ab, bd, dq, ac, be, dr, ad, bf, ds, ae, bg, dt int32
	var du, bh, dv, dw, dx, dy, bi, dz, dA, dB, dC, bj, dD, dE, dF, dG int32
	var bk, dH, dI, dJ, dK, bl, dL, dM, dN, dO, bm, dP, dQ, dR, dS, bn int32
	var dT, dU, dV, dW, bo, dX, dY, dZ, af, bp, d0, ag, bq, d1, ah, br int32
	var d2, ai, bs, d3, aj, bt, d4, ak, bu, d5, al, bv, d6, am, bw, d7 int32
	var an, bx, d8, ao, by, d9, ap, bz, ea, eb, bA, ec, ed, ee, aq, bB int32
	var ef, eg, bC, eh, ei, bD, p, bE, i, ej, bF, bG, ek, el, em, ar int32
	var q, bH, bI, bJ, bK, j, as, bL, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, at, eT, k, bM, bN, eU, eV, eW int32
	var bO, e, eX, bP, eY, bQ, eZ, e0, g, r, bR, e1, e2, l, n, bS int32
	var bT, au, av, bU, bV, f, d, s, t, e3, h, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, aw, u, cc, cd, ce int32
	var cf int32
	_ = em
	ax = 0
	cg = m.G0
	b = cg - 304
	m.G0 = b
	base.MemoryFill(m, b+32, ax, int32(128))
	ch = m.G1
	base.MemoryCopy(m, b+160, ch+778560, int32(132))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ax {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 62423
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 7679
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 26280
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G26
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+98397, b)
	a = m.M
k:
	ar = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if q == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
c:
	bJ = ar + 4
	if bJ != 128 {
		ar = bJ
		goto y
	}
	bK = m.G1
	Fn5825(m, bK+62399, 2061, bK+1659)
	a = m.M
	cf = 0
z:
	m.G0 = b + 304
	return cf
d:
	bL = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	er = *(*int32)(unsafe.Add(a, uint32(b)+136))
	es = *(*int32)(unsafe.Add(a, uint32(b)+132))
	et = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[98])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[99])))
	eT = *(*int32)(unsafe.Add(a, uint32(at)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eS, at, eT)
	a = m.M
	if k == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bM + 1
	e = k
m:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[106])))
	eY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if bQ == 0 {
		goto B
	}
	eZ = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	g = eZ
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto D
	}
	if 1073741823 < r {
		goto n
	}
	bR = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e2 = m.G32
	if e1 == e2 {
		goto E
	}
	f = g
	d = 0
	s = b + 160 | 4
	t = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	e3 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[104])))
	if h == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bW + 1
G:
	bX = m.Env.PyObject_Vectorcall(m, f, s, t, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bX == 0 {
		goto a
	}
	cb = bX
H:
	aw = 0
I:
	u = *(*int32)(unsafe.Add(a, uint32(b+32+aw)))
	if u == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ce = aw + 4
	if ce != 128 {
		aw = ce
		goto I
	}
	cf = cb
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	as = j
	goto d
j:
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto t
	}
l:
	ci = m.G1
	cj = Fn5880(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+62423)
	a = m.M
	if cj < 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ck != 0 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cl != 0 {
		goto N
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
N:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cm != 0 {
		goto P
	}
	cn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[105])))
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aB + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
P:
	co = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if co != 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
R:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cp != 0 {
		goto T
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cq != 0 {
		goto V
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
V:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		goto X
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cs != 0 {
		goto Z
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aG + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct != 0 {
		goto ab
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cu != 0 {
		goto ad
	}
	cv = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aI {
		goto ae
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aI + 1
ae:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy != 0 {
		goto af
	}
	cz = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aJ {
		goto ag
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aJ + 1
ag:
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
af:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cC != 0 {
		goto ah
	}
	cD = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aK {
		goto ai
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK + 1
ai:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cF
ah:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cG != 0 {
		goto aj
	}
	cH = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aL {
		goto ak
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aL + 1
ak:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
aj:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cK != 0 {
		goto al
	}
	cL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aM {
		goto am
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM + 1
am:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO != 0 {
		goto an
	}
	cP = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aN {
		goto ao
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aN + 1
ao:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS != 0 {
		goto ap
	}
	cT = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < aO {
		goto aq
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = aO + 1
aq:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
ap:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cW != 0 {
		goto ar
	}
	cX = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aP {
		goto as
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aP + 1
as:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c0 != 0 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c1 != 0 {
		goto av
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c2 != 0 {
		goto ax
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 != 0 {
		goto az
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
az:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c4 != 0 {
		goto aB
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aB:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c5 != 0 {
		goto aD
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c6 != 0 {
		goto aF
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c7 != 0 {
		goto aH
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aH:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c8 != 0 {
		goto aJ
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		goto aL
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aL:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != 0 {
		goto aN
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a0 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
aN:
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db != 0 {
		goto aP
	}
	dc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < a1 {
		goto aQ
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = a1 + 1
aQ:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
aP:
	df = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if df != 0 {
		goto aR
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a2 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dg != 0 {
		goto aT
	}
	dh = m.G33
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G33
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 != 0 {
		as = a4
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a5 + 1
	j = o
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	dk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dk != 0 {
		goto aW
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a9 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dl != 0 {
		goto aY
	}
	dm = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[105])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ba {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dn != 0 {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bb {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
a0:
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dp != 0 {
		goto a4
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dq != 0 {
		goto a6
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
a6:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dr != 0 {
		goto a8
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
a8:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != 0 {
		goto ba
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bg {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dt != 0 {
		goto bc
	}
	du = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bh {
		goto bd
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh + 1
bd:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dx != 0 {
		goto be
	}
	dy = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bi {
		goto bf
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bi + 1
bf:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
be:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dB != 0 {
		goto bg
	}
	dC = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bj {
		goto bh
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bj + 1
bh:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
bg:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dF != 0 {
		goto bi
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto bj
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
bj:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dJ != 0 {
		goto bk
	}
	dK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bl {
		goto bl
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bl + 1
bl:
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
bk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dN != 0 {
		goto bm
	}
	dO = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bm {
		goto bn
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bm + 1
bn:
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
bm:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dR != 0 {
		goto bo
	}
	dS = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bn {
		goto bp
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bn + 1
bp:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dU
bo:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dV != 0 {
		goto bq
	}
	dW = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < bo {
		goto br
	}
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(dX))) = bo + 1
br:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
bq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dZ != 0 {
		goto bs
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
bs:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d0 != 0 {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
bu:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d1 != 0 {
		goto bw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < br {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = br + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
bw:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d2 != 0 {
		goto by
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
by:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if d3 != 0 {
		goto bA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
bA:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d4 != 0 {
		goto bC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
bC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d5 != 0 {
		goto bE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d6 != 0 {
		goto bG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d7 != 0 {
		goto bI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
bI:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d8 != 0 {
		goto bK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < by {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d9 != 0 {
		goto bM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
bM:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ea != 0 {
		goto bO
	}
	eb = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bA {
		goto bP
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bA + 1
bP:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ee != 0 {
		goto bQ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bB + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef != 0 {
		goto bS
	}
	eg = m.G33
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G33
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
bS:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bD != 0 {
		as = bD
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		j = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	W = V
	goto h
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		W = U
		goto h
	}
	V = U
	a8 = a7
	goto q
K:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a6 < 1073741824 {
		V = T
		a8 = a6
		goto q
	}
	W = T
	goto h
u:
	bF = i + 7019
	goto v
w:
	bG = i + 99017
	goto x
a:
	ca = m.G1
	Fn5825(m, ca+62399, 2355, ca+1659)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5832(m, at)
	a = m.M
	if bO == 0 {
		goto a
	}
	e = bO
	goto m
B:
	e0 = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	g = e0
	goto C
r:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto a
D:
	if 1073741823 < r {
		goto a
	}
	b8 = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = e
	goto r
E:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bS + 1
bV:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bT + 1
bW:
	au = 1
	av = b + 160
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		f = l
		d = n
		s = av
		t = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	s = av
	t = au
	goto e
F:
	if d == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 == 0 {
		b9 = f
		goto r
	}
	goto a
	goto a
}
func Fn7852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var df, b, aP, dg, U, aQ, ap, aR, aq, aS, dh, di, ar, aT, as, aU int32
	var V, dj, dk, dl, dm, dn, aV, at, au, aW, do, aX, aY, av, z, A int32
	var dp, dq, dr, ds, aZ, k, g, aw, a0, t, dt, ax, du, H, a1, a2 int32
	var dv, dw, dx, a3, ay, a4, u, dy, a5, dz, a6, dA, dB, v, a7, a8 int32
	var a9, ba, bb, bc, bd, be, W, bf, dC, dD, dE, bg, dF, h, bh, dG int32
	var az, dH, I, bi, bj, dI, dJ, dK, bk, aA, bl, dL, aB, dM, J, bm int32
	var bn, dN, dO, dP, bo, aC, w, dQ, bp, dR, bq, dS, dT, x, br, bs int32
	var bt, bu, bv, bw, bx, by, X, bz, dU, dV, dW, bA, dX, f, dY, dZ int32
	var bB, aD, d0, d1, bC, d2, B, bD, d3, d4, d5, d6, d7, d8, d9, bE int32
	var bF, bG, bH, ea, aE, eb, K, bI, bJ, ec, ed, ee, bK, p, ef, bL int32
	var eg, bM, eh, ei, y, bN, bO, bP, bQ, bR, bS, Y, bT, ej, ek, el int32
	var bU, em, q, en, C, eo, ep, bV, aF, bW, eq, er, aG, es, et, eu int32
	var Z, aH, bX, bY, bZ, b0, L, D, b1, b2, aa, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ev, ab, ce, ew, ex, cf, aI, cg, ey, ez int32
	var ch, eA, eB, eC, ac, aJ, ci, cj, ck, cl, N, E, cm, cn, ad, ae int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s, eD, eE, af, aK, cy int32
	var cz, cA, cB, cC, O, F, cD, P, cE, cF, cG, cH, aL, cI, eF, eG int32
	var eH, ag, aM, cJ, cK, cL, cM, G, cN, Q, cO, aN, cP, cQ, cR, cS int32
	var cT, cU, aO, i, j, c, d, e, ah, cV, cW, l, n, o, ai, cX int32
	var cY, cZ, c0, c1, c2, R, aj, c3, c4, c5, r, ak, c6, c7, al, c8 int32
	var c9, S, am, eI, eJ, eK, an, da, db, ao, dc, dd, de, T int32
	var eL int64
	_, _, _, _, _, _ = dl, dE, dW, d5, el, eK
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aP = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	eL = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eL
	if l3 == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto v
	}
	aQ = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V + 56284
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V + 26280
	dj = m.G26
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, V+98397, b+64)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	de = m.G1
	Fn7660(m, de+56245, 711, de+1735)
	a = m.M
	T = 0
h:
	m.G0 = b + 160
	return T
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 56284
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 26280
	eI = m.G26
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, am+98397, b+96)
	a = m.M
	goto f
af:
	S = z + 2
	goto d
ag:
	S = z + 3
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	a0 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
	ax = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[110])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if H == aw {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	u = H
aj:
	dy = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if a6 == 0 {
		goto ak
	}
	dA = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, u, a5)
	a = m.M
	v = dA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto am
	}
	i = 0
	j = 712
a:
	c = i
	d = 0
	e = j
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		l = c
		n = d
		o = e
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		l = c
		n = d
		o = e
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		l = c
		n = d
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	l = c
	n = d
	o = e
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		R = o
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		R = o
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		R = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	R = o
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	c5 = m.G1
	Fn7660(m, c5+56245, R, c5+1735)
	a = m.M
	r = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		T = r
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		T = r
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		T = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = r
	goto h
x:
	aV = (2 - l2) & 3
	if aV == 0 {
		av = l2
		goto an
	}
	at = l2
	au = b + 128 + l2<<2
	aW = aV
ao:
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if do == 0 {
		S = at
		goto d
	}
	aX = at + 1
	aY = aW + -1
	if aY != 0 {
		at = aX
		au = au + 4
		aW = aY
		goto ao
	}
	av = aX
an:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = av
	A = b + 128 + av<<2
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if dp == 0 {
		S = z
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dq != 0 {
		goto aq
	}
	S = z + 1
	goto d
ac:
	dm = m.G1
	dn = Fn7760(m, l3, aQ, b+136, b+128, l2, U, dm+56284)
	a = m.M
	if dn < 0 {
		goto f
	}
	goto x
v:
	if l2 != 2 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	goto i
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	dh = m.G1
	di = Fn7760(m, l3, aQ, b+136, b+128, l2, U, dh+56284)
	a = m.M
	if di < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	goto w
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dr == 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if ds == 0 {
		goto ag
	}
	aZ = z + 4
	if aZ != 2 {
		z = aZ
		A = A + 16
		goto ap
	}
	goto i
av:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	if ba == be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if W != 0 {
		goto ax
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 35472
	dC = m.G9
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, bf+59457, b+48)
	a = m.M
	i = 0
	j = 714
	goto a
z:
	l = 0
	n = bb
	o = 712
	goto c
ah:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto A
	}
	dv = m.G8
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a2, dw)
	a = m.M
	if dx != 0 {
		goto ay
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	bb = a3
	goto z
A:
	ay = Fn7656(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	if ay != 0 {
		u = ay
		goto aj
	}
	a4 = 0
	l = a4
	n = a4
	o = 712
	goto c
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	dB = m.Env.PyObject_GetAttr(m, u, a5)
	a = m.M
	v = dB
	goto al
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	ba = m.Env.PyObject_IsInstance(m, k, v)
	a = m.M
	if ba != -1 {
		goto av
	}
	bb = a9
	goto z
p:
	i = 0
	j = aO
	goto a
C:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G32
	if eD == eE {
		goto az
	}
	cC = b + 140
	O = s
	F = 0
	cD = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	P = Fn7646(m, O, cC, cD)
	a = m.M
	if F == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	cI = 714
	if P == aL {
		c = aL
		d = h
		e = cI
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G32
	if eF == eG {
		goto aB
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	G = eH
	cN = -2147483646
	Q = h
	cO = b + 140
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	aN = Fn7646(m, Q, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	if G == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	if aN != 0 {
		r = aN
		goto e
	}
	aO = cI
	goto p
aw:
	bl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109])))
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[110])))
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aB, dM)
	a = m.M
	if J == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	w = J
aF:
	dQ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[112])))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bq == 0 {
		goto aG
	}
	dS = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, w, bp)
	a = m.M
	x = dS
aH:
	br = 715
	if x == 0 {
		aO = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = m.Env.PyObject_IsInstance(m, k, x)
	a = m.M
	if bv == -1 {
		c = bu
		d = x
		e = br
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bv == 0 {
		goto aI
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if X != 0 {
		goto aJ
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 35454
	dU = m.G9
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bz+59457, b+32)
	a = m.M
	i = by
	j = 716
	goto a
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		h = W
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	dF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	h = dF
aK:
	bh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	az = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[113])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dG, az, dH)
	a = m.M
	if I == 0 {
		goto aL
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	s = I
	goto C
aL:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dI = m.G8
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bj, dJ)
	a = m.M
	if dK != 0 {
		goto aN
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	c = bk
	d = h
	e = 714
	goto b
I:
	aA = Fn7656(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	if aA != 0 {
		s = aA
		goto C
	}
	c = 0
	d = h
	e = 714
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto J
	}
	dN = m.G8
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bn, dO)
	a = m.M
	if dP != 0 {
		goto aO
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	i = bo
	j = 715
	goto a
J:
	aC = Fn7656(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	if aC != 0 {
		w = aC
		goto aF
	}
	i = 0
	j = 715
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aG:
	dT = m.Env.PyObject_GetAttr(m, w, bp)
	a = m.M
	x = dT
	goto aH
s:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ex = m.G12
	if ew != ex {
		goto aP
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
K:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eC = m.G32
	if eB == eC {
		goto aR
	}
	N = f
	E = 0
	cm = b + 140
	cn = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	co = Fn7646(m, N, cm, cn)
	a = m.M
	if E == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if co != 0 {
		r = co
		goto e
	}
	c = 0
	d = cv
	e = 716
	goto b
aI:
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if B != 0 {
		goto aT
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 5204
	d3 = m.G9
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, bD+59457, b)
	a = m.M
O:
	i = 0
	j = 717
	goto a
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if bA <= 1073741823 {
		goto aU
	}
	f = X
aV:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G12
	if dY != dZ {
		goto aW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	goto s
aU:
	*(*int32)(unsafe.Add(a, uint32(X))) = bA + 1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f = dX
	goto aV
aW:
	aD = Fn7846(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	if aD == 0 {
		l = f
		n = 0
		o = 716
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d1 = m.G12
	if d0 == d1 {
		goto s
	}
	bC = 0
	d2 = Fn7847(m, b+156)
	a = m.M
	if bC <= d2 {
		goto s
	}
	c = f
	d = bC
	e = 716
	goto b
P:
	ev = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[114])))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		r = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	r = ab
	goto e
aT:
	d6 = m.G33
	if B == d6 {
		goto Q
	}
	d7 = m.G34
	if B == d7 {
		goto Q
	}
	d8 = m.G5
	if B != d8 {
		goto aY
	}
Q:
	d9 = m.G33
	bG = base.B2i32(B == d9)
aZ:
	if bG == 0 {
		goto P
	}
	bH = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[109])))
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[110])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aE, eb)
	a = m.M
	if K == 0 {
		goto a0
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		p = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bI + 1
	p = K
R:
	ef = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[115])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bM == 0 {
		goto a1
	}
	eh = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, p, bL)
	a = m.M
	y = eh
a2:
	bN = 717
	if y != 0 {
		goto a3
	}
	c = 0
	d = p
	e = bN
	goto b
aY:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aZ
	}
	i = bE
	j = 717
	goto a
a0:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto a4
	}
	ec = m.G8
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bJ, ed)
	a = m.M
	if ee == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bK = Fn7656(m, aE)
	a = m.M
	if bK == 0 {
		goto O
	}
	p = bK
	goto R
a1:
	ei = m.Env.PyObject_GetAttr(m, p, bL)
	a = m.M
	y = ei
	goto a2
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bQ = m.Env.PyObject_IsInstance(m, k, y)
	a = m.M
	if bQ == -1 {
		i = y
		j = bN
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if bQ == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y != 0 {
		goto a5
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 35454
	ej = m.G9
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, bT+59457, b+16)
	a = m.M
	cd = 0
a6:
	i = cd
	j = 718
	goto a
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		q = Y
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU + 1
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	q = em
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	en = m.G14
	C = Fn7646(m, en, b+140, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	if C == 0 {
		R = 718
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ep = m.G12
	if eo != ep {
		goto a8
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
U:
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eu = m.G32
	if et == eu {
		goto ba
	}
	L = q
	D = 0
	b1 = b + 140
	b2 = -2147483646
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	b3 = Fn7646(m, L, b1, b2)
	a = m.M
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	if b3 != 0 {
		r = b3
		goto e
	}
	cd = cc
	goto a6
a8:
	aF = Fn7846(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bW = 718
	if aF == 0 {
		aO = bW
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = m.G12
	if eq == er {
		goto U
	}
	aG = 0
	es = Fn7847(m, b+152)
	a = m.M
	if es < aG {
		c = aG
		d = aG
		e = bW
		goto b
	}
	goto U
ba:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	L = Z
	D = aH
	b1 = b + 136
	b2 = 3
	goto bb
aP:
	aI = Fn7846(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cg = 716
	if aI == 0 {
		i = f
		j = cg
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ez = m.G12
	if ey == ez {
		goto K
	}
	ch = 0
	eA = Fn7847(m, b+148)
	a = m.M
	if eA < ch {
		c = f
		d = ch
		e = cg
		goto b
	}
	goto K
aR:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci + 1
be:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	N = aJ
	E = ac
	cm = b + 136
	cn = 3
	goto aS
az:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cC = b + 136
	O = af
	F = aK
	cD = 2
	goto aA
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	G = ag
	cN = 3
	Q = aM
	cO = b + 136
	goto aC
}
func Fn11519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, b, z, dj, ah, ai, aC, dk, dl, aD, dm, aE, dn, aF, aj, aG int32
	var do, aH, dp, aI, ak, aJ, dq, aK, dr, aL, al, aM, ds, aN, dt, aO int32
	var am, aP, du, aQ, dv, aR, an, aS, dw, aT, dx, aU, ao, aV, dy, aW int32
	var dz, aX, ap, dA, G, dB, dC, dD, H, aY, aZ, aq, a0, dE, x, dF int32
	var a1, a2, dG, a3, dH, dI, a4, ar, dJ, dK, dL, dM, a5, dN, dO, dP int32
	var I, dQ, a6, dR, t, dS, J, g, h, e, K, L, N, dT, a7, c int32
	var dU, a8, dV, O, dW, dX, dY, P, a9, ba, Q, bb, bc, R, bd, be int32
	var S, bf, bg, T, bh, bi, U, bj, bk, V, bl, bm, bn, dZ, bo, bp int32
	var d0, d1, d2, d3, bq, br, bs, as, bt, at, bu, o, d4, bv, d5, bw int32
	var d6, d7, bx, by, bz, d8, d9, ea, eb, bA, bB, bC, au, bD, bE, av int32
	var p, ec, bF, ed, bG, ee, ef, bH, bI, bJ, eg, eh, ei, ej, bK, bL int32
	var bM, bN, ek, aw, el, A, bO, bP, em, en, eo, bQ, l, ep, bR, eq int32
	var bS, er, es, i, bT, bU, B, f, et, bV, eu, bW, ev, ew, bX, bY int32
	var bZ, ex, b0, ey, b1, ez, eA, b2, eB, b3, eC, b4, eD, eE, b5, eF int32
	var b6, eG, b7, eH, eI, b8, b9, eJ, ax, eK, C, ca, cb, eL, eM, eN int32
	var cc, q, eO, cd, eP, ce, eQ, eR, cf, cg, ch, ci, eS, ay, eT, D int32
	var cj, ck, eU, eV, eW, cl, r, eX, cm, eY, cn, eZ, e0, co, cp, cq int32
	var e1, e2, u, e3, cr, e4, cs, e5, e6, ct, cu, cv, v, e7, cw, e8 int32
	var cx, e9, fa, cy, cz, cA, fb, fc, s, fd, cB, fe, cC, ff, fg, n int32
	var cD, cE, fh, fi, az, aA, cF, cG, cH, cI, E, cJ, aB, cK, w, cL int32
	var cM, fj, cN, fk, cO, fl, fm, cP, cQ, cR, cS, cT, cU, W, X, cV int32
	var cW, j, k, cX, cY, cZ, c0, d, c1, y, Y, c2, c3, Z, c4, c5 int32
	var aa, c6, c7, ab, c8, c9, ac, da, db, ad, dc, dd, ae, de, df, af int32
	var dg, dh, F int32
	var ag, fn, fo, fp, fq int64
	_, _ = dD, dY
	di = m.G0
	b = di - 144
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	fn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fq
	if l3 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 99017
	dW = m.G26
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, O+98397, b)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if V == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bn = m.G1
	Fn11411(m, bn+75747, 296, bn+2493)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
x:
	bp = 0
	if bp <= bo {
		goto ad
	}
	d = 339
a:
	c1 = m.G1
	Fn11411(m, c1+75747, d, c1+2493)
	a = m.M
	y = bp
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Y == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ab == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ac == 0 {
		goto r
	}
	da = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < da {
		goto r
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = db
	if db != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ad == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ae == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if af == 0 {
		F = y
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		F = y
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		F = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = y
	goto e
ae:
	dZ = m.Env.PyObject_SetAttr(m, c, a7, K)
	a = m.M
	bo = dZ
	goto x
u:
	dT = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[121])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if a8 == 0 {
		goto ae
	}
	dV = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, K)
	a = m.M
	bo = dV
	goto x
v:
	if l2 != 1 {
		goto ac
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	dE = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(dE)))
	if x < 1073741824 {
		goto ag
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
ah:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	dG = *(*int32)(unsafe.Add(a, uint32(a2)))
	ar = dG
ai:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	if 1073741823 < ar {
		goto z
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = ar + 1
z:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = m.G33
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a5 {
		goto aj
	}
	dN = m.G33
	*(*int32)(unsafe.Add(a, uint32(dN))) = a5 + 1
aj:
	dO = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dO
	dP = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	if I < 1073741824 {
		goto ak
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dQ
A:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	dS = m.G33
	J = t
	g = t
	h = t
	e = t
	K = t
	L = dS
	N = t
	goto u
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
w:
	dk = m.G1
	dl = Fn11489(m, l3, l1+l2<<2, b+64, b+112, l2, ah, dk+77850)
	a = m.M
	if dl < 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD != 0 {
		aj = aD
		goto al
	}
	dm = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < aE {
		goto am
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = aE + 1
am:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	aj = aF
al:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG != 0 {
		ak = aG
		goto an
	}
	do = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < aH {
		goto ao
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = aH + 1
ao:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	ak = aI
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ != 0 {
		al = aJ
		goto ap
	}
	dq = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < aK {
		goto aq
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = aK + 1
aq:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	al = aL
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM != 0 {
		am = aM
		goto ar
	}
	ds = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < aN {
		goto as
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = aN + 1
as:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	am = aO
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP != 0 {
		an = aP
		goto at
	}
	du = m.G33
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aQ {
		goto au
	}
	dv = m.G33
	*(*int32)(unsafe.Add(a, uint32(dv))) = aQ + 1
au:
	aR = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	an = aR
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS != 0 {
		ao = aS
		goto av
	}
	dw = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aT {
		goto aw
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aT + 1
aw:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	ao = aU
av:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aV != 0 {
		ap = aV
		goto ax
	}
	dy = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < aW {
		goto ay
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = aW + 1
ay:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	ap = aX
ax:
	if l2 != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dA != 0 {
		J = ap
		g = ak
		h = al
		e = am
		K = aj
		L = an
		N = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 99017
	dB = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, G+98397, b+32)
	a = m.M
	goto f
ab:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	goto w
aA:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = x + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	if x < 1073741822 {
		goto aB
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	goto z
ag:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	if x != 1073741823 {
		goto aA
	}
	goto ah
aB:
	dI = m.G5
	a4 = x + 3
	*(*int32)(unsafe.Add(a, uint32(dI))) = a4
	ar = a4
	goto ai
ak:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	if I == 1073741823 {
		goto A
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = I + 2
	goto A
ad:
	d0 = m.G33
	if g == d0 {
		goto B
	}
	d1 = m.G34
	if g == d1 {
		goto B
	}
	d2 = m.G5
	if g != d2 {
		goto aC
	}
B:
	d3 = m.G33
	br = base.B2i32(g == d3)
aD:
	if br == 0 {
		goto aE
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs < 1073741824 {
		at = g
		bu = bs
		goto C
	}
	o = g
D:
	d4 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[122])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if bw == 0 {
		goto aF
	}
	d6 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, o)
	a = m.M
	bx = d6
aG:
	if 0 <= bx {
		goto aH
	}
	j = 340
	k = o
b:
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		d = j
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cY
	if cY != 0 {
		d = j
		goto a
	}
	cZ = j
	c0 = k
aI:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	d = cZ
	goto a
aC:
	bq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aD
	}
	d = 340
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
	o = at
	goto D
aE:
	as = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bt {
		o = as
		goto D
	}
	at = as
	bu = bt
	goto C
aF:
	d7 = m.Env.PyObject_SetAttr(m, c, bv, o)
	a = m.M
	bx = d7
	goto aG
aH:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	d8 = m.G33
	if h == d8 {
		goto F
	}
	d9 = m.G34
	if h == d9 {
		goto F
	}
	ea = m.G5
	if h != ea {
		goto aJ
	}
F:
	eb = m.G33
	bB = base.B2i32(h == eb)
aK:
	if bB == 0 {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC < 1073741824 {
		bE = bC
		av = h
		goto G
	}
	p = h
H:
	ec = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[123])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if bG == 0 {
		goto aM
	}
	ee = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, p)
	a = m.M
	bH = ee
aN:
	if 0 <= bH {
		goto aO
	}
	j = 341
	k = p
	goto b
aJ:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto aK
	}
	d = 341
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(av))) = bE + 1
	p = av
	goto H
aL:
	au = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		p = au
		goto H
	}
	bE = bD
	av = au
	goto G
aM:
	ef = m.Env.PyObject_SetAttr(m, c, bF, p)
	a = m.M
	bH = ef
	goto aN
aO:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	eg = m.G33
	if e == eg {
		goto J
	}
	eh = m.G34
	if e == eh {
		goto J
	}
	ei = m.G5
	if e != ei {
		goto aP
	}
J:
	ej = m.G33
	bL = base.B2i32(e == ej)
aQ:
	if bL == 0 {
		goto aR
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	f = e
c:
	et = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[124])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eu)+76))
	if bW == 0 {
		goto aS
	}
	ev = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, f)
	a = m.M
	bX = ev
aT:
	if 0 <= bX {
		goto aU
	}
	j = 342
	k = f
	goto b
aP:
	bK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bK {
		bL = bK
		goto aQ
	}
	d = 342
	goto a
K:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		d = W
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		d = W
		goto a
	}
	cZ = W
	c0 = X
	goto aI
aR:
	bN = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[125])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[126])))
	el = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aw, el)
	a = m.M
	if A == 0 {
		goto aV
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		l = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
	l = A
L:
	ep = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[127])))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bS == 0 {
		goto aW
	}
	er = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l, bR)
	a = m.M
	i = er
aX:
	if i != 0 {
		goto aY
	}
	W = 342
	X = l
	goto K
aV:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto M
	}
	em = m.G8
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bP, en)
	a = m.M
	if eo != 0 {
		goto aZ
	}
	d = 342
	goto a
M:
	bQ = Fn11433(m, aw)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto L
	}
	d = 342
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aW:
	es = m.Env.PyObject_GetAttr(m, l, bR)
	a = m.M
	i = es
	goto aX
aY:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	if B == 1073741823 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto c
aS:
	ew = m.Env.PyObject_SetAttr(m, c, bV, f)
	a = m.M
	bX = ew
	goto aT
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	ex = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[128])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if b1 == 0 {
		goto a0
	}
	ez = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, c, b0, L)
	a = m.M
	b2 = ez
a1:
	if 0 <= b2 {
		goto a2
	}
	d = 343
	goto a
a0:
	eA = m.Env.PyObject_SetAttr(m, c, b0, L)
	a = m.M
	b2 = eA
	goto a1
a2:
	eB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[129])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eC)+76))
	if b4 == 0 {
		goto a3
	}
	eD = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, c, b3, N)
	a = m.M
	b5 = eD
a4:
	if 0 <= b5 {
		goto a5
	}
	d = 344
	goto a
a3:
	eE = m.Env.PyObject_SetAttr(m, c, b3, N)
	a = m.M
	b5 = eE
	goto a4
a5:
	eF = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[130])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+76))
	if b7 == 0 {
		goto a6
	}
	eH = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, J)
	a = m.M
	b8 = eH
a7:
	if 0 <= b8 {
		goto a8
	}
	d = 345
	goto a
a6:
	eI = m.Env.PyObject_SetAttr(m, c, b6, J)
	a = m.M
	b8 = eI
	goto a7
a8:
	b9 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[131])))
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, ax, eK)
	a = m.M
	if C == 0 {
		goto a9
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		q = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ca + 1
	q = C
P:
	eO = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[132])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eP)+76))
	if ce == 0 {
		goto ba
	}
	eQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, q)
	a = m.M
	cf = eQ
bb:
	if 0 <= cf {
		goto bc
	}
	j = 346
	k = q
	goto b
a9:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto Q
	}
	eL = m.G8
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cb, eM)
	a = m.M
	if eN != 0 {
		goto bd
	}
	d = 346
	goto a
Q:
	cc = Fn11433(m, ax)
	a = m.M
	if cc != 0 {
		q = cc
		goto P
	}
	d = 346
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ba:
	eR = m.Env.PyObject_SetAttr(m, c, cd, q)
	a = m.M
	cf = eR
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	ci = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[125])))
	ay = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[133])))
	eT = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eS, ay, eT)
	a = m.M
	if D == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cj {
		r = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cj + 1
	r = D
S:
	eX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[134])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if cn == 0 {
		goto bf
	}
	eZ = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, r)
	a = m.M
	co = eZ
bg:
	if 0 <= co {
		goto bh
	}
	j = 347
	k = r
	goto b
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto T
	}
	eU = m.G8
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, ck, eV)
	a = m.M
	if eW != 0 {
		goto bi
	}
	d = 347
	goto a
T:
	cl = Fn11433(m, ay)
	a = m.M
	if cl != 0 {
		r = cl
		goto S
	}
	d = 347
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bf:
	e0 = m.Env.PyObject_SetAttr(m, c, cm, r)
	a = m.M
	co = e0
	goto bg
bh:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[135])))
	u = Fn11415(m, e2)
	a = m.M
	if u == 0 {
		d = 348
		goto a
	}
	e3 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[136])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cs == 0 {
		goto bj
	}
	e5 = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, u)
	a = m.M
	ct = e5
bk:
	if 0 <= ct {
		goto bl
	}
	j = 348
	k = u
	goto b
bj:
	e6 = m.Env.PyObject_SetAttr(m, c, cr, u)
	a = m.M
	ct = e6
	goto bk
bl:
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 349
		goto a
	}
	e7 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[137])))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cx == 0 {
		goto bm
	}
	e9 = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, c, cw, v)
	a = m.M
	cy = e9
bn:
	if 0 <= cy {
		goto bo
	}
	j = 349
	k = v
	goto b
bm:
	fa = m.Env.PyObject_SetAttr(m, c, cw, v)
	a = m.M
	cy = fa
	goto bn
bo:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[138])))
	s = Fn11415(m, fc)
	a = m.M
	if s == 0 {
		d = 350
		goto a
	}
	fd = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[139])))
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cC == 0 {
		goto bp
	}
	ff = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	n = ff
bq:
	if n != 0 {
		goto br
	}
	W = 350
	X = s
	goto K
bp:
	fg = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	n = fg
	goto bq
br:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	fh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fi = m.G32
	if fh == fi {
		goto bs
	}
	E = n
	cJ = b + 68
	aB = 0
	cK = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	w = Fn11423(m, E, cJ, cK)
	a = m.M
	Fn11398(m, aB)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	if w != 0 {
		goto bu
	}
	d = 350
	goto a
bs:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cF + 1
bv:
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	E = az
	cJ = b + 64
	aB = aA
	cK = 2
	goto bt
bu:
	fj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[140])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if cO == 0 {
		goto bx
	}
	fl = m.T0[cO].(func(*base.Module, int32, int32, int32) int32)(m, c, cN, w)
	a = m.M
	cP = fl
by:
	if 0 <= cP {
		goto bz
	}
	j = 350
	k = w
	goto b
bx:
	fm = m.Env.PyObject_SetAttr(m, c, cN, w)
	a = m.M
	cP = fm
	goto by
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cQ {
		goto aa
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cR
	if cR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		y = cS
		goto y
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	y = cU
	goto y
}
