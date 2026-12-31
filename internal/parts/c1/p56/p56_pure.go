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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6 + 76419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6 + 106951
	ic = m.G16
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, a6+106331, b+80)
	a = m.M
b:
	c1 = m.G1
	Fn780(m, c1+76392, 2178, c1+2244)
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
	Fn780(m, hN+76392, hE, hN+2244)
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
	h6 = Fn927(m, l3, l1+l2<<2, b+168, bO, b+140, l2, bM, h5+76419, bO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4 + 76419
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4 + 106951
	h7 = m.G16
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, a4+106331, b+112)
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
	dT = 29040
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	iI = m.G34
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, dS+55460, b+64)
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
	iC = m.Env.PyErr_Format(m, iB, iz+106415, b+32)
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
	dI = 29040
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH + dI
	iD = m.G34
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, dH+55460, b+48)
	a = m.M
	ab = f
	ac = j
	ad = bZ
	ae = dG
	goto l
ck:
	dI = 106951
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
	dT = 106951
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf
		jg = m.G16
		jh = *(*int32)(unsafe.Add(a, uint32(jg)))
		ji = m.Env.PyErr_Format(m, jh, eq+28805, b+16)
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
	Fn780(m, fy+76392, b9, fy+2244)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = gk + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kl
		km = m.G16
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		ko = m.Env.PyErr_Format(m, kn, gk+28805, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 55170
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 29040
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, co+106331, b+48)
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
	Fn2071(m, j5+55141, 512, j5+2406)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 55170
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5 + 29040
	nz = m.G16
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, c5+106331, b+80)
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
	Fn2071(m, jG+55141, H, jG+2406)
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
	kh = Fn2161(m, l3, et, b+128, b+112, l2, cn, kg+55170)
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
	kc = Fn2161(m, l3, et, b+128, b+112, l2, cn, kb+55170)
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
	gC = 29040
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB + gC
	lO = m.G34
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, gB+55460, b+32)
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
	lh = m.Env.PyErr_Format(m, lg, le+106415, b)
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
	fG = 29040
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF + fG
	li = m.G34
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, fF+55460, b+16)
	a = m.M
	dJ = fE
	dK = dA
	goto V
cG:
	fG = 106951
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
	gC = 106951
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
	m.Env.PyErr_SetString(m, gN, gL+100335)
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
	ck = m.Env.PyImport_AddModuleRef(m, cj+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[36]))) = ck
	if ck == 0 {
		d = ba
		c = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+68456)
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
	gQ = m.Env.PyObject_SetAttrString(m, gO, bb+88099, gP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd + 14378
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 57703
	cp = b + 32
	gS = m.Env.PyOS_snprintf(m, cp, int32(200), bd+79118, b)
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
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+106951, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39]))) = cv
	if cv == 0 {
		d = ct
		c = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+106951, cw)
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
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+275072+bg))))
	ad = cA
	aT = gW | 65280
	s = bg + 1
aX:
	if aT&1 == 0 {
		goto aY
	}
	gX = m.G1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+275072+s))))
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
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+274896+aX))))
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
	cD = gZ + 275072 + s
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
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+275072+s+2))))
	bi = s + 3
	aU = g1
	bj = aL<<7&16256 + bh
	goto s
a1:
	kL = m.G1
	kM = m.G6
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	m.Env.PyErr_SetString(m, kN, kL+77622)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+933188+bo)))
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
	hg = m.Env.PyDict_GetItemString(m, bq, hf+14378)
	a = m.M
	if hg != 0 {
		goto a9
	}
	cN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[32])))
	hi = m.Env.PyDict_SetItemString(m, bq, cN+14378, hh)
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
	*(*int32)(unsafe.Add(a, uint32(g5+933188+aX+24))) = aZ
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
	b3 = m.Env.PyCode_NewEmpty(m, f0+3195, f0+14373, c)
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
	m.Env.PyErr_SetString(m, kY, kW+14373)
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
	f9 = m.Env.PyCode_NewEmpty(m, f8+3195, f8+14373, c)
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
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+78765)
	a = m.M
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg + 80465
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg + 106951
	jx = m.G16
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cg+106331, b+48)
	a = m.M
b:
	en = m.G1
	Fn5720(m, en+80443, 99, en+1906)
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
	Fn5720(m, jj+80443, b9, jj+1906)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(ee+954212+ef<<2)+1868))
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
	jr = Fn5817(m, l3, l1+l2<<2, b+112, b+108, l2, dh, jq+80465)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 80465
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 106951
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, cd+106331, b+80)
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
	Fn5720(m, i0+80443, iY, i0+1906)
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
	Fn5720(m, iW+80443, d5, iW+1906)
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
	md = m.Env.PyErr_Format(m, mc, ma+55460, b+32)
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
	jQ = Fn5818(m, jP+954328, e)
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
	dS = j2 + 29040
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
	jY = m.Env.PyErr_Format(m, jX, jV+106415, b)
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
	eT = 29040
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS + eT
	jZ = m.G34
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eS+55460, b+16)
	a = m.M
	dU = dq
	dV = eR
	goto D
bY:
	eT = 106951
	goto bZ
bT:
	j4 = m.G1
	as = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		dR = e4
		dS = j4 + 106951
		dT = 1
		goto E
	}
	j5 = m.G1
	bi = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bi == 0 {
		dR = as
		dS = j5 + 29040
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
	Y = *(*int32)(unsafe.Add(a, uint32(h1+954212+h2<<2)+1904))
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
	Fn5720(m, ie+36628, dI, ie+1906)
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
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ca, b, cb, c, w, x, at, cc, cd, ce, cf, au, cg, ch, ci int32
	var y, av, cj, z, aw, ck, A, ax, cl, B, ay, cm, C, az, cn, D int32
	var aA, co, E, aB, cp, cq, aC, cr, cs, ct, cu, aD, cv, cw, cx, cy int32
	var aE, cz, cA, cB, cC, aF, cD, cE, cF, cG, aG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, cO, aI, cP, cQ, cR, cS, aJ, cT, cU, cV, F, aK, cW int32
	var G, aL, cX, H, aM, cY, I, aN, cZ, J, aO, c0, K, aP, c1, L int32
	var aQ, c2, N, aR, c3, O, aS, c4, P, aT, c5, Q, aU, c6, c7, aV int32
	var c8, c9, da, R, aW, db, dc, aX, dd, de, aY, o, aZ, p, a0, df int32
	var a1, a2, a3, S, T, a4, dg, U, a5, dh, V, a6, di, W, a7, dj int32
	var X, a8, dk, Y, a9, dl, Z, ba, dm, dn, bb, do, dp, dq, dr, bc int32
	var ds, dt, du, dv, bd, dw, dx, dy, dz, be, dA, dB, dC, dD, bf, dE int32
	var dF, dG, dH, bg, dI, dJ, dK, dL, bh, dM, dN, dO, dP, bi, dQ, dR int32
	var dS, aa, bj, dT, ab, bk, dU, ac, bl, dV, ad, bm, dW, ae, bn, dX int32
	var af, bo, dY, ag, bp, dZ, ah, bq, d0, ai, br, d1, aj, bs, d2, ak int32
	var bt, d3, d4, bu, d5, d6, d7, al, bv, d8, d9, bw, ea, eb, bx, q int32
	var by, i, ec, bz, bA, ed, ee, ef, am, r, bB, bC, bD, bE, j, an int32
	var bF, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var ao, eL, k, bG, bH, eM, eN, eO, bI, e, eP, bJ, eQ, bK, eR, eS int32
	var g, s, bL, eT, eU, l, n, bM, bN, ap, aq, bO, bP, f, d, t int32
	var u, eV, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, ar, v, b6, b7, b8, b9 int32
	_ = ef
	as = 0
	ca = m.G0
	b = ca - 288
	m.G0 = b
	base.MemoryFill(m, b+32, as, int32(124))
	cb = m.G1
	base.MemoryCopy(m, b+160, cb+795184, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto k
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56965
	ec = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	if -1 < l2 {
		goto v
	}
	bz = i + 8377
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if -1 < l2 {
		goto x
	}
	bA = i + 29040
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ed = m.G16
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, i+106331, b)
	a = m.M
k:
	am = 0
z:
	r = *(*int32)(unsafe.Add(a, uint32(b+32+am)))
	if r == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	bD = am + 4
	if bD != 124 {
		am = bD
		goto z
	}
	bE = m.G1
	Fn5882(m, bE+56941, 14, bE+1538)
	a = m.M
	b9 = 0
A:
	m.G0 = b + 288
	return b9
d:
	bF = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+132))
	el = *(*int32)(unsafe.Add(a, uint32(b)+128))
	em = *(*int32)(unsafe.Add(a, uint32(b)+124))
	en = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	er = *(*int32)(unsafe.Add(a, uint32(b)+104))
	es = *(*int32)(unsafe.Add(a, uint32(b)+100))
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[107])))
	ao = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	eL = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, eK, ao, eL)
	a = m.M
	if k == 0 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		e = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bG + 1
	e = k
m:
	eP = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[109])))
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bK == 0 {
		goto C
	}
	eR = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, e, bJ)
	a = m.M
	g = eR
D:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto E
	}
	if 1073741823 < s {
		goto n
	}
	bL = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	eT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eU = m.G32
	if eT == eU {
		goto F
	}
	f = g
	d = 0
	t = b + 160 | 4
	u = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	eV = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[110])))
	if h == 0 {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ + 1
H:
	bR = m.Env.PyObject_Vectorcall(m, f, t, u, h)
	a = m.M
	if d == 0 {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if bR == 0 {
		goto a
	}
	b5 = bR
I:
	ar = 0
J:
	v = *(*int32)(unsafe.Add(a, uint32(b+32+ar)))
	if v == 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	b8 = ar + 4
	if b8 != 124 {
		ar = b8
		goto J
	}
	b9 = b5
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	an = j
	goto d
j:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		goto u
	}
l:
	cc = m.G1
	cd = Fn5937(m, l3, l1+l2<<2, b+160, b+32, l2, w, cc+56965)
	a = m.M
	if cd < 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ce != 0 {
		goto M
	}
	cf = m.G62
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < au {
		goto N
	}
	cg = m.G62
	*(*int32)(unsafe.Add(a, uint32(cg))) = au + 1
N:
	ch = m.G62
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
M:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ci != 0 {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
O:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cj != 0 {
		goto Q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ck != 0 {
		goto S
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
S:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cl != 0 {
		goto U
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
U:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm != 0 {
		goto W
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
W:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cn != 0 {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co != 0 {
		goto aa
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
aa:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cp != 0 {
		goto ac
	}
	cq = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aC {
		goto ad
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
ad:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ct != 0 {
		goto ae
	}
	cu = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aD {
		goto af
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD + 1
af:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
ae:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cx != 0 {
		goto ag
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto ah
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
ah:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cB != 0 {
		goto ai
	}
	cC = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aF {
		goto aj
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aF + 1
aj:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cF != 0 {
		goto ak
	}
	cG = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aG {
		goto al
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aG + 1
al:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cJ != 0 {
		goto am
	}
	cK = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aH {
		goto an
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aH + 1
an:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
am:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cN != 0 {
		goto ao
	}
	cO = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aI {
		goto ap
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aI + 1
ap:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cR != 0 {
		goto aq
	}
	cS = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aJ {
		goto ar
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aJ + 1
ar:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cU
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cV != 0 {
		goto as
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
as:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cW != 0 {
		goto au
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
au:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		goto aw
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aM + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto ay
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
ay:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cZ != 0 {
		goto aA
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c0 != 0 {
		goto aC
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c1 != 0 {
		goto aE
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c2 != 0 {
		goto aG
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c3 != 0 {
		goto aI
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c4 != 0 {
		goto aK
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c5 != 0 {
		goto aM
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c6 != 0 {
		goto aO
	}
	c7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aV {
		goto aP
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aV + 1
aP:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
aO:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da != 0 {
		goto aQ
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
aQ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db != 0 {
		goto aS
	}
	dc = m.G26
	aX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aX {
		goto aT
	}
	dd = m.G26
	*(*int32)(unsafe.Add(a, uint32(dd))) = aX + 1
aT:
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = de
aS:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY != 0 {
		an = aY
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
	j = o
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	goto l
q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dg != 0 {
		goto aV
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if dh != 0 {
		goto aX
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a6 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
aX:
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if di != 0 {
		goto aZ
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
aZ:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dj != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dk != 0 {
		goto a3
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dl != 0 {
		goto a5
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ba + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
a5:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != 0 {
		goto a7
	}
	dn = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bb {
		goto a8
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = bb + 1
a8:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
a7:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dq != 0 {
		goto a9
	}
	dr = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < bc {
		goto ba
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = bc + 1
ba:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
a9:
	du = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if du != 0 {
		goto bb
	}
	dv = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < bd {
		goto bc
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = bd + 1
bc:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dx
bb:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dy != 0 {
		goto bd
	}
	dz = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < be {
		goto be
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = be + 1
be:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
bd:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dC != 0 {
		goto bf
	}
	dD = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bf {
		goto bg
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bf + 1
bg:
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dF
bf:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dG != 0 {
		goto bh
	}
	dH = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bg {
		goto bi
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bg + 1
bi:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
bh:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dK != 0 {
		goto bj
	}
	dL = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < bh {
		goto bk
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = bh + 1
bk:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dN
bj:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dO != 0 {
		goto bl
	}
	dP = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bi {
		goto bm
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bi + 1
bm:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dR
bl:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dS != 0 {
		goto bn
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
bn:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dT != 0 {
		goto bp
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bk {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bk + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dU != 0 {
		goto br
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
br:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dV != 0 {
		goto bt
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
bt:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dW != 0 {
		goto bv
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
bv:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dX != 0 {
		goto bx
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bo {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bo + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dY != 0 {
		goto bz
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dZ != 0 {
		goto bB
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d0 != 0 {
		goto bD
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+68))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d1 != 0 {
		goto bF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bs + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
bF:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d2 != 0 {
		goto bH
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
bH:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 != 0 {
		goto bJ
	}
	d4 = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < bu {
		goto bK
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = bu + 1
bK:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d6
bJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d7 != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
bL:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d8 != 0 {
		goto bN
	}
	d9 = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto bO
	}
	ea = m.G26
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
bO:
	eb = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
bN:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx != 0 {
		an = bx
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = by + 1
	j = q
	goto b
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a4 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	goto r
K:
	a1 = m.G62
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < a2 {
		S = a1
		goto h
	}
	a3 = m.G62
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	S = a3
	goto h
L:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= a0 {
		S = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df == 0 {
		goto r
	}
	goto q
v:
	bz = i + 7696
	goto w
x:
	bA = i + 106951
	goto y
a:
	b4 = m.G1
	Fn5882(m, b4+56941, 340, b4+1538)
	a = m.M
	b5 = 0
	goto I
B:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto bQ
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bH, eN)
	a = m.M
	if eO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	bI = Fn5889(m, ao)
	a = m.M
	if bI == 0 {
		goto a
	}
	e = bI
	goto m
C:
	eS = m.Env.PyObject_GetAttr(m, e, bJ)
	a = m.M
	g = eS
	goto D
s:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto a
E:
	if 1073741823 < s {
		goto a
	}
	b2 = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto a
	}
	b3 = e
	goto s
F:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
bR:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + 1
bS:
	ap = 1
	aq = b + 160
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		f = l
		d = n
		t = aq
		u = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = l
	d = n
	t = aq
	u = ap
	goto e
G:
	if d == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b3 = f
		goto s
	}
	goto a
	goto a
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8170(m, a5)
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
	Fn8350(m)
	a = m.M
	Fn8159(m, gX+70925, V, gX+1010)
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
	j = 141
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
	j = 171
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
	gA = 29040
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gz + gA
	k9 = m.G34
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, gz+55460, b+32)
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
	k8 = Fn8358(m)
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
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[111])))
	co = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[112])))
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
	cq = 193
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[113])))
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
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kY
	f8 = 0
	aV = Fn8152(m, aU, f6, f7, f8)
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
	gh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[115])))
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
	gj = 194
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
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[116])))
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
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[117])))
	aL = Fn8151(m, jM)
	a = m.M
	if aL != 0 {
		goto a3
	}
	aN = 187
	aO = n
j:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8338(m, l1, j4, j5, j6)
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
	Fn8344(m, ac, b+80, b+76, b+72)
	a = m.M
	Fn8335(m, ac, b+84, b+88, b+92)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ka != 0 {
		goto a4
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[112])))
	E = Fn8151(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bm = 193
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[113])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aQ = Fn8152(m, aP, fr, fs, 0)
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
	fB = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[115])))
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
	fD = 194
	if B != 0 {
		goto bc
	}
	ap = 0
	aq = fD
h:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8338(m, ac, kC, kD, kE)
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
	cz = 140
	if l2 == bv {
		p = bv
		q = cz
		goto b
	}
	g3 = m.G1
	g4 = m.G16
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+67988)
	a = m.M
	g = l1
	h = 0
	i = bv
	j = cz
	goto a
bd:
	cA = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[111])))
	bw = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[118])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[119])))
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
	cG = 141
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
	ax = Fn8152(m, aw, cN, cO, cP)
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
	hi = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	hj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	hk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[111])))
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	bz = Fn8153(m, az+842276, 8, hi, c, hj, hk, hl)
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
	V = 145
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
	cD = Fn8162(m, bw)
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
	hm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[111])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	bA = Fn8153(m, aA+842292, 8, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 155
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hq = m.G9
	hr = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[125])))
	if cW == hq {
		goto bn
	}
	hs = m.G10
	if cW != hs {
		goto bo
	}
bn:
	ht = Fn8357(m, bB, cX)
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
	V = 169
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
		V = 171
		goto d
	}
	bC = 0
	cY = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[126])))
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[127])))
	hx = m.Env.PyDict_SetItem(m, s, hv, hw)
	a = m.M
	if hx < bC {
		o = bC
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bD = 172
	if H == 0 {
		p = bC
		q = bD
		goto b
	}
	cZ = 0
	c0 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[128])))
	hz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[129])))
	hA = m.Env.PyDict_SetItem(m, H, hy, hz)
	a = m.M
	if hA < cZ {
		p = cZ
		q = bD
		goto b
	}
	c1 = 0
	c2 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[130])))
	hC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[131])))
	hD = m.Env.PyDict_SetItem(m, H, hB, hC)
	a = m.M
	if hD < c1 {
		p = c1
		q = bD
		goto b
	}
	bE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[132])))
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
	c6 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[133])))
	if c5 == hH {
		goto br
	}
	hJ = m.G10
	if c5 != hJ {
		goto bs
	}
br:
	hK = Fn8357(m, bF, c6)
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
	j = 173
	goto a
bs:
	hL = m.Env.PyObject_GetItem(m, bF, c6)
	a = m.M
	W = hL
	goto bt
bu:
	bG = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[133])))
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
	da = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[134])))
	if c9 == hP {
		goto bv
	}
	hR = m.G10
	if c9 != hR {
		goto bw
	}
bv:
	hS = Fn8357(m, bH, da)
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
	j = 174
	goto a
bw:
	hT = m.Env.PyObject_GetItem(m, bH, da)
	a = m.M
	X = hT
	goto bx
by:
	bI = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[134])))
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
	de = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[135])))
	if dd == hX {
		goto bz
	}
	hZ = m.G10
	if dd != hZ {
		goto bA
	}
bz:
	h0 = Fn8357(m, bJ, de)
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
	j = 175
	goto a
bA:
	h1 = m.Env.PyObject_GetItem(m, bJ, de)
	a = m.M
	Y = h1
	goto bB
bC:
	df = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[135])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[125])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[136])))
	if di == h9 {
		goto bD
	}
	ib = m.G10
	if di != ib {
		goto bE
	}
bD:
	ic = Fn8357(m, bK, dj)
	a = m.M
	t = ic
bF:
	dk = 177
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
	ie = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[138])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[136])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[139])))
	if dv == ik {
		goto bI
	}
	im = m.G10
	if dv != im {
		goto bJ
	}
bI:
	in = Fn8357(m, bM, dw)
	a = m.M
	u = in
bK:
	dx = 178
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
	ip = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[138])))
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
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[140])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[141])))
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[142])))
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
	A = 180
	if dJ == aj {
		p = aj
		q = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ix = m.G9
	iy = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[143])))
	if dK == ix {
		goto bN
	}
	iz = m.G10
	if dK != iz {
		goto bO
	}
bN:
	iA = Fn8357(m, bP, dL)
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
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	cc = 0
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[138])))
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
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	aH = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[138])))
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
	jI = Fn8361(m, jH, aI)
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[143])))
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
	a2 = 171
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
	iL = Fn8193(m, dY, iK)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[144])))
	if d4 == iP {
		goto b4
	}
	iR = m.G10
	if d4 != iR {
		goto b5
	}
b4:
	iS = Fn8357(m, bW, d5)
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
	j = 181
	goto a
b5:
	iT = m.Env.PyObject_GetItem(m, bW, d5)
	a = m.M
	aa = iT
	goto b6
b7:
	bX = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[144])))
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
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[145])))
	if d9 == iX {
		goto b8
	}
	iZ = m.G10
	if d9 != iZ {
		goto b9
	}
b8:
	i0 = Fn8357(m, bY, ea)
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
	j = 182
	goto a
b9:
	i1 = m.Env.PyObject_GetItem(m, bY, ea)
	a = m.M
	ab = i1
	goto ca
cb:
	eb = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[145])))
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
	ef = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[146])))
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
	eh = 183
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
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[147])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[146])))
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
	Fn8336(m, l1, b+92, b+88, b+84)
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
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[148])))
	b2 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, ji, b+48, int32(-2147483644), b2)
	a = m.M
	Fn8127(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	if aC == b2 {
		goto z
	}
	es = Fn8349(m, l0, aC, b+108)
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
	Fn8180(m, l0+16)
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
	jt = m.Env.PyErr_Format(m, js, jq+106415, b)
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
	eG = 29040
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF + eG
	ju = m.G34
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, eF+55460, b+16)
	a = m.M
	as = d
	at = b6
	au = e
	goto f
cm:
	eG = 106951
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
	jz = Fn8355(m, jy, 2)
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
	jN = Fn8193(m, aK, aL)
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
	Fn8187(m, l1, aK, aJ, bj)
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
	Fn8338(m, l1, j1, j2, j3)
	a = m.M
	goto N
co:
	jO = m.G20
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = Fn8337(m, l1, jP)
	a = m.M
	if jQ == 0 {
		aN = 186
		aO = ao
		goto j
	}
	ce = m.G1
	Fn8159(m, ce+70717, 186, ce+1010)
	a = m.M
	Fn8335(m, l1, b+96, b+100, b+104)
	a = m.M
	cf = 190
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[149])))
	I = Fn8151(m, jR)
	a = m.M
	if I == 0 {
		aN = cf
		aO = ao
		goto j
	}
	jS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[150])))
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
	bl = Fn8152(m, aM, fd, fe, ff)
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[116])))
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
	Fn8338(m, ac, kw, kx, ky)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8187(m, ac, kz, kA, kB)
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
	j = 193
	goto a
aG:
	cp = Fn8162(m, co)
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
	gA = 106951
	goto aN
}
func Fn10239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hA, b, cz, hB, aY, cA, by, cB, bz, cC, bA, hC, hD, bB, cD, bC int32
	var cE, aZ, hE, hF, hG, bD, hH, hI, cF, bE, bF, cG, hJ, cH, cI, bG int32
	var ah, ai, hK, hL, hM, hN, cJ, d, c, bH, hO, cK, hP, cL, hQ, hR int32
	var S, bI, cM, cN, hS, hT, cO, hU, cP, hV, hW, s, hX, hY, hZ, h0 int32
	var cQ, cR, cS, cT, cU, bJ, cV, bK, h1, h2, aB, cW, cX, cY, cZ, h3 int32
	var c0, h4, c1, h5, c2, h6, h7, x, c3, h8, h9, a0, bL, c4, c5, c6 int32
	var c7, bM, c8, aC, c9, bN, aj, da, db, T, a1, dc, dd, ia, U, de int32
	var ib, ic, df, dg, dh, bO, ak, di, dj, dk, bP, id, dl, a2, bQ, ie int32
	var ig, ih, dm, dn, ii, ij, al, do, dp, dq, am, dr, ds, aD, ik, il int32
	var im, in, dt, io, du, ip, iq, V, dv, ir, is, dw, dx, dy, a3, dz int32
	var it, iu, aE, a4, dA, dB, dC, iv, iw, dD, e, dE, dF, dG, ix, iy int32
	var iz, dH, iA, dI, dJ, dK, iB, bR, iC, aF, dL, dM, iD, iE, iF, dN int32
	var y, iG, dO, iH, dP, iI, iJ, w, dQ, dR, dS, iK, iL, a5, a6, dT int32
	var dU, dV, dW, an, aG, dX, dY, iM, iN, dZ, aH, d0, d1, d2, d3, d4 int32
	var ao, d5, d6, aI, iO, bS, W, iP, d7, bT, d8, bU, d9, iQ, X, g int32
	var p, iR, ea, iS, eb, iT, iU, t, ec, iV, iW, a7, ed, bV, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bW, ep, eq, er, z, es, iX int32
	var a8, Y, L, iY, et, iZ, i0, i1, i2, i3, bX, eu, bY, ev, i4, ew int32
	var bZ, ex, i5, i6, b0, a9, i7, b1, i8, aJ, ey, ez, i9, ja, jb, eA int32
	var A, jc, eB, jd, eC, je, jf, B, b2, eD, eE, jg, eF, jh, eG, ji int32
	var jj, Z, eH, eI, eJ, eK, eL, eM, jk, jl, eN, eO, eP, ba, eQ, jm int32
	var eR, h, b3, bb, q, C, jn, jo, eS, jp, b4, eT, b5, eU, eV, b6 int32
	var b7, eW, eX, jq, jr, js, eY, eZ, bc, e0, e1, e2, bd, e3, e4, e5 int32
	var be, e6, e7, e8, bf, e9, fa, fb, fc, fd, fe, ff, aa, bg, fg, fh int32
	var jt, fi, ju, fj, jv, jw, u, fk, fl, fm, jx, jy, bh, fn, b8, fo int32
	var fp, fq, fr, fs, jz, b9, jA, ca, ft, jB, jC, jD, jE, ap, cb, jF int32
	var jG, aK, fu, fv, aq, fw, fx, bi, fy, ab, fz, D, E, F, G, fA int32
	var bj, fB, fC, fD, fE, fF, fG, fH, fI, N, fJ, fK, fL, fM, O, P int32
	var Q, cc, fN, jH, fO, jI, fP, jJ, jK, ac, fQ, jL, jM, fR, fS, fT int32
	var cd, ce, fU, jN, jO, aL, cf, fV, fW, jP, ad, fX, jQ, fY, jR, fZ int32
	var jS, jT, ae, cg, jU, jV, f, f0, f1, f2, f3, bk, f4, f5, f6, jW int32
	var R, jX, jY, jZ, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, j0 int32
	var j1, ch, gi, gj, gk, gl, gm, H, gn, gp, j2, ci, j3, aM, gq, gr int32
	var j4, j5, j6, gs, cj, gt, gu, gv, gw, af, j7, gx, j8, gy, j9, ka int32
	var I, gz, gA, gB, kb, kc, ar, aN, gC, gD, ck, cl, gE, gF, ag, bl int32
	var bm, bn, kd, ke, gG, kf, bo, gH, gI, gJ, gK, bp, gL, gM, gN, kg int32
	var gO, kh, gP, ki, kj, r, gQ, gR, kk, kl, aO, gS, cm, gT, gU, gV int32
	var cn, gW, gX, co, cp, gY, cq, cr, cs, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, ct, i, j, k, l, n, o, bq, g7, g8, as, at, g9, ha, hb int32
	var cu, aP, aQ, aR, aS, aT, aU, br, hc, hd, au, cv, av, cw, cx, cy int32
	var bs, he, hf, hg, hh, hi, hj, hk, aw, ax, ay, az, aA, hl, hm, hn int32
	var ho, J, K, v, hp, hq, bt, hr, hs, bu, ht, hu, aV, bv, km, kn int32
	var ko, bw, hv, hw, bx, hx, hy, hz, aW, aX int32
	var kp int64
	_, _ = hG, ko
	hA = m.G0
	b = hA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cz = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hB
	kp = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	if l3 == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto i
	}
	if aY == 0 {
		goto W
	}
	cA = l1 + l2<<2
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto X
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 75213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 29040
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, aZ+106331, b)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bx == 0 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto r
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	hz = m.G1
	Fn10013(m, hz+75114, 1089, hz+1036)
	a = m.M
	aW = 0
	aX = b
k:
	m.G0 = aX + 96
	return aW
i:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		goto j
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hv {
		goto j
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hw
	if hw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 75213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 29040
	km = m.G16
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, bv+106331, b+32)
	a = m.M
	goto i
a9:
	aV = ah + 2
	goto f
ba:
	aV = ah + 3
	goto f
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[153])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if cL == bH {
		goto bb
	}
	hQ = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	S = hQ
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	bI = 0
	if S != 0 {
		goto bd
	}
	as = bI
	at = 1095
g:
	g9 = 0
	ha = as
	hb = at
be:
	cu = 0
	aP = cu
	aQ = cu
	aR = cu
	aS = g9
	aT = ha
	aU = hb
m:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto s
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto s
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	au = aP
	cv = aQ
	av = aR
	cw = aS
	cx = aT
	cy = aU
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto v
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	hk = m.G1
	Fn10013(m, hk+75114, cy, hk+1036)
	a = m.M
	aw = cv
	ax = 0
	ay = b
	az = cw
	aA = cx
Z:
	if aA == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if az == 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hn {
		J = aw
		K = ax
		v = ay
		goto h
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ho
	if ho != 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	J = aw
	K = ax
	v = ay
h:
	if J == 0 {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bt == 0 {
		goto y
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hr {
		goto y
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hs
	if hs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if bu == 0 {
		aW = K
		aX = v
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ht {
		aW = K
		aX = v
		goto k
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hu
	if hu != 0 {
		aW = K
		aX = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aW = K
	aX = v
	goto k
aa:
	cF = (2 - l2) & 3
	if cF == 0 {
		bG = l2
		goto bf
	}
	bE = l2
	bF = b + 56 + l2<<2
	cG = cF
bg:
	hJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hJ == 0 {
		aV = bE
		goto f
	}
	cH = bE + 1
	cI = cG + -1
	if cI != 0 {
		bE = cH
		bF = bF + 4
		cG = cI
		goto bg
	}
	bG = cH
bf:
	if uint32(l2+1) < 3 {
		goto l
	}
	ah = bG
	ai = b + 56 + bG<<2
bh:
	hK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hK == 0 {
		aV = ah
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if hL != 0 {
		goto bi
	}
	aV = ah + 1
	goto f
a6:
	bD = 0
	hH = m.G1
	hI = Fn10114(m, l3, cA, b+64, bD, b+56, l2, aY, hH+75213, bD)
	a = m.M
	if hI < bD {
		goto i
	}
	goto aa
W:
	if l2 != 2 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	goto l
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = 0
	hC = m.G1
	hD = Fn10114(m, l3, cA, b+64, bA, b+56, l2, aY, hC+75213, bA)
	a = m.M
	if hD < bA {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto aa
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto X
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if hM == 0 {
		goto a9
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if hN == 0 {
		goto ba
	}
	cJ = ah + 4
	if cJ != 2 {
		ah = cJ
		ai = ai + 16
		goto bh
	}
	goto l
bb:
	hR = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	S = hR
	goto bc
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	hS = m.G5
	if S != hS {
		goto n
	}
	hT = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[154])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cP == 0 {
		goto bn
	}
	hV = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	s = hV
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto bp
	}
	as = bI
	at = 1096
	goto g
a:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bq == 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g7 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g8
	if g8 != 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aP = i
	aQ = j
	aR = k
	aS = l
	aT = n
	aU = o
	goto m
ac:
	ct = 0
	i = g6
	j = ct
	k = ct
	l = ct
	n = e
	o = 1107
	goto a
ad:
	if fN == 0 {
		goto z
	}
	jH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[155])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fP == 0 {
		goto bq
	}
	jJ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ac = jJ
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	if ac != 0 {
		goto bs
	}
	as = e
	at = 1107
	goto g
b:
	cc = 0
	i = O
	j = cc
	k = P
	l = cc
	n = cc
	o = Q
	goto a
ae:
	aD = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[156])))
	im = m.Env.PyObject_HasAttrWithError(m, d, il)
	a = m.M
	switch im + 1 {
	case 0:
		i = aD
		j = aD
		k = aD
		l = aD
		n = aD
		o = 1103
		goto a
	case 1:
		goto bt
	default:
	}
	in = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[155])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if du == 0 {
		goto bu
	}
	ip = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	V = ip
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if V != 0 {
		goto bw
	}
	as = 0
	at = 1104
	goto g
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	bP = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id
	dl = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[159])))
	if bQ != ie {
		goto by
	}
	dm = 24
bz:
	dn = *(*int32)(unsafe.Add(a, uint32(a2+dm)))
	if dn == 0 {
		goto af
	}
	ii = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a2, dl, -2147483646, 0)
	a = m.M
	al = ii
bA:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if al == am {
		i = do
		j = am
		k = am
		l = am
		n = am
		o = di
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ae
ai:
	O = dj
	P = 0
	Q = dk
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto bB
	}
	as = bI
	at = 1101
	goto g
bC:
	ia = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	U = ia
	goto aj
bD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[160])))
	x = Fn9994(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	c3 = 1099
	if x == c2 {
		dj = bJ
		dk = c3
		goto ai
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G32
	if h8 == h9 {
		goto bE
	}
	bM = 0
	c8 = -2147483648
	aC = x
	c9 = b + 68
bF:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	aj = Fn9997(m, aC, c9, c8, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	Fn9980(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ak:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if aj == T {
		i = T
		j = T
		k = T
		l = T
		n = T
		o = c3
		goto a
	}
	a1 = 0
	Fn10050(m, aj, a1, a1, a1)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dc {
		goto al
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd
	if dd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = a1
	at = 1099
	goto g
n:
	h3 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[155])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if c1 == 0 {
		goto bC
	}
	h5 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	U = h5
	goto aj
bn:
	hW = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	s = hW
	goto bo
bp:
	hX = m.G26
	if s == hX {
		goto am
	}
	hY = m.G14
	if s == hY {
		goto am
	}
	hZ = m.G5
	if s != hZ {
		goto bG
	}
am:
	h0 = m.G26
	cS = base.B2i32(s == h0)
bH:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto an
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	if cS == bJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bI:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, h2, b+64, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aB != 0 {
		goto bJ
	}
	O = bK
	P = 0
	Q = 1097
	goto b
bG:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bH
	}
	O = cQ
	P = 0
	Q = 1096
	goto b
bJ:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto n
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	bM = bL
	c8 = 1
	aC = a0
	c9 = b + 64
	goto bF
bB:
	de = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[162])))
	df = Fn10143(m, U, ic)
	a = m.M
	if !(de <= df) {
		O = de
		P = 0
		Q = 1101
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if df == bO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ak = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	di = 1102
	if ak != 0 {
		goto bx
	}
	dj = bO
	dk = di
	goto ai
af:
	ij = m.Env.PyObject_VectorcallDict(m, a2, dl, int32(-2147483646), int32(0))
	a = m.M
	al = ij
	goto bA
by:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if ig&8 == 0 {
		goto af
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	dm = ih
	goto bz
bt:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[163])))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[164])))
	iC = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iB, bR, iC)
	a = m.M
	if aF == dJ {
		goto bM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		y = aF
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dL + 1
	y = aF
ar:
	iG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[165])))
	iH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dP == 0 {
		goto bN
	}
	iI = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, y, dO)
	a = m.M
	w = iI
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	dQ = 1115
	if w != 0 {
		goto bP
	}
	O = 0
	P = y
	Q = dQ
	goto b
bu:
	iq = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	V = iq
	goto bv
bw:
	dv = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[162])))
	dw = Fn10143(m, V, is)
	a = m.M
	if !(dv <= dw) {
		O = dv
		P = 0
		Q = 1104
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	if dw == 0 {
		goto o
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	dz = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[158])))
	aE = Fn9997(m, iu, b+68, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE != 0 {
		goto bQ
	}
	a4 = 0
	au = a3
	cv = a4
	av = a4
	cw = a4
	cx = a4
	cy = 1105
	goto Y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dD = 0
	e = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483646), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if e != 0 {
		goto bS
	}
	O = dD
	P = 0
	Q = 1106
	goto b
bQ:
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto o
bS:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dG
	ix = m.G5
	iy = m.G14
	iz = m.G26
	dH = base.B2i32(e == iz) | (base.B2i32(e == iy) | base.B2i32(e == ix))
	if dH == 1 {
		iA = m.G26
		fN = base.B2i32(e == iA)
		goto ad
	}
	dI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dI {
		fN = dI
		goto ad
	}
	g6 = dG
	goto ac
au:
	fM = 0
	O = fM
	P = fM
	Q = 1115
	goto b
bM:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bT
	}
	iD = m.G20
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dM, iE)
	a = m.M
	if iF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dN = Fn10016(m, bR)
	a = m.M
	if dN == 0 {
		goto au
	}
	y = dN
	goto ar
bN:
	iJ = m.Env.PyObject_GetAttr(m, y, dO)
	a = m.M
	w = iJ
	goto bO
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iL = m.G32
	if iK == iL {
		goto bU
	}
	an = 0
	aG = w
	dX = b + 64 | 4
	dY = -2147483645
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iN
	dZ = 0
	aH = Fn9997(m, aG, dX, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	if an == dZ {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto aw
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	if aH == ao {
		i = d2
		j = ao
		k = ao
		l = ao
		n = ao
		o = dQ
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bS = iO
bW:
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	if W == 0 {
		goto bX
	}
	iP = m.G5
	if W != iP {
		goto bY
	}
bX:
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if d7 != 0 {
		bS = d7
		goto bW
	}
	bT = 0
	X = bT
	g = bT
	p = bT
bZ:
	iR = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[153])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eb == 0 {
		goto b0
	}
	iT = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	t = iT
b1:
	if t == 0 {
		goto ay
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ec + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a7 = m.Env.PyObject_VectorcallMethod(m, iW, b+64, int32(-2147483646), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
B:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	if a7 == eh {
		goto ay
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
az:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ek
	if g == ek {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if X == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	bW = 0
	if p == bW {
		N = bW
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		N = bW
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	er = 0
	if eq != 0 {
		N = er
		goto e
	}
	fI = er
b4:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	N = fI
e:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		J = N
		K = fJ
		v = b
		goto h
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	J = N
	K = fL
	v = b
	goto h
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dT + 1
b5:
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dU + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	an = a5
	aG = a6
	dX = b + 64
	dY = 4
	goto bV
bY:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d8 + 1
b7:
	bU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d9 + 1
b8:
	iQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	g = bU
	p = iQ
	goto bZ
b0:
	iU = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	t = iU
	goto b1
ay:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	es = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	iX = m.G16
	a8 = 1117
	if es == z {
		ab = a8
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(es)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iX)))
	if Y == L {
		goto E
	}
	iY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if et&67108864 == 0 {
		goto b9
	}
	iZ = Fn10024(m, Y, L)
	a = m.M
	b0 = iZ
aB:
	if b0 == 0 {
		ab = a8
		goto d
	}
E:
	a9 = m.G1
	Fn10013(m, a9+75114, 1117, a9+1036)
	a = m.M
	Fn10115(m, aI, b+92, b+84, b+88)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[163])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[170])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i7, b1, i8)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		A = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey + 1
	A = aJ
aC:
	jc = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[171])))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eC == 0 {
		goto cb
	}
	je = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, A, eB)
	a = m.M
	B = je
cc:
	b2 = 1119
	if B != 0 {
		goto cd
	}
	D = 0
	E = z
	F = A
	G = b2
c:
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = X
	if bj == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	fF = 0
	if p == fF {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		goto H
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	i = D
	j = E
	k = F
	l = fF
	n = 0
	o = G
	goto a
b3:
	bV = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ef = bV
cf:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto B
ce:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto B
	}
	ef = ee
	goto cf
d:
	fz = 0
	D = fz
	E = z
	F = fz
	G = ab
	goto c
b9:
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < i1 {
		goto p
	}
	if -1 < et {
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if i2&1073741824 == 0 {
		goto p
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if i3&64 == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bX == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eu < 1 {
		ab = a8
		goto d
	}
	bY = bX + 16
	ev = eu
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i4 == L {
		goto E
	}
	ew = ev + -1
	if ew == 0 {
		ab = a8
		goto d
	}
	bY = bY + 4
	ev = ew
	goto ch
p:
	i6 = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	b0 = i6
	goto aB
cg:
	bZ = Y
ci:
	if bZ == 0 {
		goto cj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if ex != L {
		bZ = ex
		goto ci
	}
	goto E
cj:
	i5 = m.G23
	b0 = base.B2i32(L == i5)
	goto aB
aD:
	ab = 1119
	goto d
ca:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto ck
	}
	i9 = m.G20
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, ez, ja)
	a = m.M
	if jb == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eA = Fn10016(m, b1)
	a = m.M
	if eA == 0 {
		goto aD
	}
	A = eA
	goto aC
cb:
	jf = m.Env.PyObject_GetAttr(m, A, eB)
	a = m.M
	B = jf
	goto cc
cd:
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto aE
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	if eE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	jg = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[172])))
	jh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if eG == 0 {
		goto cl
	}
	ji = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	Z = ji
cm:
	if Z != 0 {
		goto cn
	}
	D = B
	E = z
	F = 0
	G = b2
	goto c
cl:
	jj = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	Z = jj
	goto cm
cn:
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	eJ = m.Env.PyObject_IsInstance(m, d, Z)
	a = m.M
	if eJ == -1 {
		D = 0
		E = z
		F = Z
		G = b2
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	if eJ == 0 {
		goto co
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = m.G11
	if eM == jk {
		goto cp
	}
	jl = m.G13
	if eM != jl {
		goto cq
	}
cp:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if eN <= 1073741823 {
		goto cr
	}
	h = d
	b3 = 0
	bb = 0
aH:
	q = 0
	C = b3
I:
	if bb != 0 {
		goto cs
	}
	jn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jo = m.G11
	eS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jn != jo {
		goto ct
	}
	if eS <= C {
		goto q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp+C<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eT < 1073741824 {
		eV = eT
		b6 = b4
		goto aI
	}
	b7 = b4
aJ:
	aa = b7
	bg = C + 1
cu:
	if q == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	jt = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[153])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fj == 0 {
		goto cv
	}
	jv = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	u = jv
cw:
	fk = 0
	fl = 1121
	if u != 0 {
		goto cx
	}
	D = fk
	E = aa
	F = h
	G = fl
	goto c
co:
	jz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[173])))
	jA = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b9 == jA {
		goto cy
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	jC = m.G33
	if ft == jC {
		goto aK
	}
	if jB&268435456 == 0 {
		goto aK
	}
cy:
	jD = m.Env.PyNumber_Remainder(m, b9, ca)
	a = m.M
	ap = jD
cz:
	if ap != 0 {
		goto cA
	}
	ab = 1124
	goto d
cq:
	eP = 1120
	ba = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ba == 0 {
		ab = eP
		goto d
	}
	eQ = 0
	jm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jm)+112))
	if eR == eQ {
		D = eQ
		E = z
		F = ba
		G = eP
		goto c
	}
	h = ba
	b3 = -1
	bb = eR
	goto aH
cr:
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
	eO = 0
	h = d
	b3 = eO
	bb = eO
	goto aH
q:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc == 0 {
		goto K
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto K
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == e2 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == e5 {
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto M
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
M:
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = X
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	if bf == e9 {
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		goto N
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if p == 0 {
		N = q
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		N = q
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff == 0 {
		fI = q
		goto b4
	}
	N = q
	goto e
cs:
	eW = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eW != 0 {
		aa = eW
		bg = C
		goto cu
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto q
	}
	jq = m.G15
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn10041(m, eX, jr)
	a = m.M
	if js != 0 {
		goto cB
	}
	D = 0
	E = q
	F = h
	G = 1120
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	b7 = b6
	goto aJ
ct:
	if eS <= C {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16+C<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eU {
		b7 = b5
		goto aJ
	}
	eV = eU
	b6 = b5
	goto aI
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
cv:
	jw = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	u = jw
	goto cw
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fm + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bh = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483646), int32(0))
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto P
	}
	b8 = fn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		fp = b8
		goto cD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto P
	}
	fp = fo
cD:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fq
	if fq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bh == 0 {
		D = fk
		E = aa
		F = h
		G = fl
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fr {
		q = aa
		C = bg
		goto I
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fs
	if fs != 0 {
		q = aa
		C = bg
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	q = aa
	C = bg
	goto I
aK:
	jE = m.Env.PyUnicode_Format(m, b9, ca)
	a = m.M
	ap = jE
	goto cz
cA:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	jF = m.G16
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	aK = Fn9997(m, jG, b+68, -2147483647, cb)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fu {
		goto aM
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fv
	if fv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	if aK == 0 {
		bi = cb
		goto Q
	}
	aq = 0
	Fn10050(m, aK, aq, aq, aq)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fw {
		bi = aq
		goto Q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fx
	if fx != 0 {
		bi = aq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bi = aq
Q:
	fy = 0
	D = bi
	E = fy
	F = fy
	G = 1123
	goto c
z:
	jP = m.G26
	ad = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cF:
	jQ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[174])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fZ == 0 {
		goto cG
	}
	jS = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	ae = jS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	cg = 1109
	if ae == 0 {
		g0 = ad
		g1 = cg
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if f == bk {
		cq = bk
		cr = ad
		cs = cg
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
cI:
	if ad == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	jW = m.G26
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jW == R {
		goto aQ
	}
	jX = m.G14
	if R == jX {
		goto aQ
	}
	jY = m.G5
	if R != jY {
		goto cJ
	}
aQ:
	jZ = m.G26
	f9 = base.B2i32(R == jZ)
cK:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gc
	if f9 == gc {
		goto cL
	}
	if dH != 0 {
		gf = base.B2i32(e == jP)
		goto aS
	}
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gd <= ge {
		gf = ge
		goto aS
	}
	co = gd
	cp = 1110
aT:
	gY = 0
	i = co
	j = gY
	k = gY
	l = f
	n = e
	o = cp
	goto a
bq:
	jK = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ac = jK
	goto br
bs:
	fQ = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[162])))
	fR = Fn10143(m, ac, jM)
	a = m.M
	if fR < fQ {
		g6 = fQ
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if fR == cd {
		goto z
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	fU = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[158])))
	aL = Fn9997(m, jO, b+68, -2147483647, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	if aL == 0 {
		cf = 0
		au = cd
		cv = cf
		av = cf
		cw = cf
		cx = e
		cy = 1108
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto z
aW:
	g5 = 0
	i = g2
	j = g5
	k = g5
	l = g3
	n = e
	o = g4
	goto a
aN:
	g2 = 0
	g3 = g0
	g4 = g1
	goto aW
R:
	gZ = 0
	i = gZ
	j = gZ
	k = cq
	l = cr
	n = e
	o = cs
	goto a
cM:
	cq = bk
	cr = H
	cs = 1112
	goto R
cG:
	jT = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	ae = jT
	goto cH
cJ:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if f8 < f7 {
		co = f7
		cp = cg
		goto aT
	}
	f9 = f8
	goto cK
aX:
	goto cM
aY:
	j7 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[165])))
	j8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gy == 0 {
		goto cN
	}
	j9 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, af, gx)
	a = m.M
	I = j9
cO:
	if I == 0 {
		goto aX
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gB
	kb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kc = m.G32
	if kb == kc {
		goto cP
	}
	ag = I
	bl = gB
	bm = -2147483645
	bn = b + 64 | 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ke
	gG = 0
	kf = Fn9997(m, ag, bn, bm, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kf
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo == gG {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp != 0 {
		goto cQ
	}
	g9 = H
	ha = e
	hb = 1112
	goto be
cL:
	gt = 0
	gu = m.G5
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < gv {
		aw = gt
		ax = gu
		ay = b
		az = f
		aA = e
		goto Z
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = gv + 1
	aw = gt
	ax = gw
	ay = b
	az = f
	aA = e
	goto Z
aS:
	if gf != 0 {
		goto cR
	}
	H = f
cS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gn
	gp = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[163])))
	ci = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[164])))
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, ci, j3)
	a = m.M
	if aM == gn {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gq + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
	goto aY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gg + 1
cV:
	gh = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.Env.PyObject_VectorcallMethod(m, j1, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gi {
		goto a1
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gj
	if gj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gk
	if ch == 0 {
		co = gk
		cp = 1111
		goto aT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gl {
		goto a2
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gm
	if gm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = ch
	goto cS
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto a3
	}
	j4 = m.G20
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gr, j5)
	a = m.M
	if j6 != 0 {
		goto cW
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gs
	g2 = gs
	g3 = H
	g4 = 1112
	goto aW
a3:
	cj = Fn10016(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	if cj != 0 {
		af = cj
		goto aY
	}
	goto aX
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cN:
	ka = m.Env.PyObject_GetAttr(m, af, gx)
	a = m.M
	I = ka
	goto cO
cP:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC + 1
cX:
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gD + 1
cY:
	ck = 4
	cl = b + 64
	gE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gE {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ag = aN
	bl = ar
	bm = ck
	bn = cl
	goto T
cQ:
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto a4
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gN
	kg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[153])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gP == gN {
		goto cZ
	}
	ki = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	r = ki
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	gQ = 1113
	if r == 0 {
		g0 = H
		g1 = gQ
		goto aN
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gR + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aO = m.Env.PyObject_VectorcallMethod(m, kl, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	gS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gS {
		goto V
	}
	cm = gS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		gU = cm
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gT {
		goto V
	}
	gU = gT
c2:
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gV
	if gV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	if aO == cn {
		cq = cn
		cr = H
		cs = gQ
		goto R
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ad = H
	goto cE
cZ:
	kj = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	r = kj
	goto c0
}
