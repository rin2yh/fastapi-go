//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p55"
	"unsafe"
)

func Fn1127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, h3, b, h4, bM, bN, cS, bO, h5, h6, S, a4, h7, h8, h9, a5 int32
	var cT, j, aw, cU, cV, ia, bP, ib, ax, cW, a6, ic, id, ie, cX, cY int32
	var cZ, ig, ih, ii, c0, bQ, c1, L, ij, ik, a7, bR, c2, c3, c4, c5 int32
	var aa, ay, c6, c7, c8, c, c9, da, db, dc, dd, bS, de, az, N, il int32
	var bT, T, im, df, bU, dg, bV, dh, in, U, q, r, di, dj, io, bW int32
	var ip, aA, dk, dl, iq, ir, is, dm, z, it, iu, a8, bX, dn, do, dp int32
	var dq, aB, dr, ds, dt, iv, a9, du, dv, dw, dx, dy, f, dz, iw, ix int32
	var dA, dB, bY, dC, iy, dD, ba, dE, dF, aC, iz, iA, iB, iC, bZ, dG int32
	var dH, dI, iD, iE, iF, bb, dJ, aD, dK, b0, b1, dL, dM, s, dN, dO int32
	var b2, iG, b3, A, aE, dP, dQ, dR, iH, dS, dT, iI, iJ, iK, bc, iL int32
	var iM, bd, b4, dU, dV, dW, dX, d, e, dY, dZ, iN, iO, d0, be, d1 int32
	var iP, iQ, iR, bf, d2, d3, iS, d4, d5, ab, ac, ad, ae, d6, d7, iT int32
	var iU, iV, iW, d8, d9, ea, iX, eb, iY, ec, iZ, i0, u, b5, ed, i1 int32
	var b6, i2, aF, ee, ef, i3, i4, i5, eg, B, i6, eh, i7, ei, i8, i9 int32
	var v, ej, ek, ja, af, el, jb, jc, O, em, en, eo, ep, jd, je, eq int32
	var jf, jg, jh, ji, jj, jk, bg, b7, er, es, et, eu, ev, ag, ew, aG int32
	var w, ex, ey, ez, eA, eB, eC, eD, jl, jm, eE, bh, eF, jn, eG, jo int32
	var jp, jq, eH, bi, eI, eJ, b8, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, bj, bk, ah, ai, aj, eV, C, D, b9, aH, bl, eW, eX, eY int32
	var eZ, e0, P, ca, e1, ak, e2, al, e3, E, g, e4, jr, cb, js, aI int32
	var e5, e6, jt, ju, jv, e7, F, jw, e8, jx, e9, jy, jz, h, fa, fb int32
	var jA, jB, jC, jD, fc, jE, fd, cc, fe, cd, ce, ff, fg, cf, fh, jF int32
	var aJ, fi, cg, ch, fj, jG, fk, ci, am, jH, jI, jJ, bm, cj, fl, ck int32
	var fm, jK, fn, cl, fo, jL, fp, aK, cm, jM, bn, fq, fr, jN, jO, bo int32
	var fs, ft, fu, fv, fw, fx, aL, fy, G, fz, fA, jP, cn, jQ, aM, fB int32
	var fC, jR, jS, jT, fD, H, jU, jV, co, cp, fE, fF, fG, fH, an, aN int32
	var fI, fJ, V, fK, fL, fM, fN, bp, fO, fP, fQ, jW, cq, jX, aO, fR int32
	var fS, jY, jZ, j0, fT, I, j1, j2, cr, cs, fU, fV, fW, fX, ao, aP int32
	var fY, fZ, Q, f0, f1, f2, f3, aQ, f4, f5, j3, f6, j4, f7, j5, j6 int32
	var i, ct, f8, j7, cu, j8, aR, f9, ga, j9, ka, kb, gb, J, kc, gc int32
	var kd, gd, ke, kf, t, bq, ge, gf, kg, ap, gg, kh, ki, cv, R, gh int32
	var gi, gj, kj, kk, gk, kl, km, kn, ko, kp, kq, cw, cx, gl, gm, gn int32
	var gp, aS, aq, gq, gr, x, gs, gt, gu, gv, gw, gx, gy, kr, ks, gz int32
	var br, gA, kt, gB, ku, kv, kw, gC, bs, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, bt, gM, gN, gO, bu, gP, gQ, gR, bv, gS, gT, gU, bw, gV int32
	var gW, gX, gY, gZ, g0, g1, cy, cz, cA, aT, aU, aV, aW, aX, cB, cC int32
	var g2, cD, ar, cE, cF, cG, as, at, au, aY, bx, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, K, cH, kx, hc, hd, cI, he, aZ, hf, cJ, hg, hh int32
	var a0, a1, hi, hj, hk, by, hl, hm, hn, ho, hp, hq, av, bz, bA, ky int32
	var kz, bB, hr, hs, ht, hu, hv, hw, bC, k, l, n, o, p, hx, bD int32
	var hy, hz, hA, hB, hC, hD, cK, a2, bE, cL, hE, bF, hF, hG, bG, hH int32
	var hI, hJ, hK, bH, hL, hM, hN, kA, hO, hP, hQ, y, W, X, hR, hS int32
	var cM, hT, cN, hU, hV, hW, cO, cP, cQ, bI, bJ, bK, hX, hY, Y, Z int32
	var hZ, h0, bL, h1, h2, a3 int32
	var kB int64
	_, _, _, _, _, _, _, _, _ = h9, ie, iC, iF, iK, ji, jO, ko, kz
	cR = 0
	h3 = m.G0
	b = h3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cR
	h4 = m.G1
	kB = *(*int64)(unsafe.Add(a, uint32(h4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kB
	if l3 == cR {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto b
	}
	if bM == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6 + 76977
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6 + 107542
	ic = m.G16
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a6+106922, b+80)
	a = m.M
b:
	c1 = m.G1
	Fn780(m, c1+76950, 2178, c1+2244)
	a = m.M
	a3 = 0
h:
	m.G0 = b + 176
	return a3
i:
	if Y == 0 {
		goto p
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto p
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bL == 0 {
		a3 = Z
		goto h
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h1 {
		a3 = Z
		goto h
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h2
	if h2 != 0 {
		a3 = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	a3 = Z
	goto h
al:
	hX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hX {
		Y = bI
		Z = bJ
		goto i
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hY
	if hY != 0 {
		Y = bI
		Z = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	Y = bI
	Z = bJ
	goto i
am:
	if cQ == 0 {
		Y = cO
		Z = cP
		goto i
	}
	bI = cO
	bJ = cP
	bK = cQ
	goto al
an:
	if 1073741823 < cM {
		goto ao
	}
	hW = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hW
	if hW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ao:
	cO = hU
	cP = hT
	cQ = hV
	goto am
c:
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if hR <= 1073741823 {
		goto bu
	}
	bI = W
	bJ = y
	bK = X
	goto al
ap:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = hO
	W = hP
	X = hQ
	goto c
aq:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto q
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto q
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto r
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	if a2 == 0 {
		goto s
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hJ {
		goto s
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hK
	if hK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bH == 0 {
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto t
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	hN = m.G1
	Fn780(m, hN+76950, hE, hN+2244)
	a = m.M
	if bE != 0 {
		goto bv
	}
	cO = cK
	cP = 0
	cQ = cL
	goto am
bw:
	az = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bT = il
bx:
	T = *(*int32)(unsafe.Add(a, uint32(bT)))
	if T == 0 {
		goto by
	}
	im = m.G5
	if T != im {
		goto bz
	}
by:
	df = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if df != 0 {
		bT = df
		goto bx
	}
	bU = 0
	U = bU
	q = bU
	r = bU
bA:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	bW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	ip = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, io, bW, ip)
	a = m.M
	if aA == di {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		z = aA
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dk + 1
	z = aA
ar:
	it = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iu = m.G32
	if it == iu {
		goto bC
	}
	aB = z
	dr = 0
	ds = az
	dt = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	iv = Fn772(m, aB, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iv
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a9 == 0 {
		goto u
	}
	du = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < du {
		goto u
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dv
	if dv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	f = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if f == 0 {
		eU = dw
		goto at
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iw = m.G13
	if dz == iw {
		goto bE
	}
	ix = m.G11
	if dz != ix {
		goto bF
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dA != 2 {
		aC = dA
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dC {
		dD = dB
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dC + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = iy
bG:
	ba = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	b0 = ba
	b1 = bY
av:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto aw
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = b0
	e = b1
v:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iO = m.G11
	if iN != iO {
		goto bI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d0 <= be {
		goto ay
	}
	if be <= d0>>1 {
		goto ay
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be + 1
	iP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+be<<2))) = e
j:
	iT = m.G26
	if d == iT {
		goto az
	}
	iU = m.G14
	if d == iU {
		goto az
	}
	iV = m.G5
	if d != iV {
		goto bK
	}
az:
	iW = m.G26
	ea = base.B2i32(d == iW)
bL:
	if ea == 0 {
		goto aA
	}
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[3])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if ec == 0 {
		goto bM
	}
	iZ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	u = iZ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	b5 = 0
	if u != 0 {
		goto bO
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
a:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = U
	if bD == 0 {
		goto w
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hy {
		goto w
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hz
	if hz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	hA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hA {
		goto x
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hB
	if hB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	hC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hC {
		goto y
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hD
	if hD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cK = n
	a2 = k
	bE = l
	cL = o
	hE = p
	goto aq
z:
	de = 0
	cK = j
	a2 = bS
	bE = de
	cL = de
	hE = 2181
	goto aq
aB:
	ij = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ik = m.G32
	if ij == ik {
		goto bP
	}
	aa = 0
	ay = L
	c6 = b + 172
	c7 = -2147483648
bQ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aa
	c = Fn772(m, ay, c6, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if aa == c8 {
		goto A
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	db = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < db {
		goto aC
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dc
	if dc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	if c != 0 {
		goto bw
	}
	bS = dd
	goto z
bR:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aD
	}
	ig = m.G20
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, cZ, ih)
	a = m.M
	if ii != 0 {
		goto bS
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	bS = c0
	goto z
bT:
	if S == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cX {
		goto b
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cY
	if cY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
B:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aw
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cU {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cU + 1
bU:
	cV = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	bP = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	ib = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bP, ib)
	a = m.M
	if ax == 0 {
		goto bR
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	L = ax
	goto aB
aj:
	if l2 != 1 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cT {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cT + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	j = a5
	goto B
ak:
	bO = 0
	h5 = m.G1
	h6 = Fn927(m, l3, l1+l2<<2, b+168, bO, b+140, l2, bM, h5+76977, bO)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h6 < bO {
		goto bT
	}
	if l2 != 0 {
		j = S
		goto B
	}
	if S != 0 {
		j = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4 + 76977
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4 + 107542
	h7 = m.G16
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, a4+106922, b+112)
	a = m.M
	goto b
bs:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cS + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	goto ak
aD:
	bQ = Fn783(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ != 0 {
		L = bQ
		goto aB
	}
	bS = 0
	goto z
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bP:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
bY:
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aE:
	aa = bR
	ay = a7
	c6 = b + 168
	c7 = 1
	goto bQ
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
b0:
	bV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dh {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dh + 1
b1:
	in = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = T
	q = bV
	r = in
	goto bA
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bl == 0 {
		goto C
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eY
	if aH == eY {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
D:
	P = *(*int32)(unsafe.Add(a, uint32(N)+88))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	if P != 0 {
		goto b2
	}
	e1 = 0
	E = e1
	g = e1
E:
	e4 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	cb = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[5])))
	js = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jr, cb, js)
	a = m.M
	if aI == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e5 {
		F = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5 + 1
	F = aI
aG:
	jw = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[6])))
	jx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if e9 == 0 {
		goto b4
	}
	jy = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, F, e8)
	a = m.M
	h = jy
b5:
	if h != 0 {
		goto b6
	}
	k = F
	l = c
	n = C
	o = D
	p = 2185
	goto a
d:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eV
	C = ah
	D = ai
	b9 = aj
	aH = eV
	goto aF
aH:
	ah = j
	ai = 0
	aj = 2183
	goto d
bB:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto b7
	}
	iq = m.G20
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_GivenExceptionMatches(m, dl, ir)
	a = m.M
	if is == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dm = Fn783(m, bW)
	a = m.M
	if dm == 0 {
		goto aH
	}
	z = dm
	goto ar
bC:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dn {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dn + 1
b8:
	do = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < do {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = do + 1
b9:
	dp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	aB = bX
	dr = a8
	ds = b + 168
	dt = 2
	goto bD
k:
	C = j
	D = 0
	b9 = bj
	aH = bk
	goto aF
at:
	bj = 2183
	bk = eU
	goto k
l:
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d6 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d7
	if d7 != 0 {
		ah = ac
		ai = ad
		aj = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ah = ac
	ai = ad
	aj = ae
	goto d
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto aJ
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	iG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	A = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if A == b2 {
		dP = b2
		goto cb
	}
	aE = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	if aE != 0 {
		goto cc
	}
	dP = 1
cb:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto aK
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	iH = Fn1035(m)
	a = m.M
	if iH != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	dS = m.G1
	if A != 0 {
		goto ce
	}
	dT = 29282
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	iI = m.G34
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, dS+55781, b+64)
	a = m.M
cd:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	if A == bc {
		eU = bc
		goto at
	}
	bd = bc
cg:
	b4 = 2183
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dU {
		bj = b4
		bk = bd
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dV
	if dV != 0 {
		bj = b4
		bk = bd
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bj = b4
	bk = bd
	goto k
aL:
	ab = f
	ac = j
	ad = 0
	ae = 2183
	goto l
bF:
	s = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if s != 0 {
		goto ca
	}
	goto aL
ch:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ + 1
ci:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		b0 = aD
		b1 = bb
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	b0 = aD
	b1 = bb
	goto av
au:
	if aC < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	iz = m.G1
	iA = m.G34
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+107006, b+32)
	a = m.M
	goto aL
bE:
	dF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dF == 2 {
		goto ch
	}
	aC = dF
	goto au
cj:
	bZ = 0
	dG = 2183
	if !(bZ <= aC) {
		ab = f
		ac = j
		ad = bZ
		ae = dG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	dH = m.G1
	if aC == 1 {
		goto ck
	}
	dI = 29282
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH + dI
	iD = m.G34
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, dH+55781, b+48)
	a = m.M
	ab = f
	ac = j
	ad = bZ
	ae = dG
	goto l
ck:
	dI = 107542
	goto cl
cm:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		d = aE
		e = A
		goto v
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		d = aE
		e = A
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aE
	e = A
	goto v
cc:
	iL = m.T0[b3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	iM = Fn1038(m, iL, 2)
	a = m.M
	if -1 < iM {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bd = s
	goto cg
ce:
	dT = 107542
	goto cf
ay:
	iS = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= iS {
		goto j
	}
	d4 = 2184
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		ah = d
		ai = e
		aj = d4
		goto d
	}
	ab = d5
	ac = d
	ad = e
	ae = d4
	goto l
bI:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, iR, b+168, int32(-2147483646), int32(0))
	a = m.M
	if bf == 0 {
		ah = d
		ai = e
		aj = 2184
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d2 {
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d3
	if d3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto j
bK:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bL
	}
	k = d8
	l = c
	n = d
	o = e
	p = 2192
	goto a
aA:
	if q == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if U == 0 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto G
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if r == 0 {
		y = c
		W = d
		X = e
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		y = c
		W = d
		X = e
		goto c
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		y = c
		W = d
		X = e
		goto c
	}
	hO = c
	hP = d
	hQ = e
	goto ap
bM:
	i0 = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	u = i0
	goto bN
bO:
	ed = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[5])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b6, i2)
	a = m.M
	if aF == 0 {
		goto cn
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		B = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee + 1
	B = aF
aM:
	i6 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[8])))
	i7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ei == 0 {
		goto co
	}
	i8 = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, B, eh)
	a = m.M
	v = i8
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	if v != 0 {
		goto cq
	}
	k = B
	l = c
	n = d
	o = e
	p = 2193
	goto a
cn:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aN
	}
	i3 = m.G20
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ef, i4)
	a = m.M
	if i5 != 0 {
		goto cr
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
aN:
	eg = Fn783(m, b6)
	a = m.M
	if eg != 0 {
		B = eg
		goto aM
	}
	k = b5
	l = c
	n = d
	o = e
	p = 2193
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
co:
	i9 = m.Env.PyObject_GetAttr(m, B, eh)
	a = m.M
	v = i9
	goto cp
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto aO
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	ja = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[9])))
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	O = m.Env.PyObject_VectorcallMethod(m, jc, b+168, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto aP
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	eo = 2194
	if O == 0 {
		k = 0
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jd = m.G33
	if ep == jd {
		goto ct
	}
	je = m.G5
	if O != je {
		eq = m.G1
		jf = *(*int32)(unsafe.Add(a, uint32(ep)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf
		jg = m.G16
		jh = *(*int32)(unsafe.Add(a, uint32(jg)))
		ji = m.Env.PyErr_Format(m, jh, eq+29047, b+16)
		a = m.M
		k = O
		l = c
		n = d
		o = e
		p = eo
		goto a
	}
ct:
	jj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jk = m.G32
	if jj == jk {
		goto cu
	}
	ev = -2147483647
	ag = 0
	ew = az
	aG = v
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	w = Fn772(m, aG, ew, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	if ag == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	ez = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ez {
		goto aQ
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eA
	if eA != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto aR
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eD
	if w != 0 {
		goto cw
	}
	k = eD
	l = c
	n = d
	o = e
	p = 2193
	goto a
cu:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < er {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = er + 1
cx:
	es = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < es {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = es + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	et = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	ev = 2
	ag = b7
	ew = b + 168
	aG = bg
	goto cv
cw:
	jl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jm = m.G11
	if jl != jm {
		goto cz
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eE <= bh {
		goto aT
	}
	if bh <= eE>>1 {
		goto aT
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh + 1
	jn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(jn+bh<<2))) = w
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eK {
		goto aU
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eL
	if eL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eM {
		goto aV
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eN
	if eN != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aA
cz:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	eH = 0
	bi = m.Env.PyObject_VectorcallMethod(m, jq, b+168, int32(-2147483646), eH)
	a = m.M
	if bi != 0 {
		goto cB
	}
	k = eH
	l = c
	n = d
	o = e
	p = 2193
	goto a
aT:
	eG = 0
	jo = m.Env.PyList_Append(m, u, w)
	a = m.M
	if eG <= jo {
		goto m
	}
	k = eG
	l = c
	n = d
	o = e
	p = 2193
	goto a
cB:
	eI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto m
b2:
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2 + 1
cC:
	al = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	if al == 0 {
		E = 0
		g = ak
		goto E
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e3 {
		E = al
		g = ak
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e3 + 1
	E = al
	g = ak
	goto E
aW:
	k = 0
	l = c
	n = C
	o = D
	p = 2185
	goto a
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cD
	}
	jt = m.G20
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, e6, ju)
	a = m.M
	if jv == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	e7 = Fn783(m, cb)
	a = m.M
	if e7 == 0 {
		goto aW
	}
	F = e7
	goto aG
b4:
	jz = m.Env.PyObject_GetAttr(m, F, e8)
	a = m.M
	h = jz
	goto b5
b6:
	fa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fa {
		goto aX
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fb
	if fb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	if g == h {
		bn = 1
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if -1 < jB {
		goto J
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if jC&64 == 0 {
		goto J
	}
	jD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < fc {
		goto aY
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if jE&64 == 0 {
		goto aY
	}
	fd = 1
	if g == h {
		aJ = fd
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cc == 0 {
		goto cE
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if 1 <= fe {
		goto cF
	}
	fi = 0
cG:
	bn = fi
I:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aZ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aZ:
	if P == 0 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if jN == E {
		goto a0
	}
	jO = m.Env.PyException_SetTraceback(m, P, E)
	a = m.M
a0:
	bo = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = P
	if bo == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
K:
	if g == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if E == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
M:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	if bn == aL {
		k = aL
		l = c
		n = C
		o = D
		p = b9
		goto a
	}
	fy = m.G1
	Fn780(m, fy+76950, b9, fy+2244)
	a = m.M
	Fn941(m, N, b+156, b+164, b+160)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fz {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fz + 1
cH:
	fA = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[11])))
	jQ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jP, cn, jQ)
	a = m.M
	if aM == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		H = aM
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fB + 1
	H = aM
a1:
	jU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jV = m.G32
	if jU == jV {
		goto cJ
	}
	an = 0
	aN = H
	fI = -2147483647
	fJ = az
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	V = Fn772(m, aN, fJ, fI)
	a = m.M
	if an == 0 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fK {
		goto N
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fL
	if fL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	fM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fM {
		goto a2
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fN
	if fN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	bp = 0
	if V == bp {
		g2 = bp
		goto a3
	}
	if D == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	fQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[12])))
	jX = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jW, cq, jX)
	a = m.M
	if aO == 0 {
		goto cL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fR {
		I = aO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fR + 1
	I = aO
a4:
	j1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cM
	}
	ao = 0
	aP = I
	fY = -2147483647
	fZ = az
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	Q = Fn772(m, aP, fZ, fY)
	a = m.M
	if ao == 0 {
		goto P
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < f0 {
		goto P
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = f1
	if f1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	aQ = 0
	if Q == aQ {
		cB = aQ
		goto Q
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto a6
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	j3 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[3])))
	j4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j4)+72))
	if f7 == 0 {
		goto cO
	}
	j5 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, Q, f6)
	a = m.M
	i = j5
cP:
	if i != 0 {
		goto cQ
	}
	ct = 0
	aT = ct
	aU = 2188
	aV = aQ
	aW = ct
	aX = ct
n:
	ar = aT
	cE = Q
	cF = V
	cG = aU
	as = aV
	at = aW
	au = aX
a7:
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	if ar == bx {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	if as == 0 {
		goto S
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g5 {
		goto S
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	if at == 0 {
		goto T
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g7 {
		goto T
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g8
	if g8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	if au == 0 {
		goto U
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g9 {
		goto U
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ha
	if ha != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	hb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	K = *(*int32)(unsafe.Add(a, uint32(hb)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(hb))) = cH
	if K == cH {
		goto cR
	}
	kx = m.G5
	if K != kx {
		goto cS
	}
cR:
	if K == 0 {
		goto V
	}
	hc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hc {
		goto V
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hd
	if hd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	hg = 0
	hh = cH
	a0 = hg
	a1 = hg
cT:
	Fn941(m, aY, b+152, b+148, b+144)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto a8
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hj
	if hj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a8:
	hk = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hh
	if by == 0 {
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto W
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	if a1 == 0 {
		goto X
	}
	hn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hn {
		goto X
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ho
	if ho != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	if a0 == 0 {
		goto Y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hp {
		goto Y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hq
	if hq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == 0 {
		goto a9
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if ky == av {
		goto a9
	}
	kz = m.Env.PyException_SetTraceback(m, bA, av)
	a = m.M
a9:
	bB = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = bA
	if bB == 0 {
		goto Z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hr {
		goto Z
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs
	if hs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
Z:
	if bz == 0 {
		goto aa
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ht {
		goto aa
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hu
	if hu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aa:
	if av == 0 {
		goto ab
	}
	hv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hv {
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hw
	if hw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	k = bC
	l = cE
	n = C
	o = cF
	p = cG
	goto a
J:
	jM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bn = jM
	goto I
aY:
	if fc&67108864 == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= cg {
		goto cU
	}
	cm = 0
ba:
	bn = cm
	goto I
e:
	fi = aJ
	goto cG
cE:
	cf = g
cV:
	if cf == 0 {
		goto cW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if fh != h {
		cf = fh
		goto cV
	}
	aJ = fd
	goto e
cF:
	cd = cc + 16
	ce = fe + -1
cX:
	ff = *(*int32)(unsafe.Add(a, uint32(cd)))
	fg = base.B2i32(ff == h)
	if ff == h {
		aJ = fg
		goto e
	}
	if ce != 0 {
		cd = cd + 4
		ce = ce + -1
		goto cX
	}
	aJ = fg
	goto e
cW:
	jF = m.G23
	aJ = base.B2i32(h == jF)
	goto e
cU:
	ch = h + 16
	fj = cg
cY:
	jG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if g == jG {
		goto cZ
	}
	fk = fj + -1
	if fk != 0 {
		ch = ch + 4
		fj = fk
		goto cY
	}
	ci = 0
c0:
	am = *(*int32)(unsafe.Add(a, uint32(h+16+ci<<2)))
	jH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if -1 < jI {
		goto f
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jJ&64 == 0 {
		goto f
	}
	bm = 1
	if g == am {
		aK = bm
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cj == 0 {
		goto c1
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if fl < 1 {
		goto f
	}
	ck = cj + 16
	fm = fl
c2:
	jK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jK == am {
		aK = bm
		goto g
	}
	fn = fm + -1
	if fn == 0 {
		goto f
	}
	ck = ck + 4
	fm = fn
	goto c2
cZ:
	cm = 1
	goto ba
g:
	cm = aK
	goto ba
c3:
	aK = 0
	goto g
f:
	fp = ci + 1
	if fp != cg {
		ci = fp
		goto c0
	}
	goto c3
c1:
	cl = g
c4:
	if cl == 0 {
		goto c5
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cl)+128))
	if fo != am {
		cl = fo
		goto c4
	}
	aK = bm
	goto g
c5:
	jL = m.G23
	if am == jL {
		aK = bm
		goto g
	}
	goto f
a3:
	cD = 0
	ar = cD
	cE = c
	cF = D
	cG = 2186
	as = g2
	at = cD
	au = cD
	goto a7
bb:
	g2 = 0
	goto a3
cI:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto c6
	}
	jR = m.G20
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_GivenExceptionMatches(m, fC, jS)
	a = m.M
	if jT == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	fD = Fn783(m, cn)
	a = m.M
	if fD == 0 {
		goto bb
	}
	H = fD
	goto a1
cJ:
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fE + 1
c7:
	fF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fF + 1
c8:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto bc
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bc:
	an = cp
	aN = co
	fI = 2
	fJ = b + 168
	goto cK
Q:
	cC = 0
	ar = cC
	cE = c
	cF = V
	cG = 2187
	as = cB
	at = cC
	au = cC
	goto a7
cL:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto c9
	}
	jY = m.G20
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, fS, jZ)
	a = m.M
	if j0 == 0 {
		cB = bp
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	fT = Fn783(m, cq)
	a = m.M
	if fT == 0 {
		cB = bp
		goto Q
	}
	I = fT
	goto a4
cM:
	cr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fU {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fU + 1
da:
	fV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fV {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fV + 1
db:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		goto bd
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	ao = cs
	aP = cr
	fY = 2
	fZ = b + 168
	goto cN
cO:
	j6 = m.Env.PyObject_GetAttr(m, Q, f6)
	a = m.M
	i = j6
	goto cP
cQ:
	f8 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[1])))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[5])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cu, j8)
	a = m.M
	if aR == 0 {
		goto dc
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f9 {
		J = aR
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f9 + 1
	J = aR
be:
	kc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[8])))
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if gd == 0 {
		goto dd
	}
	ke = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, J, gc)
	a = m.M
	t = ke
de:
	bq = 2189
	if t == 0 {
		cy = J
		cz = bq
		cA = aQ
		goto ac
	}
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto bf
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	if gf != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	kg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[13])))
	gg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gg {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gg + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	cv = 0
	R = m.Env.PyObject_VectorcallMethod(m, ki, b+168, int32(-2147483646), cv)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto bg
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gi
	if gi != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	if R != 0 {
		goto dg
	}
	aT = 0
	aU = bq
	aV = t
	aW = i
	aX = cv
	goto n
ac:
	aT = cy
	aU = cz
	aV = cA
	aW = i
	aX = 0
	goto n
bh:
	cy = 0
	cz = 2189
	cA = aQ
	goto ac
dc:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto dh
	}
	j9 = m.G20
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, ga, ka)
	a = m.M
	if kb == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	gb = Fn783(m, cu)
	a = m.M
	if gb == 0 {
		goto bh
	}
	J = gb
	goto be
dd:
	kf = m.Env.PyObject_GetAttr(m, J, gc)
	a = m.M
	t = kf
	goto de
dg:
	gj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G33
	if gj == kj {
		goto di
	}
	kk = m.G5
	if R != kk {
		gk = m.G1
		kl = *(*int32)(unsafe.Add(a, uint32(gj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gk + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kl
		km = m.G16
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		ko = m.Env.PyErr_Format(m, kn, gk+29047, b)
		a = m.M
		aT = R
		aU = bq
		aV = t
		aW = i
		aX = cv
		goto n
	}
di:
	kp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kq = m.G32
	if kp == kq {
		goto dj
	}
	aS = t
	aq = 0
	gq = -2147483647
	gr = az
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	x = Fn772(m, aS, gr, gq)
	a = m.M
	if aq == 0 {
		goto ad
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gs {
		goto ad
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt
	if gt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto bi
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gw {
		goto bj
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gx
	if gx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	if x != 0 {
		goto dl
	}
	gy = 0
	cy = gy
	cz = bq
	cA = gy
	goto ac
dj:
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gl + 1
dm:
	gm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gm {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm + 1
dn:
	gn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gn {
		goto bk
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gp
	if gp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bk:
	aS = cw
	aq = cx
	gq = 2
	gr = b + 168
	goto dk
dl:
	kr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ks = m.G11
	if kr != ks {
		goto do
	}
	gz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gz <= br {
		goto bl
	}
	if br <= gz>>1 {
		goto bl
	}
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gA + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = br + 1
	kt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(kt+br<<2))) = x
o:
	gG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gG {
		goto bm
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gH
	if gH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gI {
		goto bn
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ
	if gJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bo:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bt == 0 {
		goto ae
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto ae
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ae:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gO
	bu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bu == gO {
		goto af
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gP {
		goto af
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gQ
	if gQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gR
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == gR {
		goto ag
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gS {
		goto ag
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gT
	if gT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ag:
	gU = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = U
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gV
	if bw == gV {
		goto ah
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		goto ah
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ah:
	if q == 0 {
		goto ai
	}
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto ai
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if r == 0 {
		goto bp
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bp
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g1
	if g1 == 0 {
		hO = Q
		hP = C
		hQ = V
		goto ap
	}
	y = Q
	W = C
	X = V
	goto c
dq:
	gE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto o
bq:
	aT = 0
	aU = 2188
	aV = gD
	aW = i
	aX = x
	goto n
do:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	gC = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kw, b+168, int32(-2147483646), gC)
	a = m.M
	if bs != 0 {
		goto dq
	}
	gD = gC
	goto bq
bl:
	gB = 0
	ku = m.Env.PyList_Append(m, i, x)
	a = m.M
	if ku < gB {
		gD = gB
		goto bq
	}
	goto o
bp:
	y = Q
	W = C
	X = V
	goto c
cS:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	he = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < he {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = he + 1
dr:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aZ != 0 {
		goto ds
	}
	cJ = 0
br:
	hh = K
	a0 = cJ
	a1 = cI
	goto cT
ds:
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		cJ = aZ
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hf + 1
	cJ = aZ
	goto br
bv:
	kA = *(*int32)(unsafe.Add(a, uint32(bE)))
	cM = kA
	hT = 0
	cN = bE
	hU = cK
	hV = cL
	goto an
bu:
	hS = hR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	cM = hS
	hT = y
	cN = y
	hU = W
	hV = X
	goto an
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, ka, b, es, cn, et, c9, eu, da, ev, db, ew, kb, kc, dc, ex int32
	var dd, ey, de, ez, co, kd, ke, kf, kg, kh, eA, eB, df, dg, ki, dh int32
	var di, av, aw, kj, kk, kl, km, eC, c, U, eD, kn, ko, eE, kp, eF int32
	var kq, kr, N, eG, k, eH, ks, kt, dj, cp, eI, dk, eJ, eK, eL, eM int32
	var eN, ku, eO, kv, eP, kw, kx, aj, eQ, eR, eS, r, ky, eT, kz, eU int32
	var kA, kB, s, kC, dl, eV, kD, aQ, dm, eW, dn, eX, eY, eZ, e0, aR int32
	var e1, do, dp, dq, kE, kF, dr, e2, kG, kH, kI, kJ, ds, e3, aS, kK int32
	var kL, aT, e4, cq, aU, e5, e6, e7, e8, cr, kM, e9, kN, fa, kO, kP int32
	var t, fb, kQ, kR, fc, fd, fe, cs, ak, kS, ff, ct, kT, dt, cu, cv int32
	var cw, fg, i, cx, aV, fh, du, f, l, h, g, Z, kU, kV, fi, kW int32
	var dv, fj, dw, fk, fl, dx, dy, fm, fn, kX, kY, kZ, fo, fp, k0, fq int32
	var k1, fr, k2, k3, u, k4, k5, fs, k6, ft, k7, k8, k9, fu, la, n int32
	var fv, fw, fx, lb, lc, fy, fz, cy, fA, ld, fB, dz, fC, fD, aW, le int32
	var lf, lg, lh, dA, fE, fF, fG, li, lj, lk, cz, fH, dB, fI, fJ, fK int32
	var dC, aX, aY, fL, fM, y, fN, fO, ll, dD, al, aZ, fP, lm, ln, fQ int32
	var fR, fS, fT, fU, j, o, fV, fW, lo, fX, lp, fY, lq, lr, aa, ls int32
	var fZ, lt, f0, lu, lv, am, f1, f2, f3, lw, lx, f4, dE, f5, f6, f7 int32
	var dF, ly, lz, cA, f8, f9, ga, gb, lA, lB, lC, lD, gc, gd, ge, lE int32
	var dG, gf, lF, lG, cB, gg, gh, ab, lH, gi, lI, gj, lJ, lK, O, gk int32
	var gl, lL, lM, gm, cC, gn, dH, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, lN, gB, gC, lO, lP, lQ, dI, dJ, dK, e, cD, gD, gE int32
	var lR, gF, lS, gG, lT, lU, P, cE, a0, gH, gI, lV, lW, v, gJ, dL int32
	var gK, gL, gM, gN, lX, lY, gO, dM, lZ, gP, gQ, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, gR, gS, mc, V, gT, gU, gV, md, me, dN, mf, mg, gW int32
	var mh, gX, mi, mj, mk, ml, ad, gY, gZ, w, mm, dO, g0, g1, g2, g3 int32
	var a1, dP, d, dQ, ac, dR, p, dS, g4, g5, g6, g7, mn, mo, W, g8 int32
	var g9, ha, a2, mp, mq, mr, ms, hb, hc, hd, he, hf, mt, hg, mu, hh int32
	var mv, mw, X, dT, hi, hj, hk, hl, mx, my, mz, mA, ae, hm, hn, dU int32
	var z, ho, hp, hq, hr, mB, mC, mD, mE, hs, ht, hu, hv, cF, ax, hw int32
	var hx, hy, hz, hA, hB, Q, mF, hC, mG, hD, mH, mI, R, cG, hE, hF int32
	var mJ, mK, hG, dV, mL, hH, hI, mM, mN, mO, mP, mQ, mR, mS, mT, hJ int32
	var hK, mU, x, hL, hM, hN, hO, mV, mW, mX, mY, af, hP, hQ, hR, hS int32
	var dW, A, hT, hU, hV, hW, mZ, m0, m1, m2, hX, hY, hZ, h0, ay, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, dX, dY int32
	var dZ, d0, az, aA, aB, aC, aD, aE, ag, ah, ih, ii, ij, ik, m3, il int32
	var m4, im, m5, m6, S, in, m7, m8, d1, ai, io, d2, ip, iq, ir, is int32
	var m9, it, na, iu, nb, nc, q, nd, iv, ne, iw, nf, ng, B, nh, ni int32
	var ix, iy, iz, iA, iB, nj, d3, cH, iC, C, nk, nl, iD, cI, iE, nm int32
	var iF, nn, no, np, d4, cJ, iG, iH, iI, iJ, iK, iL, nq, iM, nr, iN int32
	var ns, nt, T, iO, iP, nu, nv, iQ, cK, iR, d5, iS, iT, iU, d6, d7 int32
	var iV, iW, iX, iY, iZ, a3, a4, a5, i0, nw, nx, ny, d8, a6, a7, a8 int32
	var a9, ba, bb, bc, i1, i2, cL, cM, cN, cO, cP, i3, i4, i5, i6, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, d9, i7, i8, i9, ja, jb, jc int32
	var jd, je, jf, ea, eb, ec, ed, ee, ef, eg, jg, jh, ji, jj, jk, jl int32
	var jm, jn, eh, ei, ej, ek, el, em, en, eo, ep, jo, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, jp, jq, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, eq, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, jr, js, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, jt, ju, bY int32
	var an, bZ, b0, b1, b2, b3, b4, b5, b6, b7, jv, jw, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, jx, jy, ci, cj, jz, jA, jB, jC, jD, jE int32
	var jF, D, E, F, G, H, I, J, K, L, jG, ao, Y, ap, aq, ar int32
	var as, at, au, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, c2 int32
	var jT, jU, c3, jV, jW, c4, jX, jY, ck, c5, nz, nA, nB, c6, jZ, j0 int32
	var c7, j1, j2, c8, j3, j4, j5, cl, cm int32
	var nC, nD, nE, nF, j6, j7, nG, nH, nI, j8, j9 int64
	var nJ, nK float64
	_, _, _, _, _ = kf, lh, lk, lQ, nB
	er = 0
	ka = m.G0
	b = ka - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	es = m.G1
	nC = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nD
	if l3 == er {
		goto ab
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < 0 {
		goto g
	}
	if cn == 0 {
		goto ab
	}
	et = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 55231
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 29282
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, co+106922, b+48)
	a = m.M
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c8 == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
x:
	j5 = m.G1
	Fn2071(m, j5+55202, 512, j5+2406)
	a = m.M
	cl = b
	cm = 0
i:
	m.G0 = cl + 144
	return cm
g:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c6 == 0 {
		goto h
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jZ {
		goto h
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = j0
	if j0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 55231
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5 + 29282
	nz = m.G16
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, c5+106922, b+80)
	a = m.M
	goto g
bn:
	ck = aw + 2
	goto c
bo:
	ck = aw + 3
	goto c
bp:
	ck = l2 + dg
	goto c
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eD + 1
bq:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ko = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[16])))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eF == 0 {
		goto br
	}
	kq = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	N = kq
bs:
	eG = 513
	k = 0
	if N != 0 {
		goto bt
	}
	ci = eG
	cj = 0
k:
	jz = 0
	jA = jz
	jB = U
	jC = ci
	jD = cj
	jE = jz
bu:
	jF = 0
	D = jA
	E = b
	F = jF
	G = jB
	H = jC
	I = k
	J = jD
	K = jE
	L = jF
a:
	jG = m.G1
	Fn2071(m, jG+55202, H, jG+2406)
	a = m.M
	ao = D
	Y = E
	ap = F
	aq = G
	ar = I
	as = J
	at = K
	au = L
y:
	if as == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ao == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	if at == 0 {
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jL {
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jM
	if jM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto C
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jO
	if jO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	if ap == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jP {
		goto D
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jQ
	if jQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if aq == 0 {
		goto E
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jR {
		goto E
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jS
	if jS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+112))
	if c2 == 0 {
		goto F
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jT {
		goto F
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jU
	if jU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	if c3 == 0 {
		goto G
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jV {
		goto G
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jW
	if jW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+120))
	if c4 == 0 {
		cl = Y
		cm = ar
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jX {
		cl = Y
		cm = ar
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jY
	if jY != 0 {
		cl = Y
		cm = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	cl = Y
	cm = ar
	goto i
ae:
	eA = 3
	eB = l2 & eA
	if eB == eA {
		di = l2
		goto bv
	}
	df = b + 112 + l2<<2
	dg = 0
bw:
	ki = *(*int32)(unsafe.Add(a, uint32(df)))
	if ki == 0 {
		goto bp
	}
	dh = dg + 1
	if eB^dh != 3 {
		df = df + 4
		dg = dh
		goto bw
	}
	di = l2 + dh
bv:
	if uint32(l2) < 3 {
		goto j
	}
	av = b + 112 + di<<2
	aw = di
bx:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if kj == 0 {
		ck = aw
		goto c
	}
	kk = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if kk != 0 {
		goto by
	}
	ck = aw + 1
	goto c
bk:
	kg = m.G1
	kh = Fn2161(m, l3, et, b+128, b+112, l2, cn, kg+55231)
	a = m.M
	if kh < 0 {
		goto g
	}
	goto ae
ab:
	if l2 != 3 {
		goto bm
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ex {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ex + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ey {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ey + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ez {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ez + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	goto j
ac:
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ew {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ew + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = db
	kb = m.G1
	kc = Fn2161(m, l3, et, b+128, b+112, l2, cn, kb+55231)
	a = m.M
	if kc < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ae
ad:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ev {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = ev + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	goto ac
bl:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c9
	goto ad
by:
	kl = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if kl == 0 {
		goto bn
	}
	km = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if km == 0 {
		goto bo
	}
	eC = aw + 4
	if eC != 3 {
		av = av + 16
		aw = eC
		goto bx
	}
	goto j
br:
	kr = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	N = kr
	goto bs
bt:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eH + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	dj = 0
	cp = m.Env.PyObject_VectorcallMethod(m, kt, b+128, int32(-2147483645), dj)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto H
	}
	dk = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		eK = dk
		goto bG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ
bG:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if cp == 0 {
		ci = eG
		cj = dj
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eM {
		goto af
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eN
	if eN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
af:
	ku = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[16])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eP == 0 {
		goto bH
	}
	kw = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	aj = kw
bI:
	if aj != 0 {
		goto bJ
	}
	ci = 514
	cj = dj
	goto k
bH:
	kx = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	aj = kx
	goto bI
bJ:
	eQ = m.Env.PyObject_Size(m, aj)
	a = m.M
	if eQ == -1 {
		jf = aj
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto ah
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	r = m.Env.PyLong_FromSsize_t(m, eQ)
	a = m.M
	if r != 0 {
		goto bK
	}
	ci = 514
	cj = 0
	goto k
I:
	jx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jx {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jy
	if jy != 0 {
		D = b8
		E = b9
		F = ca
		G = cb
		H = cc
		I = cd
		J = ce
		K = cg
		L = ch
		goto a
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	D = b8
	E = b9
	F = ca
	G = cb
	H = cc
	I = cd
	J = ce
	K = cg
	L = ch
	goto a
l:
	if an == 0 {
		goto J
	}
	jv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jv {
		goto J
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jw
	if jw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if b5 == 0 {
		D = bY
		E = bZ
		F = b0
		G = b1
		H = b2
		I = b3
		J = b4
		K = b6
		L = b7
		goto a
	}
	b8 = bY
	b9 = bZ
	ca = b0
	cb = b1
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	goto I
ai:
	jt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jt {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ju
	if ju != 0 {
		bY = cR
		an = cS
		bZ = cT
		b0 = cU
		b1 = cV
		b2 = cW
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	bY = cR
	an = cS
	bZ = cT
	b0 = cU
	b1 = cV
	b2 = cW
	b3 = cX
	b4 = cY
	b5 = cZ
	b6 = c0
	b7 = c1
	goto l
m:
	if bM == 0 {
		bY = bN
		an = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		b4 = bU
		b5 = bV
		b6 = bW
		b7 = bX
		goto l
	}
	cQ = bM
	cR = bN
	cS = bO
	cT = bP
	cU = bQ
	cV = bR
	cW = bS
	cX = bT
	cY = bU
	cZ = bV
	c0 = bW
	c1 = bX
	goto ai
K:
	jr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jr {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = js
	if js != 0 {
		bM = bz
		bN = bA
		bO = bB
		bP = bC
		bQ = bD
		bR = bE
		bS = bF
		bT = bG
		bU = bH
		bV = bI
		bW = bK
		bX = bL
		goto m
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bM = bz
	bN = bA
	bO = bB
	bP = bC
	bQ = bD
	bR = bE
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bK
	bX = bL
	goto m
n:
	eq = 0
	if bx == eq {
		bM = bn
		bN = bo
		bO = bp
		bP = bq
		bQ = br
		bR = bs
		bS = bt
		bT = bu
		bU = bv
		bV = bw
		bW = by
		bX = eq
		goto m
	}
	bz = bn
	bA = bo
	bB = bp
	bC = bq
	bD = br
	bE = bs
	bF = bt
	bG = bu
	bH = bv
	bI = bw
	bJ = bx
	bK = by
	bL = eq
	goto K
o:
	jp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jp {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jq
	if jq != 0 {
		bn = aF
		bo = aG
		bp = aH
		bq = b
		br = aI
		bs = aJ
		bt = aK
		bu = k
		bv = aL
		bw = aN
		bx = aO
		by = aP
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bn = aF
	bo = aG
	bp = aH
	bq = b
	br = aI
	bs = aJ
	bt = aK
	bu = k
	bv = aL
	bw = aN
	bx = aO
	by = aP
	goto n
L:
	jo = 0
	aF = eh
	aG = ei
	aH = jo
	aI = ej
	aJ = ek
	aK = el
	aL = em
	aM = en
	aN = jo
	aO = eo
	aP = ep
	goto o
aj:
	jn = 0
	eh = jn
	ei = jg
	ej = jh
	ek = ji
	el = jj
	em = jk
	en = jl
	eo = jn
	ep = jm
	goto L
M:
	jg = eb
	jh = 0
	ji = ec
	jj = ed
	jk = ee
	jl = ef
	jm = eg
	goto aj
ag:
	ea = 0
	eb = ea
	ec = U
	ed = 514
	ee = ea
	ef = jf
	eg = ea
	goto M
bK:
	ky = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[18])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if eU == 0 {
		goto bL
	}
	kA = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	s = kA
bM:
	if s == 0 {
		jf = r
		goto ag
	}
	kC = m.G5
	if r == kC {
		goto ak
	}
	dl = 0
	if r == s {
		aU = dl
		goto p
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kD = m.G27
	if eV != kD {
		goto bN
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aQ != dm {
		goto bO
	}
	aR = int32(uint32(aQ) >> 3)
bP:
	if aR == 0 {
		aU = dl
		goto p
	}
	if aR == 1 {
		goto bQ
	}
	e1 = aR<<2 + 8
	do = r + e1
	dp = aR
	dq = s + e1
bR:
	kE = *(*int32)(unsafe.Add(a, uint32(do)))
	kF = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = kE - kF
	if uint32(dp) < 2 {
		aT = dr
		goto al
	}
	e2 = -4
	if dr == 0 {
		do = do + e2
		dp = dp + -1
		dq = dq + e2
		goto bR
	}
	aT = dr
al:
	if aT == 0 {
		aU = dl
		goto p
	}
	if aQ&2 != 0 {
		goto bS
	}
	e4 = aT
bT:
	cq = e4
N:
	aU = base.B2i32(0 < cq)
p:
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	if aU != 0 {
		goto bU
	}
	cr = 0
	cL = cr
	cM = cr
	cN = cr
	cO = U
	cP = cr
O:
	i3 = m.G5
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < i4 {
		i6 = i3
		goto bV
	}
	i5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i5))) = i4 + 1
	i6 = i5
bV:
	ao = cL
	Y = b
	ap = cN
	aq = cO
	ar = i6
	as = cM
	at = cP
	au = 0
	goto y
bL:
	kB = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	s = kB
	goto bM
P:
	jg = f
	jh = a0
	ji = l
	jj = cE
	jk = e
	jl = i
	jm = g
	goto aj
ao:
	eh = i7
	ei = i8
	ej = i9
	ek = ja
	el = jb
	em = jc
	en = jd
	eo = 0
	ep = je
	goto L
q:
	d9 = 0
	if bj == d9 {
		bn = bd
		bo = be
		bp = bf
		bq = b
		br = d9
		bs = bg
		bt = bh
		bu = k
		bv = bi
		bw = bk
		bx = bl
		by = bm
		goto n
	}
	aF = bd
	aG = be
	aH = bf
	aI = d9
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
	aN = bk
	aO = bl
	aP = bm
	goto o
bQ:
	kK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aT = kK - kL
	goto al
ap:
	e3 = 0
	if e3 <= ds {
		aU = ds
		goto p
	}
	aS = 0
	bd = s
	be = aS
	bf = aS
	bg = U
	bh = 514
	bi = aS
	bj = r
	bk = e3
	bl = aS
	bm = aS
	goto q
ak:
	kI = m.Env.PyObject_RichCompare(m, r, s, int32(4))
	a = m.M
	kJ = Fn2173(m, kI)
	a = m.M
	ds = kJ
	goto ap
bN:
	kG = m.G25
	if eV != kG {
		goto ak
	}
	kH = Fn2229(m, r, s)
	a = m.M
	ds = kH
	goto ap
bO:
	eW = 3
	dn = aQ & eW
	eX = dm & eW
	if !(uint32(dn) <= uint32(eX)) {
		cq = -1
		goto N
	}
	if !(uint32(eX) <= uint32(dn)) {
		cq = 1
		goto N
	}
	eY = 3
	eZ = int32(uint32(aQ) >> (uint(eY) % 32))
	e0 = (eZ - int32(uint32(dm)>>(uint(eY)%32))) * (1 - dn)
	if e0 != 0 {
		cq = e0
		goto N
	}
	aR = eZ
	goto bP
bS:
	e4 = 0 - aT
	goto bT
bU:
	kM = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[19])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fa == 0 {
		goto bW
	}
	kO = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	t = kO
bX:
	if t != 0 {
		goto bY
	}
	ci = 517
	cj = 0
	goto k
bW:
	kP = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	t = kP
	goto bX
bY:
	fb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kQ = m.G11
	if fb == kQ {
		goto bZ
	}
	kR = m.G13
	if fb != kR {
		goto b0
	}
bZ:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if fc <= 1073741823 {
		goto b1
	}
	i = t
	cx = 0
	aV = 0
Q:
	fh = b + 128 | 4
	du = 0
	f = du
	l = U
	h = du
	g = du
	Z = cx
R:
	if aV != 0 {
		goto b2
	}
	kU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kV = m.G11
	fi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kU != kV {
		goto b3
	}
	if fi <= Z {
		goto r
	}
	kW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(kW+Z<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if fj < 1073741824 {
		fl = fj
		dx = dv
		goto aq
	}
	dy = dv
ar:
	e = dy
	cD = Z + 1
b4:
	if h == 0 {
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	lR = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[16])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gG == 0 {
		goto b5
	}
	lT = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, c, gF)
	a = m.M
	P = lT
b6:
	cE = 518
	a0 = 0
	if P == a0 {
		goto P
	}
	gH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gH + 1
b7:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gI
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	v = m.Env.PyObject_VectorcallMethod(m, lW, b+128, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto T
	}
	dL = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		gL = dL
		goto b8
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
b8:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if v == 0 {
		goto P
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lX = m.G27
	lY = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[21])))
	if gN != lX {
		goto b9
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if dM&1 == 0 {
		goto ca
	}
	lZ = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	V = lZ
d:
	if V != 0 {
		goto cb
	}
	h9 = v
	ia = a0
	ib = cE
	ic = e
	id = i
	ie = 0
cc:
	ig = 0
	aF = ig
	aG = f
	aH = h9
	aI = ia
	aJ = l
	aK = ib
	aL = ic
	aM = id
	aN = ig
	aO = ie
	aP = g
	goto o
as:
	if 1073741823 < dt {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	fg = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fg
	if fg != 0 {
		i = cu
		cx = cv
		aV = cw
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = cu
	cx = cv
	aV = cw
	goto Q
b0:
	cs = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if cs != 0 {
		goto cd
	}
	ak = 0
	cQ = t
	cR = ak
	cS = ak
	cT = b
	cU = ak
	cV = U
	cW = 517
	cX = k
	cY = ak
	cZ = ak
	c0 = ak
	c1 = ak
	goto ai
b1:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	fe = 0
	dt = fd
	cu = t
	cv = fe
	cw = fe
	goto as
cd:
	kS = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	if ff == 0 {
		ct = 0
		i7 = t
		i8 = ct
		i9 = ct
		ja = U
		jb = 517
		jc = ct
		jd = cs
		je = ct
		goto ao
	}
	kT = *(*int32)(unsafe.Add(a, uint32(t)))
	dt = kT
	cu = cs
	cv = -1
	cw = ff
	goto as
at:
	i1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i1 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i2
	if i2 != 0 {
		f = a3
		l = a4
		h = e
		g = a5
		Z = cD
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = a3
	l = a4
	h = e
	g = a5
	Z = cD
	goto R
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
e:
	bd = a6
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = e
	bj = i
	bk = w
	bl = bb
	bm = bc
	goto q
au:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto at
	}
	nw = m.G15
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = Fn2093(m, i0, nx)
	a = m.M
	if ny != 0 {
		goto ce
	}
	d8 = 0
	a6 = d8
	a7 = a3
	a8 = d8
	a9 = a4
	ba = 518
	bb = d8
	bc = a5
	goto e
av:
	iZ = 0
	a6 = iZ
	a7 = d
	a8 = iZ
	a9 = ac
	ba = iY
	bb = a2
	bc = p
	goto e
aw:
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto ax
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	ij = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ij {
		goto ay
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ik
	if ik != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	m3 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[16])))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if im == 0 {
		goto cf
	}
	m5 = m.T0[im].(func(*base.Module, int32, int32) int32)(m, c, il)
	a = m.M
	S = m5
cg:
	if S != 0 {
		goto ch
	}
	is = 0
ci:
	D = d
	E = b
	F = 0
	G = ag
	H = 540
	I = k
	J = e
	K = ah
	L = is
	goto a
b:
	bd = az
	be = d
	bf = aA
	bg = aB
	bh = aC
	bi = e
	bj = i
	bk = w
	bl = aD
	bm = aE
	goto q
U:
	az = dX
	aA = dY
	aB = dZ
	aC = d0
	aD = 0
	aE = p
	goto b
r:
	fo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fo {
		goto az
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fp
	if fp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[16])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto cj
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	u = k2
ck:
	if u != 0 {
		goto cl
	}
	jA = f
	jB = l
	jC = 530
	jD = h
	jE = g
	goto bu
b2:
	fm = m.T0[aV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fm != 0 {
		e = fm
		cD = Z
		goto b4
	}
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto r
	}
	kX = m.G15
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = Fn2093(m, fn, kY)
	a = m.M
	if kZ != 0 {
		goto cm
	}
	eb = f
	ec = l
	ed = 517
	ee = h
	ef = i
	eg = g
	goto M
aq:
	*(*int32)(unsafe.Add(a, uint32(dx))) = fl + 1
	dy = dx
	goto ar
b3:
	if fi <= Z {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i+16+Z<<2)))
	fk = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fk {
		dy = dw
		goto ar
	}
	fl = fk
	dx = dw
	goto aq
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
cj:
	k3 = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	u = k3
	goto ck
cl:
	k4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k5 = m.G11
	if k4 != k5 {
		goto cn
	}
	fs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if fs <= k6>>1 {
		goto co
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ft
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+ft<<2)))
	fu = k8
cp:
	n = fu
cq:
	if n != 0 {
		goto cr
	}
	eb = f
	ec = l
	ed = 530
	ee = h
	ef = u
	eg = g
	goto M
cn:
	la = Fn2215(m, u)
	a = m.M
	n = la
	goto cq
co:
	k9 = Fn2214(m, u)
	a = m.M
	fu = k9
	goto cp
cr:
	fv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fv {
		goto aA
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fw
	if fw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lb = m.G13
	if fx == lb {
		goto cs
	}
	lc = m.G11
	if fx != lc {
		goto ct
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fy != 2 {
		aW = fy
		goto aB
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fA {
		fB = fz
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fA + 1
	ld = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fB = ld
cu:
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fC <= 1073741823 {
		fJ = fC
		fK = cy
		dC = dz
		goto aC
	}
	aX = cy
	aY = dz
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		j = aX
		o = aY
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM == 0 {
		fS = aX
		fT = n
		fU = aY
		goto aE
	}
	j = aX
	o = aY
s:
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	lo = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[16])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fY == 0 {
		goto cv
	}
	lq = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	aa = lq
cw:
	if aa != 0 {
		goto cx
	}
	D = f
	E = b
	F = 0
	G = j
	H = 531
	I = k
	J = h
	K = g
	L = o
	goto a
V:
	b8 = f
	b9 = b
	ca = 0
	cb = l
	cc = dJ
	cd = k
	ce = h
	cf = n
	cg = g
	ch = dK
	goto I
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	lN = Fn2165(m)
	a = m.M
	if lN != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gy
	gB = m.G1
	if al != 0 {
		goto cz
	}
	gC = 29282
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB + gC
	lO = m.G34
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, gB+55781, b+32)
	a = m.M
cy:
	dI = 0
	bd = dI
	be = f
	bf = dI
	bg = l
	bh = 530
	bi = h
	bj = al
	bk = 0
	bl = dI
	bm = g
	goto q
aE:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	j = fS
	o = fU
	goto s
cB:
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto aI
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ll = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ll)+112))
	al = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if al != 0 {
		goto cC
	}
	gy = 0
	goto aG
aJ:
	dJ = 530
	dK = 0
	goto V
ct:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cB
	}
	goto aJ
aC:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fJ + 1
	aX = fK
	aY = dC
	goto aD
cD:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fH + 1
cE:
	dB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fI {
		aX = cz
		aY = dB
		goto aD
	}
	fJ = fI
	fK = cz
	dC = dB
	goto aC
aB:
	if aW < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	le = m.G1
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, le+107006, b)
	a = m.M
	goto aJ
cs:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fD == 2 {
		goto cD
	}
	aW = fD
	goto aB
cF:
	dA = 0
	fE = 530
	if aW < dA {
		dJ = fE
		dK = dA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	fF = m.G1
	if aW == 1 {
		goto cG
	}
	fG = 29282
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF + fG
	li = m.G34
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, fF+55781, b+16)
	a = m.M
	dJ = fE
	dK = dA
	goto V
cG:
	fG = 107542
	goto cH
cC:
	aZ = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aZ == 0 {
		gy = 1
		goto aG
	}
	fP = 0
	lm = m.T0[dD].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ln = Fn2166(m, lm, 2)
	a = m.M
	if !(fP <= ln) {
		h9 = y
		ia = fP
		ib = 530
		ic = h
		id = al
		ie = aZ
		goto cc
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fQ {
		j = al
		o = aZ
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fR
	if fR != 0 {
		j = al
		o = aZ
		goto s
	}
	fS = al
	fT = y
	fU = aZ
	goto aE
cv:
	lr = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	aa = lr
	goto cw
cx:
	ls = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[22])))
	lt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if f0 == 0 {
		goto cI
	}
	lu = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aa, fZ)
	a = m.M
	am = lu
cJ:
	if am != 0 {
		goto cK
	}
	b8 = f
	b9 = b
	ca = 0
	cb = j
	cc = 531
	cd = k
	ce = h
	cf = aa
	cg = g
	ch = o
	goto I
cI:
	lv = m.Env.PyObject_GetAttr(m, aa, fZ)
	a = m.M
	am = lv
	goto cJ
cK:
	f1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f1 {
		goto aK
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f2
	if f2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	f3 = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[23])))
	f4 = Fn2167(m, am, lx)
	a = m.M
	if !(f3 <= f4) {
		dE = 0
		bz = dE
		bA = f
		bB = dE
		bC = b
		bD = dE
		bE = j
		bF = 531
		bG = k
		bH = h
		bI = f3
		bJ = am
		bK = g
		bL = o
		goto K
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		goto aL
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f6
	if f6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	if f4 != 0 {
		goto cL
	}
	ab = j
t:
	lH = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[16])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if gj == 0 {
		goto cM
	}
	lJ = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	O = lJ
cN:
	gk = 538
	if O != 0 {
		goto cO
	}
	D = f
	E = b
	F = 0
	G = ab
	H = gk
	I = k
	J = h
	K = g
	L = o
	goto a
cL:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f7 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f7 + 1
cP:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dF
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	cA = m.Env.PyObject_VectorcallMethod(m, lz, b+128, int32(-2147483647), dF)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto aM
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f9
	if f9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if cA == 0 {
		D = f
		E = b
		F = dF
		G = j
		H = 533
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto aN
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gb
	if gb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aN:
	lA = m.G26
	if j == lA {
		goto aO
	}
	lB = m.G14
	if j == lB {
		goto aO
	}
	lC = m.G5
	if j != lC {
		goto cQ
	}
aO:
	lD = m.G26
	ge = base.B2i32(j == lD)
cR:
	if ge == 0 {
		goto cS
	}
	ab = j
	goto t
cQ:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cR
	}
	D = f
	E = b
	F = gc
	G = j
	H = 534
	I = k
	J = h
	K = g
	L = o
	goto a
cS:
	lE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[25])))
	gf = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < gf {
		cB = dG
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = gf + 1
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[25])))
	cB = lG
cT:
	gg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gg {
		ab = cB
		goto t
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gh
	if gh != 0 {
		ab = cB
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ab = cB
	goto t
cM:
	lK = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	O = lK
	goto cN
cO:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gl + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	gm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, lM, b+128, int32(-2147483645), gm)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		goto W
	}
	dH = gn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		gq = dH
		goto cV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gp {
		goto W
	}
	gq = gp
cV:
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	if cC == 0 {
		D = f
		E = b
		F = gm
		G = ab
		H = gk
		I = k
		J = h
		K = g
		L = o
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gs {
		goto aP
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gt
	if gt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aP:
	gu = 0
	gv = m.G5
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < gw {
		ao = f
		Y = b
		ap = gu
		aq = ab
		ar = gv
		as = h
		at = g
		au = o
		goto y
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = gw + 1
	ao = f
	Y = b
	ap = gu
	aq = ab
	ar = gx
	as = h
	at = g
	au = o
	goto y
cz:
	gC = 107542
	goto cA
b5:
	lU = m.Env.PyObject_GetAttr(m, c, gF)
	a = m.M
	P = lU
	goto b6
cW:
	gR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if gP != 0 {
		goto cX
	}
	gS = gR
cY:
	mc = m.Env.PyLong_FromLong(m, gS+-1)
	a = m.M
	V = mc
	goto d
b9:
	l9 = m.G25
	if gN != l9 {
		goto cZ
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ma = m.Env.PyFloat_FromDouble(m, base.F64_add(nJ, float64(-1)))
	a = m.M
	V = ma
	goto d
ca:
	gP = dM & 2
	gQ = int32(uint32(dM) >> 3)
	if gQ == 1 {
		goto cW
	}
	if gQ != 2 {
		goto c0
	}
	nE = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	nF = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	j6 = nE<<30 | nF
	if gP != 0 {
		goto c1
	}
	j7 = j6
c2:
	l4 = m.Env.PyLong_FromLongLong(m, j7+-1)
	a = m.M
	V = l4
	goto d
c0:
	l5 = m.G27
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+48))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l8 = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, v, gO)
	a = m.M
	V = l8
	goto d
c1:
	j7 = 0 - j6
	goto c2
cZ:
	mb = m.Env.PyNumber_Subtract(m, v, gO)
	a = m.M
	V = mb
	goto d
cX:
	gS = 0 - gR
	goto cY
cb:
	gT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gT {
		goto aQ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gU
	if gU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gV = m.G1
	nG = *(*int64)(unsafe.Add(a, uint32(gV)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nG
	md = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[26])))
	me = m.G41
	dN = *(*int32)(unsafe.Add(a, uint32(me)+4))
	if md != dN {
		goto c3
	}
	gW = 24
c4:
	mh = m.G41
	gX = *(*int32)(unsafe.Add(a, uint32(mh+gW)))
	if gX == 0 {
		goto aR
	}
	mi = m.G41
	mj = m.T0[gX].(func(*base.Module, int32, int32, int32, int32) int32)(m, mi, fh, -2147483645, 0)
	a = m.M
	ad = mj
c5:
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto aS
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	if ad == 0 {
		goto P
	}
	w = m.Env.PyObject_GetIter(m, ad)
	a = m.M
	if w != 0 {
		goto c6
	}
	i7 = ad
	i8 = f
	i9 = a0
	ja = l
	jb = cE
	jc = e
	jd = i
	je = g
	goto ao
aR:
	mk = m.G41
	ml = m.Env.PyObject_VectorcallDict(m, mk, fh, int32(-2147483645), int32(0))
	a = m.M
	ad = ml
	goto c5
c3:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mf&8 == 0 {
		goto aR
	}
	mg = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	gW = mg
	goto c4
c6:
	mm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(mm)+112))
	if dO == 0 {
		g0 = 0
		aF = ad
		aG = f
		aH = g0
		aI = a0
		aJ = l
		aK = cE
		aL = e
		aM = i
		aN = w
		aO = g0
		aP = g
		goto o
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if g3 == 0 {
		a3 = f
		a4 = l
		a5 = g
		goto au
	}
	dP = f
	dQ = g3
	dR = l
	dS = g
	a1 = dP
	d = dQ
	ac = dR
	p = dS
c7:
	if a1 == 0 {
		goto X
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g4 {
		goto X
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g5
	if g5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
X:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
c8:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g7
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	W = m.Env.PyObject_VectorcallMethod(m, mo, b+128, int32(-2147483647), g7)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g8 {
		goto aU
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g9
	if g9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	ha = 519
	a2 = 0
	if W == a2 {
		iY = ha
		goto av
	}
	mp = m.G26
	if W == mp {
		goto aV
	}
	mq = m.G14
	if W == mq {
		goto aV
	}
	mr = m.G5
	if W != mr {
		goto c9
	}
aV:
	ms = m.G26
	hd = base.B2i32(W == ms)
da:
	he = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < he {
		goto aW
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hf
	if hf != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	if hd != 0 {
		goto db
	}
	Q = ac
aX:
	mF = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[16])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hD == 0 {
		goto dc
	}
	mH = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, c, hC)
	a = m.M
	R = mH
dd:
	cG = 523
	if R != 0 {
		goto de
	}
	hE = 0
	az = hE
	aA = hE
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
df:
	ag = Q
	ah = A
	goto aw
c9:
	hb = 0
	hc = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if hb <= hc {
		hd = hc
		goto da
	}
	a6 = W
	a7 = d
	a8 = hb
	a9 = ac
	ba = ha
	bb = 0
	bc = p
	goto e
db:
	mt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[16])))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if hh == 0 {
		goto dg
	}
	mv = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	X = mv
dh:
	dT = 520
	if X == 0 {
		iY = dT
		goto av
	}
	hi = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+52))
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+56))
	if hk == 0 {
		goto aY
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl == 0 {
		goto aY
	}
	mx = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, X, d)
	a = m.M
	ae = mx
aZ:
	if ae != 0 {
		goto di
	}
	a6 = X
	a7 = d
	a8 = 0
	a9 = ac
	ba = dT
	bb = a2
	bc = p
	goto e
dg:
	mw = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	X = mw
	goto dh
aY:
	if hj == 0 {
		goto dj
	}
	my = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	if my != 0 {
		mz = Fn2169(m, X, d)
		a = m.M
		ae = mz
		goto aZ
	}
dj:
	mA = Fn2170(m, X, d)
	a = m.M
	ae = mA
	goto aZ
di:
	hm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hm {
		goto a0
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hn
	if hn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	dU = 0
	z = Fn2168(m, ae, dU, dU)
	a = m.M
	if z == 0 {
		a6 = 0
		a7 = d
		a8 = dU
		a9 = ac
		ba = dT
		bb = ae
		bc = p
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto a1
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hp
	if hp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	hq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a2:
	mB = m.G26
	if z == mB {
		goto a3
	}
	mC = m.G14
	if z == mC {
		goto a3
	}
	mD = m.G5
	if z != mD {
		goto dk
	}
a3:
	mE = m.G26
	hu = base.B2i32(z == mE)
dl:
	if hu == 0 {
		Q = z
		goto aX
	}
	hv = 521
	cF = 0
	ax = Fn2168(m, z, cF, cF)
	a = m.M
	if ax == cF {
		hA = cF
		hB = hv
		goto a4
	}
	hw = 0
	hx = Fn2198(m, ax, e)
	a = m.M
	if hx < hw {
		dX = ax
		dY = hw
		dZ = z
		d0 = hv
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		goto a5
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	if hx == 0 {
		Q = z
		goto aX
	}
	ag = z
	ah = p
	goto aw
a4:
	dX = 0
	dY = hA
	dZ = z
	d0 = hB
	goto U
dk:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dl
	}
	hA = hs
	hB = 521
	goto a4
dc:
	mI = m.Env.PyObject_GetAttr(m, c, hC)
	a = m.M
	R = mI
	goto dd
de:
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mJ = m.G27
	mK = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[21])))
	if hF != mJ {
		goto dm
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dV&1 == 0 {
		goto dn
	}
	mL = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = mL
f:
	if x != 0 {
		goto do
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = a2
	aE = p
	goto b
dp:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hH != 0 {
		goto dq
	}
	hK = hJ
dr:
	mU = m.Env.PyLong_FromLong(m, hK+-1)
	a = m.M
	x = mU
	goto f
dm:
	mR = m.G25
	if hF != mR {
		goto ds
	}
	nK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mS = m.Env.PyFloat_FromDouble(m, base.F64_add(nK, float64(-1)))
	a = m.M
	x = mS
	goto f
dn:
	hH = dV & 2
	hI = int32(uint32(dV) >> 3)
	if hI == 1 {
		goto dp
	}
	if hI != 2 {
		goto dt
	}
	nH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	nI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	j8 = nH<<30 | nI
	if hH != 0 {
		goto du
	}
	j9 = j8
dv:
	mM = m.Env.PyLong_FromLongLong(m, j9+-1)
	a = m.M
	x = mM
	goto f
dt:
	mN = m.G27
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+48))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+4))
	mQ = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	x = mQ
	goto f
du:
	j9 = 0 - j8
	goto dv
ds:
	mT = m.Env.PyNumber_Subtract(m, d, hG)
	a = m.M
	x = mT
	goto f
dq:
	hK = 0 - hJ
	goto dr
do:
	hL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+52))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)+56))
	if hN == 0 {
		goto a6
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if hO == 0 {
		goto a6
	}
	mV = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, R, x)
	a = m.M
	af = mV
a7:
	if af != 0 {
		goto dw
	}
	az = R
	aA = 0
	aB = Q
	aC = cG
	aD = x
	aE = p
	goto b
a6:
	if hM == 0 {
		goto dx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	if mW != 0 {
		mX = Fn2169(m, R, x)
		a = m.M
		af = mX
		goto a7
	}
dx:
	mY = Fn2170(m, R, x)
	a = m.M
	af = mY
	goto a7
dw:
	hP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hP {
		goto a8
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hQ
	if hQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a8:
	hR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hR {
		goto a9
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hS
	if hS != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a9:
	dW = 0
	A = Fn2168(m, af, 1, dW)
	a = m.M
	if A == dW {
		dX = dW
		dY = af
		dZ = Q
		d0 = cG
		goto U
	}
	hT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hT {
		goto ba
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hU
	if hU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	if p == 0 {
		goto Y
	}
	hV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hV {
		goto Y
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hW
	if hW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	mZ = m.G26
	if A == mZ {
		goto bb
	}
	m0 = m.G14
	if A == m0 {
		goto bb
	}
	m1 = m.G5
	if A != m1 {
		goto dy
	}
bb:
	m2 = m.G26
	hZ = base.B2i32(A == m2)
dz:
	if hZ == 0 {
		goto bc
	}
	h0 = 524
	ay = Fn2168(m, A, -1, 1)
	a = m.M
	if ay != 0 {
		goto dA
	}
	h1 = 0
	h2 = h0
dB:
	h3 = 0
	az = h3
	aA = h1
	aB = Q
	aC = h2
	aD = h3
	aE = A
	goto b
bc:
	h8 = m.T0[dO].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if h8 == 0 {
		a3 = d
		a4 = Q
		a5 = A
		goto au
	}
	dP = d
	dQ = h8
	dR = Q
	dS = A
	a1 = dP
	d = dQ
	ac = dR
	p = dS
	goto c7
dA:
	h4 = 0
	h5 = Fn2198(m, ay, e)
	a = m.M
	if h4 <= h5 {
		goto dC
	}
	az = 0
	aA = h4
	aB = Q
	aC = h0
	aD = ay
	aE = A
	goto b
dy:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto dz
	}
	h1 = hX
	h2 = 524
	goto dB
dC:
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h6 {
		goto bd
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h7
	if h7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	if h5 != 0 {
		goto df
	}
	goto bc
cf:
	m6 = m.Env.PyObject_GetAttr(m, c, il)
	a = m.M
	S = m6
	goto cg
dD:
	m9 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[28])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if iu == 0 {
		goto dE
	}
	nb = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, c, it)
	a = m.M
	q = nb
dF:
	if q != 0 {
		goto dG
	}
	d6 = 541
	d7 = d1
be:
	D = d
	E = b
	F = ai
	G = ag
	H = d6
	I = k
	J = e
	K = ah
	L = d7
	goto a
ch:
	in = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < in {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = in + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	d1 = 0
	ai = m.Env.PyObject_VectorcallMethod(m, m8, b+128, int32(-2147483646), d1)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < io {
		goto Z
	}
	d2 = io + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d2
	if d2 != 0 {
		iq = d2
		goto dI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ip {
		goto Z
	}
	iq = ip
dI:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ir
	if ir != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if ai != 0 {
		goto dD
	}
	is = d1
	goto ci
dE:
	nc = m.Env.PyObject_GetAttr(m, c, it)
	a = m.M
	q = nc
	goto dF
bf:
	eh = iX
	ei = d
	ej = ai
	ek = ag
	el = 541
	em = e
	en = C
	eo = q
	ep = ah
	goto L
dJ:
	iV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iV {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iW
	if iW != 0 {
		cL = d
		cM = e
		cN = ai
		cO = ag
		cP = ah
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	cL = d
	cM = e
	cN = ai
	cO = ag
	cP = ah
	goto O
dG:
	nd = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[16])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if iw == 0 {
		goto dK
	}
	nf = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, c, iv)
	a = m.M
	B = nf
dL:
	if B != 0 {
		goto dM
	}
	iA = 0
dN:
	iB = 0
	bz = iB
	bA = d
	bB = 0
	bC = b
	bD = ai
	bE = ag
	bF = 541
	bG = k
	bH = e
	bI = iA
	bJ = q
	bK = ah
	bL = iB
	goto K
dK:
	ng = m.Env.PyObject_GetAttr(m, c, iv)
	a = m.M
	B = ng
	goto dL
u:
	nk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G11
	if nk != nl {
		goto dO
	}
	iD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if iD <= cI {
		goto bg
	}
	if cI <= iD>>1 {
		goto bg
	}
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = iE + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cI + 1
	nm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(nm+cI<<2))) = C
v:
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	nq = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[16])))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if iN == 0 {
		goto dQ
	}
	ns = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, iM)
	a = m.M
	T = ns
dR:
	iO = 542
	if T != 0 {
		goto dS
	}
	d6 = iO
	d7 = 0
	goto be
bj:
	if 1073741823 < d3 {
		C = cH
		goto u
	}
	iC = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iC
	if iC != 0 {
		C = cH
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = cH
	goto u
dT:
	nj = *(*int32)(unsafe.Add(a, uint32(B)))
	d3 = nj
	cH = iz
	goto bj
dM:
	nh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ni = m.G33
	if nh != ni {
		goto dU
	}
	ix = *(*int32)(unsafe.Add(a, uint32(B)))
	if ix <= 1073741823 {
		goto dV
	}
	C = B
	goto u
dU:
	iz = m.Env.PyObject_Str(m, B)
	a = m.M
	if iz != 0 {
		goto dT
	}
	iA = B
	goto dN
dV:
	iy = ix + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	d3 = iy
	cH = B
	goto bj
dO:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	d4 = 0
	cJ = m.Env.PyObject_VectorcallMethod(m, np, b+128, int32(-2147483646), d4)
	a = m.M
	if cJ == d4 {
		iX = d4
		goto bf
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto v
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iH
	if iH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto v
bg:
	iF = 0
	nn = m.Env.PyList_Append(m, q, C)
	a = m.M
	if iF <= nn {
		goto v
	}
	iX = iF
	goto bf
dQ:
	nt = m.Env.PyObject_GetAttr(m, c, iM)
	a = m.M
	T = nt
	goto dR
dS:
	iP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iP {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = iP + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	iQ = 0
	cK = m.Env.PyObject_VectorcallMethod(m, nv, b+128, int32(-2147483646), iQ)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iR {
		goto aa
	}
	d5 = iR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d5
	if d5 != 0 {
		iT = d5
		goto dX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iS {
		goto aa
	}
	iT = iS
dX:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if cK != 0 {
		goto dJ
	}
	d6 = iO
	d7 = iQ
	goto be
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.M
	var gJ, b, gK, cf, gL, gM, gN, cg, ch, aR, ba, ci, cj, ck, cl, cm int32
	var cn, bb, gO, gP, gQ, gR, bc, co, bd, cp, gS, cq, be, gT, cr, gU int32
	var cs, ct, cu, cv, cw, cx, cy, bf, n, aS, cz, cA, bg, gV, gW, ad int32
	var aT, s, gX, gY, cB, cC, gZ, cD, cE, bh, aL, g0, g1, bi, aU, bj int32
	var bk, aV, aW, bl, aX, bm, bn, g2, g3, cF, cG, aY, g4, aZ, cH, cI int32
	var g5, cJ, cK, cL, bo, g6, g7, g8, cM, g9, ha, bp, hb, hc, hd, he int32
	var bq, hf, hg, cN, hh, hi, br, hj, hk, hl, t, cO, hm, cP, ae, hn int32
	var ho, hp, cQ, cR, cS, cT, bs, hq, j, hr, hs, u, cU, ht, cV, af int32
	var hu, hv, hw, cW, cX, cY, cZ, bt, hx, hy, hz, v, c0, hA, c1, ag int32
	var hB, hC, hD, c2, c3, c4, c5, bu, hE, hF, hG, w, c6, hH, c7, ah int32
	var hI, hJ, hK, c8, c9, da, db, bv, hL, hM, hN, x, dc, hO, dd, ai int32
	var hP, hQ, hR, de, df, dg, dh, bw, hS, hT, hU, y, di, hV, dj, aj int32
	var hW, hX, hY, dk, dl, dm, dn, bx, hZ, h0, h1, z, do, h2, dp, ak int32
	var h3, h4, h5, dq, dr, ds, dt, by, h6, h7, h8, A, du, h9, dv, al int32
	var ia, ib, ic, dw, dx, dy, dz, bz, id, ie, ig, B, dA, ih, dB, am int32
	var ii, ij, ik, dC, dD, dE, dF, bA, il, im, in, C, dG, io, dH, an int32
	var ip, iq, ir, dI, dJ, dK, dL, bB, is, it, iu, D, dM, iv, dN, ao int32
	var iw, ix, iy, dO, dP, dQ, dR, bC, iz, iA, iB, E, dS, iC, dT, ap int32
	var iD, iE, iF, dU, dV, dW, dX, bD, iG, iH, iI, F, dY, iJ, dZ, aq int32
	var iK, iL, iM, d0, d1, d2, d3, bE, iN, iO, iP, G, d4, iQ, d5, ar int32
	var iR, iS, iT, d6, d7, d8, d9, bF, iU, iV, iW, H, ea, iX, eb, as int32
	var iY, iZ, i0, ec, ed, ee, ef, bG, i1, i2, i3, I, eg, i4, eh, at int32
	var i5, i6, i7, ei, ej, ek, el, bH, i8, i9, ja, J, em, jb, en, au int32
	var jc, jd, je, eo, ep, eq, er, bI, jf, jg, jh, K, es, ji, et, av int32
	var jj, jk, jl, eu, ev, ew, ex, bJ, jm, jn, jo, L, ey, jp, ez, aw int32
	var jq, jr, js, eA, eB, eC, eD, bK, jt, ju, jv, N, eE, jw, eF, ax int32
	var jx, jy, jz, eG, eH, eI, eJ, bL, jA, jB, jC, O, eK, jD, eL, ay int32
	var jE, jF, jG, eM, eN, eO, eP, bM, jH, jI, jJ, P, eQ, jK, eR, az int32
	var jL, jM, jN, eS, eT, eU, eV, bN, jO, jP, jQ, Q, eW, jR, eX, aA int32
	var jS, jT, jU, eY, eZ, e0, e1, bO, jV, jW, jX, R, e2, jY, e3, aB int32
	var jZ, j0, j1, e4, e5, e6, e7, bP, j2, j3, j4, S, e8, j5, e9, aC int32
	var j6, j7, j8, fa, fb, fc, fd, bQ, j9, ka, kb, T, fe, kc, ff, aD int32
	var kd, ke, kf, fg, fh, fi, fj, bR, kg, kh, ki, U, fk, kj, fl, aE int32
	var kk, kl, km, fm, fn, fo, fp, bS, kn, ko, kp, V, fq, kq, fr, aF int32
	var kr, ks, kt, fs, ft, fu, fv, bT, ku, kv, kw, W, fw, kx, fx, aG int32
	var ky, kz, kA, fy, fz, fA, fB, bU, kB, kC, kD, X, fC, kE, fD, aH int32
	var kF, kG, kH, fE, fF, fG, fH, aI, fI, fJ, kI, kJ, kK, fK, fL, h int32
	var i, e, g, f, fM, fN, a0, fO, fP, fQ, kL, kM, kN, bV, bW, fR int32
	var fS, d, c, kO, kP, kQ, kR, kS, aM, aN, kT, a1, fT, kU, a2, bX int32
	var aO, bY, bZ, b0, kV, kW, kX, kY, kZ, fU, fV, b1, fW, k0, a3, fX int32
	var p, b2, Y, fY, o, fZ, f0, b3, f1, f2, f3, f4, f5, f6, k1, k2 int32
	var f7, f8, f9, aJ, aK, k, a4, ga, gb, gc, gd, ge, gf, k3, Z, a5 int32
	var gg, gh, k4, q, gi, k5, a6, b4, aP, b5, b6, b7, k6, gj, gk, aQ int32
	var b8, k7, b9, gl, gm, gn, aa, k8, k9, gp, ca, cb, la, r, a7, cc int32
	var a8, gq, gr, cd, ab, gs, gt, gu, gv, gw, lb, lc, gx, ld, gy, gz int32
	var l, le, lf, gA, ac, lg, gB, gC, gD, gE, gF, lh, a9, li, gG, gH int32
	var lj, lk, gI, ce int32
	var ll, lm, ln, lo, lp int64
	_, _, _ = gS, k2, lg
	gJ = m.G0
	b = gJ - 240
	m.G0 = b
	gK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[32])))
	if cf == 0 {
		goto aH
	}
	if cf != l0 {
		goto aI
	}
	ce = 0
o:
	m.G0 = b + 240
	return ce
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + 1
aJ:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[33]))) = aR
	ba = 0
	if aR != 0 {
		goto aK
	}
	d = ba
	c = 1
a:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[32])))
	if kP == 0 {
		goto aL
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[33])))
	if d^1|base.B2i32(kR == 0) != 0 {
		goto e
	}
	kS = m.G1
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[34])))
	if aN == 0 {
		goto h
	}
	kT = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[35])))
	if a1 < 1 {
		goto p
	}
	fT = a1 + -1
	kU = *(*int32)(unsafe.Add(a, uint32(aN+fT<<3)+4))
	if kU < c {
		goto h
	}
	if a1 == 1 {
		goto p
	}
	a2 = 0
	bX = fT
aM:
	aO = int32(uint32(bX-a2)>>1) + a2
	bY = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+4))
	if c < bY {
		bZ = a2
		b0 = aO
		goto aN
	}
	if c <= bY {
		b1 = aO
		goto aO
	}
	bZ = aO + 1
	b0 = bX
aN:
	if bZ < b0 {
		a2 = bZ
		bX = b0
		goto aM
	}
	fU = aO
	fV = bY
aP:
	b1 = fU + base.B2i32(fV < c)
aO:
	if a1 <= b1 {
		goto h
	}
	fW = aN + b1<<3
	k0 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	if k0 != c {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fX {
		l = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX + 1
	l = a3
d:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[33])))
	gA = 0
	ac = m.Env.PyFrame_New(m, aM, l, lf, gA)
	a = m.M
	if ac == gA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = c
	lg = m.Env.PyTraceBack_Here(m, ac)
	a = m.M
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ac == 0 {
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gD {
		goto e
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gE
	if gE != 0 {
		goto e
	}
	gF = ac
aR:
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
e:
	lh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[32])))
	if a9 == 0 {
		goto f
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[32]))) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
f:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[32])))
	if lk != 0 {
		goto aS
	}
	gI = -1
aT:
	ce = gI
	goto o
aI:
	gL = m.G1
	gM = m.G6
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+100926)
	a = m.M
	ce = -1
	goto o
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci + 1
aU:
	cj = m.G1
	ck = m.Env.PyImport_AddModuleRef(m, cj+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[36]))) = ck
	if ck == 0 {
		d = ba
		c = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[37]))) = cm
	if cm == 0 {
		d = ba
		c = 1
		goto a
	}
	cn = 0
	bb = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	gQ = m.Env.PyObject_SetAttrString(m, gO, bb+88690, gP)
	a = m.M
	if !(cn <= gQ) {
		d = cn
		c = 1
		goto a
	}
	gR = m.G7
	bc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if bc&-65536 == 51314688 {
		goto aV
	}
	co = 16
	*(*int32)(unsafe.Add(a, uint32(b+co))) = int32(uint32(bc) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bc)>>(uint(co)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd + 14574
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 58180
	cp = b + 32
	gS = m.Env.PyOS_snprintf(m, cp, int32(200), bd+79676, b)
	a = m.M
	cq = 1
	be = 0
	gT = m.Env.PyErr_WarnEx(m, be, cp, cq)
	a = m.M
	if gT < be {
		d = be
		c = cq
		goto a
	}
aV:
	cr = 0
	gU = m.G1
	cs = m.Env.PyTuple_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[38]))) = cs
	if cs == 0 {
		d = cr
		c = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+107542, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39]))) = cv
	if cv == 0 {
		d = ct
		c = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+107542, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[40]))) = cy
	if cy == 0 {
		d = cw
		c = 1
		goto a
	}
	bf = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bf, int32(792))
	a = m.M
	if n == bf {
		d = bf
		c = 1
		goto a
	}
	aS = n + 16
	cz = 0
	cA = cz
	bg = cz
aW:
	gV = m.G1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+275664+bg))))
	ad = cA
	aT = gW | 65280
	s = bg + 1
aX:
	if aT&1 == 0 {
		goto aY
	}
	gX = m.G1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+275664+s))))
	*(*uint8)(unsafe.Add(a, uint32(aS+ad))) = uint8(gY)
	cB = 1
	aV = ad + cB
	aW = s + cB
aZ:
	if 792 <= uint32(aV) {
		goto a0
	}
	if aT&512 == 0 {
		cA = aV
		bg = aW
		goto aW
	}
	ad = aV
	aT = int32(uint32(aT) >> 1)
	s = aW
	goto aX
a0:
	if aW != 515 {
		goto a1
	}
	bl = 0
	aX = bl
	bm = bl
	bn = bl
a2:
	g2 = m.G1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+275488+aX))))
	cF = g3 & 63
	cG = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aS+bm, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	if aY == cG {
		aZ = aY
		goto r
	}
	if uint32(bn) < 4 {
		aZ = aY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = g4
r:
	if aZ != 0 {
		goto a3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	d = 0
	c = 1
	goto a
aY:
	cC = s + 2
	gZ = m.G1
	cD = gZ + 275664 + s
	cE = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	bh = cE & 255
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	if cE <= -1 {
		goto a4
	}
	bi = cC
	aU = aL
	bj = bh
s:
	bk = aU + 3
	if bk == 0 {
		goto a5
	}
	base.MemoryCopy(m, aS+ad, aS+(ad-(bj+aU))+-3, bk)
a5:
	aV = bk + ad
	aW = bi
	goto aZ
a4:
	if !(base.I32_extend8_s(aL) < 0) {
		bi = cC
		aU = aL & 31
		bj = aL<<2&384 + bh
		goto s
	}
	g0 = m.G1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+275664+s+2))))
	bi = s + 3
	aU = g1
	bj = aL<<7&16256 + bh
	goto s
a1:
	kL = m.G1
	kM = m.G6
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	m.Env.PyErr_SetString(m, kN, kL+78180)
	a = m.M
	bV = 0
	bW = 1
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		d = bV
		c = bW
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		d = bV
		c = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = bV
	c = bW
	goto a
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bo = 24
a7:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+936452+bo)))
	g8 = m.Env.PyObject_Hash(m, g7)
	a = m.M
	if g8 == -1 {
		goto i
	}
	cM = bo + 4
	if cM != 196 {
		bo = cM
		goto a7
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[41])))
	if ha == 0 {
		goto a8
	}
	bp = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[32])))
	hc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[42])))
	hd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[43])))
	he = m.Env.PyObject_SetAttr(m, hb, hc, hd)
	a = m.M
	if he < 0 {
		goto g
	}
a8:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto g
	}
	hf = m.G1
	hg = m.Env.PyDict_GetItemString(m, bq, hf+14574)
	a = m.M
	if hg != 0 {
		goto a9
	}
	cN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[32])))
	hi = m.Env.PyDict_SetItemString(m, bq, cN+14574, hh)
	a = m.M
	if hi < 0 {
		goto g
	}
a9:
	br = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[45])))
	hl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[46])))
	t = Fn3374(m, hk, b+32, hl)
	a = m.M
	if t == 0 {
		goto g
	}
	cO = 1
	hm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[44])))
	ae = Fn3375(m, t, cP)
	a = m.M
	if ae == 0 {
		h = cO
		i = t
		goto c
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	hp = m.Env.PyDict_SetItem(m, ho, cP, ae)
	a = m.M
	if hp < 0 {
		e = cO
		g = t
		f = ae
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bs = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	j = 1
	hr = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[45])))
	hs = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[46])))
	u = Fn3374(m, hr, b+32, hs)
	a = m.M
	if u != 0 {
		goto ba
	}
	d = j
	c = 2
	goto a
a3:
	g5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g5+936452+aX+24))) = aZ
	cJ = bn + 1
	if cJ != 43 {
		aX = aX + 4
		bm = bm + cF
		bn = cJ
		goto a2
	}
	goto a6
g:
	fQ = 1
	d = fQ
	c = fQ
	goto a
b:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a0 = 1
	if f == 0 {
		d = a0
		c = e
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		d = a0
		c = e
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		d = a0
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = a0
	c = e
	goto a
c:
	e = h
	g = i
	f = 0
	goto b
ba:
	cU = 2
	ht = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[47])))
	af = Fn3375(m, u, cV)
	a = m.M
	if af == 0 {
		h = cU
		i = u
		goto c
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[33])))
	hw = m.Env.PyDict_SetItem(m, hv, cV, af)
	a = m.M
	if hw < 0 {
		e = cU
		g = u
		f = af
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bt = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[45])))
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46])))
	v = Fn3374(m, hy, b+32, hz)
	a = m.M
	if v == 0 {
		d = j
		c = 3
		goto a
	}
	c0 = 3
	hA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[48])))
	ag = Fn3375(m, v, c1)
	a = m.M
	if ag == 0 {
		h = c0
		i = v
		goto c
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[33])))
	hD = m.Env.PyDict_SetItem(m, hC, c1, ag)
	a = m.M
	if hD < 0 {
		e = c0
		g = v
		f = ag
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bu = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[45])))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[46])))
	w = Fn3374(m, hF, b+32, hG)
	a = m.M
	if w == 0 {
		d = j
		c = 4
		goto a
	}
	c6 = 4
	hH = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[49])))
	ah = Fn3375(m, w, c7)
	a = m.M
	if ah == 0 {
		h = c6
		i = w
		goto c
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[33])))
	hK = m.Env.PyDict_SetItem(m, hJ, c7, ah)
	a = m.M
	if hK < 0 {
		e = c6
		g = w
		f = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto B
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bv = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[46])))
	x = Fn3374(m, hM, b+32, hN)
	a = m.M
	if x == 0 {
		d = j
		c = 7
		goto a
	}
	dc = 7
	hO = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[50])))
	ai = Fn3375(m, x, dd)
	a = m.M
	if ai == 0 {
		h = dc
		i = x
		goto c
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[33])))
	hR = m.Env.PyDict_SetItem(m, hQ, dd, ai)
	a = m.M
	if hR < 0 {
		e = dc
		g = x
		f = ai
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bw = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[45])))
	hU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[46])))
	y = Fn3374(m, hT, b+32, hU)
	a = m.M
	if y == 0 {
		d = j
		c = 8
		goto a
	}
	di = 8
	hV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[51])))
	aj = Fn3375(m, y, dj)
	a = m.M
	if aj == 0 {
		h = di
		i = y
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[33])))
	hY = m.Env.PyDict_SetItem(m, hX, dj, aj)
	a = m.M
	if hY < 0 {
		e = di
		g = y
		f = aj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bx = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[46])))
	z = Fn3374(m, h0, b+32, h1)
	a = m.M
	if z == 0 {
		d = j
		c = 11
		goto a
	}
	do = 11
	h2 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[52])))
	ak = Fn3375(m, z, dp)
	a = m.M
	if ak == 0 {
		h = do
		i = z
		goto c
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[33])))
	h5 = m.Env.PyDict_SetItem(m, h4, dp, ak)
	a = m.M
	if h5 < 0 {
		e = do
		g = z
		f = ak
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	by = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[45])))
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	A = Fn3374(m, h7, b+32, h8)
	a = m.M
	if A == 0 {
		d = j
		c = 12
		goto a
	}
	du = 12
	h9 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[53])))
	al = Fn3375(m, A, dv)
	a = m.M
	if al == 0 {
		h = du
		i = A
		goto c
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[33])))
	ic = m.Env.PyDict_SetItem(m, ib, dv, al)
	a = m.M
	if ic < 0 {
		e = du
		g = A
		f = al
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bz = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	ig = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[46])))
	B = Fn3374(m, ie, b+32, ig)
	a = m.M
	if B == 0 {
		d = j
		c = 13
		goto a
	}
	dA = 13
	ih = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[54])))
	am = Fn3375(m, B, dB)
	a = m.M
	if am == 0 {
		h = dA
		i = B
		goto c
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[33])))
	ik = m.Env.PyDict_SetItem(m, ij, dB, am)
	a = m.M
	if ik < 0 {
		e = dA
		g = B
		f = am
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	bA = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	in = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	C = Fn3374(m, im, b+32, in)
	a = m.M
	if C == 0 {
		d = j
		c = 16
		goto a
	}
	dG = 16
	io = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55])))
	an = Fn3375(m, C, dH)
	a = m.M
	if an == 0 {
		h = dG
		i = C
		goto c
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[33])))
	ir = m.Env.PyDict_SetItem(m, iq, dH, an)
	a = m.M
	if ir < 0 {
		e = dG
		g = C
		f = an
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto O
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	bB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[45])))
	iu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[46])))
	D = Fn3374(m, it, b+32, iu)
	a = m.M
	if D == 0 {
		d = j
		c = 19
		goto a
	}
	dM = 19
	iv = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[56])))
	ao = Fn3375(m, D, dN)
	a = m.M
	if ao == 0 {
		h = dM
		i = D
		goto c
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[33])))
	iy = m.Env.PyDict_SetItem(m, ix, dN, ao)
	a = m.M
	if iy < 0 {
		e = dM
		g = D
		f = ao
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[45])))
	iB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[46])))
	E = Fn3374(m, iA, b+32, iB)
	a = m.M
	if E == 0 {
		d = j
		c = 20
		goto a
	}
	dS = 20
	iC = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[57])))
	ap = Fn3375(m, E, dT)
	a = m.M
	if ap == 0 {
		h = dS
		i = E
		goto c
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[33])))
	iF = m.Env.PyDict_SetItem(m, iE, dT, ap)
	a = m.M
	if iF < 0 {
		e = dS
		g = E
		f = ap
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	bD = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[45])))
	iI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[46])))
	F = Fn3374(m, iH, b+32, iI)
	a = m.M
	if F == 0 {
		d = j
		c = 21
		goto a
	}
	dY = 21
	iJ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[58])))
	aq = Fn3375(m, F, dZ)
	a = m.M
	if aq == 0 {
		h = dY
		i = F
		goto c
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[33])))
	iM = m.Env.PyDict_SetItem(m, iL, dZ, aq)
	a = m.M
	if iM < 0 {
		e = dY
		g = F
		f = aq
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d2 {
		goto U
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
	iP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	G = Fn3374(m, iO, b+32, iP)
	a = m.M
	if G == 0 {
		d = j
		c = 22
		goto a
	}
	d4 = 22
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[59])))
	ar = Fn3375(m, G, d5)
	a = m.M
	if ar == 0 {
		h = d4
		i = G
		goto c
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[33])))
	iT = m.Env.PyDict_SetItem(m, iS, d5, ar)
	a = m.M
	if iT < 0 {
		e = d4
		g = G
		f = ar
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto V
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	bF = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[60])))
	iW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61])))
	H = Fn3374(m, iV, b+32, iW)
	a = m.M
	if H == 0 {
		d = j
		c = 23
		goto a
	}
	ea = 23
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[62])))
	as = Fn3375(m, H, eb)
	a = m.M
	if as == 0 {
		h = ea
		i = H
		goto c
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[33])))
	i0 = m.Env.PyDict_SetItem(m, iZ, eb, as)
	a = m.M
	if i0 < 0 {
		e = ea
		g = H
		f = as
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	bG = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[60])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[61])))
	I = Fn3374(m, i2, b+32, i3)
	a = m.M
	if I == 0 {
		d = j
		c = 24
		goto a
	}
	eg = 24
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[63])))
	at = Fn3375(m, I, eh)
	a = m.M
	if at == 0 {
		h = eg
		i = I
		goto c
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[33])))
	i7 = m.Env.PyDict_SetItem(m, i6, eh, at)
	a = m.M
	if i7 < 0 {
		e = eg
		g = I
		f = at
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto aa
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	bH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[60])))
	ja = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[61])))
	J = Fn3374(m, i9, b+32, ja)
	a = m.M
	if J == 0 {
		d = j
		c = 25
		goto a
	}
	em = 25
	jb = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[64])))
	au = Fn3375(m, J, en)
	a = m.M
	if au == 0 {
		h = em
		i = J
		goto c
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[33])))
	je = m.Env.PyDict_SetItem(m, jd, en, au)
	a = m.M
	if je < 0 {
		e = em
		g = J
		f = au
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	bI = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[60])))
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	K = Fn3374(m, jg, b+32, jh)
	a = m.M
	if K == 0 {
		d = j
		c = 26
		goto a
	}
	es = 26
	ji = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[65])))
	av = Fn3375(m, K, et)
	a = m.M
	if av == 0 {
		h = es
		i = K
		goto c
	}
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[33])))
	jl = m.Env.PyDict_SetItem(m, jk, et, av)
	a = m.M
	if jl < 0 {
		e = es
		g = K
		f = av
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto ad
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	bJ = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[60])))
	jo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[61])))
	L = Fn3374(m, jn, b+32, jo)
	a = m.M
	if L == 0 {
		d = j
		c = 27
		goto a
	}
	ey = 27
	jp = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[66])))
	aw = Fn3375(m, L, ez)
	a = m.M
	if aw == 0 {
		h = ey
		i = L
		goto c
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[33])))
	js = m.Env.PyDict_SetItem(m, jr, ez, aw)
	a = m.M
	if js < 0 {
		e = ey
		g = L
		f = aw
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto af
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	bK = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[60])))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[61])))
	N = Fn3374(m, ju, b+32, jv)
	a = m.M
	if N == 0 {
		d = j
		c = 28
		goto a
	}
	eE = 28
	jw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[67])))
	ax = Fn3375(m, N, eF)
	a = m.M
	if ax == 0 {
		h = eE
		i = N
		goto c
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[33])))
	jz = m.Env.PyDict_SetItem(m, jy, eF, ax)
	a = m.M
	if jz < 0 {
		e = eE
		g = N
		f = ax
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto ah
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto ai
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bL = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	jC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[61])))
	O = Fn3374(m, jB, b+32, jC)
	a = m.M
	if O == 0 {
		d = j
		c = 29
		goto a
	}
	eK = 29
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[68])))
	ay = Fn3375(m, O, eL)
	a = m.M
	if ay == 0 {
		h = eK
		i = O
		goto c
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[33])))
	jG = m.Env.PyDict_SetItem(m, jF, eL, ay)
	a = m.M
	if jG < 0 {
		e = eK
		g = O
		f = ay
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	bM = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[60])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[61])))
	P = Fn3374(m, jI, b+32, jJ)
	a = m.M
	if P == 0 {
		d = j
		c = 30
		goto a
	}
	eQ = 30
	jK = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[69])))
	az = Fn3375(m, P, eR)
	a = m.M
	if az == 0 {
		h = eQ
		i = P
		goto c
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[33])))
	jN = m.Env.PyDict_SetItem(m, jM, eR, az)
	a = m.M
	if jN < 0 {
		e = eQ
		g = P
		f = az
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	bN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[60])))
	jQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[61])))
	Q = Fn3374(m, jP, b+32, jQ)
	a = m.M
	if Q == 0 {
		d = j
		c = 31
		goto a
	}
	eW = 31
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[70])))
	aA = Fn3375(m, Q, eX)
	a = m.M
	if aA == 0 {
		h = eW
		i = Q
		goto c
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[33])))
	jU = m.Env.PyDict_SetItem(m, jT, eX, aA)
	a = m.M
	if jU < 0 {
		e = eW
		g = Q
		f = aA
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto an
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	bO = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[60])))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[61])))
	R = Fn3374(m, jW, b+32, jX)
	a = m.M
	if R == 0 {
		d = j
		c = 32
		goto a
	}
	e2 = 32
	jY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[71])))
	aB = Fn3375(m, R, e3)
	a = m.M
	if aB == 0 {
		h = e2
		i = R
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[33])))
	j1 = m.Env.PyDict_SetItem(m, j0, e3, aB)
	a = m.M
	if j1 < 0 {
		e = e2
		g = R
		f = aB
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e4 {
		goto ap
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5
	if e5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	bP = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[60])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[61])))
	S = Fn3374(m, j3, b+32, j4)
	a = m.M
	if S == 0 {
		d = j
		c = 33
		goto a
	}
	e8 = 33
	j5 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[72])))
	aC = Fn3375(m, S, e9)
	a = m.M
	if aC == 0 {
		h = e8
		i = S
		goto c
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[33])))
	j8 = m.Env.PyDict_SetItem(m, j7, e9, aC)
	a = m.M
	if j8 < 0 {
		e = e8
		g = S
		f = aC
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto ar
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[60])))
	kb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[61])))
	T = Fn3374(m, ka, b+32, kb)
	a = m.M
	if T == 0 {
		d = j
		c = 34
		goto a
	}
	fe = 34
	kc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[73])))
	aD = Fn3375(m, T, ff)
	a = m.M
	if aD == 0 {
		h = fe
		i = T
		goto c
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[33])))
	kf = m.Env.PyDict_SetItem(m, ke, ff, aD)
	a = m.M
	if kf < 0 {
		e = fe
		g = T
		f = aD
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fi {
		goto au
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fj
	if fj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	bR = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[60])))
	ki = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
	U = Fn3374(m, kh, b+32, ki)
	a = m.M
	if U == 0 {
		d = j
		c = 35
		goto a
	}
	fk = 35
	kj = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[74])))
	aE = Fn3375(m, U, fl)
	a = m.M
	if aE == 0 {
		h = fk
		i = U
		goto c
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[33])))
	km = m.Env.PyDict_SetItem(m, kl, fl, aE)
	a = m.M
	if km < 0 {
		e = fk
		g = U
		f = aE
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		goto aw
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	bS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	kp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[61])))
	V = Fn3374(m, ko, b+32, kp)
	a = m.M
	if V == 0 {
		d = j
		c = 36
		goto a
	}
	fq = 36
	kq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[75])))
	aF = Fn3375(m, V, fr)
	a = m.M
	if aF == 0 {
		h = fq
		i = V
		goto c
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[33])))
	kt = m.Env.PyDict_SetItem(m, ks, fr, aF)
	a = m.M
	if kt < 0 {
		e = fq
		g = V
		f = aF
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fs {
		goto ax
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	bT = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[60])))
	kw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[61])))
	W = Fn3374(m, kv, b+32, kw)
	a = m.M
	if W == 0 {
		d = j
		c = 37
		goto a
	}
	fw = 37
	kx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[76])))
	aG = Fn3375(m, W, fx)
	a = m.M
	if aG == 0 {
		h = fw
		i = W
		goto c
	}
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[33])))
	kA = m.Env.PyDict_SetItem(m, kz, fx, aG)
	a = m.M
	if kA < 0 {
		e = fw
		g = W
		f = aG
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aA:
	bU = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	kD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61])))
	X = Fn3374(m, kC, b+32, kD)
	a = m.M
	if X == 0 {
		d = j
		c = 38
		goto a
	}
	fC = 38
	kE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[77])))
	aH = Fn3375(m, X, fD)
	a = m.M
	if aH == 0 {
		h = fC
		i = X
		goto c
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[33])))
	kH = m.Env.PyDict_SetItem(m, kG, fD, aH)
	a = m.M
	if kH < 0 {
		e = fC
		g = X
		f = aH
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto aB
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	fI = 0
	fJ = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[33])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[78])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, aI)
	a = m.M
	if !(fI <= kK) {
		e = 1
		g = aI
		f = fI
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fK {
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fL
	if fL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = b2
	if p == b2 {
		goto bb
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fY + 1
bc:
	o = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if o == 0 {
		goto aD
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fZ + 1
aD:
	f0 = m.G1
	b3 = m.Env.PyCode_NewEmpty(m, f0+3195, f0+14569, c)
	a = m.M
	if b3 != 0 {
		goto bd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f1 {
		goto aE
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f2
	if f2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	f3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	if o == 0 {
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f5 {
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f6
	if f6 == 0 {
		gF = o
		goto aR
	}
	goto e
p:
	kZ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fU = 0
	fV = kZ
	goto aP
aL:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV != 0 {
		goto f
	}
	kW = m.G1
	kX = m.G3
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+14569)
	a = m.M
	goto f
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = p
	if a4 == 0 {
		goto k
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto k
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
k:
	if aK == 0 {
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	if aJ == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ge {
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gf
	if gf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	k3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[34])))
	if Z != 0 {
		goto be
	}
	a5 = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if a5 == 0 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a5))) = k
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[34]))) = a5
	*(*int64)(unsafe.Add(a, uint32(gg)+uint32(_consts[35]))) = 274877906945
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gh + 1
	l = k
	goto d
bb:
	f7 = 0
	f8 = m.G1
	f9 = m.Env.PyCode_NewEmpty(m, f8+3195, f8+14569, c)
	a = m.M
	if f9 == f7 {
		goto e
	}
	aJ = f7
	aK = b2
	k = f9
	goto j
bd:
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if k1 == o {
		aJ = o
		aK = Y
		k = b3
		goto j
	}
	k2 = m.Env.PyException_SetTraceback(m, p, o)
	a = m.M
	aJ = o
	aK = Y
	k = b3
	goto j
be:
	k4 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[35])))
	if q < 1 {
		goto aG
	}
	gi = q + -1
	k5 = *(*int32)(unsafe.Add(a, uint32(Z+gi<<3)+4))
	if k5 < c {
		aa = q
		goto n
	}
	if q == 1 {
		goto aG
	}
	a6 = 0
	b4 = gi
bf:
	aP = int32(uint32(b4-a6)>>1) + a6
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+aP<<3)+4))
	if c < b5 {
		b6 = a6
		b7 = aP
		goto bg
	}
	if c <= b5 {
		aQ = aP
		goto bh
	}
	b6 = aP + 1
	b7 = b4
bg:
	if b6 < b7 {
		a6 = b6
		b4 = b7
		goto bf
	}
	gj = aP
	gk = b5
bi:
	aQ = gj + base.B2i32(gk < c)
bh:
	if q <= aQ {
		aa = aQ
		goto n
	}
	b8 = Z + aQ<<3
	k7 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if k7 != c {
		aa = aQ
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gl + 1
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gm {
		l = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gn
	if gn != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = k
	goto d
n:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[79])))
	if q != k9 {
		r = q
		a7 = Z
		goto bk
	}
	gp = q + 64
	ca = m.Env.PyMem_Realloc(m, Z, gp<<3)
	a = m.M
	if ca == 0 {
		l = k
		goto d
	}
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[79]))) = gp
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34]))) = ca
	la = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	r = la
	a7 = ca
bk:
	if r <= aa {
		gx = r
		goto bl
	}
	cc = (r - aa) & 3
	if cc == 0 {
		cd = r
		goto bm
	}
	a8 = r<<3 + a7 + -8
	gq = cc
bn:
	ll = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8+8))) = ll
	gr = gq + -1
	if gr != 0 {
		a8 = a8 + -8
		gq = gr
		goto bn
	}
	cd = r - cc
bm:
	if 4294967292 < uint32(aa-r) {
		goto bo
	}
	ab = cd<<3 + a7 + -32
	gs = cd
bp:
	gt = ab + 24
	lm = *(*int64)(unsafe.Add(a, uint32(gt)))
	*(*int64)(unsafe.Add(a, uint32(ab+32))) = lm
	gu = ab + 16
	ln = *(*int64)(unsafe.Add(a, uint32(gu)))
	gv = ab + 8
	lo = *(*int64)(unsafe.Add(a, uint32(gv)))
	*(*int64)(unsafe.Add(a, uint32(gu))) = lo
	*(*int64)(unsafe.Add(a, uint32(gt))) = ln
	lp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(gv))) = lp
	gw = gs + -4
	if aa < gw {
		ab = ab + -32
		gs = gw
		goto bp
	}
bo:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[35])))
	gx = lc
bl:
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[35]))) = gx + 1
	gy = a7 + aa<<3
	*(*int32)(unsafe.Add(a, uint32(gy))) = k
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = c
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gz + 1
	l = k
	goto d
aG:
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gj = 0
	gk = k6
	goto bi
aS:
	gI = 0
	goto aT
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4740(m, l0, l1, 0)
	return a
}
func Fn5816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, jo, b, jp, dh, di, ea, jq, jr, R, cd, js, jt, ju, ce, eb int32
	var a8, ec, cf, ed, jv, ee, ef, a9, jw, cg, jx, jy, jz, eg, eh, jA int32
	var ei, ej, ek, el, em, en, f, eo, jB, dj, jC, ba, ep, eq, jD, jE int32
	var jF, er, F, jG, jH, dk, dl, es, et, eu, ev, ap, bb, ew, ex, ey int32
	var d, ez, eA, eB, eC, eD, l, u, eE, dm, aq, S, eF, jI, eG, jJ int32
	var jK, e, O, jL, eH, bc, ch, bd, dn, g, G, H, C, I, jM, eI int32
	var jN, jO, jP, jQ, k, eJ, jR, jS, eK, eL, ci, eM, jT, do, cj, eN int32
	var jU, eO, dp, eP, eQ, be, jV, jW, jX, jY, dq, eR, eS, eT, jZ, j0 int32
	var j1, ck, eU, cl, eV, dr, eW, eX, eY, ds, eZ, bf, bg, bh, e0, e1 int32
	var r, e2, e3, j2, e4, j3, cm, ar, j4, as, j5, bi, j6, j7, e5, e6 int32
	var e7, e8, e9, fa, i, j, c, fb, fc, fd, fe, ff, fg, fh, j8, dt int32
	var j9, bj, fi, fj, ka, kb, kc, fk, J, kd, ke, du, dv, fl, fm, fn int32
	var fo, T, at, fp, fq, kf, U, fr, n, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, kg, kh, ki, fG, kj, fH, kk, kl int32
	var v, fI, km, fJ, kn, fK, ko, kp, au, kq, kr, co, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, ks, fT, kt, fU, ku, kv, s, fV, kw, fW, kx, fX int32
	var ky, kz, av, kA, kB, cp, fY, fZ, f0, f1, f2, f3, f4, f5, kC, f6 int32
	var kD, f7, kE, kF, t, f8, kG, f9, kH, ga, kI, kJ, aw, gb, kK, kL int32
	var cq, gc, gd, ge, gf, gg, gh, gi, gj, kM, gk, kN, gl, kO, kP, w int32
	var gm, kQ, gn, kR, gp, kS, kT, ax, kU, kV, cr, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, kW, kX, gA, gB, gC, cs, gD, gE, gF, kY, dw int32
	var kZ, bk, gG, gH, k0, k1, k2, gI, K, k3, k4, dx, dy, gJ, gK, gL int32
	var gM, ay, V, gN, gO, k5, W, gP, x, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, k6, k7, g0, g1, g2, g3, g4, ct, k8, g5, k9, cu, cv int32
	var dz, cw, g6, p, cx, bl, y, h, la, lb, g7, lc, dA, g8, dB, g9 int32
	var dC, ha, dD, hb, hc, ld, le, lf, hd, he, lg, lh, li, lj, hf, hg int32
	var hh, lk, dE, ll, bm, hi, hj, lm, ln, lo, hk, D, lp, lq, cy, bn int32
	var hl, hm, hn, ho, lr, hp, dF, ls, hq, hr, X, bo, bp, hs, ht, E int32
	var hu, hv, hw, hx, hy, hz, lt, lu, lv, lw, hA, hB, hC, hD, hE, hF int32
	var lx, hG, ly, hH, lz, lA, q, z, hI, dG, hJ, lB, hK, lC, lD, hL int32
	var cz, hM, lE, hN, lF, lG, lH, dH, cA, hO, hP, hQ, hR, hS, hT, lI int32
	var hU, lJ, hV, lK, lL, az, hW, lM, lN, L, hX, hY, hZ, cB, h0, lO int32
	var h1, h2, Y, lP, lQ, h3, h4, h5, h6, P, h7, h8, lR, bq, lS, lT int32
	var lU, lV, lW, aA, h9, ia, ib, ic, lX, id, br, dI, ie, ig, ih, ii int32
	var ij, ik, il, cC, cD, cE, cF, Z, o, im, in, io, lY, ip, aa, lZ int32
	var l4, iq, cG, ir, l5, is, l6, l7, l8, dJ, cH, it, iu, iv, iw, ix int32
	var iy, iz, bs, iA, iB, iC, iD, iE, iF, iG, iH, bt, bu, bv, bw, dK int32
	var iI, iJ, dL, dM, dN, dO, dP, dQ, A, B, dR, dS, dT, iK, iL, l9 int32
	var ma, mb, mc, md, dU, dV, cI, cJ, cK, aB, cL, cM, cN, cO, cP, cQ int32
	var iM, iN, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, dW, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, iO, iP, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, iQ, iR int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, iS, iT, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, iU, iV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, iW, iX, iY, iZ, i0, aW, aX, aY, aZ, a0, a1 int32
	var b8, a2, a3, a4, a5, a6, a7, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, b9, ca, jj, Q, N, ao, jk int32
	var jl, df, jm, jn, cb, cc int32
	var me, dg int64
	_, _, _, _, _, _, _ = ju, jw, jz, jY, j1, lP, md
	d9 = 0
	jo = m.G0
	b = jo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d9
	jp = m.G1
	me = *(*int64)(unsafe.Add(a, uint32(jp)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = me
	if l3 == d9 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dh < 0 {
		goto b
	}
	if dh == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg + 81023
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg + 107542
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cg+106922, b+48)
	a = m.M
b:
	en = m.G1
	Fn5720(m, en+81001, 99, en+1906)
	a = m.M
	cb = 0
	cc = b
h:
	m.G0 = cc + 128
	return cb
d:
	jk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jk {
		goto T
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jl
	if jl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	df = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if df == 0 {
		cb = Q
		cc = N
		goto h
	}
	jm = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jm {
		cb = Q
		cc = N
		goto h
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jn
	if jn != 0 {
		cb = Q
		cc = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	cb = Q
	cc = N
	goto h
e:
	jj = m.G1
	Fn5720(m, jj+81001, b9, jj+1906)
	a = m.M
	Q = 0
	N = b
	ao = ca
	goto d
U:
	eo = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[81])))
	dj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[82])))
	jC = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, jB, dj, jC)
	a = m.M
	if ba == 0 {
		goto bi
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ep {
		F = ba
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ep + 1
	F = ba
V:
	jG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jH = m.G32
	if jG == jH {
		goto bj
	}
	ap = 0
	bb = F
	ew = b + 116
	ex = -2147483648
bk:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	d = Fn5718(m, bb, ew, ex)
	a = m.M
	if ap == ey {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	eB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eB {
		goto W
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eC
	if eC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	if d != 0 {
		goto bl
	}
	b9 = 100
	ca = f
	goto e
X:
	jA = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	ei = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if ei != 0 {
		f = ei
		goto U
	}
	ej = 99
	ek = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < el {
		b9 = ej
		ca = ek
		goto e
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = el + 1
	b9 = ej
	ca = em
	goto e
bm:
	if R == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
r:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[83])))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[84])))
	if ed < 1 {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if jv != 12 {
		goto X
	}
	ee = m.G1
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[84]))) = ef
	a9 = *(*int32)(unsafe.Add(a, uint32(ee+957476+ef<<2)+1868))
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	jw = m.Env.PyObject_Init(m, a9, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, a9)
	a = m.M
	f = a9
	goto U
R:
	if l2 != 1 {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	a8 = ce
	goto r
S:
	jq = m.G1
	jr = Fn5817(m, l3, l1+l2<<2, b+112, b+108, l2, dh, jq+81023)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr < 0 {
		goto bm
	}
	if l2 != 0 {
		a8 = R
		goto r
	}
	if R != 0 {
		a8 = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 81023
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 107542
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, cd+106922, b+80)
	a = m.M
	goto b
bg:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ea {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ea + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	goto S
bi:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto Y
	}
	jD = m.G20
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, eq, jE)
	a = m.M
	if jF != 0 {
		goto bp
	}
	b9 = 100
	ca = f
	goto e
Y:
	er = Fn5723(m, dj)
	a = m.M
	if er != 0 {
		F = er
		goto V
	}
	b9 = 100
	ca = f
	goto e
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	dk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bq:
	et = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < et {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = et + 1
br:
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	ap = dl
	bb = dk
	ew = b + 112
	ex = 1
	goto bk
bl:
	eD = 0
	l = m.Env.PyList_New(m, eD)
	a = m.M
	if l != 0 {
		goto bs
	}
	iX = 101
bt:
	iY = iX
	iZ = 0
bu:
	i0 = m.G1
	Fn5720(m, i0+81001, iY, i0+1906)
	a = m.M
	aW = 0
	aX = aW
	aY = b
	aZ = aW
	a0 = f
	a1 = aW
	b8 = d
	a2 = eD
	a3 = l
	a4 = iZ
	a5 = aW
	a6 = aW
	a7 = aW
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i1 {
		goto ab
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i2
	if i2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ab:
	if a3 == 0 {
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i3 {
		goto s
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i4
	if i4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a4 == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto w
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a6 == 0 {
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jd {
		goto x
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = je
	if je != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jf {
		goto y
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jg
	if jg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if aZ == 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jh {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ji
	if ji != 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Q = aX
	N = aY
	ao = a0
	goto d
bs:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		iX = 102
		goto bt
	}
	eE = 0
	dm = m.Env.PyList_New(m, eE)
	a = m.M
	if dm == 0 {
		iY = 103
		iZ = u
		goto bu
	}
	aq = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aq != 0 {
		goto bv
	}
	S = 0
	cI = S
	cJ = eE
	cK = S
	aB = dm
	cL = S
	cM = S
	cN = 103
	cO = S
	cP = S
	cQ = S
z:
	iM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iM {
		goto ac
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iN
	if iN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	cR = cI
	cS = cL
	cT = 0
	cU = cK
	cV = cJ
	cW = cN
	cX = cO
	cY = cQ
	cZ = cM
	c0 = cP
ad:
	dW = 0
	if cS == dW {
		aC = cR
		aD = cT
		aE = cU
		aF = dW
		aG = cV
		aH = cW
		aI = cX
		aJ = cY
		aK = cZ
		aL = c0
		goto i
	}
	bx = cR
	by = cS
	bz = cT
	bA = cU
	bB = dW
	bC = cV
	bD = cW
	bE = cX
	bF = cY
	bG = cZ
	bH = c0
ae:
	iO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iO {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iP
	if iP != 0 {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aC = bx
	aD = bz
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
i:
	if aD == 0 {
		bI = aC
		bJ = b
		bK = aE
		bL = aF
		bM = f
		bN = d
		bO = aG
		bP = l
		bQ = u
		bR = aH
		bS = aI
		bT = aJ
		bU = aK
		bV = aL
		goto A
	}
	aM = aC
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	aS = aI
	aT = aJ
	aU = aK
	aV = aL
B:
	iQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iQ {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iR
	if iR != 0 {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bI = aM
	bJ = b
	bK = aO
	bL = aP
	bM = f
	bN = d
	bO = aQ
	bP = l
	bQ = u
	bR = aR
	bS = aS
	bT = aT
	bU = aU
	bV = aV
A:
	if bI == 0 {
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		ah = bP
		ai = bQ
		aj = bR
		ak = bS
		al = bT
		am = bU
		an = bV
		goto C
	}
	c1 = bI
	c2 = bJ
	c3 = bK
	c4 = bL
	c5 = bM
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
bw:
	iS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iS {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iT
	if iT != 0 {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	ab = c2
	ac = c3
	ad = c4
	ae = c5
	af = c6
	ag = c7
	ah = c8
	ai = c9
	aj = da
	ak = db
	al = dc
	am = dd
	an = de
C:
	if ad == 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iU {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iV
	if iV != 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bW = ab
	bX = ac
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
	b2 = ai
	b3 = aj
	b4 = ak
	b5 = al
	b6 = am
	b7 = an
j:
	dX = bW
	dY = bX
	dZ = bY
	d0 = b6
	d1 = bZ
	d2 = b0
	d3 = b1
	d4 = b2
	d5 = b3
	d6 = b4
	d7 = b7
	d8 = b5
af:
	iW = m.G1
	Fn5720(m, iW+81001, d5, iW+1906)
	a = m.M
	aX = 0
	aY = dX
	aZ = dY
	a0 = dZ
	a1 = d0
	b8 = d1
	a2 = d2
	a3 = d3
	a4 = d4
	a5 = d6
	a6 = d7
	a7 = d8
	goto aa
bv:
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a8
	jI = m.G26
	eG = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < eG {
		goto by
	}
	jJ = m.G26
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eG + 1
by:
	jK = m.G26
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = jK
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e == 0 {
		O = 0
		aM = O
		aN = aq
		aO = O
		aP = O
		aQ = O
		aR = 103
		aS = O
		aT = O
		aU = O
		aV = O
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jL))) = aq
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH != 0 {
		goto bz
	}
	bc = 0
	iB = bc
	iC = bc
	iD = bc
	iE = bc
	iF = bc
bA:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iG + 1
bB:
	aX = d
	aY = b
	aZ = iB
	a0 = f
	a1 = iC
	b8 = d
	a2 = e
	a3 = l
	a4 = u
	a5 = iF
	a6 = iD
	a7 = iE
	goto aa
D:
	cI = 0
	cJ = e
	cK = g
	aB = k
	cL = dU
	cM = G
	cN = dV
	cO = I
	cP = H
	cQ = C
	goto z
E:
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto ag
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iL
	if iL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	l9 = Fn5822(m)
	a = m.M
	if l9 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	ma = m.G1
	mb = m.G34
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, ma+55781, b+32)
	a = m.M
bC:
	cR = 0
	cS = dR
	cT = ar
	cU = g
	cV = e
	cW = 105
	cX = I
	cY = C
	cZ = G
	c0 = H
	goto ad
ah:
	bW = b
	bX = g
	bY = f
	bZ = d
	b0 = e
	b1 = l
	b2 = u
	b3 = 106
	b4 = c
	b5 = C
	b6 = i
	b7 = j
	goto j
a:
	dX = b
	dY = A
	dZ = f
	d0 = i
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = B
	d6 = c
	d7 = j
	d8 = n
	goto af
ai:
	A = g
	B = 113
	goto a
F:
	bx = dL
	by = dM
	bz = dN
	bA = dO
	bB = dP
	bC = e
	bD = dQ
	bE = c
	bF = n
	bG = i
	bH = j
	goto ae
aj:
	dL = 0
	dM = dK
	dN = dK
	dO = g
	dP = iI
	dQ = iJ
	goto F
ak:
	A = g
	B = 114
	goto a
al:
	A = g
	B = 115
	goto a
am:
	A = g
	B = 116
	goto a
an:
	A = g
	B = 118
	goto a
f:
	c1 = bt
	c2 = b
	c3 = bu
	c4 = bv
	c5 = f
	c6 = d
	c7 = e
	c8 = l
	c9 = u
	da = bw
	db = c
	dc = n
	dd = i
	de = j
	goto bw
ao:
	bt = p
	bu = o
	bv = iH
	bw = 120
	goto f
bz:
	ch = b + 116
	bd = 0
	dn = eH
	g = bd
	G = bd
	H = bd
	C = bd
	I = bd
bD:
	jM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dn <= jM>>1 {
		goto bE
	}
	eI = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eI
	jN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+eI<<2)))
	k = jO
bF:
	if k != 0 {
		goto bG
	}
	dX = b
	dY = g
	dZ = f
	d0 = G
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = 105
	d6 = I
	d7 = H
	d8 = C
	goto af
bH:
	iB = bs
	iC = i
	iD = j
	iE = n
	iF = c
	goto bA
bE:
	jP = m.G1
	jQ = Fn5818(m, jP+957592, e)
	a = m.M
	k = jQ
	goto bF
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jR = m.G13
	if eJ == jR {
		goto bI
	}
	jS = m.G11
	if eJ != jS {
		goto bJ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eK != 3 {
		be = eK
		goto ap
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eM {
		do = eL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eM + 1
	jT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = jT
bK:
	cj = *(*int32)(unsafe.Add(a, uint32(do)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eN {
		eO = do
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eN + 1
	jU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eO = jU
bL:
	dp = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if eP <= 1073741823 {
		eX = eP
		eY = cj
		ds = dp
		eZ = ci
		goto aq
	}
	bf = cj
	bg = dp
	bh = ci
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		i = bf
		j = bg
		c = bh
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 == 0 {
		e7 = k
		e8 = bf
		e9 = bg
		fa = bh
		goto as
	}
	i = bf
	j = bg
	c = bh
k:
	if I == 0 {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto H
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if H == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto I
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	fh = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[81])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[85])))
	j9 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j8, dt, j9)
	a = m.M
	if bj == 0 {
		goto bM
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fi {
		J = bj
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fi + 1
	J = bj
at:
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ke = m.G32
	if kd == ke {
		goto bN
	}
	T = 0
	at = J
	fp = -2147483648
	fq = ch
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	kf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[86])))
	if U == 0 {
		fz = T
		fA = at
		goto bP
	}
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fr + 1
bQ:
	n = m.Env.PyObject_Vectorcall(m, at, fq, fp, U)
	a = m.M
	if T == 0 {
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto au
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fw {
		goto av
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fx
	if fx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if n != 0 {
		goto bR
	}
	fy = 0
	fz = fy
	fA = fy
bP:
	cR = fz
	cS = fA
	cT = 0
	cU = g
	cV = e
	cW = 106
	cX = c
	cY = C
	cZ = i
	c0 = j
	goto ad
as:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	i = e8
	j = e9
	c = fa
	goto k
bS:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	j2 = m.G1
	e4 = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	ar = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar != 0 {
		goto bT
	}
	dR = e4
	dS = j2 + 29282
	dT = 0
	goto E
ax:
	dU = 0
	dV = 105
	goto D
bJ:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto bS
	}
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(ds))) = eX + 1
	bf = eY
	bg = ds
	bh = eZ
	goto ar
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eU + 1
bV:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741824 <= eW {
		bf = cl
		bg = dr
		bh = ck
		goto ar
	}
	eX = eW
	eY = cl
	ds = dr
	eZ = ck
	goto aq
ap:
	if be < 4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	jV = m.G1
	jW = m.G34
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_Format(m, jX, jV+107006, b)
	a = m.M
	goto ax
bI:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ == 3 {
		goto bU
	}
	be = eQ
	goto ap
bX:
	dq = 0
	eR = 105
	if be < dq {
		dU = dq
		dV = eR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	eS = m.G1
	if be == 1 {
		goto bY
	}
	eT = 29282
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS + eT
	jZ = m.G34
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eS+55781, b+16)
	a = m.M
	dU = dq
	dV = eR
	goto D
bY:
	eT = 107542
	goto bZ
bT:
	j4 = m.G1
	as = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		dR = e4
		dS = j4 + 107542
		dT = 1
		goto E
	}
	j5 = m.G1
	bi = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bi == 0 {
		dR = as
		dS = j5 + 29282
		dT = 2
		goto E
	}
	j6 = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	j7 = Fn5819(m, j6, 3)
	a = m.M
	if !(0 <= j7) {
		bx = bi
		by = as
		bz = ar
		bA = g
		bB = r
		bC = e
		bD = 105
		bE = I
		bF = C
		bG = G
		bH = H
		goto ae
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e7 = r
	e8 = as
	e9 = bi
	fa = ar
	goto as
bM:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b0
	}
	ka = m.G20
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fj, kb)
	a = m.M
	if kc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	fk = Fn5723(m, dt)
	a = m.M
	if fk == 0 {
		goto ah
	}
	J = fk
	goto at
bN:
	du = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fl {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fl + 1
b1:
	fm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fm {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = fm + 1
b2:
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto ay
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	T = dv
	at = du
	fp = 1
	fq = b + 112
	goto bO
bR:
	if C == 0 {
		goto K
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto K
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	fD = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if !(0 <= fD) {
		A = g
		B = 110
		goto a
	}
	if fD == 1 {
		bs = g
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fE <= cn {
		goto az
	}
	if cn <= fE>>1 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fF + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn + 1
	kg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(kg+cn<<2))) = n
b4:
	ki = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[87])))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fH == 0 {
		goto b5
	}
	kk = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, d, fG)
	a = m.M
	v = kk
b6:
	if v == 0 {
		goto ai
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fI + 1
b7:
	km = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[87])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fK == 0 {
		goto b8
	}
	ko = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	au = ko
b9:
	if au != 0 {
		goto ca
	}
	dK = v
	iI = 0
	iJ = 113
	goto aj
l:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iA != 0 {
		dn = iA
		g = bs
		G = i
		H = j
		C = n
		I = c
		goto bD
	}
	goto bH
az:
	kh = m.Env.PyList_Append(m, l, n)
	a = m.M
	if kh != -1 {
		goto b4
	}
	A = g
	B = 112
	goto a
b5:
	kl = m.Env.PyObject_GetAttr(m, d, fG)
	a = m.M
	v = kl
	goto b6
b8:
	kp = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	au = kp
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	co = m.Env.PyObject_VectorcallMethod(m, kr, b+112, int32(-2147483646), int32(0))
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aA
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	if co == 0 {
		goto ai
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aD:
	ks = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[89])))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fU == 0 {
		goto cb
	}
	ku = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	s = ku
cc:
	if s == 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fV {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fV + 1
cd:
	kw = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[89])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fX == 0 {
		goto ce
	}
	ky = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, c, fW)
	a = m.M
	av = ky
cf:
	if av != 0 {
		goto cg
	}
	aM = s
	aN = s
	aO = g
	aP = 0
	aQ = e
	aR = 114
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cb:
	kv = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	s = kv
	goto cc
ce:
	kz = m.Env.PyObject_GetAttr(m, c, fW)
	a = m.M
	av = kz
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cp = m.Env.PyObject_VectorcallMethod(m, kB, b+112, int32(-2147483646), int32(0))
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aF:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto aG
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if cp == 0 {
		goto ak
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aH:
	kC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[90])))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if f7 == 0 {
		goto ch
	}
	kE = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	t = kE
ci:
	if t == 0 {
		goto al
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f8 + 1
cj:
	kG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[90])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if ga == 0 {
		goto ck
	}
	kI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	aw = kI
cl:
	if aw != 0 {
		goto cm
	}
	gb = 0
	dL = t
	dM = t
	dN = gb
	dO = g
	dP = gb
	dQ = 115
	goto F
ch:
	kF = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	t = kF
	goto ci
ck:
	kJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	aw = kJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	cq = m.Env.PyObject_VectorcallMethod(m, kL, b+112, int32(-2147483646), int32(0))
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	if cq == 0 {
		goto al
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aL:
	kM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[91])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if gl == 0 {
		goto cn
	}
	kO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, d, gk)
	a = m.M
	w = kO
co:
	if w == 0 {
		goto am
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
cp:
	kQ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[91])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if gp == 0 {
		goto cq
	}
	kS = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	ax = kS
cr:
	if ax != 0 {
		goto cs
	}
	dK = w
	iI = 0
	iJ = 116
	goto aj
cn:
	kP = m.Env.PyObject_GetAttr(m, d, gk)
	a = m.M
	w = kP
	goto co
cq:
	kT = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	ax = kT
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cr = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483646), int32(0))
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto aM
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	if cr == 0 {
		goto am
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gy + 1
ct:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gz
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	gA = m.Env.PyObject_VectorcallMethod(m, kX, b+112, int32(-2147483647), gz)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	if gA == 0 {
		A = g
		B = 117
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gA
	if cs == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gD {
		goto L
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gE
	if gE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	gF = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[81])))
	dw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[93])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kY, dw, kZ)
	a = m.M
	if bk == 0 {
		goto cu
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gG {
		K = bk
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG + 1
	K = bk
aR:
	k3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k4 = m.G32
	if k3 == k4 {
		goto cv
	}
	ay = K
	V = 0
	gN = -2147483648
	gO = ch
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	k5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[94])))
	if W == 0 {
		gX = ay
		gY = V
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gP {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gP + 1
cy:
	x = m.Env.PyObject_Vectorcall(m, ay, gO, gN, W)
	a = m.M
	if V == 0 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gR
	if gR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	gU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gU {
		goto aT
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gV
	if gV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	if x != 0 {
		goto cz
	}
	gW = 0
	gX = gW
	gY = gW
cx:
	aC = gX
	aD = gY
	aE = g
	aF = 0
	aG = e
	aH = 118
	aI = c
	aJ = n
	aK = i
	aL = j
	goto i
cu:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cA
	}
	k0 = m.G20
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, gH, k1)
	a = m.M
	if k2 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gI = Fn5723(m, dw)
	a = m.M
	if gI == 0 {
		goto an
	}
	K = gI
	goto aR
cv:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gJ + 1
cB:
	gK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gK + 1
cC:
	gL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gL {
		goto aU
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gM
	if gM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	ay = dx
	V = dy
	gN = 1
	gO = b + 112
	goto cw
cz:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k6 = m.G11
	if gZ == k6 {
		goto cD
	}
	k7 = m.G13
	if gZ != k7 {
		goto cE
	}
cD:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if g0 <= 1073741823 {
		goto cF
	}
	p = x
	cx = 0
	bl = 0
N:
	y = cx
	h = g
c:
	if bl != 0 {
		goto cG
	}
	la = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lb = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if la != lb {
		goto cH
	}
	if g7 <= y {
		goto m
	}
	lc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(lc+y<<2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if g8 < 1073741824 {
		dC = dA
		ha = g8
		goto aV
	}
	dD = dA
aW:
	Z = y + 1
	o = dD
cI:
	if h == 0 {
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < im {
		goto O
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = in
	if in != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	io = 0
	lY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ip = m.Env.PySequence_Contains(m, lY, o)
	a = m.M
	if io <= ip {
		goto cJ
	}
	bt = p
	bu = o
	bv = io
	bw = 119
	goto f
aX:
	cI = iv
	cJ = e
	cK = iw
	aB = ix
	cL = iy
	cM = i
	cN = iz
	cO = c
	cP = j
	cQ = n
	goto z
aY:
	if 1073741823 < dz {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	g6 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = cu
	cx = cv
	bl = cw
	goto N
cE:
	g3 = 118
	g4 = 0
	ct = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if ct != 0 {
		goto cK
	}
	cI = 0
	cJ = e
	cK = g
	aB = x
	cL = g4
	cM = i
	cN = g3
	cO = c
	cP = j
	cQ = n
	goto z
cF:
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	g2 = 0
	cu = x
	cv = g2
	dz = g1
	cw = g2
	goto aY
cK:
	k8 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if g5 == 0 {
		iv = ct
		iw = g
		ix = x
		iy = g4
		iz = g3
		goto aX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = ct
	cv = -1
	dz = k9
	cw = g5
	goto aY
m:
	hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	lg = m.G26
	if j == lg {
		goto a0
	}
	lh = m.G14
	if j == lh {
		goto a0
	}
	li = m.G5
	if j != li {
		goto cL
	}
a0:
	lj = m.G26
	hg = base.B2i32(j == lj)
cM:
	if hg != 0 {
		goto g
	}
	hh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[81])))
	dE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[95])))
	ll = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dE, ll)
	a = m.M
	if bm == 0 {
		goto cN
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hi {
		D = bm
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hi + 1
	D = bm
a1:
	lp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lq = m.G32
	if lp != lq {
		goto cO
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hl {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl + 1
cP:
	hm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hm {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hm + 1
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	lr = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[94])))
	if hp == 0 {
		goto cR
	}
	hr = b + 112
	X = hp
	bo = bn
	bp = cy
	hs = 1
cS:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ht {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ht + 1
cT:
	E = m.Env.PyObject_Vectorcall(m, bp, hr, hs, X)
	a = m.M
	if bo == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto a3
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a3:
	hy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hy {
		goto a4
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hz
	if hz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	if E == 0 {
		goto n
	}
	lt = m.G26
	if E == lt {
		goto a5
	}
	lu = m.G14
	if E == lu {
		goto a5
	}
	lv = m.G5
	if E != lv {
		goto cU
	}
a5:
	lw = m.G26
	hD = base.B2i32(E == lw)
cV:
	hE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hE {
		goto a6
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hF
	if hF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	if hD == 0 {
		goto g
	}
	lx = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[96])))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if hH == 0 {
		goto cW
	}
	lz = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	q = lz
cX:
	if q != 0 {
		goto cY
	}
	A = h
	B = 122
	goto a
cG:
	hb = m.T0[bl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if hb != 0 {
		Z = y
		o = hb
		goto cI
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto m
	}
	ld = m.G15
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn5742(m, hc, le)
	a = m.M
	if lf != 0 {
		goto cZ
	}
	bt = p
	bu = h
	bv = 0
	bw = 118
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(dC))) = ha + 1
	dD = dC
	goto aW
cH:
	if g7 <= y {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p+16+y<<2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < g9 {
		dD = dB
		goto aW
	}
	dC = dB
	ha = g9
	goto aV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
n:
	A = h
	B = 121
	goto a
cL:
	hf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hf < 0 {
		goto n
	}
	hg = hf
	goto cM
o:
	dL = cC
	dM = cD
	dN = 0
	dO = h
	dP = cE
	dQ = cF
	goto F
a7:
	cC = q
	cD = z
	cE = il
	cF = 122
	goto o
g:
	lI = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[97])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if hV == 0 {
		goto c0
	}
	lK = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	az = lK
c1:
	hW = 127
	if az == 0 {
		A = h
		B = hW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	L = Fn5718(m, lN, ch, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	if L == 0 {
		A = h
		B = hW
		goto a
	}
	hZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[99])))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[100])))
	if h0 < 1 {
		goto a9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if lO != 32 {
		goto a9
	}
	h1 = m.G1
	h2 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[100]))) = h2
	Y = *(*int32)(unsafe.Add(a, uint32(h1+957476+h2<<2)+1904))
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y))) = dg
	lP = m.Env.PyObject_Init(m, Y, cB)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	P = Y
c2:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	h7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h7 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h7 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = L
	h8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h8 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = h8 + 1
c4:
	lR = m.G2
	bq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[101])))
	lT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	lU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	lV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	lW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	aA = Fn5821(m, lS, lR+3135, lT, P, lU, lV, lW)
	a = m.M
	if aA == 0 {
		br = P
		goto Q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto ba
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ba:
	ib = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	lX = m.Env.PyList_Extend(m, e, aA)
	a = m.M
	if lX != -1 {
		goto c5
	}
	id = 0
	aM = id
	aN = aA
	aO = h
	aP = id
	aQ = e
	aR = 125
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cN:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto c6
	}
	lm = m.G20
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, hj, ln)
	a = m.M
	if lo == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	hk = Fn5723(m, dE)
	a = m.M
	if hk == 0 {
		goto n
	}
	D = hk
	goto a1
c7:
	hC = 0
	cC = hC
	cD = D
	cE = hC
	cF = 121
	goto o
cR:
	iv = 0
	iw = h
	ix = bn
	iy = cy
	iz = 121
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dF
	ls = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[94])))
	if hq == dF {
		goto c7
	}
	hr = ch
	X = hq
	bo = dF
	bp = D
	hs = -2147483648
	goto cS
cU:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if hA <= hB {
		hD = hB
		goto cV
	}
	bt = E
	bu = h
	bv = hA
	bw = 121
	goto f
cW:
	lA = m.Env.PyObject_GetAttr(m, d, hG)
	a = m.M
	q = lA
	goto cX
cY:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bt = q
		bu = h
		bv = 0
		bw = 123
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hJ {
		hK = dG
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = hJ + 1
	lB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hK = lB
c9:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = hK
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G11
	if lC != lD {
		goto da
	}
	hL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hL <= cz {
		goto bc
	}
	if cz <= hL>>1 {
		goto bc
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
db:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cz + 1
	lE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+cz<<2))) = z
p:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hQ {
		goto bd
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hR
	if hR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto g
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hT
	if hT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto g
da:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	dH = 0
	cA = m.Env.PyObject_VectorcallMethod(m, lH, b+112, int32(-2147483646), dH)
	a = m.M
	if cA == dH {
		il = dH
		goto a7
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hO {
		goto p
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hP
	if hP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto p
bc:
	hN = 0
	lF = m.Env.PyList_Append(m, q, z)
	a = m.M
	if hN <= lF {
		goto p
	}
	il = hN
	goto a7
c0:
	lL = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	az = lL
	goto c1
be:
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
c5:
	ij = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ij {
		bs = h
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ik
	if ik != 0 {
		bs = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bs = h
	goto l
Q:
	dI = 126
	ie = m.G1
	Fn5720(m, ie+36875, dI, ie+1906)
	a = m.M
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
a9:
	lQ = *(*int32)(unsafe.Add(a, uint32(cB)+152))
	h3 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, cB, 0)
	a = m.M
	if h3 != 0 {
		P = h3
		goto c2
	}
	h4 = m.G5
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < h5 {
		br = h4
		goto Q
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = h5 + 1
	br = h6
	goto Q
cJ:
	if ip != 0 {
		y = Z
		h = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l4 = m.G11
	if lZ != l4 {
		goto dc
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if iq <= cG {
		goto bf
	}
	if cG <= iq>>1 {
		goto bf
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ir + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cG + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+cG<<2))) = o
	y = Z
	h = o
	goto c
dc:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	dJ = 0
	cH = m.Env.PyObject_VectorcallMethod(m, l8, b+112, int32(-2147483646), dJ)
	a = m.M
	if cH == dJ {
		iH = dJ
		goto ao
	}
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		y = Z
		h = o
		goto c
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iu
	if iu != 0 {
		y = Z
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	y = Z
	h = o
	goto c
bf:
	is = 0
	l6 = m.Env.PyList_Append(m, aa, o)
	a = m.M
	if is <= l6 {
		y = Z
		h = o
		goto c
	}
	iH = is
	goto ao
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, dK, b, c, dL, dM, be, dN, dO, dP, dQ, aM, bf, dR, dS, dT int32
	var dU, bg, bh, E, dV, bi, bj, bk, x, dW, dX, bl, bm, bn, F, bo int32
	var bp, bq, am, dY, G, br, dZ, an, aN, bs, bt, bu, bv, ad, O, bw int32
	var bx, aO, P, by, bz, bA, bB, bC, bD, bE, bF, bG, d0, ao, bH, bI int32
	var aP, bJ, bK, bL, Q, aQ, ap, bM, aq, R, d1, aR, H, d2, bN, aS int32
	var bO, aT, bP, d3, ar, as, at, d4, d5, I, bQ, d6, d7, d8, d9, aU int32
	var ea, bR, bS, bT, eb, ae, y, t, z, S, A, B, af, bU, ag, ec int32
	var bV, ed, ee, ef, eg, eh, bW, bX, aV, bY, bZ, b0, b1, ei, ej, ek int32
	var el, em, b2, b3, en, aW, eo, aX, aY, ep, b4, b5, b6, eq, er, J int32
	var aZ, b7, b8, es, et, b9, ca, cb, cc, cd, ce, cf, h, l, n, o int32
	var p, cg, ch, a0, T, U, ci, cj, ck, eu, au, cl, cm, ev, cn, co int32
	var u, cp, ew, ex, ey, V, cq, ah, ez, cr, eA, eB, eC, eD, eE, cs int32
	var eF, ct, eG, cu, cv, eH, eI, eJ, eK, W, a1, eL, eM, X, cw, cx int32
	var cy, cz, a2, cA, cB, cC, cD, a3, cE, cF, av, cG, cH, a4, a5, a6 int32
	var a7, a8, a9, i, d, g, e, f, j, k, eN, cI, eO, cJ, eP, eQ int32
	var eR, ai, aj, cK, cL, cM, cN, cO, cP, cQ, eS, cR, cS, eT, eU, eV int32
	var s, ak, Y, C, D, eW, eX, eY, eZ, e0, ba, cT, cU, e1, e2, e3 int32
	var e4, bb, Z, v, w, cV, aw, cW, cX, cY, cZ, ax, c0, c1, ay, c2 int32
	var c3, c4, az, c5, c6, c7, aA, c8, c9, da, aB, db, dc, dd, de, df int32
	var dg, dh, aa, aC, aD, aE, aF, di, dj, r, e5, dk, e6, dl, e7, e8 int32
	var e9, dm, fa, fb, fc, fd, K, dn, do, dp, dq, dr, ds, dt, fe, aG int32
	var du, dv, bc, bd, dw, ab, L, dx, dy, ff, q, aH, dz, dA, aI, dB int32
	var dC, aJ, dD, dE, fg, dF, al, aK, N, fh, dG, dH int32
	var dI, dJ, aL int64
	_, _, _, _, _ = dT, d8, em, ey, eJ
	ac = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dL {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	default:
		dG = b
		dH = ac
	}
ai:
	m.G0 = dG + 96
	return dH
c:
	fh = *(*int32)(unsafe.Add(a, uint32(N)+92))
	dG = N
	dH = fh
	goto ai
h:
	*(*int32)(unsafe.Add(a, uint32(al)+56)) = -1
	Fn6268(m, al)
	a = m.M
	N = aK
	goto c
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aH == 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA
	if dA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto m
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aJ == 0 {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fg == 0 {
		al = l0
		aK = b
		goto h
	}
	Fn6696(m, 0)
	a = m.M
	dF = m.G1
	Fn6255(m, dF+44408, q, dF+2714)
	a = m.M
	al = l0
	aK = b
	goto h
e:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(L)+92)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < dy {
		al = ab
		aK = L
		goto h
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = dy + 1
	al = ab
	aK = L
	goto h
C:
	if 1073741823 < bd {
		ab = l0
		L = b
		goto e
	}
	dw = bd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dw
	if dw != 0 {
		ab = l0
		L = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	ab = l0
	L = b
	goto e
f:
	if r == 0 {
		ab = l0
		L = b
		goto e
	}
	e5 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[107])))
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	if dl != 0 {
		goto aj
	}
	e7 = m.Env.PyObject_Call(m, r, dk, int32(0))
	a = m.M
	K = e7
D:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dp = 666
	if K == 0 {
		q = dp
		goto b
	}
	dq = Fn6701(m, l0, K, b+92)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if dq == 1 {
		goto ak
	}
	if dq != 0 {
		q = dp
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(dt)))
	bc = dt
	bd = fe
	goto C
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto G
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn6160(m, aE)
	a = m.M
	Fn6160(m, aC)
	a = m.M
	Fn6160(m, aF)
	a = m.M
	r = aD
	goto f
al:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if az == c4 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == c7 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = ak
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = db
	if aB == db {
		goto r
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dc {
		goto r
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dd
	if dd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if C == 0 {
		goto s
	}
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto s
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if D == 0 {
		r = Y
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		r = Y
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		r = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = Y
	goto f
d:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	if aw == 0 {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cW {
		goto t
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX
	if cX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	cY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cY {
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ
	if cZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ax = 666
	if w == 0 {
		q = ax
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		q = ax
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c1
	if c1 != 0 {
		q = ax
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = ax
	goto b
v:
	eW = m.G26
	if s == eW {
		goto H
	}
	eX = m.G14
	if s == eX {
		goto H
	}
	eY = m.G5
	if s != eY {
		goto am
	}
H:
	eZ = m.G26
	ba = base.B2i32(s == eZ)
an:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto I
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if ba < 0 {
		Z = ak
		v = C
		w = D
		goto d
	}
	if ba != 0 {
		goto al
	}
	e1 = m.Env.PyThreadState_Get(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6286(m, e1, e2, e3, e4)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	Z = ak
	v = C
	w = D
	goto d
a:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn6160(m, eN)
	a = m.M
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn6160(m, i)
	a = m.M
	Fn6160(m, j)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6160(m, eO)
	a = m.M
	cJ = m.G1
	Fn6255(m, cJ+44351, k, cJ+2714)
	a = m.M
	Fn6697(m, l1, b+88, b+84, b+80)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	ai = m.Env.PyTuple_FromArray(m, b+68, int32(3))
	a = m.M
	if ai == cI {
		Z = d
		v = e
		w = f
		goto d
	}
	aj = Fn6295(m, g, ai, 0)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if aj == 0 {
		Z = d
		v = e
		w = f
		goto d
	}
	cO = Fn6701(m, l0, aj, b+92)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	if cO == 1 {
		goto ao
	}
	if cO != 0 {
		Z = d
		v = e
		w = f
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cR
	s = eS
	ak = d
	Y = cR
	C = e
	D = f
	goto v
w:
	i = a4
	d = a5
	g = a6
	e = a7
	f = a8
	j = 0
	k = a9
	goto a
M:
	ch = cf
	a0 = cg
N:
	switch a0 {
	case 0:
		goto ap
	default:
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ch
	Fn6160(m, ev)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(co)+32))
	if u != 0 {
		goto aq
	}
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 52213
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, cp+67918, b+32)
	a = m.M
	i = h
	d = l
	g = n
	e = o
	f = p
	j = cn
	k = 668
	goto a
O:
	cf = b9
	h = ca
	l = cb
	n = cc
	o = cd
	p = ce
	cg = 0
	goto M
j:
	q = 666
	goto b
ar:
	es = m.G4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	m.Env.PyErr_SetObject(m, et, bh)
	a = m.M
	goto j
g:
	aZ = 666
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		q = aZ
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		q = aZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = aZ
	goto b
as:
	eq = m.G4
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	m.Env.PyErr_SetObject(m, er, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	J = x
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b5 {
		ab = l0
		L = b
		goto e
	}
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6
	bc = l2
	bd = b6
	goto C
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	en = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aL
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aL
	ep = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ep
	if l2 == 0 {
		Z = aY
		v = aW
		w = aX
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b4 {
		s = l2
		ak = aY
		Y = b3
		C = aW
		D = aX
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b4 + 1
	s = l2
	ak = aY
	Y = b3
	C = aW
	D = aX
	goto v
P:
	ei = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = m.G1
	ek = m.G16
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ej+29139, b+64)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	a4 = b2
	a5 = ar
	a6 = R
	a7 = as
	a8 = at
	a9 = 667
	goto w
af:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dJ
	bY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	if l2 != 0 {
		b9 = l2
		ca = aV
		cb = b1
		cc = bX
		cd = bY
		ce = b0
		goto O
	}
	i = aV
	d = b1
	g = bX
	e = bY
	f = b0
	j = bZ
	k = 668
	goto a
ae:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dI
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	if l2 != 0 {
		goto at
	}
	af = 667
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bU == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if ag == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	ec = m.G63
	bV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ag == bV {
		aa = t
		aC = B
		aD = y
		aE = z
		aF = A
		goto i
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.G35
	if ag == ee {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if ag == eg {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	eh = Fn6292(m, ag, bV)
	a = m.M
	if eh == 0 {
		i = t
		d = B
		g = y
		e = z
		f = A
		j = S
		k = af
		goto a
	}
	aa = t
	aC = B
	aD = y
	aE = z
	aF = A
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = d1
au:
	H = *(*int32)(unsafe.Add(a, uint32(aR)))
	if H == 0 {
		goto av
	}
	d2 = m.G5
	if H != d2 {
		goto aw
	}
av:
	bN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bN != 0 {
		aR = bN
		goto au
	}
	aS = 0
	ar = aS
	as = aS
	at = aS
ax:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d5)+132))
	if I != 0 {
		goto ay
	}
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ + 41242
	d6 = m.G17
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, bQ+67918, b+16)
	a = m.M
az:
	a4 = 0
	a5 = ar
	a6 = R
	a7 = as
	a8 = at
	a9 = 667
	goto w
Q:
	if 1073741823 < aQ {
		aq = Q
		R = ap
		goto k
	}
	bM = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		aq = Q
		R = ap
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aq = Q
	R = ap
	goto k
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bJ
	if l2 == bJ {
		J = aP
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bK {
		aq = l2
		R = aP
		goto k
	}
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bL
	Q = l2
	aQ = bL
	ap = aP
	goto Q
ac:
	dM = m.G5
	if l2 == dM {
		goto aA
	}
	be = 665
	if l2 == 0 {
		q = be
		goto b
	}
	dN = m.G1
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	m.Env.PyErr_SetString(m, dP, dN+68508)
	a = m.M
	q = be
	goto b
aA:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	if aM == 0 {
		bf = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bf + 52213
		dR = m.G17
		dS = *(*int32)(unsafe.Add(a, uint32(dR)))
		dT = m.Env.PyErr_Format(m, dS, bf+67918, b)
		a = m.M
		goto j
	}
	dU = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108])))
	E = m.Env.X_PyType_Lookup(m, bg, bh)
	a = m.M
	if E == 0 {
		goto ar
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+136))
	if bi != 0 {
		goto aB
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		x = E
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	x = E
R:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[109])))
	F = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if F == 0 {
		goto as
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	if bp != 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = F
	br = bo
aE:
	dZ = m.G32
	if br == dZ {
		goto aF
	}
	ad = G
	O = 0
	bw = b + 72
	bx = -2147483648
aG:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = Fn6235(m, ad, bw, bx, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if O == aO {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	if P == bC {
		J = x
		goto g
	}
	bD = Fn6701(m, l0, P, b+92)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto T
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if bD == 1 {
		goto aH
	}
	if bD != 0 {
		J = x
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	Q = bG
	aQ = d0
	ap = x
	goto Q
aB:
	bk = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, E, aM, bg)
	a = m.M
	if bk == 0 {
		goto j
	}
	x = bk
	goto R
aC:
	am = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, F, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	if am == 0 {
		J = x
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = am
	br = dY
	goto aE
aF:
	an = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bt + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	ad = an
	O = aN
	bw = b + 68
	bx = 1
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	N = b
	goto c
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bP {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bP + 1
aL:
	d3 = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	ar = H
	as = aT
	at = d3
	goto ax
ay:
	d9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[110])))
	if aU != ea {
		goto aM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		ae = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bR + 1
	ae = I
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	if ae != 0 {
		b9 = aq
		ca = ae
		cb = ar
		cc = R
		cd = as
		ce = at
		goto O
	}
	goto az
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	if bS == 0 {
		goto P
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		goto P
	}
	eb = m.T0[bT].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ae = eb
	goto V
at:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
aN:
	cf = l2
	h = t
	l = B
	n = y
	o = z
	p = A
	cg = 1
	goto M
aO:
	ch = eu
	a0 = 1
	goto N
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		ct = co
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cs + 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ct = eF
aP:
	eG = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if cu != 0 {
		goto aQ
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv + 51767
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cv+67918, b+48)
	a = m.M
	i = h
	d = l
	g = n
	e = o
	f = p
	j = u
	k = 668
	goto a
aR:
	V = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cq == V {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if ah == 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	ez = m.G63
	cr = *(*int32)(unsafe.Add(a, uint32(ez)))
	if ah == cr {
		aa = h
		aC = l
		aD = n
		aE = o
		aF = p
		goto i
	}
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.G35
	if ah == eB {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ah == eD {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = V
		k = U
		goto a
	}
	eE = Fn6292(m, ah, cr)
	a = m.M
	if eE != 0 {
		aa = h
		aC = l
		aD = n
		aE = o
		aF = p
		goto i
	}
	i = h
	d = l
	g = n
	e = o
	f = p
	j = V
	k = U
	goto a
ap:
	T = Fn6774(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = 667
	if T == 0 {
		a4 = h
		a5 = l
		a6 = n
		a7 = o
		a8 = p
		a9 = U
		goto w
	}
	ci = Fn6701(m, l0, T, b+92)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if ci == 1 {
		goto aS
	}
	if ci != 0 {
		goto aR
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto aO
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	N = b
	goto c
aQ:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = Fn6769(m, cu, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	a1 = 668
	if W == 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = u
		k = a1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	X = m.Env.PyObject_VectorcallMethod(m, eM, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	if X == a2 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = a2
		k = a1
		goto a
	}
	cA = Fn6701(m, l0, X, b+92)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cD
	if cA == 1 {
		goto aT
	}
	if cA != 0 {
		i = h
		d = l
		g = n
		e = o
		f = p
		j = cD
		k = a1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a0 = 0
	goto N
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if av == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	N = b
	goto c
ao:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	eT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eT
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	eU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cS
	eV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	N = b
	goto c
am:
	e0 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ba = e0
	goto an
aj:
	e8 = m.G1
	e9 = m.Env.Py_EnterRecursiveCall(m, e8+14230)
	a = m.M
	if e9 != 0 {
		goto ab
	}
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, r, dk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dm != 0 {
		K = dm
		goto D
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa != 0 {
		goto ab
	}
	fb = m.G1
	fc = m.G24
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+53211)
	a = m.M
ab:
	K = 0
	goto D
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < du {
		goto B
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dv
	if dv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	N = b
	goto c
}
func Fn8395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g0, b, c, g1, g2, bv, cz, g3, g4, g5, cA, g6, bw, g7, av int32
	var cB, cC, g8, g9, ha, cD, C, hb, cE, hc, cF, hd, he, z, cG, cH int32
	var cI, hf, hg, a6, bx, cJ, cK, cL, cM, cN, ag, aw, cO, hh, cP, ax int32
	var cQ, cR, cS, cT, by, cU, cV, ay, az, hi, hj, hk, hl, bz, aA, hm int32
	var hn, ho, hp, bA, bB, cW, hq, hr, cX, hs, ht, hu, a7, s, bC, cY int32
	var hv, hw, hx, H, bD, cZ, c0, hy, hz, hA, c1, c2, hB, hC, hD, bE int32
	var hE, hF, hG, c3, c4, bF, c5, hH, hI, c6, hJ, hK, hL, W, bG, hM int32
	var hN, hO, c7, c8, bH, c9, hP, hQ, da, hR, hS, hT, X, bI, hU, hV int32
	var hW, db, dc, bJ, dd, hX, hY, de, hZ, h0, h1, Y, df, h2, h3, h4 int32
	var dg, dh, a8, h5, h6, h7, h8, bK, di, h9, ia, dj, ib, ic, id, t int32
	var dk, dl, dm, ie, ig, dn, ah, do, bL, dp, dq, dr, ds, ih, ii, ij int32
	var dt, du, bM, dv, ik, il, dw, im, in, io, u, dx, dy, dz, ip, iq int32
	var dA, ai, dB, bN, dC, dD, dE, dF, ir, is, it, dG, dH, bO, dI, iu int32
	var iv, iw, aj, dJ, A, bP, dK, ix, iy, dL, iz, iA, iB, f, dM, iC int32
	var iD, dN, dO, dP, a9, dQ, iE, dR, iF, ba, bQ, bb, bc, dS, d, bd int32
	var aB, Z, iG, iH, dT, iI, bR, dU, bS, dV, dW, bT, bU, dX, dY, iJ int32
	var iK, iL, dZ, d0, iM, d1, ak, iN, be, iO, bV, d2, d3, bW, d4, iP int32
	var iQ, d5, iR, iS, iT, aa, d6, bX, iU, iV, iW, d7, d8, bY, d9, iX int32
	var iY, ea, iZ, i0, i1, ab, eb, i2, i3, i4, ec, ed, ee, i5, ef, bZ int32
	var i6, eg, i7, i8, k, eh, ei, b0, i9, ja, al, ej, b1, ek, el, em int32
	var en, eo, jb, jc, jd, ep, eq, bf, er, je, jf, jg, jh, ji, b2, aC int32
	var es, et, eu, b3, ev, ew, jj, jk, jl, jm, e, ex, ey, jn, jo, ez int32
	var eA, b4, eB, jp, eC, b5, eD, eE, aD, jq, jr, js, jt, b6, eF, eG int32
	var ju, jv, jw, b7, eH, b8, eI, b9, eJ, aE, eK, eL, l, eM, eN, jx int32
	var ca, cb, aF, eO, jy, jz, eP, eQ, eR, eS, aG, jA, jB, jC, bg, eT int32
	var eU, jD, cc, jE, bh, bi, eV, eW, jF, aH, jG, cd, aI, jH, jI, eX int32
	var jJ, jK, n, aJ, am, eY, an, eZ, bj, aK, jL, jM, aL, jN, e0, e1 int32
	var ao, bk, e2, e3, e4, jO, jP, jQ, ce, cf, jR, I, jS, e5, jT, e6 int32
	var jU, jV, D, e7, e8, jW, jX, cg, ch, e9, fa, fb, fc, ci, aM, fd int32
	var fe, ff, bl, fg, fh, fi, fj, jY, cj, jZ, j0, j1, j2, j3, aN, aO int32
	var j4, j5, j6, J, ac, j7, j8, j9, ka, kb, kc, E, bm, ad, kd, ke int32
	var kf, K, fk, kg, kh, ki, fl, fm, kj, kk, bn, ck, fn, fo, fp, fq int32
	var aP, cl, fr, fs, kl, km, kn, aQ, ft, fu, fv, fw, fx, fy, fz, fA int32
	var ko, fB, cm, kp, fC, kq, kr, B, fD, fE, ks, kt, cn, ku, kv, aR int32
	var fF, fG, fH, fI, fJ, F, kw, kx, ky, kz, kA, kB, ap, aq, kC, kD int32
	var kE, kF, ae, kG, kH, aS, fK, fL, fM, bo, fN, fO, fP, bp, fQ, fR int32
	var kI, fS, fT, kJ, co, kK, aT, fU, fV, kL, kM, kN, fW, cp, fX, L int32
	var cq, af, kO, kP, kQ, N, fY, fZ, kR, kS, kT, f0, f1, kU, kV, bq int32
	var br, f2, f3, f4, f5, f6, ar, aU, f7, kW, kX, kY, f8, aV, f9, ga int32
	var gb, gc, gd, ge, cr, gf, gg, kZ, gh, cs, k0, gi, k1, k2, v, gj int32
	var gk, k3, k4, k5, k6, aW, gl, ct, gm, gn, gp, gq, gr, gs, gt, k7 int32
	var gu, gv, gw, cu, k8, gx, gy, gz, gA, k9, la, lb, gB, as, at, au int32
	var aX, gC, o, cv, cw, cx, gD, p, q, g, h, i, j, gE, gF, gG int32
	var gH, gI, O, P, Q, R, S, T, lc, aY, aZ, a0, a1, a2, a3, a4 int32
	var gJ, gK, gL, gM, gN, gO, G, U, w, x, y, V, bs, gP, gQ, bt int32
	var gR, gS, gT, gU, gV, gW, ld, gX, a5, bu, cy, le, gY, gZ int32
	_, _, _ = jt, jw, lb
	r = 0
	g0 = m.G0
	b = g0 - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		gY = b
		gZ = r
	}
aK:
	m.G0 = gY + 112
	return gZ
G:
	le = *(*int32)(unsafe.Add(a, uint32(cy)+108))
	gY = cy
	gZ = le
	goto aK
i:
	*(*int32)(unsafe.Add(a, uint32(a5)+56)) = -1
	Fn8175(m, a5)
	a = m.M
	cy = bu
	goto G
d:
	bs = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if bs == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if bt == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gT {
		goto p
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gU
	if gU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	gV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gV {
		goto q
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gW
	if gW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	ld = *(*int32)(unsafe.Add(a, uint32(U)+88))
	if ld == 0 {
		a5 = G
		bu = x
		goto i
	}
	gX = m.G1
	Fn8383(m)
	a = m.M
	Fn8164(m, gX+71445, V, gX+1010)
	a = m.M
	a5 = G
	bu = x
	goto i
H:
	if a4 == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if a3 == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a0 == 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gN {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gO
	if gO != 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	G = l0
	U = aY
	w = aZ
	x = b
	y = a1
	V = a2
	goto d
e:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = O
	aZ = P
	a0 = Q
	a1 = R
	a2 = S
	a3 = T
	a4 = lc
	goto H
I:
	O = gE
	P = gF
	Q = gG
	R = gH
	S = gI
	T = 0
	goto e
a:
	gE = g
	gF = h
	gG = 0
	gH = i
	gI = j
	goto I
b:
	g = l1
	h = 0
	i = p
	j = q
	goto a
J:
	gD = 0
	g = l1
	h = gD
	i = gD
	j = 145
	goto a
t:
	cx = 0
	O = l1
	P = cx
	Q = cv
	R = cx
	S = cw
	T = cx
	goto e
c:
	g = l1
	h = 0
	i = o
	j = 174
	goto a
g:
	gC = 0
	g = l1
	h = gC
	i = gC
	j = aX
	goto a
f:
	O = l1
	P = 0
	Q = as
	R = at
	S = A
	T = au
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gz = m.G1
	if cb != 0 {
		goto aM
	}
	gA = 29282
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gz + gA
	k9 = m.G34
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, gz+55781, b+32)
	a = m.M
	gB = 0
	O = l1
	P = gB
	Q = d
	R = cu
	S = A
	T = gB
	goto e
K:
	gy = 0
	O = l1
	P = gy
	Q = d
	R = gx
	S = A
	T = gy
	goto e
L:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	cu = 0
	k8 = Fn8391(m)
	a = m.M
	if k8 == cu {
		goto aL
	}
	gx = cu
	goto K
N:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kI != 0 {
		goto aO
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fS
	fT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[112])))
	co = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[113])))
	kK = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, co, kK)
	a = m.M
	if aT == fS {
		goto aP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	L = aT
aR:
	cq = 196
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		aX = cq
		goto g
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kP = m.G14
	kQ = m.G26
	if kO != 0 {
		goto aS
	}
	N = kP
aT:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fY + 1
aU:
	fZ = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[114])))
	kT = m.Env.PyDict_SetItem(m, af, kS, N)
	a = m.M
	if kT < fZ {
		gE = l1
		gF = fZ
		gG = af
		gH = N
		gI = cq
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto O
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	kU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kV = m.G32
	if kU == kV {
		goto aV
	}
	f6 = b + 48 | 4
	ar = 0
	aU = L
	f7 = -2147483645
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	kW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kW
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kY
	f8 = 0
	aV = Fn8157(m, aU, f6, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	if ar == f8 {
		goto u
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto u
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gb {
		goto P
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gc
	if gc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	gd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gd {
		goto Q
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ge
	if ge != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	if aV == cr {
		p = cr
		q = cq
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		goto R
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gg
	if gg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aO:
	kZ = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[116])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gi == 0 {
		goto aX
	}
	k1 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, cs, gh)
	a = m.M
	v = k1
aY:
	gj = 197
	if v == 0 {
		aX = gj
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gk + 1
aZ:
	k3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	aW = m.Env.PyObject_VectorcallMethod(m, k6, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	gl = *(*int32)(unsafe.Add(a, uint32(v)))
	if gl < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
v:
	if aW == 0 {
		aX = gj
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gq {
		goto S
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < gt {
		a5 = l0
		bu = b
		goto i
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = gt + 1
	a5 = l0
	bu = b
	goto i
T:
	if aS == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
w:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fM
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == fM {
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		goto x
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fP
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp == fP {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto N
z:
	n = 0
	Fn8127(m, n)
	a = m.M
	Fn8127(m, n)
	a = m.M
	Fn8127(m, n)
	a = m.M
	Fn8127(m, n)
	a = m.M
	Fn8127(m, n)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if aJ == n {
		bj = n
		aK = n
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eY + 1
a1:
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	if an != 0 {
		goto a2
	}
	bj = 0
	aK = am
A:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[118])))
	aL = Fn8156(m, jM)
	a = m.M
	if aL != 0 {
		goto a3
	}
	aN = 190
	aO = n
j:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8371(m, l1, j4, j5, j6)
	a = m.M
	J = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	Fn8127(m, J)
	a = m.M
	Fn8127(m, aO)
	a = m.M
	Fn8127(m, J)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8127(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	Fn8377(m, ac, b+80, b+76, b+72)
	a = m.M
	Fn8368(m, ac, b+84, b+88, b+92)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ka != 0 {
		goto a4
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[113])))
	E = Fn8156(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bm = 196
	if E == 0 {
		ap = J
		aq = bm
		goto h
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad == 0 {
		ap = J
		aq = bm
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ke = m.G14
	kf = m.G26
	if kd != 0 {
		goto a5
	}
	K = ke
a6:
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fk + 1
a7:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[114])))
	ki = m.Env.PyDict_SetItem(m, ad, kh, K)
	a = m.M
	if ki < 0 {
		ap = K
		aq = bm
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fl {
		goto U
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fm
	if fm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	kj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kk = m.G32
	if kj == kk {
		goto a8
	}
	aP = E
	cl = 0
	fr = b + 48 | 4
	fs = -2147483645
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	kl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aQ = Fn8157(m, aP, fr, fs, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn8127(m, cl)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	if aQ == fy {
		ap = fv
		aq = bm
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
a4:
	ko = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[116])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kp = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fC == 0 {
		goto ba
	}
	kq = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, cm, fB)
	a = m.M
	B = kq
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	fD = 197
	if B != 0 {
		goto bc
	}
	ap = 0
	aq = fD
h:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8371(m, ac, kC, kD, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8127(m, kF)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	kG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8127(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	kH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8127(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	g = ac
	h = ae
	i = ap
	j = aq
	goto a
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if l2 != 0 {
		aS = eX
		goto T
	}
	goto z
aI:
	g2 = m.G5
	if l2 == g2 {
		goto bd
	}
	bv = 0
	cz = 144
	if l2 == bv {
		p = bv
		q = cz
		goto b
	}
	g3 = m.G1
	g4 = m.G16
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+68508)
	a = m.M
	g = l1
	h = 0
	i = bv
	j = cz
	goto a
bd:
	cA = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[112])))
	bw = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[119])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bw, g7)
	a = m.M
	if av == 0 {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		C = av
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cB + 1
	C = av
Y:
	hb = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[120])))
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cF == 0 {
		goto bf
	}
	hd = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, C, cE)
	a = m.M
	z = hd
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	cG = 145
	if z == 0 {
		cv = C
		cw = cG
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	hf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hg = m.G32
	if hf == hg {
		goto bh
	}
	cN = b + 52
	ag = 0
	aw = z
	cO = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	hh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hh
	cP = 0
	ax = Fn8157(m, aw, cN, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ag == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	if ax == by {
		p = by
		q = cG
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	az = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	hj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	hk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[112])))
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	bz = Fn8158(m, az+845380, 8, hi, c, hj, hk, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if bz != 0 {
		goto bj
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 149
	goto d
be:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bk
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cC, g9)
	a = m.M
	if ha == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cD = Fn8167(m, bw)
	a = m.M
	if cD == 0 {
		goto J
	}
	C = cD
	goto Y
bf:
	he = m.Env.PyObject_GetAttr(m, C, cE)
	a = m.M
	z = he
	goto bg
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cJ + 1
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	cN = b + 48
	ag = bx
	aw = a6
	cO = 2
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	aA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[122])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[125])))
	bA = Fn8158(m, aA+845396, 8, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 159
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hq = m.G9
	hr = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[126])))
	if cW == hq {
		goto bn
	}
	hs = m.G10
	if cW != hs {
		goto bo
	}
bn:
	ht = Fn8390(m, bB, cX)
	a = m.M
	a7 = ht
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	if a7 != 0 {
		goto bq
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 172
	goto d
bo:
	hu = m.Env.PyObject_GetItem(m, bB, cX)
	a = m.M
	a7 = hu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	s = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 174
		goto d
	}
	bC = 0
	cY = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[127])))
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[128])))
	hx = m.Env.PyDict_SetItem(m, s, hv, hw)
	a = m.M
	if hx < bC {
		o = bC
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bD = 175
	if H == 0 {
		p = bC
		q = bD
		goto b
	}
	cZ = 0
	c0 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[129])))
	hz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[130])))
	hA = m.Env.PyDict_SetItem(m, H, hy, hz)
	a = m.M
	if hA < cZ {
		p = cZ
		q = bD
		goto b
	}
	c1 = 0
	c2 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[131])))
	hC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[132])))
	hD = m.Env.PyDict_SetItem(m, H, hB, hC)
	a = m.M
	if hD < c1 {
		p = c1
		q = bD
		goto b
	}
	bE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[133])))
	hG = m.Env.PyDict_SetItem(m, s, hF, H)
	a = m.M
	if hG < bE {
		o = bE
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hH = m.G9
	hI = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[134])))
	if c5 == hH {
		goto br
	}
	hJ = m.G10
	if c5 != hJ {
		goto bs
	}
br:
	hK = Fn8390(m, bF, c6)
	a = m.M
	W = hK
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = bE
	j = 176
	goto a
bs:
	hL = m.Env.PyObject_GetItem(m, bF, c6)
	a = m.M
	W = hL
	goto bt
bu:
	bG = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[134])))
	hO = m.Env.PyDict_SetItem(m, s, hN, W)
	a = m.M
	if hO < bG {
		o = bG
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hP = m.G9
	hQ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[135])))
	if c9 == hP {
		goto bv
	}
	hR = m.G10
	if c9 != hR {
		goto bw
	}
bv:
	hS = Fn8390(m, bH, da)
	a = m.M
	X = hS
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	if X != 0 {
		goto by
	}
	g = l1
	h = 0
	i = bG
	j = 177
	goto a
bw:
	hT = m.Env.PyObject_GetItem(m, bH, da)
	a = m.M
	X = hT
	goto bx
by:
	bI = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[135])))
	hW = m.Env.PyDict_SetItem(m, s, hV, X)
	a = m.M
	if hW < bI {
		o = bI
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hX = m.G9
	hY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[136])))
	if dd == hX {
		goto bz
	}
	hZ = m.G10
	if dd != hZ {
		goto bA
	}
bz:
	h0 = Fn8390(m, bJ, de)
	a = m.M
	Y = h0
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y != 0 {
		goto bC
	}
	g = l1
	h = 0
	i = bI
	j = 178
	goto a
bA:
	h1 = m.Env.PyObject_GetItem(m, bJ, de)
	a = m.M
	Y = h1
	goto bB
bC:
	df = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
	h4 = m.Env.PyDict_SetItem(m, s, h3, Y)
	a = m.M
	if h4 < df {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[126])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h8 = m.Env.PyDict_SetItem(m, s, h6, h7)
	a = m.M
	if h8 < a8 {
		o = a8
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	h9 = m.G9
	ia = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[137])))
	if di == h9 {
		goto bD
	}
	ib = m.G10
	if di != ib {
		goto bE
	}
bD:
	ic = Fn8390(m, bK, dj)
	a = m.M
	t = ic
bF:
	dk = 180
	if t == 0 {
		p = a8
		q = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dl + 1
bG:
	dm = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	dn = 0
	ah = m.Env.PyObject_VectorcallMethod(m, ig, b+48, int32(-2147483646), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto C
	}
	bL = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		dq = bL
		goto bH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp
bH:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if ah == 0 {
		p = dn
		q = dk
		goto b
	}
	ds = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[137])))
	ij = m.Env.PyDict_SetItem(m, s, ii, ah)
	a = m.M
	if ij < ds {
		o = ds
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ik = m.G9
	il = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[140])))
	if dv == ik {
		goto bI
	}
	im = m.G10
	if dv != im {
		goto bJ
	}
bI:
	in = Fn8390(m, bM, dw)
	a = m.M
	u = in
bK:
	dx = 181
	if u == 0 {
		aX = dx
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dy + 1
bL:
	dz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	dA = 0
	ai = m.Env.PyObject_VectorcallMethod(m, iq, b+48, int32(-2147483646), dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dB {
		goto D
	}
	bN = dB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		dD = bN
		goto bM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC
bM:
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if ai == 0 {
		p = dA
		q = dx
		goto b
	}
	dF = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[141])))
	it = m.Env.PyDict_SetItem(m, s, is, ai)
	a = m.M
	if it < dF {
		o = dF
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	dI = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[142])))
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[143])))
	iw = m.Env.PyDict_SetItem(m, s, iu, iv)
	a = m.M
	if iw < bO {
		o = bO
		goto c
	}
	aj = 0
	dJ = m.Env.PyList_New(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	A = 183
	if dJ == aj {
		p = aj
		q = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ix = m.G9
	iy = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[144])))
	if dK == ix {
		goto bN
	}
	iz = m.G10
	if dK != iz {
		goto bO
	}
bN:
	iA = Fn8390(m, bP, dL)
	a = m.M
	f = iA
bP:
	if f == 0 {
		p = aj
		q = A
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G11
	if dM == iC {
		goto bQ
	}
	iD = m.G13
	if dM != iD {
		goto bR
	}
bQ:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if dN <= 1073741823 {
		goto bS
	}
	d = f
	bd = 0
	aB = 0
E:
	Z = bd
bT:
	if aB != 0 {
		goto bU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = m.G11
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iG != iH {
		goto bV
	}
	if dT <= Z {
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(iI+Z<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dU < 1073741824 {
		dW = dU
		bT = bR
		goto aj
	}
	bU = bR
ak:
	e = bU
	ex = Z + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jn = m.G13
	if ey == jn {
		goto bX
	}
	jo = m.G11
	if ey != jo {
		goto bY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != 2 {
		aD = ez
		goto al
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eB {
		eC = eA
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eB + 1
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = jp
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eD <= 1073741823 {
		b9 = b5
		eJ = eD
		goto am
	}
	aE = b5
an:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		aG = aE
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL == 0 {
		eR = aE
		eS = e
		goto ao
	}
	aG = aE
l:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	Fn8127(m, jA)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn8127(m, jC)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eT + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	eU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	cc = 0
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[139])))
	bh = m.Env.PyObject_VectorcallMethod(m, jE, b+48, int32(-2147483646), cc)
	a = m.M
	Fn8127(m, bg)
	a = m.M
	if bh == cc {
		gx = cc
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	eW = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	aH = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[139])))
	cd = m.Env.PyObject_VectorcallMethod(m, jG, b+48, int32(-2147483646), aH)
	a = m.M
	Fn8127(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if cd == aH {
		as = d
		at = aH
		au = bh
		goto f
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aI == 0 {
		O = l1
		P = cd
		Q = d
		R = aH
		S = A
		T = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bh
	jH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jI = Fn8396(m, jH, aI)
	a = m.M
	if jI != 0 {
		cv = d
		cw = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Z = ex
	goto bT
bE:
	id = m.Env.PyObject_GetItem(m, bK, dj)
	a = m.M
	t = id
	goto bF
bJ:
	io = m.Env.PyObject_GetItem(m, bM, dw)
	a = m.M
	u = io
	goto bK
bO:
	iB = m.Env.PyObject_GetItem(m, bP, dL)
	a = m.M
	f = iB
	goto bP
ap:
	if 1073741823 < bQ {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	dS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ba
	bd = bb
	aB = bc
	goto E
bR:
	a9 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if a9 != 0 {
		goto b2
	}
	dQ = 0
	O = l1
	P = dQ
	Q = dQ
	R = aj
	S = A
	T = f
	goto e
bS:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	dP = 0
	ba = f
	bQ = dO
	bb = dP
	bc = dP
	goto ap
b2:
	iE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iE)+112))
	if dR == 0 {
		as = a9
		at = aj
		au = f
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = a9
	bQ = iF
	bb = -1
	bc = dR
	goto ap
k:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto aq
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	iM = m.G1
	d1 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[144])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iO = m.Env.PyDict_SetItem(m, ak, iN, be)
	a = m.M
	if d1 <= iO {
		goto b3
	}
	bV = 0
	aY = l1
	aZ = bV
	a0 = bV
	a1 = d1
	a2 = 174
	a3 = bV
	a4 = ak
	goto H
bU:
	dX = m.T0[aB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		e = dX
		ex = Z
		goto bW
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto k
	}
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = Fn8198(m, dY, iK)
	a = m.M
	if iL == 0 {
		cv = d
		cw = A
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dW + 1
	bU = bT
	goto ak
bV:
	if dT <= Z {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+16+Z<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dV {
		bU = bS
		goto ak
	}
	dW = dV
	bT = bS
	goto aj
b3:
	d2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	iP = m.G9
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[145])))
	if d4 == iP {
		goto b4
	}
	iR = m.G10
	if d4 != iR {
		goto b5
	}
b4:
	iS = Fn8390(m, bW, d5)
	a = m.M
	aa = iS
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa != 0 {
		goto b7
	}
	d6 = 0
	g = l1
	h = d6
	i = d6
	j = 184
	goto a
b5:
	iT = m.Env.PyObject_GetItem(m, bW, d5)
	a = m.M
	aa = iT
	goto b6
b7:
	bX = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[145])))
	iW = m.Env.PyDict_SetItem(m, ak, iV, aa)
	a = m.M
	if iW < bX {
		o = bX
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iX = m.G9
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[146])))
	if d9 == iX {
		goto b8
	}
	iZ = m.G10
	if d9 != iZ {
		goto b9
	}
b8:
	i0 = Fn8390(m, bY, ea)
	a = m.M
	ab = i0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab != 0 {
		goto cb
	}
	g = l1
	h = 0
	i = bX
	j = 185
	goto a
b9:
	i1 = m.Env.PyObject_GetItem(m, bY, ea)
	a = m.M
	ab = i1
	goto ca
cb:
	eb = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[146])))
	i4 = m.Env.PyDict_SetItem(m, ak, i3, ab)
	a = m.M
	if i4 < eb {
		o = eb
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	i5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[147])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eg == ee {
		goto cc
	}
	i7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bZ, ef)
	a = m.M
	k = i7
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	eh = 186
	if k == 0 {
		aX = eh
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ei + 1
ce:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	al = m.Env.PyObject_VectorcallMethod(m, ja, b+48, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto F
	}
	b1 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		el = b1
		goto cf
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto F
	}
	el = ek
cf:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	if em != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = en
	if al == en {
		p = b0
		q = eh
		goto b
	}
	eo = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[147])))
	jd = m.Env.PyDict_SetItem(m, ak, jc, al)
	a = m.M
	if jd < eo {
		o = eo
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn8369(m, l1, b+92, b+88, b+84)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < er {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = er + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	je = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jg
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[149])))
	b2 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, ji, b+48, int32(-2147483644), b2)
	a = m.M
	Fn8127(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	if aC == b2 {
		goto z
	}
	es = Fn8382(m, l0, aC, b+108)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if es == 1 {
		goto ch
	}
	if es != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = jj
	goto T
cc:
	i8 = m.Env.PyObject_GetAttr(m, bZ, ef)
	a = m.M
	k = i8
	goto cd
ch:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jm
	Fn8185(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cy = b
	goto G
ao:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aG = eR
	goto l
bY:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto ci
	}
	as = d
	at = 0
	au = e
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eJ + 1
	aE = b9
	goto an
cj:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	eH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eH + 1
ck:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= eI {
		aE = b8
		goto an
	}
	b9 = b8
	eJ = eI
	goto am
al:
	if aD < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jq = m.G1
	jr = m.G34
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+107006, b)
	a = m.M
	as = d
	at = 0
	au = e
	goto f
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eE == 2 {
		goto cj
	}
	aD = eE
	goto al
cl:
	b6 = 0
	if aD < b6 {
		as = d
		at = b6
		au = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	eF = m.G1
	if aD == 1 {
		goto cm
	}
	eG = 29282
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF + eG
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, eF+55781, b+16)
	a = m.M
	as = d
	at = b6
	au = e
	goto f
cm:
	eG = 107542
	goto cn
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	if cb == 0 {
		gu = 0
		goto L
	}
	aF = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aF == 0 {
		gu = 1
		goto L
	}
	eO = 0
	jy = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn8388(m, jy, 2)
	a = m.M
	if jz < eO {
		O = l1
		P = aF
		Q = d
		R = l
		S = A
		T = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eP {
		aG = aF
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ
	if eQ != 0 {
		aG = aF
		goto l
	}
	eR = aF
	eS = l
	goto ao
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eZ {
		bj = an
		aK = am
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eZ + 1
	bj = an
	aK = am
	goto A
a3:
	jN = Fn8198(m, aK, aL)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto ay
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	Fn8192(m, l1, aK, aJ, bj)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if jN == ao {
		goto co
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e2
	if bk == e2 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e3 {
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e4
	if e4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8371(m, l1, j1, j2, j3)
	a = m.M
	goto N
co:
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = Fn8370(m, l1, jP)
	a = m.M
	if jQ == 0 {
		aN = 189
		aO = ao
		goto j
	}
	ce = m.G1
	Fn8164(m, ce+71237, 189, ce+1010)
	a = m.M
	Fn8368(m, l1, b+96, b+100, b+104)
	a = m.M
	cf = 193
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[150])))
	I = Fn8156(m, jR)
	a = m.M
	if I == 0 {
		aN = cf
		aO = ao
		goto j
	}
	jS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[151])))
	jT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if e6 == 0 {
		goto cp
	}
	jU = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, I, e5)
	a = m.M
	D = jU
cq:
	if D != 0 {
		goto cr
	}
	aN = cf
	aO = I
	goto j
cp:
	jV = m.Env.PyObject_GetAttr(m, I, e5)
	a = m.M
	D = jV
	goto cq
cr:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	jW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jX = m.G32
	if jW == jX {
		goto cs
	}
	ci = 0
	aM = D
	fd = b + 52
	fe = -2147483648
ct:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	bl = Fn8157(m, aM, fd, fe, ff)
	a = m.M
	Fn8127(m, ci)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aA:
	if bl != 0 {
		goto cu
	}
	aN = cf
	aO = 0
	goto j
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < e9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = e9 + 1
cv:
	fa = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fa {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fa + 1
cw:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto aB
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ci = ch
	aM = cg
	fd = b + 48
	fe = 1
	goto ct
cu:
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fi {
		goto aC
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj
	if fj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aC:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8127(m, jY)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	goto m
a5:
	K = kf
	goto a6
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fn + 1
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fo {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fo + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	fp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	aP = bn
	cl = ck
	fr = b + 48
	fs = 4
	goto a9
ba:
	kr = m.Env.PyObject_GetAttr(m, cm, fB)
	a = m.M
	B = kr
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	cn = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[117])))
	aR = m.Env.PyObject_VectorcallMethod(m, kv, b+48, int32(-2147483645), cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn8127(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if aR == fH {
		ap = cn
		aq = fD
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto aF
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	kw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8371(m, ac, kw, kx, ky)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8192(m, ac, kz, kA, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	g = ac
	h = F
	i = F
	j = aN
	goto a
aP:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aG
	}
	kL = m.G20
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fV, kM)
	a = m.M
	if kN != 0 {
		goto cA
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = fW
cB:
	g = l1
	h = 0
	i = fX
	j = 196
	goto a
aG:
	cp = Fn8167(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	if cp != 0 {
		L = cp
		goto aR
	}
	fX = 0
	goto cB
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aS:
	N = kQ
	goto aT
aV:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = f2 + 1
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f3 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	f4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	f6 = b + 48
	ar = bq
	aU = br
	f7 = 4
	goto aW
aX:
	k2 = m.Env.PyObject_GetAttr(m, cs, gh)
	a = m.M
	v = k2
	goto aY
a0:
	ct = gl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gn = ct
cF:
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto v
cE:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gm {
		goto v
	}
	gn = gm
	goto cF
aM:
	gA = 107542
	goto aN
}
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, iC, b, iD, cb, cc, de, iE, iF, al, bq, iG, iH, iI, br, df int32
	var am, a3, an, bs, iJ, iK, iL, dg, dh, di, e, cd, g, ce, dj, iM int32
	var iN, dk, dl, bt, dm, iO, dn, do, d, dp, cf, cg, f, q, iP, iQ int32
	var dq, iR, ch, dr, ci, ds, dt, cj, bu, ck, du, iS, iT, iU, dv, dw int32
	var aM, dx, l, dy, dz, dA, iV, dB, dC, bv, iW, dD, iX, cl, iY, a4 int32
	var dE, dF, iZ, i0, i1, dG, K, i2, i3, cm, cn, dH, dI, dJ, dK, aN int32
	var a5, dL, dM, i4, dN, dO, dP, dQ, ao, co, C, dR, i5, i6, dS, dT int32
	var dU, bw, i7, dV, dW, i8, cp, bx, by, bz, dX, bA, a6, n, dY, o int32
	var L, p, i9, ja, dZ, jb, cq, d0, cr, d1, cs, d2, bB, ct, d3, jc int32
	var jd, je, d4, d5, r, bC, d6, jf, jg, d7, d8, cu, d9, jh, ea, cv int32
	var eb, ec, a7, ji, jj, jk, jl, cw, ed, ee, jm, jn, jo, bD, ef, cx int32
	var eg, cy, eh, ei, u, ej, ek, cz, jp, cA, ap, el, em, en, eo, jq int32
	var jr, js, ep, eq, N, er, es, aO, et, eu, ev, ew, jt, cB, ju, a8 int32
	var ex, ey, jv, jw, jx, ez, O, jy, jz, bE, cC, eA, eB, eC, eD, eE int32
	var a9, eF, eG, jA, bF, eH, eI, eJ, eK, eL, ba, jB, eM, eN, eO, eP int32
	var jC, jD, jE, aP, aQ, eQ, eR, jF, cD, jG, bb, eS, eT, jH, jI, jJ int32
	var eU, D, cE, eV, jK, jL, bG, cF, eW, eX, eY, eZ, bc, e0, e1, e2 int32
	var e3, bH, e4, e5, cG, e6, e7, e8, e9, fa, fb, fc, c, E, fd, fe int32
	var ff, jM, cH, jN, bd, fg, fh, jO, jP, jQ, cI, be, cJ, fi, fj, fk int32
	var fl, fm, jR, P, fn, jS, fo, jT, fp, jU, jV, aa, cK, cL, fq, fr int32
	var jW, fs, jX, ft, jY, jZ, aq, fu, fv, fw, fx, fy, fz, j0, bf, fA int32
	var fB, j1, j2, cM, aR, bI, j3, j4, j5, fC, v, fD, fE, fF, j6, bJ int32
	var fG, j7, fH, ar, j8, bg, j9, ka, kb, cN, kc, kd, fI, ke, fJ, kf int32
	var kg, as, cO, kh, fK, ki, fL, kj, kk, at, bK, fM, fN, fO, fP, fQ int32
	var fR, fS, kl, Q, fT, km, fU, kn, fV, ko, kp, au, cP, fW, fX, kq int32
	var fY, kr, fZ, ks, kt, av, f0, f1, f2, f3, f4, f5, f6, ab, ku, bh int32
	var bL, kv, kw, kx, f7, w, f8, f9, ga, ky, bM, gb, kz, gc, aw, kA int32
	var bN, kB, kC, kD, gd, ac, ge, gf, gg, kE, kF, gh, kG, kH, gi, gj int32
	var gk, gl, gm, aS, gn, gp, gq, gr, gs, cQ, kI, kJ, aT, gt, gu, gv int32
	var bi, gw, gx, gy, gz, bj, kK, cR, ax, kL, gA, cS, gB, cT, gC, kM int32
	var ay, az, aA, kN, gD, kO, gE, kP, kQ, F, gF, bO, gG, kR, kS, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, kT, bP, kU, kV, kW, cU, gQ, kX int32
	var gR, kY, kZ, aB, gS, k0, gT, gU, k1, cV, k2, k3, gV, k4, R, gW int32
	var k5, gX, k6, gY, k7, k8, aC, cW, cX, gZ, g0, k9, g1, la, g2, lb int32
	var lc, aD, g3, g4, g5, g6, g7, g8, ld, bk, g9, ha, le, hb, lf, bl int32
	var lg, lh, li, cY, lj, aE, cZ, bQ, hc, hd, he, lk, bR, hf, ll, hg int32
	var ad, lm, bS, ln, lo, lp, hh, ae, hi, hj, hk, lq, lr, hl, hm, ls int32
	var lt, hn, ho, hp, hq, hr, bm, hs, ht, hu, hv, hw, lu, lv, aU, hx int32
	var hy, bn, hz, hA, hB, hC, hD, hE, hF, hG, c0, c1, c2, c3, c4, c5 int32
	var c6, hH, aF, hI, hJ, hK, lw, lx, hL, ly, lz, hM, hN, hO, hP, hQ int32
	var aV, hR, hS, hT, hU, hV, c7, lA, lB, aW, hW, hX, hY, bo, hZ, h0 int32
	var h1, h2, c8, c9, da, G, H, I, h3, aX, aY, aZ, h4, a0, a1, a2 int32
	var h5, h, i, j, k, db, S, T, U, V, W, X, Y, Z, h6, h7 int32
	var bT, bU, bV, bW, bX, bY, bZ, h8, h9, ia, b0, af, ag, ah, ai, aj int32
	var ak, ib, x, y, z, J, A, B, s, t, b1, ic, id, ie, ig, ih int32
	var ii, b2, ij, ik, b3, il, im, in, dc, b4, b5, b6, b7, b8, b9, io int32
	var ip, aG, aH, aI, aJ, aK, aL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, ca, iA, iB, bp int32
	var lC int64
	_, _, _, _, _ = iI, iL, jl, jo, jE
	dd = 0
	iC = m.G0
	b = iC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	iD = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(iD)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	if l3 == dd {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto f
	}
	if cb == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 25180
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs + 107542
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bs+106922, b+48)
	a = m.M
f:
	h8 = m.G1
	Fn11831(m, h8+25170, 301, h8+1278)
	a = m.M
	bp = 0
j:
	m.G0 = b + 144
	return bp
k:
	if aJ == 0 {
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iq {
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ir
	if ir != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < is {
		goto p
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = it
	if it != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aI == 0 {
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iu {
		goto q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iv
	if iv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	if aG == 0 {
		goto r
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	if aL == 0 {
		goto s
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iy {
		goto s
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iz
	if iz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca == 0 {
		bp = aH
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iA {
		bp = aH
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB
	if iB != 0 {
		bp = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bp = aH
	goto j
P:
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	goto k
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 == 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto u
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto v
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ii
	if ii != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b2 == 0 {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto w
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b3 == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto x
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	in = m.G1
	Fn11831(m, in+25170, J, in+1278)
	a = m.M
	dc = 0
	if an == dc {
		aG = x
		aH = dc
		aI = y
		aJ = z
		aK = A
		aL = B
		goto k
	}
	b4 = x
	b5 = dc
	b6 = y
	b7 = z
	b8 = A
	b9 = B
	goto P
e:
	ib = 0
	x = af
	y = ag
	z = ah
	J = ai
	A = aj
	B = ak
	s = ib
	t = ib
	goto b
Q:
	b0 = 0
	af = b0
	ag = b0
	ah = h9
	ai = ia
	aj = b0
	ak = b0
	goto e
bb:
	di = 0
	e = m.Env.PyList_New(m, di)
	a = m.M
	if e != 0 {
		goto bc
	}
	h9 = di
	ia = 320
	goto Q
bd:
	if al == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	an = m.Env.PyList_New(m, a3)
	a = m.M
	if an != 0 {
		goto bb
	}
	h9 = a3
	ia = 319
	goto Q
N:
	if l2 != 1 {
		goto ba
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	am = br
	goto y
O:
	iE = m.G1
	iF = Fn12017(m, l3, l1+l2<<2, b+112, b+100, l2, cb, iE+25180)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iF < 0 {
		goto bd
	}
	if l2 != 0 {
		am = al
		goto y
	}
	if al != 0 {
		am = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq + 25180
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq + 107542
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_Format(m, iH, bq+106922, b+80)
	a = m.M
	goto f
a9:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	goto O
bc:
	cd = 0
	g = m.Env.PyList_New(m, cd)
	a = m.M
	if g == 0 {
		ce = 0
		af = ce
		ag = cd
		ah = e
		ai = 321
		aj = ce
		ak = ce
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iM = m.G11
	if dj == iM {
		goto bg
	}
	iN = m.G13
	if dj != iN {
		goto bh
	}
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		dl = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	dl = 0
bi:
	d = am
	dp = 0
	cf = dl
bj:
	cg = b + 116
	f = 0
	q = dp
d:
	if cf != 0 {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != iQ {
		goto bl
	}
	if dq <= q {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(iR+q<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dr < 1073741824 {
		dt = dr
		cj = ch
		goto R
	}
	bu = ch
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	c = bu
	E = q + 1
bm:
	if f == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ff = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[153])))
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[154])))
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cH, jN)
	a = m.M
	if bd == 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = bd
bp:
	cJ = 0
	fi = m.Env.PyObject_IsInstance(m, c, be)
	a = m.M
	if fi != -1 {
		goto bq
	}
	h = cJ
	i = c
	j = d
	k = 325
a:
	db = 0
	S = h
	T = i
	U = j
	V = e
	W = k
	X = db
	Y = db
	Z = db
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h6 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h7
	if h7 != 0 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bT = S
	bU = T
	bV = V
	bW = W
	bX = X
	bY = Y
	bZ = Z
A:
	x = bT
	y = bU
	z = bV
	J = bW
	A = g
	B = bX
	s = bY
	t = bZ
	goto b
bh:
	bt = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if bt == 0 {
		dm = 0
		af = dm
		ag = cd
		ah = e
		ai = 324
		aj = g
		ak = dm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	if dn != 0 {
		d = bt
		dp = -1
		cf = dn
		goto bj
	}
	do = 0
	h = do
	i = do
	j = bt
	k = 324
	goto a
h:
	h5 = 0
	S = a0
	T = c
	U = d
	V = e
	W = a1
	X = h5
	Y = a2
	Z = h5
	goto g
i:
	h4 = 0
	S = aX
	T = c
	U = d
	V = e
	W = aY
	X = h4
	Y = h4
	Z = aZ
	goto g
c:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = h3
	aX = h3
	aY = H
	aZ = I
	goto i
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	G = c9
	H = da
	I = 0
	goto c
T:
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto U
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	hK = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	ly = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	hN = 25
	hO = 31
	hP = 2
	hQ = 7
	aV = Fn12061(m, b+112, 4, ly+lz+33, hM<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hM)>>(uint(hP)%32))&hQ|(hL<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hL)>>(uint(hP)%32))&hQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	hR = 327
	if aV == 0 {
		aX = aR
		aY = hR
		aZ = v
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hU {
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hV
	if hV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	aW = Fn11824(m, lB, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hY
	if aW == hY {
		h = c7
		i = c
		j = d
		k = hR
		goto a
	}
	bo = 0
	Fn11865(m, aW, bo, bo, bo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hZ <= 1073741823 {
		goto br
	}
	G = b + 140
	H = 327
	I = bo
	goto c
Y:
	hH = 0
	if c2 != 0 {
		S = c0
		T = c1
		U = c2
		V = c3
		W = c4
		X = c5
		Y = hH
		Z = c6
		goto g
	}
	bT = c0
	bU = c1
	bV = c3
	bW = c4
	bX = c5
	bY = hH
	bZ = c6
	goto A
Z:
	Fn12025(m, bj, aA, ay, az)
	a = m.M
	c0 = 0
	c1 = c
	c2 = d
	c3 = e
	c4 = hF
	c5 = bP
	c6 = hG
	goto Y
aa:
	hF = hE
	hG = 0
	goto Z
bs:
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	hC = b + 140
	hD = 340
	if hB == 0 {
		c8 = aU
		c9 = hC
		da = hD
		goto B
	}
	G = hC
	H = hD
	I = bn
	goto c
ab:
	h = 0
	i = c
	j = d
	k = hA
	goto a
ac:
	cZ = 341
	bQ = 0
	hc = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	he = hd + hc
	if uint32(hd) <= uint32(he) {
		goto bt
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(lk+he<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		hg = bR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf + 1
	ad = bR
bu:
	if ad == 0 {
		h = bQ
		i = c
		j = d
		k = cZ
		goto a
	}
	lm = m.G1
	bS = m.Env.PyObject_Str(m, ad)
	a = m.M
	if bS == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[157])))
	lo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lp = m.G33
	if lo == lp {
		ae = bS
		goto bv
	}
	hh = Fn12018(m, bS, ln)
	a = m.M
	if hh == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ae = hh
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	hk = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	hl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	hm = 340
	ls = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	bm = Fn12061(m, b+112, 4, ls+lt+33, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hl<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hl)>>(uint(hq)%32))&hr))
	a = m.M
	if bm == 0 {
		a0 = bQ
		a1 = hm
		a2 = ae
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	lu = m.G16
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	aU = Fn11824(m, lv, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ah:
	if aU == 0 {
		hA = hm
		goto ab
	}
	bn = 0
	Fn11865(m, aU, bn, bn, bn)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hz <= 1073741823 {
		goto bs
	}
	G = b + 140
	H = 340
	I = bn
	goto c
bw:
	h = 0
	i = c
	j = d
	k = 342
	goto a
ai:
	h = 0
	i = f
	j = fb
	k = fc
	goto a
l:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	aM = m.Env.PySet_New(m, e)
	a = m.M
	if aM != 0 {
		goto bx
	}
	dx = 0
	af = dx
	ag = f
	ah = e
	ai = 345
	aj = g
	ak = dx
	goto e
bk:
	ck = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck != 0 {
		c = ck
		E = q
		goto bm
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto l
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn11854(m, du, iT)
	a = m.M
	if iU != 0 {
		goto by
	}
	fb = d
	fc = 324
	goto ai
R:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dt + 1
	bu = cj
	goto S
bl:
	if dq <= q {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ds {
		bu = ci
		goto S
	}
	dt = ds
	cj = ci
	goto R
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bx:
	l = m.Env.PySequence_List(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if l == 0 {
		fb = aM
		fc = 345
		goto ai
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	dA = 0
	iV = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(dA <= iV) {
		af = dA
		ag = f
		ah = e
		ai = 345
		aj = g
		ak = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	iW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iW == bv {
		aP = bv
		aQ = bv
		goto m
	}
	dD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[153])))
	cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[158])))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cl, iY)
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dE {
		K = a4
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE + 1
	K = a4
am:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i3 = m.G32
	if i2 == i3 {
		goto bA
	}
	aN = 0
	a5 = K
	dL = -2147483647
	dM = cg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	i4 = Fn11824(m, a5, dM, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i4
	if aN == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
an:
	ao = 349
	co = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == co {
		goto ao
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G11
	if dR == i5 {
		goto bC
	}
	i6 = m.G13
	if dR != i6 {
		goto bD
	}
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if dS <= 1073741823 {
		goto bE
	}
	bA = 0
	a6 = 0
	n = C
D:
	dY = 0
	o = dY
	L = bA
	p = dY
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if a6 != 0 {
		goto bF
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ja = m.G11
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != ja {
		goto bG
	}
	if dZ <= L {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jb+L<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if d0 < 1073741824 {
		cs = cq
		d2 = d0
		goto ap
	}
	bB = cq
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	r = bB
	bC = L + 1
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jf = m.G13
	if d6 == jf {
		goto bI
	}
	jg = m.G11
	if d6 != jg {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d7 != 2 {
		a7 = d7
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d9 {
		ea = d8
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d9 + 1
	jh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ea = jh
bK:
	cv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cy = cu
as:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	N = cy
F:
	if o == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	ew = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[153])))
	cB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[159])))
	ju = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cB, ju)
	a = m.M
	if a8 == ev {
		goto bM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ex {
		O = a8
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex + 1
	O = a8
au:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jz = m.G32
	if jy == jz {
		goto bN
	}
	eE = 0
	a9 = O
	eF = cg
	eG = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	jA = Fn11824(m, a9, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bF == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	eL = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == eL {
		goto aw
	}
	jB = m.Env.PyList_Extend(m, an, ba)
	a = m.M
	if jB == -1 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		o = N
		L = bC
		p = aO
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		o = N
		L = bC
		p = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = N
	L = bC
	p = aO
	goto E
ax:
	fa = 0
	af = fa
	ag = f
	ah = l
	ai = 349
	aj = g
	ak = fa
	goto e
ao:
	af = co
	ag = f
	ah = l
	ai = ao
	aj = g
	ak = 0
	goto e
ay:
	c0 = o
	c1 = f
	c2 = ap
	c3 = l
	c4 = 349
	c5 = p
	c6 = n
	goto Y
az:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = 0
	t = n
	goto b
aw:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = eL
	t = n
	goto b
m:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[153])))
	cD = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[160])))
	jG = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cD, jG)
	a = m.M
	if bb == eQ {
		goto bP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		D = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS + 1
	D = bb
aA:
	cE = m.Env.PyNumber_Add(m, an, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	if cE != 0 {
		goto bQ
	}
	eV = 0
	S = aP
	T = f
	U = D
	V = l
	W = 352
	X = aQ
	Y = eV
	Z = eV
	goto g
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bR
	}
	iZ = m.G20
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dF, i0)
	a = m.M
	if i1 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dG = Fn11838(m, cl)
	a = m.M
	if dG == 0 {
		goto ax
	}
	K = dG
	goto am
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	aN = cn
	a5 = cm
	dL = 2
	dM = b + 112
	goto bB
aC:
	if 1073741823 < cp {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	dX = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bA = bx
	a6 = by
	n = bz
	goto D
bD:
	bw = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bw == 0 {
		goto ao
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i7)+112))
	if dV != 0 {
		goto bU
	}
	dW = 0
	x = co
	y = f
	z = l
	J = ao
	A = g
	B = dW
	s = dW
	t = bw
	goto b
bE:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	dU = 0
	cp = dT
	bx = dU
	by = dU
	bz = C
	goto aC
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(C)))
	cp = i8
	bx = -1
	by = dV
	bz = bw
	goto aC
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	eO = m.G1
	if ap != 0 {
		goto bW
	}
	eP = 29282
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO + eP
	jC = m.G34
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, eO+55781, b+32)
	a = m.M
	goto ay
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		aP = o
		aQ = p
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		aP = o
		aQ = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aP = o
	aQ = p
	goto m
bF:
	ct = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct != 0 {
		r = ct
		bC = L
		goto bH
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto n
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = Fn11854(m, d3, jd)
	a = m.M
	if je != 0 {
		goto bY
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
	bB = cs
	goto aq
bG:
	if dZ <= L {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+L<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		bB = cr
		goto aq
	}
	cs = cr
	d2 = d1
	goto ap
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bJ:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if u != 0 {
		goto bZ
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
b0:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef + 1
b1:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eg {
		cy = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eg + 1
	cy = bD
	goto as
ar:
	if a7 < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ji = m.G1
	jj = m.G34
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+107006, b)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ec == 2 {
		goto b0
	}
	a7 = ec
	goto ar
b2:
	cw = 0
	if a7 < cw {
		x = o
		y = f
		z = l
		J = ao
		A = g
		B = p
		s = cw
		t = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	ed = m.G1
	if a7 == 1 {
		goto b3
	}
	ee = 29282
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + ee
	jm = m.G34
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, ed+55781, b+16)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = cw
	t = n
	goto b
b3:
	ee = 107542
	goto b4
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	jp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	ap = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ap == cz {
		em = cz
		goto b5
	}
	el = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if el != 0 {
		goto b6
	}
	em = 1
b5:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jq = Fn12092(m)
	a = m.M
	if jq == 0 {
		goto bV
	}
	goto ay
b6:
	jr = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	js = Fn12093(m, jr, 2)
	a = m.M
	if !(0 <= js) {
		S = o
		T = f
		U = ap
		V = l
		W = 349
		X = p
		Y = u
		Z = n
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		N = ap
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		N = ap
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	N = ap
	goto F
bM:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto b7
	}
	jv = m.G20
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ey, jw)
	a = m.M
	if jx == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ez = Fn11838(m, cB)
	a = m.M
	if ez == 0 {
		goto az
	}
	O = ez
	goto au
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA + 1
b8:
	eB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eB + 1
b9:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eE = bE
	a9 = cC
	eF = b + 112
	eG = 3
	goto bO
bW:
	eP = 107542
	goto bX
J:
	af = aP
	ag = f
	ah = l
	ai = 352
	aj = g
	ak = aQ
	goto e
bP:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ca
	}
	jH = m.G20
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eT, jI)
	a = m.M
	if jJ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eU = Fn11838(m, cD)
	a = m.M
	if eU == 0 {
		goto J
	}
	D = eU
	goto aA
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G32
	if jK == jL {
		goto cb
	}
	bc = D
	e0 = 0
	e1 = -2147483647
	e2 = cg
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	e3 = Fn11824(m, bc, e2, e1)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH == 0 {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e5
	if e5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if e3 != 0 {
		b4 = aP
		b5 = e3
		b6 = f
		b7 = l
		b8 = g
		b9 = aQ
		goto P
	}
	goto J
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eW + 1
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eX + 1
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	bc = cF
	e0 = bG
	e1 = 2
	e2 = b + 112
	goto cc
bn:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aJ
	}
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fh, jP)
	a = m.M
	if jQ != 0 {
		goto cf
	}
	G = b + 140
	H = 325
	I = 0
	goto c
aJ:
	cI = Fn11838(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI != 0 {
		be = cI
		goto bp
	}
	h = 0
	i = c
	j = d
	k = 325
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fl
	if fi == fl {
		goto cg
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		goto ch
	}
	bf = 0
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fA <= bf {
		goto aL
	}
	if bf <= fA>>1 {
		goto aL
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j1+bf<<2))) = c
	f = c
	q = E
	goto d
cg:
	kd = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[161])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fJ == 0 {
		goto ck
	}
	kf = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	as = kf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	cO = 330
	if as == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	kh = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[162])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fL == 0 {
		goto cm
	}
	kj = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	at = kj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if at == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	bK = 0
	fM = Fn12060(m, as, at)
	a = m.M
	if fM < bK {
		h = bK
		i = c
		j = d
		k = cO
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	if fM == fR {
		goto co
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto aO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(kl+fS<<2+-4)))
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT + 1
cp:
	km = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fV == 0 {
		goto cq
	}
	ko = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Q, fU)
	a = m.M
	au = ko
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	cP = 331
	if au == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aP
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	kq = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[163])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fZ == 0 {
		goto cs
	}
	ks = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	av = ks
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if av == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	f0 = 0
	f1 = Fn12038(m, au, av)
	a = m.M
	if f1 < f0 {
		h = f0
		i = c
		j = d
		k = cP
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto aQ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	if f1 == f6 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ku = m.G1
	bh = 333
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == ab {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[157])))
	kw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kx = m.G33
	if kw == kx {
		w = bL
		goto cu
	}
	f7 = Fn12018(m, bL, kv)
	a = m.M
	if f7 == 0 {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	w = f7
cu:
	f8 = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = f9 + f8
	if uint32(f9) <= uint32(ga) {
		goto cv
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ky+ga<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		gc = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	aw = bM
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	if aw == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kA = m.G1
	bN = m.Env.PyObject_Str(m, aw)
	a = m.M
	if bN == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[157])))
	kC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	kD = m.G33
	if kC == kD {
		ac = bN
		goto cx
	}
	gd = Fn12018(m, bN, kB)
	a = m.M
	if gd == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	ac = gd
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aT
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gg = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	gh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	kG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gj = 25
	gk = 31
	gl = 2
	gm = 7
	aS = Fn12061(m, b+112, 4, kG+kH+33, gi<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gi)>>(uint(gl)%32))&gm|(gh<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gh)>>(uint(gl)%32))&gm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	gn = 332
	if aS != 0 {
		goto cy
	}
	S = ab
	T = c
	U = d
	V = e
	W = gn
	X = 0
	Y = w
	Z = ac
	goto g
aL:
	kc = m.Env.PyList_Append(m, e, c)
	a = m.M
	if kc != -1 {
		f = c
		q = E
		goto d
	}
	h = 0
	i = c
	j = d
	k = 329
	goto a
cz:
	j2 = m.G1
	cM = 328
	aR = 0
	bI = m.Env.PyObject_Str(m, c)
	a = m.M
	if bI == aR {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[157])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j5 = m.G33
	if j4 == j5 {
		v = bI
		goto cA
	}
	fC = Fn12018(m, bI, j3)
	a = m.M
	if fC == 0 {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	v = fC
cA:
	fD = -1
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fF = fE + fD
	if uint32(fE) <= uint32(fF) {
		goto cB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j6+fF<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fG {
		fH = bJ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fG + 1
	ar = bJ
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	if ar == 0 {
		aX = aR
		aY = cM
		aZ = v
		goto i
	}
	j8 = m.G1
	bg = m.Env.PyObject_Str(m, ar)
	a = m.M
	if bg != 0 {
		goto cD
	}
	G = b + 132
	H = 328
	I = v
	goto c
ch:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(jR+fm<<2+-4)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fn + 1
cE:
	jS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	jT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fp == 0 {
		goto cF
	}
	jU = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	aa = jU
cG:
	cK = 326
	cL = 0
	if aa == cL {
		h = cL
		i = c
		j = d
		k = cK
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	jW = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[163])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ft == 0 {
		goto cH
	}
	jY = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	aq = jY
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		a0 = cL
		a1 = cK
		a2 = aa
		goto h
	}
	fu = 0
	fv = Fn12038(m, aa, aq)
	a = m.M
	if fv < fu {
		a0 = fu
		a1 = cK
		a2 = aa
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto aX
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if fv != 0 {
		goto cz
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = j0
	goto ci
cF:
	jV = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	aa = jV
	goto cG
cH:
	jZ = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	aq = jZ
	goto cI
aU:
	ar = fH
	goto cC
cB:
	j7 = Fn12095(m, e, fD)
	a = m.M
	fH = j7
	goto aU
cD:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[157])))
	ka = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kb = m.G33
	if ka == kb {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
		aF = bg
		goto T
	}
	cN = Fn12018(m, bg, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	if cN != 0 {
		aF = cN
		goto T
	}
	aX = aR
	aY = 328
	aZ = v
	goto i
ck:
	kg = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	as = kg
	goto cl
cm:
	kk = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	at = kk
	goto cn
co:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gV != 0 {
		goto cJ
	}
	bk = 0
cK:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if g9 <= bk {
		goto aY
	}
	if bk <= g9>>1 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	le = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(le+bk<<2))) = c
	f = c
	q = E
	goto d
aO:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cR = kK
cM:
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ax == 0 {
		goto cN
	}
	kL = m.G5
	if ax != kL {
		goto cO
	}
cN:
	gA = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gA != 0 {
		cR = gA
		goto cM
	}
	cS = 0
	ay = cS
	az = cS
	aA = cS
cP:
	kN = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[164])))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gE == 0 {
		goto cQ
	}
	kP = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	F = kP
cR:
	if F == 0 {
		goto aZ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF <= bO {
		goto a0
	}
	if bO <= gF>>1 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gG + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO + 1
	kR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kR+bO<<2))) = F
cT:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto a1
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
	if aA == gJ {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL
	if gL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gM {
		goto M
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN
	if gN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if az == 0 {
		f = c
		q = E
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		f = c
		q = E
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		f = c
		q = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = c
	q = E
	goto d
cq:
	kp = m.Env.PyObject_GetAttr(m, Q, fU)
	a = m.M
	au = kp
	goto cr
cs:
	kt = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	av = kt
	goto ct
aS:
	aw = gc
	goto cw
cv:
	kz = Fn12095(m, e, f8)
	a = m.M
	gc = kz
	goto aS
cy:
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	kI = m.G16
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aT = Fn11824(m, kJ, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	gt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a4:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gv
	if aT == gv {
		h = cQ
		i = c
		j = d
		k = gn
		goto a
	}
	bi = 0
	Fn11865(m, aT, bi, bi, bi)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if !(gw <= 1073741823) {
		G = b + 136
		H = 332
		I = bi
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gx
	gy = b + 136
	gz = 332
	if gx == 0 {
		c8 = aT
		c9 = gy
		da = gz
		goto B
	}
	G = gy
	H = gz
	I = bi
	goto c
cO:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB + 1
cU:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gC + 1
cV:
	kM = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	ay = ax
	az = kM
	aA = cT
	goto cP
cQ:
	kQ = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	F = kQ
	goto cR
aZ:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11790(m, kT)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	Fn11790(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn12031(m, bj, kV)
	a = m.M
	if kW != 0 {
		goto cW
	}
	hE = 335
	goto aa
a0:
	kS = m.Env.PyList_Append(m, e, F)
	a = m.M
	if kS == -1 {
		goto aZ
	}
	goto cT
cW:
	cU = m.G1
	Fn11831(m, cU+25170, 335, cU+1278)
	a = m.M
	Fn12030(m, bj, b+136, b+132, b+140)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[165])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gR == 0 {
		goto cX
	}
	kY = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	aB = kY
cY:
	gS = 337
	if aB == 0 {
		hE = gS
		goto aa
	}
	k0 = Fn12088(m, e, aB)
	a = m.M
	if k0 == -1 {
		hF = gS
		hG = aB
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11790(m, k1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn11790(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn11790(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	Fn12025(m, bj, aA, ay, az)
	a = m.M
	f = c
	q = E
	goto d
cX:
	kZ = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	aB = kZ
	goto cY
aY:
	lj = m.Env.PyList_Append(m, g, c)
	a = m.M
	if lj != -1 {
		f = c
		q = E
		goto d
	}
	goto bw
cZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	lf = m.G1
	bl = m.Env.PyObject_Str(m, c)
	a = m.M
	if bl != 0 {
		goto c0
	}
	G = b + 136
	H = 341
	I = hb
	goto c
cJ:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k4+gV<<2+-4)))
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gW + 1
c1:
	k5 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gY == 0 {
		goto c2
	}
	k7 = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, R, gX)
	a = m.M
	aC = k7
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	cW = 339
	cX = 0
	if aC == cX {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	k9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[163])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if g2 == 0 {
		goto c4
	}
	lb = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	aD = lb
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	if aD == 0 {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	g3 = 0
	g4 = Fn12038(m, aC, aD)
	a = m.M
	if g4 < g3 {
		h = g3
		i = c
		j = d
		k = cW
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto a8
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g8
	if g8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if g4 != 0 {
		goto cZ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = ld
	goto cK
c2:
	k8 = m.Env.PyObject_GetAttr(m, R, gX)
	a = m.M
	aC = k8
	goto c3
c4:
	lc = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	aD = lc
	goto c5
c0:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[157])))
	lh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	li = m.G33
	if lh == li {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
		aE = bl
		goto ac
	}
	cY = Fn12018(m, bl, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	if cY != 0 {
		aE = cY
		goto ac
	}
	hA = 341
	goto ab
ad:
	ad = hg
	goto bu
bt:
	ll = Fn12095(m, g, hc)
	a = m.M
	hg = ll
	goto ad
br:
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h0
	h1 = b + 140
	h2 = 327
	if h0 != 0 {
		G = h1
		H = h2
		I = bo
		goto c
	}
	c8 = aW
	c9 = h1
	da = h2
	goto B
}
