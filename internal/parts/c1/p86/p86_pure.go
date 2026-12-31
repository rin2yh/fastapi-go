//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p85"
	"unsafe"
)

func Fn424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 80828
	ea = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	if -1 < l2 {
		goto ai
	}
	bt = v + 8549
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	if -1 < l2 {
		goto ak
	}
	bu = v + 29282
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, v+107279, b)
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
	Fn277(m, bH+80824, 140, bH+2009)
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
	Fn236(m, Q)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	Fn236(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fk = m.G4
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn419(m, ad, fl)
	a = m.M
	if fm == aj {
		T = B
		goto f
	}
	aZ = m.G1
	Fn277(m, aZ+80824, B, aZ+2009)
	a = m.M
	Fn423(m, ad, b+104, b+108, b+100)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	ak = 149
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	S = Fn261(m, fp, b+68, -2147483647, a0)
	a = m.M
	if S == a0 {
		T = ak
		goto f
	}
	df = 0
	fq = m.G5
	Fn265(m, S, df, df, fq)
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
	Fn420(m, ad, y, x, z)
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
	Fn277(m, ds+80824, am, ds+2009)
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
	dK = Fn411(m, l3, l1+l2<<2, b+64, ay, b+32, l2, aw, dJ+80828, ay)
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
	dP = m.G14
	a9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a9 {
		goto aB
	}
	dQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a9 + 1
aB:
	ba = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	aB = ba
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb != 0 {
		aC = bb
		goto aC
	}
	dR = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bc {
		goto aD
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc + 1
aD:
	bd = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	aC = bd
aC:
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be != 0 {
		aD = be
		goto aE
	}
	dT = m.G14
	bf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bf {
		goto aF
	}
	dU = m.G14
	*(*int32)(unsafe.Add(a, uint32(dU))) = bf + 1
aF:
	bg = m.G14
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
	dV = m.G14
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bi {
		goto aG
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi + 1
aG:
	bj = m.G14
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
	d2 = m.G14
	u = *(*int32)(unsafe.Add(a, uint32(d2)))
	if u < 1073741824 {
		goto aI
	}
	d3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
aJ:
	bq = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	d4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aH = d4
aK:
	d7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	if 1073741823 < aH {
		goto K
	}
	d8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d8))) = aH + 1
K:
	G = m.G14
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
	br = m.G14
	*(*int32)(unsafe.Add(a, uint32(br))) = u + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if u < 1073741822 {
		goto aO
	}
	d5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	goto K
aI:
	bp = m.G14
	*(*int32)(unsafe.Add(a, uint32(bp))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	if u != 1073741823 {
		goto aN
	}
	goto aJ
aO:
	d6 = m.G14
	bs = u + 3
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	aH = bs
	goto aK
ai:
	bt = v + 7868
	goto aj
ak:
	bu = v + 107899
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
	ek = m.G20
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bO, el)
	a = m.M
	if em == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bP = Fn278(m, aQ)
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
	eS = m.G26
	if e == eS {
		goto R
	}
	eT = m.G14
	if e == eT {
		goto R
	}
	eU = m.G5
	if e != eU {
		goto bc
	}
R:
	eV = m.G26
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
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bV, es)
	a = m.M
	if et == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	bW = Fn278(m, ae)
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
	eE = m.G20
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, ca, eF)
	a = m.M
	if eG == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cb = Fn278(m, ae)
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
	e2 = m.G20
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
	aU = Fn278(m, aT)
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
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dW = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dW
	fY = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 71879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 29282
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, aA+107279, b)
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
	Fn277(m, dU+71865, 544, dU+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 71879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 29282
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aQ+107279, b+32)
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
	bF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[18])))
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
	Fn277(m, dz+71865, dw, dz+2009)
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
	d3 = Fn411(m, l3, bv, b+80, aY, b+56, l2, az, d2+71879, aY)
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
	dY = Fn411(m, l3, bv, b+80, aV, b+56, l2, az, dX+71879, aV)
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
	ed = m.G26
	if u == ed {
		goto L
	}
	ee = m.G14
	if u == ee {
		goto L
	}
	ef = m.G5
	if u != ef {
		goto aC
	}
L:
	eg = m.G26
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
	eh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	H = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[20])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[21])))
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
	ek = m.G11
	if bQ == ek {
		goto aI
	}
	el = m.G13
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
	eo = m.G11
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
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[22])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[23])))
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
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = Fn276(m, b0, er)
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
	ex = m.G26
	if s == ex {
		goto T
	}
	ey = m.G14
	if s == ey {
		goto T
	}
	ez = m.G5
	if s != ez {
		goto aX
	}
T:
	eA = m.G26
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
	a9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	ce = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= ce {
		h = a9
		goto V
	}
	ch = ce
	ci = cd + 912868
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
	cm = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[25])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[26])))
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		h = ba
		goto V
	}
	ch = cg
	ci = cf + 912812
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
	cu = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[27])))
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
	eO = m.G33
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
	e0 = m.G33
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
	fc = m.G33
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
	cB = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[28])))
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
	eP = m.G27
	if bf != eP {
		goto bc
	}
	eQ = m.G27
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
	eT = m.G25
	if bf == eT {
		eU = m.G25
		eV = *(*int32)(unsafe.Add(a, uint32(eU)+44))
		eW = m.T0[eV].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aE = eW
		goto Z
	}
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[29])))
	eZ = m.Env.PyObject_Format(m, d, eY)
	a = m.M
	aE = eZ
	goto Z
a7:
	e1 = m.G27
	if bg != e1 {
		goto bd
	}
	e2 = m.G27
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
	e5 = m.G25
	if bg == e5 {
		e6 = m.G25
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
		e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		aF = e8
		goto aa
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[29])))
	fb = m.Env.PyObject_Format(m, e, fa)
	a = m.M
	aF = fb
	goto aa
a8:
	fd = m.G27
	if bh != fd {
		goto be
	}
	fe = m.G27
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
	fh = m.G25
	if bh == fh {
		fi = m.G25
		fj = *(*int32)(unsafe.Add(a, uint32(fi)+44))
		fk = m.T0[fj].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aG = fk
		goto ab
	}
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[29])))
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
	fs = m.G33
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[30])))
	w = fH
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cH + 1
bi:
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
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
	N = Fn462(m, b+80, 10, fN+fO+fP+fQ+fR+16, cJ<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cJ)>>(uint(ah)%32))&ai|(cI<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cI)>>(uint(ah)%32))&ai)|(cK<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cK)>>(uint(ah)%32))&ai)|(cL<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cL)>>(uint(ah)%32))&ai)|(cM<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(cM)>>(uint(ah)%32))&ai))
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
	ft = m.G27
	if bj != ft {
		goto bk
	}
	fu = m.G27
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
	fx = m.G25
	if bj == fx {
		fy = m.G25
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aI = fA
		goto ad
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[29])))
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
	I = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[20])))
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
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[21])))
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
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	en = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = en
	fF = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 20967
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29282
	ev = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto av
	}
	bw = T + 7868
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto ax
	}
	bx = 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, T+107279, b)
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
	Fn277(m, ej+20963, 925, ej+2009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 20967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 29282
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aD+107279, b+32)
	a = m.M
	goto i
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eA = m.G11
	if by == eA {
		goto az
	}
	eB = m.G13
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
	eE = m.G11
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
	bZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[39])))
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
	Fn277(m, dY+20963, L, dY+2009)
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
	ep = Fn411(m, l3, l1+l2<<2, b+64, aO, b+96, l2, aJ, eo+20967, aO)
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
	ao = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[40])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[40])))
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
	bw = T + 8549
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[41])))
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
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = Fn276(m, bM, eH)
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
	e = Fn509(m, g, u)
	a = m.M
	if e == 0 {
		dp = g
		dq = b1
		dr = c
		goto aK
	}
	eP = m.G26
	if e == eP {
		goto X
	}
	eQ = m.G14
	if e == eQ {
		goto X
	}
	eR = m.G5
	if e != eR {
		goto a5
	}
X:
	eS = m.G26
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[42])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[39])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[43])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[44])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[45])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[46])))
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
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, b8, e1)
	a = m.M
	if e2 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b9 = Fn278(m, a0)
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
	e5 = m.G20
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cc, e6)
	a = m.M
	if e7 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cd = Fn278(m, a1)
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
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cg, fb)
	a = m.M
	if fc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	ch = Fn278(m, a2)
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
	s = Fn261(m, Y, cp, co, cq)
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
		fl = Fn430(m, k, s)
		a = m.M
		v = fl
		goto ak
	}
bq:
	fm = Fn431(m, k, s)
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
	i = Fn261(m, Z, cL, cK, cM)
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
	fp = m.G27
	fq = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[47])))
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
	K = Fn450(m, h, t, c1)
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
	fw = m.G25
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
	fs = m.G27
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
	aw = Fn509(m, u, K)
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
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, S, b, T, l, n, q, U, V, e, g, W, X, Y, h, r int32
	var c, Z, s, aa, t, u, ab, ac, d, v, w, x, y, ad, ae, f int32
	var z, o, A, B, C, af, ag, D, E, F, ah, G, ai, H, I, i int32
	var aj, ak, al, J, K, am, L, an, N, ao, O, j, P, Q, R, k int32
	var ap int64
	_, _ = Y, al
	p = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == p {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 81984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, i+107279, b)
	a = m.M
a:
	R = m.G1
	Fn619(m, R+81792, 65, R+2155)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		k = j
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	O = m.G1
	Fn619(m, O+81792, 65, O+2155)
	a = m.M
	j = 0
	goto h
i:
	am = m.G42
	L = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < L {
		goto b
	}
	an = m.G42
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = N
	if N != 0 {
		goto b
	}
	ao = m.G42
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
o:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Z = m.G42
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto p
	}
	aa = m.G42
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
q:
	u = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483646), int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		B = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto e
	}
	B = A
s:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
	D = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < F {
		goto k
	}
	ah = m.G42
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	if G != 0 {
		goto k
	}
	ai = m.G42
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if E == 0 {
		goto b
	}
	j = E
	goto h
f:
	if l2 != 1 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto c
g:
	U = m.G1
	V = Fn705(m, l3, l1+l2<<2, b+56, b+52, l2, l, U+81984)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 81984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 107899
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+107279, b+32)
	a = m.M
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eY = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 73661
	dz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bh = z + 7868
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
	bj = z + 29282
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_Format(m, dB, z+107279, b)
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
	Fn1463(m, bo+73644, 73, bo+2859)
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
	Fn1463(m, df+73644, an, df+2859)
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
	Fn1463(m, c8+73644, r, c8+2859)
	a = m.M
	g = 0
	goto b
G:
	if bq != 0 {
		goto ar
	}
	dD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[55])))
	br = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < br {
		g = aB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = br + 1
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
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
	dv = m.G26
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dv == n {
		goto H
	}
	dw = m.G14
	if n == dw {
		goto H
	}
	dx = m.G5
	if n != dx {
		goto as
	}
H:
	dy = m.G26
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
	do = Fn1510(m, l3, l1+l2<<2, b+64, b+80, l2, ar, dn+73661)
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
	T = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 73661
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 107899
	dr = m.G16
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, V+107279, b+32)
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
	Z = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[56])))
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
	bh = z + 8549
	goto aj
ak:
	bi = 1
	goto al
am:
	bj = z + 107899
	goto an
ar:
	dG = m.G26
	if d == dG {
		goto K
	}
	dH = m.G14
	if d == dH {
		goto K
	}
	dI = m.G5
	if d != dI {
		goto aH
	}
K:
	dJ = m.G26
	bt = base.B2i32(d == dJ)
aI:
	bu = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[58])))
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
	eR = m.G32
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
	eS = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	eT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[59])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[61])))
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
	dT = m.G32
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
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[62])))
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
	Fn1463(m, bQ+73644, 91, bQ+2859)
	a = m.M
	g = 0
	goto b
aK:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto T
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bw, dN)
	a = m.M
	if dO != 0 {
		goto a0
	}
	r = 87
	goto c
T:
	bx = Fn1469(m, ad)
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
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bz, dQ)
	a = m.M
	if dR != 0 {
		goto a1
	}
	r = 91
	goto c
U:
	bA = Fn1469(m, ad)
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
	Fn1463(m, cJ+73644, u, cJ+2859)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = eP
	aV = f
	ak = 0
	goto V
v:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = m.G25
	if J != d3 {
		goto a2
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = m.G25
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
	bG = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[62])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[57])))
	aE = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[63])))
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
	d0 = m.G20
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d1)
	a = m.M
	if d2 != 0 {
		goto a9
	}
	u = 92
	goto d
X:
	b0 = Fn1469(m, aE)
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
	eB = m.G26
	if q == eB {
		goto Z
	}
	eC = m.G14
	if q == eC {
		goto Z
	}
	eD = m.G5
	if q != eD {
		goto bc
	}
Z:
	eE = m.G26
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
	ec = m.G27
	if J != ec {
		goto be
	}
	if d == c {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = m.G27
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
	d5 = m.G27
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
	d7 = m.G26
	if o == d7 {
		goto aa
	}
	d8 = m.G14
	if o == d8 {
		goto aa
	}
	d9 = m.G5
	if o != d9 {
		goto bm
	}
aa:
	ea = m.G26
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
	en = m.G33
	if J != en {
		goto bo
	}
	if d == c {
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = m.G33
	if eo != ep {
		goto g
	}
	eq = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(eq == 0)
	goto a
bf:
	eg = m.G25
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
	ei = m.G26
	if p == ei {
		goto ab
	}
	ej = m.G14
	if p == ej {
		goto ab
	}
	ek = m.G5
	if p != ek {
		goto bt
	}
ab:
	el = m.G26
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
	er = m.G42
	if J != er {
		goto bv
	}
	if d == c {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = m.G42
	if ci != es {
		goto bw
	}
	et = Fn1519(m, d, c)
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
	ey = Fn1521(m, d, c)
	a = m.M
	e = ey
	goto a
bw:
	eu = m.G38
	if ci != eu {
		goto g
	}
	ev = Fn1520(m, d, c)
	a = m.M
	e = ev
	goto a
bx:
	ez = m.G42
	if cj != ez {
		goto g
	}
	eA = Fn1522(m, d, c)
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
	eI = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[57])))
	aT = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[63])))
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
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[64])))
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
	eK = m.G20
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, cu, eL)
	a = m.M
	if eM == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cv = Fn1469(m, aT)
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
	eU = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	eV = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[59])))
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
func Fn4955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dY, b, dZ, aC, aD, ba, d0, d1, E, ai, d2, d3, d4, aj, bb int32
	var R, bc, aE, S, d5, aF, F, d6, bd, aG, ak, d7, d8, d9, be, bf int32
	var bg, aH, bh, ea, G, c, d, bi, eb, aI, ec, T, bj, bk, ed, ee int32
	var ef, aJ, H, eg, bl, eh, bm, ei, ej, g, bn, bo, ek, el, al, aK int32
	var bp, bq, br, bs, q, h, bt, bu, em, en, r, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, s, bE, bF, bG, bH, bI, aL, bJ, bK, aM, bL, bM int32
	var bN, am, bO, bP, bQ, bR, bS, bT, bU, j, bV, eo, an, I, t, ep int32
	var bW, eq, er, es, et, eu, aN, bX, bY, aO, ev, bZ, aP, b0, ew, ex int32
	var aQ, ao, ey, aR, ez, U, b1, b2, eA, eB, eC, b3, k, eD, b4, eE int32
	var b5, eF, eG, u, aS, ap, b6, b7, eH, eI, l, eJ, eK, eL, eM, eN int32
	var aT, b8, b9, ca, cb, cc, cd, eO, aq, ce, eP, P, eQ, eR, e, V int32
	var cf, cg, ch, eS, aU, eT, W, ci, cj, eU, eV, eW, ck, n, eX, cl int32
	var eY, cm, eZ, e0, i, aV, cn, co, e1, cp, e2, cq, e3, e4, J, e5 int32
	var e6, aW, aX, cr, cs, ct, cu, cv, K, cw, Q, e7, L, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, aY, cH, cI, cJ, cK, cL, e8, aZ, e9 int32
	var X, cM, cN, fa, fb, fc, cO, o, fd, cP, fe, cQ, ff, fg, p, cR int32
	var cS, cT, fh, fi, Y, Z, cU, cV, a0, a1, cW, cX, v, N, ar, as int32
	var cY, cZ, c0, c1, c2, c3, w, aa, ab, at, c4, c5, c6, au, c7, c8 int32
	var c9, av, da, db, dc, aw, dd, de, df, dg, dh, di, dj, dk, dl, f int32
	var O, ac, dm, a2, a3, a4, dn, a5, a6, a7, do, x, y, a8, dp, dq int32
	var dr, ds, dt, du, ad, z, A, B, C, D, ae, dv, ax, dw, dx, dy int32
	var dz, dA, dB, ay, dC, dD, dE, dF, az, dG, dH, aA, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, af, ag, dT, dU, aB, dV, dW, dX, ah int32
	var fj int64
	_, _ = d4, d9
	a9 = 0
	dY = m.G0
	b = dY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	dZ = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	if l3 == a9 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto b
	}
	if aC == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 66580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 107899
	d7 = m.G16
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ak+107279, b)
	a = m.M
b:
	dX = m.G1
	Fn4659(m, dX+66553, 266, dX+1823)
	a = m.M
	ah = 0
g:
	m.G0 = b + 80
	return ah
P:
	bi = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	aI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	ec = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aI, ec)
	a = m.M
	if T == 0 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	H = T
av:
	eg = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[68])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bm == 0 {
		goto aw
	}
	ei = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, H, bl)
	a = m.M
	g = ei
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto Q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+4))
	el = m.G32
	if ek == el {
		goto ay
	}
	q = g
	h = 0
	bt = aE
	bu = -2147483647
az:
	em = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	en = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r == 0 {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aB:
	bw = m.Env.PyObject_Vectorcall(m, q, bt, bu, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	if h == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto R
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bA
	if bA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw == bD {
		goto aC
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	if c == bE {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	aL = 0
	if d == aL {
		f = s
		O = aL
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		f = s
		O = aL
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	aM = 0
	if bK == aM {
		dk = s
		dl = aM
		goto T
	}
	f = s
	O = aM
c:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= ac {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + 1
	if ac == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	af = O
	ag = f
aD:
	if af == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		ah = ag
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		ah = ag
		goto g
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		ah = ag
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ah = ag
	goto g
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
aF:
	aH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bh + 1
aG:
	ea = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	c = aH
	d = ea
	goto P
aH:
	if E == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
o:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	aE = b + 60
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aF = d5
aI:
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if F == 0 {
		goto aJ
	}
	d6 = m.G5
	if F != d6 {
		goto aE
	}
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bd != 0 {
		aF = bd
		goto aI
	}
	aG = 0
	G = aG
	c = aG
	d = aG
	goto P
N:
	if l2 != 1 {
		goto as
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	R = aj
	goto o
O:
	d0 = m.G1
	d1 = Fn4926(m, l3, l1+l2<<2, b+56, b+52, l2, aC, d0+66580)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d1 < 0 {
		goto aH
	}
	if l2 != 0 {
		R = E
		goto o
	}
	if E != 0 {
		R = E
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 66580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 107899
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ai+107279, b+32)
	a = m.M
	goto b
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	goto O
e:
	dv = *(*int32)(unsafe.Add(a, uint32(S)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	if ax == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dC {
		goto s
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD
	if dD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto t
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if az == 0 {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto u
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		goto v
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto w
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if B == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	dS = m.G1
	Fn4659(m, dS+66553, ae, dS+1823)
	a = m.M
	af = ad
	ag = 0
	goto aD
U:
	du = 0
	ad = du
	z = dp
	A = du
	B = dq
	C = dr
	D = ds
	ae = dt
	goto e
a:
	a8 = 0
	dp = x
	dq = a8
	dr = a8
	ds = a8
	dt = y
	goto U
V:
	x = j
	y = 272
	goto a
A:
	do = 0
	dp = a5
	dq = do
	dr = a6
	ds = do
	dt = a7
	goto U
B:
	dn = 0
	ad = e
	z = aq
	A = dn
	B = a2
	C = dn
	D = a3
	ae = a4
	goto e
W:
	dm = 0
	a2 = dm
	a3 = dm
	a4 = 275
	goto B
X:
	x = 0
	y = 277
	goto a
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = dk
	O = dl
	goto c
h:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bV = *(*int32)(unsafe.Add(a, uint32(S)+88))
	eo = m.G17
	an = 268
	if bV == j {
		x = j
		y = an
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	t = *(*int32)(unsafe.Add(a, uint32(eo)))
	if I == t {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if bW&67108864 == 0 {
		goto aM
	}
	eq = Fn4921(m, I, t)
	a = m.M
	aQ = eq
Y:
	if aQ == 0 {
		x = j
		y = an
		goto a
	}
C:
	ao = m.G1
	Fn4659(m, ao+66553, 268, ao+1823)
	a = m.M
	Fn4920(m, S, b+76, b+68, b+72)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[66])))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	ez = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aR, ez)
	a = m.M
	if U == 0 {
		goto aN
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		k = U
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b1 + 1
	k = U
Z:
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[71])))
	eE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, k, b4)
	a = m.M
	u = eF
aP:
	aS = 272
	if u != 0 {
		goto aQ
	}
	ap = 0
	ad = ap
	z = j
	A = k
	B = ap
	C = ap
	D = ap
	ae = aS
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto f
at:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aR
	}
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bk, ee)
	a = m.M
	if ef == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	aJ = Fn4666(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ == 0 {
		goto aa
	}
	H = aJ
	goto av
aw:
	ej = m.Env.PyObject_GetAttr(m, H, bl)
	a = m.M
	g = ej
	goto ax
aA:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	if h == bQ {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
d:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am == bN {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
ay:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ab
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	q = al
	h = aK
	bt = b + 56
	bu = 2
	goto az
aC:
	if s == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
aM:
	er = *(*int32)(unsafe.Add(a, uint32(I)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+84))
	if -1 < es {
		goto i
	}
	if -1 < bW {
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if et&1073741824 == 0 {
		goto i
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if eu&64 == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aN == 0 {
		goto aU
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if bX < 1 {
		x = j
		y = an
		goto a
	}
	bY = bX
	aO = aN + 16
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ev == t {
		goto C
	}
	bZ = bY + -1
	if bZ == 0 {
		x = j
		y = an
		goto a
	}
	bY = bZ
	aO = aO + 4
	goto aV
i:
	ex = m.Env.PyErr_GivenExceptionMatches(m, I, t)
	a = m.M
	aQ = ex
	goto Y
aU:
	aP = I
aW:
	if aP == 0 {
		goto aX
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if b0 != t {
		aP = b0
		goto aW
	}
	goto C
aX:
	ew = m.G23
	aQ = base.B2i32(t == ew)
	goto Y
aN:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, b2, eB)
	a = m.M
	if eC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn4666(m, aR)
	a = m.M
	if b3 == 0 {
		goto V
	}
	k = b3
	goto Z
aO:
	eG = m.Env.PyObject_GetAttr(m, k, b4)
	a = m.M
	u = eG
	goto aP
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto ac
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[72])))
	l = m.Env.PyObject_RichCompare(m, u, eI, int32(5))
	a = m.M
	if l == 0 {
		a5 = j
		a6 = u
		a7 = aS
		goto A
	}
	eJ = m.G26
	if l == eJ {
		goto ad
	}
	eK = m.G14
	if l == eK {
		goto ad
	}
	eL = m.G5
	if l != eL {
		goto aZ
	}
ad:
	eM = m.G26
	aT = base.B2i32(l == eM)
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = 0
	if aT < ca {
		a5 = ca
		a6 = u
		a7 = aS
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto af
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if aT == 0 {
		goto a1
	}
	cd = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	aq = 0
	ce = 273
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	P = Fn4651(m, eP, b+56, 1)
	a = m.M
	if P == aq {
		x = aq
		y = ce
		goto a
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[73])))
	e = Fn4652(m, P, eR)
	a = m.M
	if e == 0 {
		a5 = aq
		a6 = P
		a7 = ce
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	if V == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	ch = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[66])))
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[67])))
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aU, eT)
	a = m.M
	if W == 0 {
		goto a2
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		n = W
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ci + 1
	n = W
ah:
	eX = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[68])))
	eY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cm == 0 {
		goto a3
	}
	eZ = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, n, cl)
	a = m.M
	i = eZ
a4:
	aV = 275
	if i != 0 {
		goto a5
	}
	a2 = 0
	a3 = n
	a4 = aV
	goto B
aZ:
	eN = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aT = eN
	goto a0
ai:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto F
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c6
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == c6 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == c9 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = G
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	if aw == dd {
		goto I
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		goto I
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
I:
	if c == 0 {
		goto J
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto J
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if d == 0 {
		f = aa
		O = ab
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		f = aa
		O = ab
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		f = aa
		O = ab
		goto c
	}
	dk = aa
	dl = ab
	goto T
a1:
	cL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[67])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aZ, e9)
	a = m.M
	if X == 0 {
		goto a6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		o = X
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cM + 1
	o = X
aj:
	fd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[68])))
	fe = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cQ == 0 {
		goto a7
	}
	ff = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, o, cP)
	a = m.M
	p = ff
a8:
	cR = 277
	if p == 0 {
		x = o
		y = cR
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto ak
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fi = m.G32
	if fh == fi {
		goto a9
	}
	v = 0
	N = p
	ar = -2147483647
	as = aE
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	cY = 0
	cZ = Fn4655(m, N, as, ar, cY)
	a = m.M
	if v == cY {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	w = 0
	if cZ == w {
		ad = w
		z = w
		A = w
		B = w
		C = w
		D = w
		ae = cR
		goto e
	}
	aa = cZ
	ab = w
	goto ai
a2:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto ba
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cj, eV)
	a = m.M
	if eW == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	ck = Fn4666(m, aU)
	a = m.M
	if ck == 0 {
		goto W
	}
	n = ck
	goto ah
a3:
	e0 = m.Env.PyObject_GetAttr(m, n, cl)
	a = m.M
	i = e0
	goto a4
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	e1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[75])))
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if cq == 0 {
		goto bb
	}
	e3 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, e, cp)
	a = m.M
	J = e3
bc:
	if J != 0 {
		goto bd
	}
	a2 = i
	a3 = 0
	a4 = aV
	goto B
bb:
	e4 = m.Env.PyObject_GetAttr(m, e, cp)
	a = m.M
	J = e4
	goto bc
bd:
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e6 = m.G32
	if e5 == e6 {
		goto be
	}
	cv = -2147483647
	K = 0
	cw = aE
	Q = i
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	e7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[76])))
	if L == 0 {
		cH = K
		cI = Q
		cJ = J
		goto bg
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
bh:
	cy = m.Env.PyObject_Vectorcall(m, Q, cw, cv, L)
	a = m.M
	if K == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cB {
		goto an
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cC
	if cC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto ap
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	if cG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	if cy != 0 {
		goto bi
	}
	aY = 0
	cH = aY
	cI = aY
	cJ = aY
bg:
	cK = 0
	ad = e
	z = cK
	A = cH
	B = cI
	C = cK
	D = cJ
	ae = aV
	goto e
be:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cr {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cr + 1
bj:
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cs {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cs + 1
bk:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto aq
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	cv = 2
	K = aX
	cw = b + 56
	Q = aW
	goto bf
bi:
	aa = cy
	ab = e
	goto ai
a6:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bl
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cN, fb)
	a = m.M
	if fc == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cO = Fn4666(m, aZ)
	a = m.M
	if cO == 0 {
		goto X
	}
	o = cO
	goto aj
a7:
	fg = m.Env.PyObject_GetAttr(m, o, cP)
	a = m.M
	p = fg
	goto a8
a9:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cU {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU + 1
bm:
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV + 1
bn:
	a0 = 2
	a1 = b + 56
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		v = Z
		N = Y
		ar = a0
		as = a1
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	v = Z
	N = Y
	ar = a0
	as = a1
	goto K
}
func Fn4972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fr = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[78])))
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
	dY = Fn4926(m, l3, l1+l2<<2, b+64, b+80, bk, aO, dX+12262)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 12262
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d0
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, bl+97391, b+48)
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
	Fn4659(m, dV+12235, 368, dV+1823)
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
	eS = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[66])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[79])))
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
	g = Fn4655(m, I, aw, ax, cM)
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
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[80])))
	ay = Fn4655(m, e0, b+68, -2147483647, a5)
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
	Fn4659(m, dz+12235, O, dz+1823)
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
	eD = m.G17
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 12262
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 29282
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, aq+107279, b+16)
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
	eb = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[66])))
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
	w = Fn4655(m, G, am, an, bC)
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
	bH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 12262
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d4
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aQ+97391, b)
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
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bt, ee)
	a = m.M
	if ef == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bu = Fn4666(m, aU)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[83])))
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
		es = Fn4973(m, e, E)
		a = m.M
		j = es
		goto Z
	}
aQ:
	et = Fn4974(m, e, E)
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
	Fn4659(m, cC+12235, 372, cC+1823)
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
	eF = Fn4921(m, H, y)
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
	eL = m.G23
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
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cG, eV)
	a = m.M
	if eW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cH = Fn4666(m, a2)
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
	cR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[84])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[66])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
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
	p = Fn4655(m, J, aA, aB, c4)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[86])))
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
	Fn4659(m, du+12235, bc, du+1823)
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
	e7 = m.G20
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_GivenExceptionMatches(m, cY, e8)
	a = m.M
	if e9 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cZ = Fn4666(m, a6)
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
	fg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[66])))
	a9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[87])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[88])))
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
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, de, fj)
	a = m.M
	if fk == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	df = Fn4666(m, a9)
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
	dp = Fn4655(m, K, aC, aD, do)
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
func Fn5036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4670(m, l0)
	a = m.M
	bC = b
	goto B
a:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto c
	}
	Fn4949(m, 0)
	a = m.M
	eq = m.G1
	Fn4659(m, eq+53923, e, eq+1823)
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
	Fn4616(m, gg)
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
	fL = m.G13
	if dn == fL {
		goto ar
	}
	fM = m.G11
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
	bM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[89])))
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
	eF = m.G63
	bK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if Y == bK {
		aZ = v
		U = u
		goto g
	}
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.G35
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
	eK = Fn4694(m, Y, bK)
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
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	m.Env.PyErr_SetString(m, ez, ex+68829)
	a = m.M
	e = bE
	goto a
aA:
	bF = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[66])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[90])))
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
	eC = m.G20
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bH, eD)
	a = m.M
	if eE != 0 {
		goto aC
	}
	e = 1288
	goto a
L:
	bI = Fn4666(m, a7)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[83])))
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
	O = Fn4655(m, Z, bY, bZ, b0)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[91])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[92])))
	if cc < 1 {
		goto S
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if eX != 20 {
		goto S
	}
	cd = m.G1
	ce = cc + -1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92]))) = ce
	P = *(*int32)(unsafe.Add(a, uint32(cd+950452+ce<<2)+uint32(_consts[93])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[94])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	p = Fn4943(m, e1, e0+2566, e2, w, e3, e4, e5)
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
	Fn4676(m, p)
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
	fl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[66])))
	bg = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[99])))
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
	ae = Fn4965(m, fq, bh, bh)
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
	fg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[66])))
	bf = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[100])))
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
	e9 = Fn4679(m, p, e8, b+64, bd)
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
	Fn4659(m, cn+35879, aK, cn+1823)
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
	fa = m.G26
	if q == fa {
		goto X
	}
	fb = m.G14
	if q == fb {
		goto X
	}
	fc = m.G5
	if q != fc {
		goto aX
	}
X:
	fd = m.G26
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
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cz, fj)
	a = m.M
	if fk != 0 {
		goto aZ
	}
	e = 1291
	goto a
Z:
	cA = Fn4666(m, bf)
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
	fn = m.G20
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
	cE = Fn4666(m, bg)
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
	cM = Fn4655(m, af, cJ, cK, cL)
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
	ft = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[66])))
	bk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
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
	n = Fn4655(m, ai, c4, c5, c6)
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[102])))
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
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cY, fw)
	a = m.M
	if fx == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cZ = Fn4666(m, bk)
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
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+29139, b+48)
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
	gb = Fn4931(m)
	a = m.M
	if gb != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+56102, b+32)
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
	bv = f2 + 29282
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
	fW = m.G34
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, fV+107363, b)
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
	fP = m.G63
	dv = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ak == dv {
		aZ = f
		U = g
		goto g
	}
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.G35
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
	fU = Fn4694(m, ak, dv)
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
	aj = Fn5038(m, g)
	a = m.M
	if aj == D {
		i = S
		j = f
		k = g
		l = D
		goto b
	}
	di = Fn4994(m, l0, aj, b+76)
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
	dy = 29282
br:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx + dy
	fZ = m.G34
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dx+56102, b+16)
	a = m.M
bp:
	aF = d
	aG = 1296
	aH = f
	aI = g
	goto m
bq:
	dy = 107899
	goto br
bi:
	f4 = m.G1
	T = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if T == 0 {
		bv = f4 + 107899
		bw = 1
		aY = 0
		goto z
	}
	f5 = m.G1
	ap = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		bv = f5 + 29282
		bw = 2
		aY = T
		goto z
	}
	f6 = m.T0[aU].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	f7 = Fn4934(m, f6, 3)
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
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+160, ch+799680, int32(132))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 51676
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 8549
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+107279, b)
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
	Fn5882(m, bK+51652, 1731, bK+1538)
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
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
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
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[107])))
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
	cj = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+51676)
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
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[103])))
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
	dh = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G26
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G26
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
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[103])))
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
	eg = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G26
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G26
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
	bF = i + 7868
	goto v
w:
	bG = i + 107899
	goto x
a:
	ca = m.G1
	Fn5882(m, ca+51652, 2025, ca+1538)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5889(m, at)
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
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+160, ch+799680, int32(132))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71284
	ej = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ej
	if -1 < l2 {
		goto u
	}
	bF = i + 8549
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if -1 < l2 {
		goto w
	}
	bG = i + 29282
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, i+107279, b)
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
	Fn5882(m, bK+71260, 2061, bK+1538)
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
	eS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	at = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[105])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[109])))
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
	h = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[107])))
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
	cj = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, v, ci+71284)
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
	z = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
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
	dh = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a3 {
		goto aU
	}
	di = m.G26
	*(*int32)(unsafe.Add(a, uint32(di))) = a3 + 1
aU:
	dj = m.G26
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
	Y = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[108])))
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
	eg = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bC {
		goto bT
	}
	eh = m.G26
	*(*int32)(unsafe.Add(a, uint32(eh))) = bC + 1
bT:
	ei = m.G26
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
	bF = i + 7868
	goto v
w:
	bG = i + 107899
	goto x
a:
	ca = m.G1
	Fn5882(m, ca+71260, 2355, ca+1538)
	a = m.M
	cb = 0
	goto H
A:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto bU
	}
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, bN, eV)
	a = m.M
	if eW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bO = Fn5889(m, at)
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
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dD, b, bd, dE, ag, be, aC, bf, aD, bg, aE, dF, dG, aF, bh, aG int32
	var bi, ah, dH, dI, dJ, aH, dK, dL, bj, aI, aJ, bk, dM, bl, bm, aK int32
	var z, A, dN, dO, dP, dQ, bn, dR, bo, t, c, dS, bp, dT, dU, p int32
	var bq, dV, aL, dW, K, br, bs, dX, dY, dZ, bt, u, bu, bv, bw, bx int32
	var by, d0, ai, d1, aj, d2, d3, e, bz, d4, bA, d5, bB, d6, d7, B int32
	var d8, d9, bC, bD, bE, bF, bG, bH, bI, ea, eb, q, bJ, ec, aM, ed int32
	var L, bK, bL, ee, ef, eg, bM, v, bN, bO, bP, bQ, bR, bS, eh, ei int32
	var ej, bT, ek, bU, el, em, C, bV, bW, bX, en, eo, ep, aN, eq, bY int32
	var er, bZ, es, et, h, b0, b1, eu, ev, b2, b3, aO, b4, b5, b6, b7 int32
	var ew, ex, b8, ey, ez, eA, f, eB, N, eC, eD, aP, eE, eF, eG, b9 int32
	var k, eH, eI, eJ, eK, eL, aQ, ca, cb, cc, eM, O, cd, ce, eN, cf int32
	var eO, aR, eP, P, cg, ch, eQ, eR, eS, ci, eT, aS, eU, Q, cj, ck int32
	var eV, eW, eX, cl, l, eY, eZ, aT, aU, cm, cn, co, cp, D, cq, R int32
	var cr, cs, r, ct, cu, cv, cw, e0, cx, e1, cy, e2, e3, i, cz, cA int32
	var e4, e5, cB, g, cC, aV, cD, cE, cF, e6, e7, e8, e9, cG, cH, fa int32
	var fb, s, fc, cI, fd, cJ, fe, ff, S, cK, cL, aW, ak, cM, fg, aX int32
	var fh, T, cN, cO, fi, fj, fk, cP, n, fl, fm, aY, aZ, cQ, cR, cS int32
	var cT, E, U, cU, cV, cW, cX, cY, cZ, c0, c1, a0, a1, a2, c2, o int32
	var fn, c3, fo, c4, fp, fq, V, c5, c6, a3, c7, al, c8, a4, a5, a6 int32
	var c9, d, da, a7, db, am, W, an, ao, dc, dd, X, w, Y, Z, aa int32
	var ab, de, df, a8, a9, ba, bb, dg, dh, di, dj, dk, ap, ac, aq, ar int32
	var as, dl, dm, at, au, av, aw, dn, do, F, ad, G, dp, bc, H, I int32
	var J, dq, dr, x, y, ds, dt, j, ax, du, dv, ay, dw, dx, ae, az int32
	var fr, fs, ft, aA, dy, dz, aB, dA, dB, dC, af int32
	var fu int64
	_, _ = dJ, ft
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bd = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dE
	fu = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	if l3 == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
		goto w
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto x
	case 2:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 29282
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ah+107279, b)
	a = m.M
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	dC = m.G1
	Fn6255(m, dC+27211, 1688, dC+2714)
	a = m.M
	af = 0
h:
	m.G0 = b + 80
	return af
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto g
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 27520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 29282
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, az+107279, b+32)
	a = m.M
	goto f
an:
	ae = z + 2
	goto c
ao:
	ae = z + 3
	goto c
i:
	dR = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[112])))
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bp == 0 {
		goto ap
	}
	dT = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	p = dT
aq:
	if p != 0 {
		goto ar
	}
	d = 1689
a:
	da = m.G1
	Fn6255(m, da+27211, d, da+2714)
	a = m.M
	j = 0
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		af = j
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		af = j
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		af = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	af = j
	goto h
y:
	bj = (2 - l2) & 3
	if bj == 0 {
		aK = l2
		goto as
	}
	aI = l2
	aJ = b + 56 + l2<<2
	bk = bj
at:
	dM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dM == 0 {
		ae = aI
		goto c
	}
	bl = aI + 1
	bm = bk + -1
	if bm != 0 {
		aI = bl
		aJ = aJ + 4
		bk = bm
		goto at
	}
	aK = bl
as:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = aK
	A = b + 56 + aK<<2
au:
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if dN == 0 {
		ae = z
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dO != 0 {
		goto av
	}
	ae = z + 1
	goto c
ak:
	aH = 0
	dK = m.G1
	dL = Fn6687(m, l3, be, b+64, aH, b+56, l2, ag, dK+27520, aH)
	a = m.M
	if dL < aH {
		goto f
	}
	goto y
w:
	if l2 != 2 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto i
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = 0
	dF = m.G1
	dG = Fn6687(m, l3, be, b+64, aE, b+56, l2, ag, dF+27520, aE)
	a = m.M
	if dG < aE {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto y
al:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto x
av:
	dP = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dP == 0 {
		goto an
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dQ == 0 {
		goto ao
	}
	bn = z + 4
	if bn != 2 {
		z = bn
		A = A + 16
		goto au
	}
	goto i
ap:
	dU = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	p = dU
	goto aq
j:
	if y == 0 {
		j = x
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		j = x
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		j = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	j = x
	goto b
k:
	dq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dq {
		x = H
		y = J
		goto j
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dr
	if dr != 0 {
		x = H
		y = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = H
	y = J
	goto j
d:
	dp = m.G1
	Fn6255(m, dp+27211, ad, dp+2714)
	a = m.M
	bc = 0
	if F == bc {
		x = bc
		y = G
		goto j
	}
	H = bc
	I = F
	J = G
	goto k
z:
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		F = au
		ad = av
		G = aw
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		F = au
		ad = av
		G = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	F = au
	ad = av
	G = aw
	goto d
p:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if ap == 0 {
		F = aq
		ad = ar
		G = as
		goto d
	}
	at = ap
	au = aq
	av = ar
	aw = as
	goto z
B:
	ap = dg
	ac = dh
	aq = di
	ar = dk
	as = dj
	goto p
C:
	if a8 != 0 {
		goto aA
	}
	F = a9
	ad = bb
	G = ba
	goto d
e:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a8 = Y
	a9 = Z
	ba = aa
	bb = ab
	goto C
q:
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	X = 0
	if am == X {
		a8 = an
		a9 = X
		ba = X
		bb = ao
		goto C
	}
	w = am
	Y = an
	Z = X
	aa = X
	ab = ao
	goto e
F:
	db = 0
	am = db
	W = p
	an = db
	ao = 1689
	goto q
G:
	a7 = 0
	w = q
	Y = a7
	Z = a7
	aa = a7
	ab = 1691
	goto e
ar:
	bq = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[113])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[114])))
	dW = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aL, dW)
	a = m.M
	if K == 0 {
		goto aB
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		u = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	u = K
H:
	bu = m.Env.PyObject_IsInstance(m, p, u)
	a = m.M
	if bu != -1 {
		goto aC
	}
	am = u
	W = p
	an = 0
	ao = 1689
	goto q
aB:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aD
	}
	dX = m.G20
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bs, dY)
	a = m.M
	if dZ == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bt = Fn6258(m, aL)
	a = m.M
	if bt == 0 {
		goto F
	}
	u = bt
	goto H
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	d0 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[112])))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bu == 0 {
		goto aE
	}
	if aj == 0 {
		goto aF
	}
	d2 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	e = d2
aG:
	if e != 0 {
		goto aH
	}
	d = 1690
	goto a
aE:
	if aj == 0 {
		goto aI
	}
	ea = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	q = ea
aJ:
	if q != 0 {
		goto aK
	}
	d = 1691
	goto a
aF:
	d3 = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	e = d3
	goto aG
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aL:
	d4 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[115])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bB == 0 {
		goto aM
	}
	d6 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, bA)
	a = m.M
	B = d6
aN:
	if B != 0 {
		goto aO
	}
	am = 0
	W = e
	an = e
	ao = 1690
	goto q
aM:
	d7 = m.Env.PyObject_GetAttr(m, c, bA)
	a = m.M
	B = d7
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bC = m.Env.PyObject_VectorcallMethod(m, d9, b+64, int32(-2147483645), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if bC != 0 {
		j = bC
		goto b
	}
	d = 1690
	goto a
aI:
	eb = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	q = eb
	goto aJ
aK:
	bJ = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[113])))
	aM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	ed = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aM, ed)
	a = m.M
	if L == 0 {
		goto aP
	}
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bK {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bK + 1
	v = L
N:
	bN = m.Env.PyObject_IsInstance(m, q, v)
	a = m.M
	if bN != -1 {
		goto aQ
	}
	bO = 0
	w = q
	Y = v
	Z = bO
	aa = bO
	ab = 1691
	goto e
aP:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aR
	}
	ee = m.G20
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bL, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bM = Fn6258(m, aM)
	a = m.M
	if bM == 0 {
		goto G
	}
	v = bM
	goto N
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if bN != 0 {
		goto aS
	}
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[118])))
	if ei == 0 {
		goto Q
	}
	ej = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[119])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if bU == 0 {
		goto aT
	}
	el = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	C = el
aU:
	bV = 1692
	if C == 0 {
		d = bV
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	en = m.G5
	if C != en {
		goto Q
	}
	eo = m.G12
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aN = 0
	Fn6291(m, ep, aN, aN, aN)
	a = m.M
	d = bV
	goto a
aS:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ew = m.G9
	ex = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[120])))
	if b7 == ew {
		goto aV
	}
	ey = m.G10
	if b7 != ey {
		goto aW
	}
aV:
	ez = Fn6799(m, t, b8)
	a = m.M
	f = ez
aX:
	if f != 0 {
		goto aY
	}
	d = 1694
	goto a
Q:
	eq = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[119])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bZ == 0 {
		goto aZ
	}
	es = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	h = es
a0:
	b0 = 1693
	if h == 0 {
		d = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b1 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b2 = m.Env.PyObject_VectorcallMethod(m, ev, b+64, int32(-2147483646), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto r
	}
	aO = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		b5 = aO
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4
a2:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if b2 == 0 {
		d = b0
		goto a
	}
	j = b2
	goto b
aT:
	em = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	C = em
	goto aU
aZ:
	et = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	h = et
	goto a0
aW:
	eA = m.Env.PyObject_GetItem(m, t, b8)
	a = m.M
	f = eA
	goto aX
aY:
	eB = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[122])))
	eC = m.G5
	if N != eC {
		goto a3
	}
	eD = m.G5
	if f != eD {
		goto l
	}
	O = 0
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	eN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[113])))
	if O == 0 {
		goto a4
	}
	eO = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	eP = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aR, eP)
	a = m.M
	if P == 0 {
		goto a5
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		o = P
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
	o = P
T:
	fn = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[124])))
	fo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if c4 == 0 {
		goto a6
	}
	fp = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	V = fp
a7:
	if V != 0 {
		goto a8
	}
	a4 = o
	a5 = 0
	a6 = 1695
U:
	c9 = 0
	ap = c9
	ac = a4
	aq = a5
	ar = a6
	as = c9
	goto p
a9:
	eM = m.Env.PyUnicode_Equal(m, f, N)
	a = m.M
	O = base.B2i32(eM == 0)
	goto m
l:
	b9 = 1694
	k = m.Env.PyObject_RichCompare(m, f, N, int32(3))
	a = m.M
	if k != 0 {
		goto ba
	}
	a4 = f
	a5 = 0
	a6 = b9
	goto U
a3:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G25
	if aP == eE {
		goto l
	}
	eF = m.G27
	if aP != eF {
		goto bb
	}
	if f != N {
		goto l
	}
	O = 0
	goto m
bb:
	eG = m.G33
	if aP != eG {
		goto l
	}
	if f != N {
		goto a9
	}
	O = 0
	goto m
ba:
	eH = m.G26
	if k == eH {
		goto V
	}
	eI = m.G14
	if k == eI {
		goto V
	}
	eJ = m.G5
	if k != eJ {
		goto bc
	}
V:
	eK = m.G26
	aQ = base.B2i32(k == eK)
bd:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto W
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cc = 0
	if cc <= aQ {
		O = aQ
		goto m
	}
	a4 = f
	a5 = cc
	a6 = b9
	goto U
bc:
	eL = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aQ = eL
	goto bd
a4:
	eT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[125])))
	eU = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cf, aS, eU)
	a = m.M
	if Q == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cj {
		l = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj + 1
	l = Q
X:
	eY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eZ = m.G32
	if eY == eZ {
		goto bf
	}
	D = 0
	cq = b + 68
	R = l
	cr = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	cs = 0
	r = Fn6235(m, R, cq, cr, cs)
	a = m.M
	if D == cs {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto s
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if r != 0 {
		goto bh
	}
	d = 1696
	goto a
a5:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto Z
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, ch, eR)
	a = m.M
	if eS != 0 {
		goto bi
	}
	d = 1695
	goto a
Z:
	ci = Fn6258(m, aR)
	a = m.M
	if ci != 0 {
		o = ci
		goto T
	}
	d = 1695
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto aa
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, ck, eW)
	a = m.M
	if eX != 0 {
		goto bj
	}
	d = 1696
	goto a
aa:
	cl = Fn6258(m, aS)
	a = m.M
	if cl != 0 {
		l = cl
		goto X
	}
	d = 1696
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bf:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cm + 1
bk:
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + 1
bl:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	D = aU
	cq = b + 64
	R = aT
	cr = 2
	goto bg
bh:
	e0 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[126])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if cy == 0 {
		goto bm
	}
	e2 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, c, cx)
	a = m.M
	i = e2
bn:
	cz = 1697
	if i != 0 {
		goto bo
	}
	a1 = cz
	a2 = 0
ac:
	c2 = m.G1
	Fn6255(m, c2+27211, a1, c2+2714)
	a = m.M
	H = 0
	I = r
	J = a2
	goto k
bm:
	e3 = m.Env.PyObject_GetAttr(m, c, cx)
	a = m.M
	i = e3
	goto bn
bo:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cB = 0
	g = m.Env.PyObject_VectorcallMethod(m, e5, b+64, int32(-2147483646), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto t
	}
	aV = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		cE = aV
		goto bq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto t
	}
	cE = cD
bq:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if g == 0 {
		a1 = cz
		a2 = cB
		goto ac
	}
	e6 = m.G26
	if g == e6 {
		goto ad
	}
	e7 = m.G14
	if g == e7 {
		goto ad
	}
	e8 = m.G5
	if g != e8 {
		goto br
	}
ad:
	e9 = m.G26
	cH = base.B2i32(g == e9)
bs:
	if cH != 0 {
		goto bt
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[123])))
	s = Fn6228(m, fb)
	a = m.M
	if s != 0 {
		goto bu
	}
	a0 = 1699
ae:
	a1 = a0
	a2 = g
	goto ac
br:
	cG = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cG {
		cH = cG
		goto bs
	}
	a0 = 1698
	goto ae
bt:
	cM = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[113])))
	aX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[128])))
	fh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fg, aX, fh)
	a = m.M
	if T == 0 {
		goto bv
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		n = T
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cN + 1
	n = T
af:
	fl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fm = m.G32
	if fl == fm {
		goto bw
	}
	E = 0
	U = n
	cU = -2147483645
	cV = b + 64 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cW = 0
	cX = Fn6235(m, U, cV, cU, cW)
	a = m.M
	if E == cW {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	if cX == 0 {
		goto v
	}
	H = cX
	I = r
	J = g
	goto k
bu:
	fc = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[124])))
	fd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cJ == 0 {
		goto by
	}
	fe = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, s, cI)
	a = m.M
	S = fe
bz:
	if S != 0 {
		goto bA
	}
	w = s
	Y = 0
	Z = r
	aa = g
	ab = 1699
	goto e
by:
	ff = m.Env.PyObject_GetAttr(m, s, cI)
	a = m.M
	S = ff
	goto bz
bA:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		dg = 0
		dh = S
		di = r
		dj = g
		dk = 1699
		goto B
	}
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak == 0 {
		w = aW
		Y = S
		Z = r
		aa = g
		ab = 1699
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = S
	H = ak
	I = r
	J = g
	goto k
v:
	a0 = 1700
	goto ae
bv:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bB
	}
	fi = m.G20
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cO, fj)
	a = m.M
	if fk == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cP = Fn6258(m, aX)
	a = m.M
	if cP == 0 {
		goto v
	}
	n = cP
	goto af
bw:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cQ + 1
bC:
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	E = aZ
	U = aY
	cU = 4
	cV = b + 64
	goto bx
a6:
	fq = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	V = fq
	goto a7
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		c7 = 0
		at = V
		au = c7
		av = 1695
		aw = c7
		goto z
	}
	al = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if al == 0 {
		c8 = 0
		ap = V
		ac = a3
		aq = c8
		ar = 1695
		as = c8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = a3
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = V
	j = al
	goto b
aA:
	dg = 0
	dh = a8
	di = a9
	dj = ba
	dk = bb
	goto B
}
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, dp, b, aO, W, aP, al, aQ, am, aR, an, aS, dq, dr, ao, aT int32
	var ap, aU, aq, aV, X, ds, dt, du, dv, dw, aW, aX, ar, as, dx, at int32
	var au, A, B, dy, dz, dA, dB, aY, aZ, c, f, e, dC, av, dD, H int32
	var a0, a1, dE, dF, dG, a2, g, dH, a3, dI, a4, dJ, dK, x, Y, a5 int32
	var a6, a7, a8, a9, dL, ba, dM, bb, dN, dO, t, bc, aw, bd, dP, be int32
	var dQ, bf, dR, dS, y, u, bg, bh, bi, bj, dT, bk, dU, bl, dV, dW int32
	var v, ax, ay, dX, bm, dY, bn, dZ, d0, z, I, bo, bp, bq, br, d1 int32
	var d2, az, aA, bs, bt, bu, bv, C, bw, J, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, d3, d4, d5, bI, d6, aB, d7, K, bJ, bK, d8 int32
	var d9, ea, bL, eb, Z, bM, bN, bO, j, ec, bP, ed, bQ, ee, ef, k int32
	var bR, bS, eg, eh, aC, aD, bT, bU, bV, bW, bX, L, D, bY, h, bZ int32
	var b0, b1, b2, aE, ei, ej, ek, el, b3, b4, b5, b6, b7, em, aF, en int32
	var N, b8, b9, eo, ep, eq, ca, l, er, cb, es, cc, et, eu, n, aG int32
	var cd, ce, ev, ew, aH, aI, cf, cg, ch, ci, cj, O, E, ck, i, cl int32
	var cm, cn, co, ex, ey, ez, eA, cp, cq, cr, cs, ct, cu, eB, eC, P int32
	var cv, cw, eD, eE, aJ, aK, cx, cy, cz, cA, F, cB, Q, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, eF, eG, aL, aM, cL, cM, cN, cO, G, cP int32
	var R, cQ, eH, eI, cR, cS, cT, cU, cV, aa, ab, cW, cX, cY, cZ, c0 int32
	var o, p, q, r, w, c1, c2, c3, c4, c5, c6, c7, c8, S, T, c9 int32
	var da, ac, ad, d, db, s, ae, dc, dd, af, de, df, ag, dg, dh, U int32
	var ah, eJ, eK, eL, ai, di, dj, aj, dk, dl, ak, dm, dn, do, V int32
	var eM, eN int64
	_, _ = du, eL
	aN = 0
	dp = m.G0
	b = dp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aO = m.G1
	eM = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eN
	if l3 == aN {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto v
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 46521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 29282
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, X+107279, b)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	do = m.G1
	Fn8677(m, do+46502, 1021, do+1614)
	a = m.M
	V = 0
g:
	m.G0 = b + 96
	return V
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 46521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 29282
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, ah+107279, b+32)
	a = m.M
	goto e
ak:
	U = B + 2
	goto c
al:
	U = B + 3
	goto c
am:
	U = l2 + as
	goto c
h:
	aZ = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[132])))
	dD = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dC, av, dD)
	a = m.M
	if H == 0 {
		goto an
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		g = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	g = H
y:
	dH = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[133])))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if a4 == 0 {
		goto ao
	}
	dJ = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	x = dJ
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		goto aq
	}
	if 1073741823 < Y {
		goto z
	}
	a5 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a6 = m.Env.PyObject_IsInstance(m, f, x)
	a = m.M
	if a6 != -1 {
		goto ar
	}
	S = x
	T = 1032
A:
	c9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c9 {
		d = T
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = da
	if da != 0 {
		d = T
		goto a
	}
	ac = S
	ad = T
k:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
a:
	db = m.G1
	Fn8677(m, db+46502, d, db+1614)
	a = m.M
	s = 0
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		V = s
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		V = s
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		V = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	V = s
	goto g
B:
	aW = 3
	aX = l2 & aW
	if aX == aW {
		au = l2
		goto as
	}
	ar = b + 80 + l2<<2
	as = 0
at:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dx == 0 {
		goto am
	}
	at = as + 1
	if aX^at != 3 {
		ar = ar + 4
		as = at
		goto at
	}
	au = l2 + at
as:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + au<<2
	B = au
au:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if dy == 0 {
		U = B
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dz != 0 {
		goto av
	}
	U = B + 1
	goto c
ah:
	dv = m.G1
	dw = Fn8778(m, l3, aP, b+64, b+80, l2, W, dv+46521)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto B
v:
	if l2 != 3 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	goto h
w:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	dq = m.G1
	dr = Fn8778(m, l3, aP, b+64, b+80, l2, W, dq+46521)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto B
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto w
ai:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto x
av:
	dA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dA == 0 {
		goto ak
	}
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dB == 0 {
		goto al
	}
	aY = B + 4
	if aY != 3 {
		A = A + 16
		B = aY
		goto au
	}
	goto h
an:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto C
	}
	dE = m.G20
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, a1, dF)
	a = m.M
	if dG != 0 {
		goto aC
	}
	d = 1032
	goto a
C:
	a2 = Fn8673(m, av)
	a = m.M
	if a2 != 0 {
		g = a2
		goto y
	}
	d = 1032
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ao:
	dK = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	x = dK
	goto ap
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		d = r
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		d = r
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 == 0 {
		ac = o
		ad = r
		goto k
	}
	d = r
	goto a
E:
	o = cY
	p = 0
	q = cZ
	r = c0
	w = c
	goto b
p:
	ec = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[134])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bQ == 0 {
		goto aD
	}
	ee = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, j, bP)
	a = m.M
	k = ee
aE:
	if k != 0 {
		goto aF
	}
	aa = j
	ab = 1036
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		d = ab
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		ac = aa
		ad = ab
		goto k
	}
	d = ab
	goto a
aq:
	if Y <= 1073741823 {
		goto aH
	}
	d = 1032
	goto a
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if a6 == 0 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
aJ:
	dL = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[135])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bb == 0 {
		goto aK
	}
	dN = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	t = dN
aL:
	bc = 0
	aw = 1033
	if t != 0 {
		goto aM
	}
	bd = 0
	o = bc
	p = bd
	q = bd
	r = aw
	w = c
	goto b
aI:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d3 = m.G25
	if bH == d3 {
		goto aN
	}
	d4 = m.G25
	d5 = m.Env.PyType_IsSubtype(m, bH, d4)
	a = m.M
	if d5 == 0 {
		goto aO
	}
aN:
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[131])))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[136])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aB, d7)
	a = m.M
	if K == 0 {
		goto aP
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		j = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
	j = K
	goto p
aK:
	dO = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	t = dO
	goto aL
aM:
	dP = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[137])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bf == 0 {
		goto aQ
	}
	dR = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, be)
	a = m.M
	y = dR
aR:
	if y == 0 {
		cY = bc
		cZ = t
		c0 = aw
		goto E
	}
	u = Fn8794(m, t, y, 0)
	a = m.M
	if u != 0 {
		goto aS
	}
	o = 0
	p = y
	q = t
	r = aw
	w = c
	goto b
aQ:
	dS = m.Env.PyObject_GetAttr(m, f, be)
	a = m.M
	y = dS
	goto aR
aS:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	dT = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[138])))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bl == 0 {
		goto aT
	}
	dV = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, e, bk)
	a = m.M
	v = dV
aU:
	ax = 0
	ay = 1034
	if v == ax {
		cY = u
		cZ = ax
		c0 = ay
		goto E
	}
	dX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[139])))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bn == 0 {
		goto aV
	}
	dZ = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, f, bm)
	a = m.M
	z = dZ
aW:
	if z != 0 {
		goto aX
	}
	o = u
	p = v
	q = ax
	r = ay
	w = c
	goto b
aT:
	dW = m.Env.PyObject_GetAttr(m, e, bk)
	a = m.M
	v = dW
	goto aU
aV:
	d0 = m.Env.PyObject_GetAttr(m, f, bm)
	a = m.M
	z = d0
	goto aW
aX:
	I = Fn8794(m, v, z, 0)
	a = m.M
	if I == 0 {
		o = u
		p = v
		q = z
		r = ay
		w = c
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aY
	}
	C = 0
	bw = b + 68
	J = c
	bx = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	by = Fn8663(m, J, bw, bx)
	a = m.M
	if C == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if by != 0 {
		s = by
		goto d
	}
	d = 1033
	goto a
aY:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bs {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bs + 1
a0:
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bt {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bt + 1
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	C = aA
	bw = b + 64
	J = az
	bx = 3
	goto aZ
aO:
	eb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[140])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		s = Z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM + 1
	s = Z
	goto d
aP:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto O
	}
	d8 = m.G20
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea != 0 {
		goto a2
	}
	d = 1036
	goto a
O:
	bL = Fn8673(m, aB)
	a = m.M
	if bL != 0 {
		j = bL
		goto p
	}
	d = 1036
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aH:
	bN = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	bO = 1032
	if bN != 0 {
		d = bO
		goto a
	}
	ac = g
	ad = bO
	goto k
aD:
	ef = m.Env.PyObject_GetAttr(m, j, bP)
	a = m.M
	k = ef
	goto aE
aF:
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	eg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eh = m.G32
	if eg == eh {
		goto a3
	}
	bX = b + 68
	L = k
	D = 0
	bY = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	h = Fn8663(m, L, bX, bY)
	a = m.M
	if D == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		goto r
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b0
	if b0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	aE = 1036
	if h == 0 {
		d = aE
		goto a
	}
	ei = m.G26
	if h == ei {
		goto R
	}
	ej = m.G14
	if h == ej {
		goto R
	}
	ek = m.G5
	if h != ek {
		goto a5
	}
R:
	el = m.G26
	b4 = base.B2i32(h == el)
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if b4 != 0 {
		goto T
	}
	b7 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[131])))
	aF = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[136])))
	en = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, em, aF, en)
	a = m.M
	if N == 0 {
		goto a7
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		l = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b8 + 1
	l = N
U:
	er = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[141])))
	es = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cc == 0 {
		goto a8
	}
	et = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, l, cb)
	a = m.M
	n = et
a9:
	if n != 0 {
		goto ba
	}
	aG = 0
	o = aG
	p = aG
	q = aG
	r = 1036
	w = l
	goto b
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bT + 1
bb:
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bU + 1
bc:
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bX = b + 64
	L = aC
	D = aD
	bY = 2
	goto a4
a5:
	b3 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= b3 {
		b4 = b3
		goto a6
	}
	S = h
	T = 1036
	goto A
T:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cK + 1
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G32
	if eF == eG {
		goto be
	}
	G = 0
	cP = b + 68
	R = c
	cQ = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	cR = Fn8663(m, R, cP, cQ)
	a = m.M
	if G == 0 {
		goto s
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto s
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto W
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if cR != 0 {
		s = cR
		goto d
	}
	d = 1037
	goto a
a7:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto bg
	}
	eo = m.G20
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b9, ep)
	a = m.M
	if eq == 0 {
		d = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	ca = Fn8673(m, aF)
	a = m.M
	if ca == 0 {
		d = aE
		goto a
	}
	l = ca
	goto U
a8:
	eu = m.Env.PyObject_GetAttr(m, l, cb)
	a = m.M
	n = eu
	goto a9
ba:
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto X
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	ev = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ew = m.G32
	if ev == ew {
		goto bh
	}
	cj = b + 68
	O = n
	E = 0
	ck = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	i = Fn8663(m, O, cj, ck)
	a = m.M
	if E == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cn {
		goto Y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	if co != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if i != 0 {
		goto bj
	}
	d = 1036
	goto a
bh:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cf {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cf + 1
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	cj = b + 64
	O = aH
	E = aI
	ck = 2
	goto bi
bj:
	ex = m.G26
	if i == ex {
		goto aa
	}
	ey = m.G14
	if i == ey {
		goto aa
	}
	ez = m.G5
	if i != ez {
		goto bm
	}
aa:
	eA = m.G26
	cq = base.B2i32(i == eA)
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto ab
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if cq != 0 {
		goto T
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ct + 1
bo:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cu + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	P = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if P != 0 {
		goto bq
	}
	aa = c
	ab = 1039
	goto aG
bm:
	cp = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= cp {
		cq = cp
		goto bn
	}
	S = i
	T = 1036
	goto A
bq:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G32
	if eD == eE {
		goto br
	}
	F = 0
	cB = b + 68
	Q = c
	cC = -2147483646
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cD = Fn8663(m, Q, cB, cC)
	a = m.M
	if F == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ae:
	if cD != 0 {
		s = cD
		goto d
	}
	d = 1039
	goto a
br:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cx + 1
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cy + 1
bu:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	F = aK
	cB = b + 64
	Q = aJ
	cC = 3
	goto bs
be:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cL {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cL + 1
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cM + 1
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ag
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	G = aM
	cP = b + 64
	R = aL
	cQ = 3
	goto bf
}
func Fn12546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	fn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 107899
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, O+107279, b)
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
	Fn12438(m, bn+85374, 296, bn+2383)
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
	Fn12438(m, c1+85374, d, c1+2383)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[149])))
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
	dM = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < a5 {
		goto aj
	}
	dN = m.G26
	*(*int32)(unsafe.Add(a, uint32(dN))) = a5 + 1
aj:
	dO = m.G26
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
	dS = m.G26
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
	dl = Fn12516(m, l3, l1+l2<<2, b+64, b+112, l2, ah, dk+87756)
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
	du = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < aQ {
		goto au
	}
	dv = m.G26
	*(*int32)(unsafe.Add(a, uint32(dv))) = aQ + 1
au:
	aR = m.G26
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 107899
	dB = m.G16
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, G+107279, b+32)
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
	d0 = m.G26
	if g == d0 {
		goto B
	}
	d1 = m.G14
	if g == d1 {
		goto B
	}
	d2 = m.G5
	if g != d2 {
		goto aC
	}
B:
	d3 = m.G26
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
	bv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[150])))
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
	as = m.G25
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
	d8 = m.G26
	if h == d8 {
		goto F
	}
	d9 = m.G14
	if h == d9 {
		goto F
	}
	ea = m.G5
	if h != ea {
		goto aJ
	}
F:
	eb = m.G26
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
	bF = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[151])))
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
	au = m.G27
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
	eg = m.G26
	if e == eg {
		goto J
	}
	eh = m.G14
	if e == eh {
		goto J
	}
	ei = m.G5
	if e != ei {
		goto aP
	}
J:
	ej = m.G26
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
	bV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[152])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[153])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[154])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[155])))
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
	em = m.G20
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, bP, en)
	a = m.M
	if eo != 0 {
		goto aZ
	}
	d = 342
	goto a
M:
	bQ = Fn12460(m, aw)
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[156])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[157])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[158])))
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
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[153])))
	ax = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[159])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[160])))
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
	eL = m.G20
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cb, eM)
	a = m.M
	if eN != 0 {
		goto bd
	}
	d = 346
	goto a
Q:
	cc = Fn12460(m, ax)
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
	eS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[153])))
	ay = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[161])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[162])))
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
	eU = m.G20
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, ck, eV)
	a = m.M
	if eW != 0 {
		goto bi
	}
	d = 347
	goto a
T:
	cl = Fn12460(m, ay)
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
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[163])))
	u = Fn12442(m, e2)
	a = m.M
	if u == 0 {
		d = 348
		goto a
	}
	e3 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[164])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[165])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[166])))
	s = Fn12442(m, fc)
	a = m.M
	if s == 0 {
		d = 350
		goto a
	}
	fd = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[167])))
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
	w = Fn12450(m, E, cJ, cK)
	a = m.M
	Fn12425(m, aB)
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
	cN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[168])))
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
