//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p39"
	"unsafe"
)

func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ih, b, bF, bG, bH, cV, bI, cW, bJ, cX, bK, cY, bL, cZ, ii int32
	var ij, c0, ik, aQ, c1, ao, il, bM, im, bN, in, bO, io, aR, c2, bP int32
	var bQ, c3, bR, c4, bS, c5, bT, c6, ip, aS, c7, av, iq, c8, c9, ir int32
	var is, it, c, K, f, aw, u, bU, iu, da, iv, db, iw, ix, S, dc int32
	var bV, dd, iy, bW, iz, ax, de, df, iA, iB, iC, bX, bY, T, iD, dg int32
	var iE, dh, iF, iG, U, di, dj, bZ, dk, dl, dm, dn, do, dp, iH, b0 int32
	var iI, ay, dq, dr, iJ, iK, iL, ds, b1, dt, du, dv, V, iM, dw, iN int32
	var dx, iO, iP, s, aT, aU, dy, dz, iQ, dA, iR, dB, iS, iT, F, dC int32
	var dD, dE, dF, iU, iV, iW, iX, v, dG, dH, dI, dJ, iY, dK, iZ, dL int32
	var i0, i1, o, dM, dN, dO, dP, i2, i3, dQ, dR, b2, dS, dT, dU, G int32
	var p, dV, i4, dW, i5, dX, i6, i7, W, dY, i8, i9, aV, dZ, d0, d1 int32
	var d2, az, d3, d4, d5, ja, jb, d6, d7, d8, aW, b3, b4, jc, d9, ea int32
	var eb, ec, aX, ed, t, b5, ee, jd, ef, d, i, je, jf, eg, jg, b6 int32
	var eh, b7, ei, ej, b8, aY, b9, ek, jh, ji, jj, el, em, en, ca, jk int32
	var jl, ap, eo, ep, eq, er, aq, es, et, h, eu, ev, aA, cb, jm, jn int32
	var jo, ew, cc, aB, cd, e, ce, j, cf, g, cg, ex, ey, ez, jp, jq int32
	var eA, eB, jr, ch, js, aC, eC, eD, jt, ju, jv, eE, H, jw, jx, aZ int32
	var ci, eF, eG, eH, eI, aD, eJ, eK, eL, jy, a0, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, jz, cj, jA, aE, eU, eV, jB, jC, jD, eW, ck, aF, eX int32
	var eY, eZ, e0, e1, e2, e3, I, aG, jE, cl, X, jF, e4, cm, e5, cn int32
	var e6, jG, Y, k, l, e7, jH, co, jI, aH, e8, e9, jJ, jK, jL, fa int32
	var cp, fb, J, fc, fd, fe, cq, ff, cr, fg, Z, jM, jN, a1, cs, fh int32
	var fi, fj, fk, aI, ar, fl, fm, aJ, fn, fo, fp, fq, fr, fs, ct, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, jO, jP, as, fD, fE, cu, fF int32
	var jQ, fG, fH, fI, aa, a2, fJ, fK, fL, a3, fM, fN, fO, fP, fQ, fR int32
	var fS, ab, jR, fT, jS, jT, jU, jV, jW, cv, fU, cw, fV, jX, fW, cx int32
	var fX, jY, cy, fY, cz, fZ, f0, cA, f1, f2, f3, a4, f4, f5, f6, a5 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, a6, gf, gg, gh, gi, cB, gj, gk int32
	var gl, aK, cC, cD, cE, cF, cG, cH, jZ, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, cI, w, L, gw, gx, ac, j0, cJ, ad, j1, gy, cK, gz, cL int32
	var gA, j2, ae, q, n, gB, gC, j3, cM, j4, aL, gD, gE, j5, j6, j7 int32
	var cN, N, j8, j9, a7, a8, gF, gG, gH, gI, O, x, gJ, gK, ka, af int32
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, ag, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, aM, ah, kb, hc int32
	var kc, kd, ke, kf, kg, cO, hd, cP, he, kh, hf, cQ, hg, ki, cR, kj int32
	var a9, hh, ba, hi, hj, hk, bb, hl, hm, hn, ho, hp, hq, hr, bc, hs int32
	var ht, hu, hv, hw, hx, hy, cS, y, z, A, B, C, D, E, P, Q int32
	var R, aN, at, bd, be, ai, bf, au, cT, bg, bh, bi, hz, hA, bj, hB int32
	var hC, hD, hE, hF, hG, bk, hH, hI, hJ, cU, bl, bm, bn, bo, bp, bq int32
	var br, hK, hL, aj, ak, al, r, am, an, hM, hN, hO, hP, hQ, hR, hS int32
	var hT, bs, hU, hV, bt, hW, hX, bu, hY, hZ, bv, h0, h1, bw, h2, h3 int32
	var bx, by, kk, kl, km, bz, h4, h5, bA, h6, h7, bB, h8, h9, bC, ia int32
	var ib, bD, ic, id, ie, aO, aP int32
	var ig, kn, ko, kp int64
	_, _, _ = iq, it, km
	bE = 0
	ih = m.G0
	b = ih - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	ig = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ig
	bF = m.G1
	kn = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	if l3 == bE {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto q
	}
	if bG == 0 {
		goto ar
	}
	switch l2 {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 17775
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 21592
	iq = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto bp
	}
	c8 = av + 4913
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	if l2 < 4 {
		goto br
	}
	c9 = 5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	ir = m.G15
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, av+102398, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA == 0 {
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h6 {
		goto r
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h7
	if h7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bB == 0 {
		goto s
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < h8 {
		goto s
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = h9
	if h9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
s:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC == 0 {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ia {
		goto t
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ib
	if ib != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bD == 0 {
		goto u
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ic {
		goto u
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = id
	if id != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
u:
	ie = m.G1
	Fn1708(m, ie+17756, 559, ie+2326)
	a = m.M
	aO = 0
	aP = b
g:
	m.G0 = aP + 128
	return aO
q:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == 0 {
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h4 {
		goto f
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h5
	if h5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 17775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21592
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, by+102398, b+32)
	a = m.M
	goto q
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	iu = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[3])))
	iv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if db == bU {
		goto bt
	}
	iw = m.T0[db].(func(*base.Module, int32, int32) int32)(m, u, da)
	a = m.M
	S = iw
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	dc = 0
	bV = 569
	if S == dc {
		goto v
	}
	dd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[4])))
	bW = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[5])))
	iz = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bW, iz)
	a = m.M
	if ax == 0 {
		goto bv
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = de + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	T = ax
bx:
	iD = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[6])))
	iE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dh == 0 {
		goto by
	}
	iF = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, T, dg)
	a = m.M
	U = iF
bz:
	if U == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < di {
		goto ax
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dk = m.Env.PySequence_Contains(m, U, S)
	a = m.M
	if dk < bZ {
		P = bZ
		Q = U
		R = bV
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dl {
		goto ay
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dm
	if dm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dn {
		goto az
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = do
	if do != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	if dk != 1 {
		goto bA
	}
	dp = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5])))
	iI = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iH, b0, iI)
	a = m.M
	if ay == 0 {
		goto bB
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	V = ay
bD:
	iM = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[6])))
	iN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if dx == 0 {
		goto bE
	}
	iO = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, V, dw)
	a = m.M
	s = iO
bF:
	aT = 0
	aU = 570
	if s == aT {
		goto aA
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto aB
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	iQ = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[3])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dB == 0 {
		goto bG
	}
	iS = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, u, dA)
	a = m.M
	F = iS
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	if F == 0 {
		P = s
		Q = aT
		R = aU
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+52))
	dE = *(*int32)(unsafe.Add(a, uint32(dC)+56))
	if dE == 0 {
		goto aC
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF == 0 {
		goto aC
	}
	iU = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, s, F)
	a = m.M
	v = iU
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	if v == 0 {
		P = s
		Q = aT
		R = aU
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto aE
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dI {
		goto aF
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dJ
	if dJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	iY = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[7])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if dL == 0 {
		goto bI
	}
	i0 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, v, dK)
	a = m.M
	o = i0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if o == 0 {
		goto aA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		goto aG
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dO + 1
bK:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	dQ = m.Env.PyObject_VectorcallMethod(m, i3, b+64, int32(-2147483647), dP)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if dR < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
w:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if dQ == G {
		at = G
		bd = G
		be = G
		ai = b
		bf = G
		au = G
		cT = aU
		bg = G
		bh = G
		goto aH
	}
	p = dQ
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dV + 1
bN:
	i4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[9])))
	i5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if dX == 0 {
		goto bO
	}
	i6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, u, dW)
	a = m.M
	W = i6
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	dY = 574
	if W != 0 {
		goto bQ
	}
	b3 = 0
	b4 = dY
aI:
	ea = b3
	eb = 0
	ec = b4
bR:
	aX = 0
	y = ea
	z = aX
	A = aX
	B = aX
	C = eb
	D = ec
	E = aX
a:
	at = y
	bd = z
	be = A
	ai = b
	bf = B
	au = C
	cT = D
	bg = E
	bh = p
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)+124))
	if bi == 0 {
		goto x
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		goto x
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+120))
	if bj == 0 {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto y
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
y:
	if au == 0 {
		goto z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hD {
		goto z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hE
	if hE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	hF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hF {
		goto A
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hG
	if hG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+116))
	if bk == 0 {
		goto B
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hH {
		goto B
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hI
	if hI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	hJ = m.G1
	Fn1708(m, hJ+17756, cT, hJ+2326)
	a = m.M
	cU = 0
	if bh == cU {
		aj = cU
		ak = bd
		al = be
		r = ai
		am = bf
		an = bg
		goto C
	}
	bl = cU
	bm = bd
	bn = be
	bo = ai
	bp = bf
	bq = bg
	br = bh
bS:
	hK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hK {
		aj = bl
		ak = bm
		al = bn
		r = bo
		am = bp
		an = bq
		goto C
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hL
	if hL != 0 {
		aj = bl
		ak = bm
		al = bn
		r = bo
		am = bp
		an = bq
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aj = bl
	ak = bm
	al = bn
	r = bo
	am = bp
	an = bq
C:
	if ak == 0 {
		goto D
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto D
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	hO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hO {
		goto E
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hP
	if hP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if am == 0 {
		goto F
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hQ {
		goto F
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hR
	if hR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	if an == 0 {
		goto G
	}
	hS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hS {
		goto G
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hT
	if hT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if bs == 0 {
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hU {
		goto H
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hV
	if hV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if bt == 0 {
		goto I
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hW {
		goto I
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX
	if hX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if bu == 0 {
		goto J
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hY {
		goto J
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hZ
	if hZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
J:
	bv = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if bv == 0 {
		goto K
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h0 {
		goto K
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h1
	if h1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if bw == 0 {
		aO = aj
		aP = r
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h2 {
		aO = aj
		aP = r
		goto g
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h3
	if h3 != 0 {
		aO = aj
		aP = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aO = aj
	aP = r
	goto g
ar:
	switch l2 + -4 {
	case 0:
		bP = bE
		goto aJ
	case 1:
		goto bT
	default:
		goto bo
	}
as:
	ii = m.G1
	ij = Fn1806(m, l3, l1+l2<<2, b+64, b+96, l2, bG, ii+17775)
	a = m.M
	if ij < 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c0 != 0 {
		ao = c0
		goto bU
	}
	ik = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[10])))
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c1 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	ao = aQ
bU:
	if 3 < uint32(l2) {
		c = ao
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if il != 0 {
		goto bW
	}
	bx = l2
	goto h
at:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bL
	goto as
au:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	goto at
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cX {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	goto au
aw:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cW {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cW + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	goto av
bn:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	goto aw
bW:
	bM = l2 + 1
	if bM == 4 {
		c = ao
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if im == 0 {
		bx = bM
		goto h
	}
	bN = l2 + 2
	if bN == 4 {
		c = ao
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if in == 0 {
		bx = bN
		goto h
	}
	bO = l2 + 3
	if bO == 4 {
		c = ao
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(b+96+bO<<2)))
	if io == 0 {
		bx = bO
		goto h
	}
	c = ao
	goto c
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c4 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c5 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c6 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	if bP != 0 {
		c = bP
		goto c
	}
	ip = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[10])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c7 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	c = aS
	goto c
bT:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aR
	bP = aR
	goto aJ
bp:
	c8 = av + 5666
	goto bq
br:
	c9 = 4
	goto bs
bt:
	ix = m.Env.PyObject_GetAttr(m, u, da)
	a = m.M
	S = ix
	goto bu
b:
	aN = 0
	at = P
	bd = aN
	be = aN
	ai = b
	bf = aN
	au = Q
	cT = R
	bg = aN
	bh = aN
	goto aH
v:
	P = dc
	Q = 0
	R = bV
	goto b
bv:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto aK
	}
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, df, iB)
	a = m.M
	if iC != 0 {
		goto b8
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	P = bX
	Q = bX
	R = bV
	goto b
aK:
	bY = Fn1720(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	if bY == 0 {
		goto v
	}
	T = bY
	goto bx
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
by:
	iG = m.Env.PyObject_GetAttr(m, T, dg)
	a = m.M
	U = iG
	goto bz
aA:
	P = 0
	Q = aT
	R = aU
	goto b
bA:
	du = m.Env.PyDict_New(m)
	a = m.M
	if du != 0 {
		p = du
		goto bM
	}
	dv = 0
	P = dv
	Q = dv
	R = 572
	goto b
bB:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aL
	}
	iJ = m.G17
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dr, iK)
	a = m.M
	if iL != 0 {
		goto b9
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ds
	dt = ds
ca:
	P = dt
	Q = 0
	R = 570
	goto b
aL:
	b1 = Fn1720(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	if b1 != 0 {
		V = b1
		goto bD
	}
	dt = 0
	goto ca
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
bE:
	iP = m.Env.PyObject_GetAttr(m, V, dw)
	a = m.M
	s = iP
	goto bF
bG:
	iT = m.Env.PyObject_GetAttr(m, u, dA)
	a = m.M
	F = iT
	goto bH
aC:
	if dD == 0 {
		goto cb
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	if iV != 0 {
		iW = Fn1725(m, s, F)
		a = m.M
		v = iW
		goto aD
	}
cb:
	iX = Fn1726(m, s, F)
	a = m.M
	v = iX
	goto aD
bI:
	i1 = m.Env.PyObject_GetAttr(m, v, dK)
	a = m.M
	o = i1
	goto bJ
bL:
	b2 = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dT = b2
cd:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto w
cc:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS
	goto cd
bO:
	i7 = m.Env.PyObject_GetAttr(m, u, dW)
	a = m.M
	W = i7
	goto bP
aM:
	ee = b + 64 | 4
	jd = m.G20
	ef = base.B2i32(c == jd)
	d = 0
	i = ed
d:
	if b5 != 0 {
		goto ce
	}
	je = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jf = m.G12
	eg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if je != jf {
		goto cf
	}
	if eg <= i {
		goto i
	}
	jg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(jg+i<<2)))
	eh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if eh < 1073741824 {
		ej = eh
		b8 = b6
		goto aN
	}
	aY = b6
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	w = aY
	L = i + 1
cg:
	if d == 0 {
		goto L
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto L
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gx
	if gx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	cJ = j0
ch:
	ad = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if ad == 0 {
		goto ci
	}
	j1 = m.G5
	if ad != j1 {
		goto cj
	}
ci:
	gy = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if gy != 0 {
		cJ = gy
		goto ch
	}
	cK = 0
	ae = cK
	q = cK
	n = cK
ck:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gB
	gC = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[4])))
	cM = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[11])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cM, j4)
	a = m.M
	if aL == gB {
		goto cl
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gD + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	N = aL
cn:
	j8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j9 = m.G28
	if j8 == j9 {
		goto co
	}
	O = N
	x = 0
	gJ = -2147483647
	gK = ee
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	ka = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[12])))
	if af == 0 {
		goto cq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gL {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gL + 1
cr:
	gM = m.Env.PyObject_Vectorcall(m, O, gK, gJ, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gM
	if x == 0 {
		goto M
	}
	gN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gN {
		goto M
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gP {
		goto aP
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gQ
	if gQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aP:
	gR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gM == gT {
		goto cs
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gU {
		goto aR
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gV
	if gV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aR:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gW
	if n == gW {
		goto N
	}
	gX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gX {
		goto N
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gY
	if gY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	if ae == 0 {
		goto O
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gZ {
		goto O
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g0
	if g0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	if q == 0 {
		d = w
		i = L
		goto d
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g1 {
		d = w
		i = L
		goto d
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g2
	if g2 != 0 {
		d = w
		i = L
		goto d
	}
ct:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = w
	i = L
	goto d
cu:
	jc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jc)+112))
	if d9 != 0 {
		ed = -1
		t = aW
		b5 = d9
		goto aM
	}
	ea = az
	eb = aW
	ec = d8
	goto bR
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, i9, b+64, int32(-2147483645), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto aS
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto aT
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	if aV == az {
		b3 = az
		b4 = dY
		goto aI
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d3 {
		goto aU
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4
	if d4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	d5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ja = m.G12
	if d5 == ja {
		goto cv
	}
	jb = m.G29
	if d5 != jb {
		goto cw
	}
cv:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		d7 = 0
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d6 + 1
	d7 = 0
cx:
	ed = d7
	t = aw
	b5 = 0
	goto aM
cw:
	d8 = 576
	aW = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	if aW != 0 {
		goto cu
	}
	b3 = az
	b4 = d8
	goto aI
aV:
	cI = 0
	y = gt
	z = d
	A = cI
	B = cI
	C = gu
	D = gv
	E = cI
	goto a
i:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto aW
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = en + 1
cy:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ap = m.Env.PyObject_VectorcallMethod(m, jl, b+64, int32(-2147483647), ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto aX
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ep
	if ep != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eq
	er = 582
	if ap == eq {
		goto P
	}
	aq = m.Env.PySet_New(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	if aq == 0 {
		goto P
	}
	es = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < es {
		goto aY
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = et
	if et != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	h = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	if h == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eu {
		goto aZ
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ev
	if ev != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aZ:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	cb = m.Env.PyIter_Next(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	if cb == aA {
		cF = aA
		cG = aA
		cH = aA
		goto cz
	}
	jm = m.G5
	jn = m.G24
	jo = m.G23
	ew = base.B2i32(K == jo)
	cc = 0
	cd = cc
	ce = cb
	cf = cc
	cg = cc
	aB = cd
	e = ce
	j = cf
	g = cg
cA:
	if aB == 0 {
		goto Q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ez
	jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(jp)+87)))
	if jq&16 == ez {
		goto cB
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	eB = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[15])))
	js = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jr, ch, js)
	a = m.M
	if aC == eA {
		goto cC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		H = aC
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC + 1
	H = aC
a0:
	jw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jx = m.G28
	if jw == jx {
		goto cD
	}
	aD = H
	eJ = 0
	eK = b + 68
	eL = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eJ
	jy = Fn1714(m, aD, eK, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jy
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eO {
		goto a1
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eP
	if eP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if eQ == 0 {
		goto S
	}
	if j == 0 {
		goto T
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = eQ
j:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	cl = jE
cF:
	X = *(*int32)(unsafe.Add(a, uint32(cl)))
	if X == 0 {
		goto cG
	}
	jF = m.G5
	if X != jF {
		goto cH
	}
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if e4 != 0 {
		cl = e4
		goto cF
	}
	cm = 0
	Y = cm
	k = cm
	l = cm
cI:
	e7 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[4])))
	co = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[16])))
	jI = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jH, co, jI)
	a = m.M
	if aH == 0 {
		goto cJ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e8 + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	J = aH
cL:
	if ew|(base.B2i32(K == jn)|base.B2i32(K == jm)) != 0 {
		fd = ew
		goto a2
	}
	fc = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if 0 <= fc {
		fd = fc
		goto a2
	}
	aa = J
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto V
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto V
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fK
	if fK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
V:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fL
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a3 == fL {
		goto W
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fM {
		goto W
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fN
	if fN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
W:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	if aa == fO {
		goto X
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if fS == fR {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if ab == c {
		goto Y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if fT&67108864 == 0 {
		goto cM
	}
	jS = Fn1718(m, ab, c)
	a = m.M
	cy = jS
a3:
	if cy == 0 {
		goto k
	}
Y:
	fY = m.G1
	Fn1708(m, fY+17756, 591, fY+2326)
	a = m.M
	Fn1709(m, aG, b+124, b+116, b+120)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fZ {
		goto a4
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	if f0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
a5:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == f3 {
		goto Z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f4 {
		goto Z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f5
	if f5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	f6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = Y
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f7
	if a5 == f7 {
		goto aa
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aa:
	if k == 0 {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto ab
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	if l == 0 {
		aK = g
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		aK = g
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		aK = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aK = g
l:
	cC = I
	cD = aK
cN:
	cE = m.Env.PyIter_Next(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	if cE != 0 {
		cd = e
		ce = cE
		cf = cC
		cg = cD
		aB = cd
		e = ce
		j = cf
		g = cg
		goto cA
	}
	cF = e
	cG = cC
	cH = cD
cz:
	jZ = Fn1843(m)
	a = m.M
	if jZ == 0 {
		goto cO
	}
	y = 0
	z = d
	A = cF
	B = cG
	C = h
	D = er
	E = cH
	goto a
ce:
	b9 = m.T0[b5].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	if b9 != 0 {
		w = b9
		L = i
		goto cg
	}
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto i
	}
	jh = m.G30
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = Fn1741(m, ek, ji)
	a = m.M
	if jj != 0 {
		goto cP
	}
	gt = 0
	gu = t
	gv = 576
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(b8))) = ej + 1
	aY = b8
	goto aO
cf:
	if eg <= i {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t+16+i<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		aY = b7
		goto aO
	}
	ej = ei
	b8 = b7
	goto aN
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
P:
	gt = ca
	gu = 0
	gv = er
	goto aV
S:
	y = 0
	z = d
	A = e
	B = j
	C = h
	D = 584
	E = g
	goto a
cQ:
	y = cB
	z = d
	A = e
	B = I
	C = h
	D = gj
	E = g
	goto a
ac:
	goto cQ
cB:
	eT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	cj = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[15])))
	jA = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cj, jA)
	a = m.M
	if aE == 0 {
		goto cR
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eU {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	aF = aE
cT:
	eX = m.Env.PyObject_IsInstance(m, e, aF)
	a = m.M
	if eX == -1 {
		goto a6
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eY {
		goto a7
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eZ
	if eZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a7:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e0
	if eX == e0 {
		cC = j
		cD = g
		goto cN
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e1 + 1
cU:
	if j == 0 {
		I = e
		goto j
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e2 {
		I = e
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e3
	if e3 != 0 {
		I = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = e
	goto j
cC:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto cV
	}
	jt = m.G17
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eD, ju)
	a = m.M
	if jv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eE = Fn1720(m, ch)
	a = m.M
	if eE == 0 {
		goto S
	}
	H = eE
	goto a0
cD:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	ci = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eF {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eF + 1
cW:
	eG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eG + 1
cX:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto a8
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a8:
	aD = ci
	eJ = aZ
	eK = b + 64
	eL = 2
	goto cE
a6:
	y = 0
	z = d
	A = e
	B = j
	C = h
	D = 585
	E = g
	goto a
cR:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto a9
	}
	jB = m.G17
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, eV, jC)
	a = m.M
	if jD != 0 {
		goto cY
	}
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eW
	y = eW
	z = d
	A = e
	B = j
	C = h
	D = 585
	E = g
	goto a
a9:
	ck = Fn1720(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	if ck == 0 {
		goto a6
	}
	aF = ck
	goto cT
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
cH:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e5 + 1
cZ:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
c0:
	jG = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	Y = X
	k = cn
	l = jG
	goto cI
cJ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto ba
	}
	jJ = m.G17
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, e9, jK)
	a = m.M
	if jL != 0 {
		goto c1
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fa
	aa = fa
	goto U
ba:
	cp = Fn1720(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	fb = 0
	if cp == fb {
		aa = fb
		goto U
	}
	J = cp
	goto cL
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
a2:
	if fd == 0 {
		goto c2
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if fe < 1073741824 {
		cr = K
		fg = fe
		goto bb
	}
	Z = K
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	jM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jN = m.G28
	if jM == jN {
		goto c3
	}
	aI = J
	ar = 0
	fl = -2147483645
	fm = ee
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aJ = Fn1714(m, aI, fm, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	if ar == 0 {
		goto ad
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fn {
		goto ad
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fo
	if fo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto bd
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto be
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	if aJ == ct {
		aa = ct
		goto U
	}
	if g == 0 {
		goto ae
	}
	ft = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	if k == fv {
		goto af
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto af
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if Y == 0 {
		goto ag
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ag
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if l == 0 {
		goto ah
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto ah
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fC + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	as = m.Env.PyObject_VectorcallMethod(m, jP, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto bf
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	if as == cu {
		fI = cu
		goto bg
	}
	fF = 0
	jQ = m.Env.PyObject_SetItem(m, f, aJ, as)
	a = m.M
	if jQ < fF {
		fI = fF
		goto bg
	}
	fG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fG {
		goto bh
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fH
	if fH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aK = aJ
	goto l
bb:
	*(*int32)(unsafe.Add(a, uint32(cr))) = fg + 1
	Z = cr
	goto bc
c2:
	cq = m.G5
	ff = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ff {
		Z = cq
		goto bc
	}
	cr = cq
	fg = ff
	goto bb
c3:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fh {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fh + 1
c6:
	fi = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fi {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	fj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fj {
		goto bi
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fk
	if fk != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	aI = a1
	ar = cs
	fl = 4
	fm = b + 64
	goto c4
bg:
	y = fI
	z = d
	A = e
	B = I
	C = h
	D = 595
	E = aJ
	goto a
k:
	ge = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = Y
	if a6 == 0 {
		goto ai
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	if k == 0 {
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		goto aj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gi
	if gi != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	cB = 0
	gj = 591
	if l == cB {
		goto ac
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gk {
		goto ac
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gl
	if gl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = cB
	z = d
	A = e
	B = I
	C = h
	D = gj
	E = g
	goto a
cM:
	jT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto m
	}
	if -1 < fT {
		goto m
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if jV&1073741824 == 0 {
		goto m
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if jW&64 == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cv == 0 {
		goto c8
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if fU < 1 {
		goto k
	}
	cw = cv + 16
	fV = fU
c9:
	jX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jX == c {
		goto Y
	}
	fW = fV + -1
	if fW == 0 {
		goto k
	}
	cw = cw + 4
	fV = fW
	goto c9
m:
	jY = m.Env.PyErr_GivenExceptionMatches(m, ab, c)
	a = m.M
	cy = jY
	goto a3
c8:
	cx = ab
da:
	if cx == 0 {
		goto db
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if fX == c {
		goto Y
	}
	cx = fX
	goto da
db:
	cy = ef
	goto a3
cO:
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto bj
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	gp = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		gs = gp
		goto dc
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = gq + 1
	gs = gr
dc:
	bl = gs
	bm = d
	bn = cF
	bo = b
	bp = cG
	bq = cH
	br = p
	goto bS
cj:
	gz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gz {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz + 1
dd:
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gA {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gA + 1
de:
	j2 = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	ae = ad
	q = j2
	n = cL
	goto ck
n:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hb
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if aM == hb {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if ah != c {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = 0
	ba = aM
dg:
	hi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hi {
		goto ak
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hj
	if hj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ak:
	hk = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = ae
	if bb == 0 {
		goto al
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hl {
		goto al
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hm
	if hm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
al:
	if n == 0 {
		goto am
	}
	hn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hn {
		goto am
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ho
	if ho != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	if q == 0 {
		d = w
		i = L
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hp {
		d = w
		i = L
		goto d
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hq
	if hq != 0 {
		d = w
		i = L
		goto d
	}
	goto ct
cq:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g6
	if x == g6 {
		goto an
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g7 {
		goto an
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g8
	if g8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g9 {
		goto n
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ha
	if ha != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto n
e:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	goto n
cl:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dh
	}
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, gE, j6)
	a = m.M
	if j7 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	cN = Fn1720(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	if cN == 0 {
		goto e
	}
	N = cN
	goto cn
co:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gF {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gF + 1
di:
	gG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gG {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gG + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	gH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	O = a8
	x = a7
	gJ = 2
	gK = b + 64
	goto cp
cs:
	if ag == 0 {
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g3 {
		goto e
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g4
	if g4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
o:
	hr = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ae
	if bc == 0 {
		goto ao
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hs {
		goto ao
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ht
	if ht != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ao:
	if n == 0 {
		goto ap
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	hw = 0
	if q == hw {
		goto aq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hx {
		goto aq
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	if hy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	cS = 0
	y = hw
	z = w
	A = cS
	B = cS
	C = t
	D = 578
	E = cS
	goto a
df:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if hc&67108864 == 0 {
		goto dk
	}
	kc = Fn1718(m, ah, c)
	a = m.M
	cR = kc
bl:
	if cR == 0 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	a9 = kj
bm:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+88)) = hh
	if a9 == hh {
		goto ak
	}
	ba = a9
	goto dg
dk:
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+84))
	if -1 < ke {
		goto p
	}
	if -1 < hc {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	if kf&1073741824 == 0 {
		goto p
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if kg&64 == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+172))
	if cO == 0 {
		goto dl
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if hd < 1 {
		goto o
	}
	cP = cO + 16
	he = hd
dm:
	kh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if kh == c {
		a9 = aM
		goto bm
	}
	hf = he + -1
	if hf == 0 {
		goto o
	}
	cP = cP + 4
	he = hf
	goto dm
p:
	ki = m.Env.PyErr_GivenExceptionMatches(m, ah, c)
	a = m.M
	cR = ki
	goto bl
dl:
	cQ = ah
dn:
	if cQ == 0 {
		goto do
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cQ)+128))
	if hg == c {
		a9 = aM
		goto bm
	}
	cQ = hg
	goto dn
do:
	cR = ef
	goto bl
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var pJ, b, pK, bb, pL, ho, pM, pN, pO, pP, pQ, er, hp, pR, hq, hr int32
	var bC, hs, pS, pT, ht, pU, pV, pW, es, hu, et, pX, pY, hv, pZ, p0 int32
	var bD, i, hw, hx, f, hy, p1, hz, p2, hA, p3, p4, c, bE, p5, aw int32
	var p6, hB, p7, p8, p9, qa, qb, eu, hC, qc, qd, hD, qe, ev, qf, bF int32
	var hE, hF, qg, qh, qi, hG, r, qj, ew, qk, ql, qm, qn, qo, qp, qq int32
	var n, ex, ey, hH, qr, qs, qt, qu, ez, qv, qw, qx, qy, bc, hI, hJ int32
	var qz, qA, eA, eB, hK, hL, hM, hN, bG, hO, hP, bd, q, hQ, hR, hS int32
	var hT, hU, hV, eC, hW, qB, eD, qC, bH, hX, hY, qD, qE, qF, hZ, ax int32
	var v, s, h0, h1, h2, F, ag, bI, be, h3, j, o, t, w, am, G int32
	var h4, qG, qH, bJ, bK, h5, h6, eE, eF, h7, h8, dt, an, du, ay, h9 int32
	var d, ia, ib, ic, id, eG, ie, ig, qI, dv, qJ, ih, qK, qL, qM, qN int32
	var qO, eH, ii, qP, bL, qQ, ij, qR, qS, qT, qU, qV, eI, ik, il, qW int32
	var qX, bM, bN, im, in, eJ, eK, io, ip, dw, ao, dx, az, iq, x, ir int32
	var is, it, iu, iv, qY, qZ, q0, q1, eL, q2, q3, q4, q5, H, iw, ix int32
	var iy, iz, iA, q6, eM, q7, bO, iB, iC, q8, q9, ra, iD, I, iE, rb int32
	var rc, rd, re, eN, rf, rg, rh, ri, ap, dy, bP, bQ, dz, iF, rj, rk int32
	var eO, eP, iG, iH, iI, iJ, iK, bf, iL, bR, bg, iM, iN, iO, iP, iQ int32
	var iR, y, dA, iS, iT, iU, iV, iW, rl, eQ, rm, bS, iX, iY, rn, ro int32
	var rp, iZ, ah, rq, rr, eR, eS, i0, i1, i2, i3, bT, bh, i4, i5, bi int32
	var i6, i7, i8, i9, ja, J, jb, jc, jd, je, jf, bj, jg, jh, p, dB int32
	var ji, jj, jk, jl, jm, bk, jn, jo, bl, jp, jq, ai, bU, jr, js, jt int32
	var ju, jv, rs, eT, rt, bV, jw, jx, ru, rv, rw, jy, aA, jz, bm, jA int32
	var jB, rx, eU, ry, rz, rA, rB, rC, rD, rE, aq, K, jC, jD, jE, jF int32
	var rF, bW, rG, jG, rH, rI, rJ, rK, rL, eV, jH, dC, jI, jJ, jK, rM int32
	var eW, rN, bX, jL, jM, rO, rP, rQ, jN, aj, rR, rS, eX, eY, jO, jP int32
	var jQ, jR, bY, bn, jS, jT, bo, jU, jV, jW, jX, jY, jZ, j0, j1, dD int32
	var j2, j3, j4, j5, j6, eZ, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, fa, kw, kx, ky, kz, kA, kB int32
	var kC, bZ, b0, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, fb, kN, kO int32
	var kP, kQ, kR, kS, kT, kU, b1, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, L, fc, b2, lm, rT, rU, fd, rV, rW, rX, rY, rZ, ln, lo int32
	var lp, lq, dE, b3, z, A, N, aB, l, lr, r0, r1, b4, b5, ls, lt int32
	var fe, ff, lu, lv, aC, ar, dF, dG, lw, k, lx, ly, lz, lA, lB, lC int32
	var lD, lE, r2, fg, r3, b6, lF, lG, r4, r5, r6, lH, aD, lI, aE, lJ int32
	var lK, lL, r7, fh, r8, b7, lM, lN, r9, sa, sb, lO, aF, g, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, b8, e, lX, lY, sc, aG, sd, lZ, se, sf int32
	var sg, sh, si, fi, l3, sj, sk, fj, bp, sl, b9, as, l4, l5, l6, l7 int32
	var l8, sm, fk, sn, ca, l9, ma, so, sp, sq, mb, B, bq, cb, at, mc int32
	var md, sr, ss, fl, fm, me, mf, mg, mh, br, cc, mi, mj, bs, mk, ml int32
	var mm, mn, mo, mp, cd, mq, mr, ms, mt, mu, mv, h, mw, st, su, ce int32
	var cf, mx, my, fn, fo, mz, mA, dH, au, dI, aH, mB, O, mC, mD, mE int32
	var mF, fp, mG, mH, sv, bt, sw, mI, sx, sy, sz, sA, sB, fq, mJ, sC int32
	var sD, mK, mL, sE, sF, fr, sG, sH, sI, sJ, aI, sK, bu, dJ, mM, mN int32
	var mO, mP, mQ, mR, mS, sL, fs, sM, cg, mT, mU, sN, sO, sP, mV, P int32
	var ch, ci, sQ, sR, ft, fu, mW, mX, mY, mZ, m0, bv, cj, m1, bw, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, dK, nc, bx, nd, ne, nf, ck int32
	var dL, dM, ng, nh, ni, nj, fv, fw, fx, fy, nk, nl, nm, nn, no, np int32
	var fz, nq, nr, ns, nt, nu, fA, nv, nw, nx, ny, nz, nA, nB, nC, nD int32
	var nE, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, nF, nG int32
	var sS, fO, sT, cl, nH, nI, sU, sV, sW, nJ, C, nK, sX, sY, cm, cn int32
	var nL, nM, fP, fQ, nN, nO, aJ, dN, dO, av, nP, D, nQ, nR, nS, nT int32
	var nU, sZ, s0, s1, s2, fR, s3, s4, s5, s6, by, nV, nW, s7, s8, fS int32
	var fT, nX, nY, nZ, n0, n1, bz, n2, co, bA, n3, n4, n5, n6, n7, n8 int32
	var bB, Q, n9, oa, ob, oc, od, oe, of, ak, og, oh, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, E, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, oi, oj, d4, d5, d6, d7, al, ok, ol int32
	var om, on, oo, op, oq, or, os, ot, ou, ov, ow, gl, gm, d8, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, ox, oy, gC, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, oz int32
	var oA, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, d9, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, oS, oT int32
	var oU, oV, gD, gE, gF, aY, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var gQ, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int32
	var pb, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var pc, g6, g7, u, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, pd, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var hk, hl, hm, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, pe, pf, ep, aZ, a0, eq, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var s9, ta, tb, tc, td, te, tf, tg, th, pE, do, ti, tj, tk, tl, tm float64
	var pF, dp, tn, pG, dq, to, tp, tq, tr, ts, hn, tt, tu, tv, tw, tx float64
	var pH, dr, ty, pI, ds float64
	pJ = m.G0
	b = pJ - 16
	m.G0 = b
	pK = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[18])))
	pL = m.G5
	if bb == pL {
		goto at
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pM = m.G22
	if ho != pM {
		goto cx
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ta = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	if base.F64_le(s9, ta) == 0 {
		bC = bb
		goto au
	}
d:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = pY
	hv = 688
	pZ = m.G35
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	bD = Fn3687(m, p0, b+12, -2147483647)
	a = m.M
	if bD == et {
		g6 = et
		g7 = hv
		goto p
	}
	i = 0
	Fn3734(m, bD, i, i, i)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hw {
		R = i
		S = b
		T = i
		U = i
		V = hv
		W = i
		X = i
		Y = i
		Z = i
		aa = i
		ab = i
		ac = i
		ad = i
		ae = i
		af = i
		goto a
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hx
	f = 0
	hy = 688
	if hx != 0 {
		R = f
		S = b
		T = f
		U = f
		V = hy
		W = f
		X = f
		Y = f
		Z = f
		aa = f
		ab = f
		ac = f
		ad = f
		ae = f
		af = f
		goto a
	}
	oW = f
	oX = b
	oY = f
	oZ = f
	o0 = hy
	o1 = bD
	o2 = f
	o3 = f
	o4 = f
	o5 = f
	o6 = f
	o7 = f
	o8 = f
	o9 = f
	pa = f
	pb = f
cy:
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
	gR = oW
	gS = oX
	gT = oY
	gU = oZ
	gV = o0
	gW = o2
	gX = o3
	gY = o4
	gZ = o5
	g0 = o6
	g1 = o7
	g2 = o8
	g3 = o9
	g4 = pa
	g5 = pb
av:
	R = gT
	S = gS
	T = gR
	U = gU
	V = gV
	W = gW
	X = gX
	Y = gY
	Z = gZ
	aa = g0
	ab = g1
	ac = g2
	ad = g3
	ae = g4
	af = g5
a:
	pd = m.G1
	Fn3701(m, pd+50596, V, pd+2189)
	a = m.M
	g8 = R
	g9 = S
	ha = T
	hb = U
	hc = 0
	hd = W
	he = X
	hf = Y
	hg = Z
	hh = aa
	hi = ab
	hj = ac
	hk = ad
	hl = ae
	hm = af
cz:
	if g8 == 0 {
		ep = g9
		aZ = ha
		a0 = hb
		eq = hc
		a1 = hd
		a2 = he
		a3 = hf
		a4 = hg
		a5 = hh
		a6 = hi
		a7 = hj
		a8 = hk
		a9 = hl
		ba = hm
		goto q
	}
	c9 = g8
	da = g9
	db = ha
	dc = hb
	dd = hc
	de = hd
	df = he
	dg = hf
	dh = hg
	di = hh
	dj = hi
	dk = hj
	dl = hk
	dm = hl
	dn = hm
aw:
	pe = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < pe {
		ep = da
		aZ = db
		a0 = dc
		eq = dd
		a1 = de
		a2 = df
		a3 = dg
		a4 = dh
		a5 = di
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		goto q
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pf
	if pf != 0 {
		ep = da
		aZ = db
		a0 = dc
		eq = dd
		a1 = de
		a2 = df
		a3 = dg
		a4 = dh
		a5 = di
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		goto q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	ep = da
	aZ = db
	a0 = dc
	eq = dd
	a1 = de
	a2 = df
	a3 = dg
	a4 = dh
	a5 = di
	a6 = dj
	a7 = dk
	a8 = dl
	a9 = dm
	ba = dn
q:
	if ba == 0 {
		goto r
	}
	pg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pg {
		goto r
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ph
	if ph != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	if a9 == 0 {
		goto s
	}
	pi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pi {
		goto s
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pj
	if pj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	if a8 == 0 {
		goto t
	}
	pk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pk {
		goto t
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pl
	if pl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	pm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pm {
		goto u
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pn
	if pn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if a7 == 0 {
		goto v
	}
	po = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < po {
		goto v
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pp
	if pp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
v:
	if a6 == 0 {
		goto w
	}
	pq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pq {
		goto w
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pr
	if pr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ps {
		goto x
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pt
	if pt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a4 == 0 {
		goto y
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pu {
		goto y
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pv
	if pv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
y:
	if a3 == 0 {
		goto z
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pw {
		goto z
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = px
	if px != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	if a2 == 0 {
		goto A
	}
	py = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < py {
		goto A
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pz
	if pz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	pA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pA {
		goto B
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pB
	if pB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	pC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pC {
		goto C
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pD
	if pD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	m.G0 = ep + 16
	return eq
p:
	u = 0
	R = u
	S = b
	T = u
	U = g6
	V = g7
	W = u
	X = u
	Y = u
	Z = u
	aa = u
	ab = u
	ac = u
	ad = u
	ae = u
	af = u
	goto a
ax:
	g6 = pc
	g7 = 687
	goto p
ay:
	p1 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[20])))
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if hA == 0 {
		goto cA
	}
	p3 = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, l0, hz)
	a = m.M
	c = p3
cB:
	bE = 0
	if c != 0 {
		goto cC
	}
	g6 = bE
	g7 = 690
	goto p
az:
	hu = 0
	if es < hu {
		pc = hu
		goto ax
	}
	if es == 0 {
		goto ay
	}
	goto d
cD:
	if l2 == bC {
		goto d
	}
	pW = Fn3858(m, l2, bC)
	a = m.M
	es = pW
	goto az
aA:
	pU = m.Env.PyObject_RichCompare(m, l2, ht, int32(1))
	a = m.M
	pV = Fn3792(m, pU)
	a = m.M
	es = pV
	goto az
au:
	hs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pS = m.G22
	if hs != pS {
		goto cE
	}
	tb = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	tc = *(*float64)(unsafe.Add(a, uint32(bC)+8))
	if base.F64_le(tb, tc) != 0 {
		goto d
	}
	goto ay
aB:
	hp = 0
	if er < hp {
		pc = hp
		goto ax
	}
	if er != 0 {
		goto d
	}
	pR = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[18])))
	hr = m.G5
	if hq == hr {
		ht = hr
		goto aA
	}
	bC = hq
	goto au
at:
	pP = m.Env.PyObject_RichCompare(m, l1, bb, int32(1))
	a = m.M
	pQ = Fn3792(m, pP)
	a = m.M
	er = pQ
	goto aB
cx:
	pN = m.G25
	if ho != pN {
		goto at
	}
	if l1 == bb {
		goto d
	}
	pO = Fn3858(m, l1, bb)
	a = m.M
	er = pO
	goto aB
cE:
	pT = m.G25
	if hs == pT {
		goto cD
	}
	ht = bC
	goto aA
cA:
	p4 = m.Env.PyObject_GetAttr(m, l0, hz)
	a = m.M
	c = p4
	goto cB
cC:
	p5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[21])))
	p6 = m.G5
	if aw == p6 {
		goto aC
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p7 = m.G22
	if hB != p7 {
		goto cF
	}
	td = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	te = *(*float64)(unsafe.Add(a, uint32(aw)+8))
	if base.F64_gt(td, te) != 0 {
		goto aD
	}
	b2 = aw
aE:
	if l1 == b2 {
		goto aF
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rT = m.G22
	if lm != rT {
		goto cG
	}
	ts = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	hn = ts
aG:
	lq = base.F64_eq(hn, float64(1))
cH:
	if lq != 0 {
		goto aF
	}
	dE = b + 12
	b3 = 0
	z = b3
	A = b3
	N = b3
	aB = b3
	l = b3
aH:
	lr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lr {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lr + 1
cI:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r1 = m.G28
	if r0 == r1 {
		goto cJ
	}
	aC = c
	ar = 0
	dF = -2147483648
	dG = dE
D:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	k = Fn3687(m, aC, dG, dF)
	a = m.M
	if ar == lw {
		goto E
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lx {
		goto E
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ly
	if ly != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	lz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lz {
		goto aI
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lA
	if lA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	lB = 0
	if k != 0 {
		goto cK
	}
	fC = A
	fD = 721
	fE = N
	fF = aB
	fG = lB
aJ:
	fH = fC
	fI = fD
	fJ = fE
	fK = fF
	fL = fG
	fM = 0
	fN = l
aK:
	nF = 0
	gG = z
	gH = fH
	gI = fI
	gJ = fJ
	gK = fK
	gL = fL
	gM = fM
	gN = fN
	gO = nF
	gP = nF
aL:
	gQ = 0
	R = c
	S = b
	T = gG
	U = gH
	V = gI
	W = gJ
	X = gK
	Y = gL
	Z = gM
	aa = gN
	ab = gO
	ac = gP
	ad = gQ
	ae = gQ
	af = gQ
	goto a
F:
	aY = 0
	gG = aY
	gH = gD
	gI = gE
	gJ = gF
	gK = aY
	gL = aY
	gM = aY
	gN = aY
	gO = aY
	gP = aY
	goto aL
aM:
	gD = 0
	gE = oU
	gF = oV
	goto F
aN:
	oS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < oS {
		gR = d9
		gS = ea
		gT = eb
		gU = ec
		gV = ed
		gW = ef
		gX = eg
		gY = eh
		gZ = ei
		g0 = ej
		g1 = ek
		g2 = el
		g3 = em
		g4 = en
		g5 = eo
		goto av
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = oT
	if oT == 0 {
		oW = d9
		oX = ea
		oY = eb
		oZ = ec
		o0 = ed
		o1 = ee
		o2 = ef
		o3 = eg
		o4 = eh
		o5 = ei
		o6 = ej
		o7 = ek
		o8 = el
		o9 = em
		pa = en
		pb = eo
		goto cy
	}
	R = eb
	S = ea
	T = d9
	U = ec
	V = ed
	W = ef
	X = eg
	Y = eh
	Z = ei
	aa = ej
	ab = ek
	ac = el
	ad = em
	ae = en
	af = eo
	goto a
c:
	if aN == 0 {
		gR = aK
		gS = b
		gT = c
		gU = aL
		gV = aM
		gW = aO
		gX = aP
		gY = aQ
		gZ = aR
		g0 = aS
		g1 = aT
		g2 = aU
		g3 = aV
		g4 = aW
		g5 = aX
		goto av
	}
	d9 = aK
	ea = b
	eb = c
	ec = aL
	ed = aM
	ee = aN
	ef = aO
	eg = aP
	eh = aQ
	ei = aR
	ej = aS
	ek = aT
	el = aU
	em = aV
	en = aW
	eo = aX
	goto aN
aO:
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
	aK = oD
	aL = oE
	aM = oF
	aN = oG
	aO = oI
	aP = oJ
	aQ = oK
	aR = oL
	aS = oM
	aT = oN
	aU = oO
	aV = oP
	aW = oQ
	aX = oR
	goto c
G:
	oB = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < oB {
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cZ
		aP = c0
		aQ = c1
		aR = c2
		aS = c3
		aT = c4
		aU = c5
		aV = c6
		aW = c7
		aX = c8
		goto c
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = oC
	if oC != 0 {
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cZ
		aP = c0
		aQ = c1
		aR = c2
		aS = c3
		aT = c4
		aU = c5
		aV = c6
		aW = c7
		aX = c8
		goto c
	}
	oD = cU
	oE = cV
	oF = cW
	oG = cX
	oH = cY
	oI = cZ
	oJ = c0
	oK = c1
	oL = c2
	oM = c3
	oN = c4
	oO = c5
	oP = c6
	oQ = c7
	oR = c8
	goto aO
h:
	if cJ == 0 {
		aK = cF
		aL = cG
		aM = cH
		aN = cI
		aO = cK
		aP = cL
		aQ = cM
		aR = cN
		aS = cO
		aT = cP
		aU = cQ
		aV = cR
		aW = cS
		aX = cT
		goto c
	}
	cU = cF
	cV = cG
	cW = cH
	cX = cI
	cY = cJ
	cZ = cK
	c0 = cL
	c1 = cM
	c2 = cN
	c3 = cO
	c4 = cP
	c5 = cQ
	c6 = cR
	c7 = cS
	c8 = cT
	goto G
H:
	oz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oz {
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		cJ = cu
		cK = cv
		cL = cw
		cM = cx
		cN = cy
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = cD
		cT = cE
		goto h
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oA
	if oA != 0 {
		cF = cp
		cG = cq
		cH = cr
		cI = cs
		cJ = cu
		cK = cv
		cL = cw
		cM = cx
		cN = cy
		cO = cz
		cP = cA
		cQ = cB
		cR = cC
		cS = cD
		cT = cE
		goto h
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	cF = cp
	cG = cq
	cH = cr
	cI = cs
	cJ = cu
	cK = cv
	cL = cw
	cM = cx
	cN = cy
	cO = cz
	cP = cA
	cQ = cB
	cR = cC
	cS = cD
	cT = cE
	goto h
aP:
	ox = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aQ:
	gC = 0
	if gq == gC {
		cF = gm
		cG = gn
		cH = gp
		cI = gC
		cJ = gr
		cK = gs
		cL = gt
		cM = gu
		cN = gv
		cO = gw
		cP = gx
		cQ = gy
		cR = gz
		cS = gA
		cT = gB
		goto h
	}
	cp = gm
	cq = gn
	cr = gp
	cs = gC
	ct = gq
	cu = gr
	cv = gs
	cw = gt
	cx = gu
	cy = gv
	cz = gw
	cA = gx
	cB = gy
	cC = gz
	cD = gA
	cE = gB
	goto H
aR:
	gl = 0
	gm = ok
	d8 = ol
	gn = om
	gp = on
	gq = oo
	gr = op
	gs = oq
	gt = or
	gu = os
	gv = ot
	gw = ou
	gx = ov
	gy = ow
	gz = gl
	gA = gl
	gB = gl
	goto aP
i:
	al = 0
	ok = al
	ol = d4
	om = al
	on = d5
	oo = d6
	op = d7
	oq = al
	or = al
	os = al
	ot = al
	ou = al
	ov = al
	ow = al
	goto aR
aS:
	oi = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < oi {
		aK = dP
		aL = dQ
		aM = dR
		aN = dS
		aO = dU
		aP = dV
		aQ = dW
		aR = dX
		aS = dY
		aT = dZ
		aU = d0
		aV = d1
		aW = d2
		aX = d3
		goto c
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = oj
	if oj != 0 {
		aK = dP
		aL = dQ
		aM = dR
		aN = dS
		aO = dU
		aP = dV
		aQ = dW
		aR = dX
		aS = dY
		aT = dZ
		aU = d0
		aV = d1
		aW = d2
		aX = d3
		goto c
	}
	oD = dP
	oE = dQ
	oF = dR
	oG = dS
	oH = dT
	oI = dU
	oJ = dV
	oK = dW
	oL = dX
	oM = dY
	oN = dZ
	oO = d0
	oP = d1
	oQ = d2
	oR = d3
	goto aO
I:
	gk = 0
	cU = f8
	cV = gk
	cW = f9
	cX = gk
	cY = ga
	cZ = gk
	c0 = gb
	c1 = gc
	c2 = gd
	c3 = ge
	c4 = gf
	c5 = gg
	c6 = gh
	c7 = gi
	c8 = gj
	goto G
aD:
	hD = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[22])))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[23])))
	qf = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qe, ev, qf)
	a = m.M
	if bF == 0 {
		goto cL
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		r = bF
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hE + 1
	r = bF
aT:
	qj = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[24])))
	qk = m.G5
	if ew == qk {
		goto cM
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qm = m.G22
	if ql != qm {
		goto cN
	}
	tf = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	tg = *(*float64)(unsafe.Add(a, uint32(ew)+8))
	qn = m.Env.PyFloat_FromDouble(m, base.F64_mul(tf, tg))
	a = m.M
	n = qn
aU:
	ex = 0
	ey = 697
	if n != 0 {
		goto cO
	}
	d4 = r
	d5 = ey
	d6 = 0
	d7 = ex
	goto i
aV:
	hC = 0
	if hC <= eu {
		goto cP
	}
	oU = 691
	oV = hC
	goto aM
aC:
	qa = m.Env.PyObject_RichCompare(m, l1, aw, int32(4))
	a = m.M
	qb = Fn3792(m, qa)
	a = m.M
	eu = qb
	goto aV
cF:
	p8 = m.G25
	if hB != p8 {
		goto aC
	}
	if l1 == aw {
		b2 = aw
		goto aE
	}
	p9 = Fn3870(m, l1, aw)
	a = m.M
	eu = p9
	goto aV
cP:
	if eu != 0 {
		goto aD
	}
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[21])))
	b2 = qd
	goto aE
J:
	gD = fc
	gE = 697
	gF = 0
	goto F
cL:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto cQ
	}
	qg = m.G17
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_GivenExceptionMatches(m, hF, qh)
	a = m.M
	if qi == 0 {
		fc = bE
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	hG = Fn3704(m, ev)
	a = m.M
	if hG == 0 {
		fc = bE
		goto J
	}
	r = hG
	goto aT
cM:
	qp = m.G5
	qq = m.Env.PyNumber_Multiply(m, qp, l1)
	a = m.M
	n = qq
	goto aU
cN:
	qo = Fn3829(m, ew, l1, 0)
	a = m.M
	n = qo
	goto aU
cO:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qr = m.G22
	qs = m.G1
	if hH != qr {
		goto cR
	}
	th = *(*float64)(unsafe.Add(a, uint32(n)+8))
	do = th
j:
	qy = m.Env.PyFloat_FromDouble(m, base.F64_add(do, float64(-1)))
	a = m.M
	bc = qy
cS:
	if bc == 0 {
		d4 = r
		d5 = ey
		d6 = n
		d7 = ex
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hI {
		goto aW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hJ
	if hJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aW:
	qz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qA = m.G28
	if qz == qA {
		goto cT
	}
	bG = r
	hO = b + 12
	hP = -2147483647
	bd = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	q = Fn3687(m, bG, hO, hP)
	a = m.M
	if bd == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
K:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hS {
		goto aX
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hT
	if hT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aX:
	hU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hU {
		goto aY
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hV
	if hV != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aY:
	eC = 0
	if q == eC {
		fc = eC
		goto J
	}
	hW = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[22])))
	eD = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[25])))
	qC = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, qB, eD, qC)
	a = m.M
	if bH == 0 {
		goto cV
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hX {
		ax = bH
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hX + 1
	ax = bH
aZ:
	v = Fn3828(m, l1, ax)
	a = m.M
	if v != 0 {
		goto cW
	}
	s = 0
	k8 = s
	k9 = s
	la = 698
	lb = s
	lc = ax
	ld = s
	le = s
	lf = s
	lg = s
	lh = s
	li = s
	lj = s
	lk = s
	ll = s
cX:
	dP = k8
	dQ = k9
	dR = la
	dS = lb
	dT = lc
	dU = ld
	dV = le
	dW = lf
	dX = lg
	dY = lh
	dZ = li
	d0 = lj
	d1 = lk
	d2 = ll
	d3 = q
	goto aS
cR:
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[21])))
	qu = m.G25
	if hH != qu {
		goto cY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ez&1 != 0 {
		do = float64(0)
		goto j
	}
	if 15 < uint32(ez) {
		goto cZ
	}
	qv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	do = base.F64_convert_i32_s(qv * (1 - ez&2))
	goto j
cY:
	qx = m.Env.PyNumber_Subtract(m, n, qt)
	a = m.M
	bc = qx
	goto cS
cZ:
	pE = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(pE, float64(-1)) != 0 {
		do = pE
		goto j
	}
	qw = m.Env.PyErr_Occurred(m)
	a = m.M
	if qw == 0 {
		do = float64(-1)
		goto j
	}
	d4 = r
	d5 = ey
	d6 = n
	d7 = ex
	goto i
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hK {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = hK + 1
c0:
	hL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hL {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = hL + 1
c1:
	hM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hM {
		goto a0
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hN
	if hN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	bG = eA
	hO = b + 8
	hP = 2
	bd = eB
	goto cU
a1:
	L = 0
	R = c
	S = b
	T = L
	U = eC
	V = 698
	W = L
	X = L
	Y = L
	Z = L
	aa = L
	ab = L
	ac = L
	ad = L
	ae = L
	af = q
	goto a
cV:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto c2
	}
	qD = m.G17
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hY, qE)
	a = m.M
	if qF == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	hZ = Fn3704(m, eD)
	a = m.M
	if hZ == 0 {
		goto a1
	}
	ax = hZ
	goto aZ
cW:
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < h0 {
		goto a2
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = h1
	if h1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	h2 = 0
	F = Fn3798(m, l1, q, h2)
	a = m.M
	if F == 0 {
		ag = 0
		R = c
		S = b
		T = ag
		U = h2
		V = 699
		W = ag
		X = ag
		Y = ag
		Z = ag
		aa = ag
		ab = ag
		ac = ag
		ad = ag
		ae = v
		af = q
		goto a
	}
	bI = b + 12
	be = 0
	h3 = be
	j = be
	o = be
	t = be
	w = be
	am = be
c3:
	G = h3
e:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h4 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h4 + 1
c4:
	qG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qH = m.G28
	if qG == qH {
		goto c5
	}
	dt = -2147483648
	an = 0
	du = bI
	ay = c
L:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	d = Fn3687(m, ay, du, dt)
	a = m.M
	if an == h9 {
		goto M
	}
	ia = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ia {
		goto M
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ib
	if ib != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ic = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ic {
		goto a3
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = id
	if id != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	if d != 0 {
		goto c6
	}
	eG = 0
	R = c
	S = b
	T = G
	U = eG
	V = 702
	W = eG
	X = eG
	Y = j
	Z = o
	aa = t
	ab = w
	ac = am
	ad = F
	ae = v
	af = q
	goto a
a4:
	R = c
	S = b
	T = d
	U = kZ
	V = k0
	W = k1
	X = k2
	Y = k3
	Z = k4
	aa = k5
	ab = k6
	ac = k7
	ad = F
	ae = v
	af = q
	goto a
a5:
	kY = 0
	kZ = kW
	k0 = kX
	k1 = kY
	k2 = kY
	k3 = j
	k4 = o
	k5 = t
	k6 = w
	k7 = am
	goto a4
a6:
	kW = kV
	kX = 703
	goto a5
a7:
	b1 = 0
	gm = d
	d8 = x
	gn = b1
	gp = 705
	gq = b1
	gr = b1
	gs = b1
	gt = b1
	gu = j
	gv = o
	gw = t
	gx = w
	gy = am
	gz = F
	gA = v
	gB = q
	goto aP
a8:
	kZ = kN
	k0 = kO
	k1 = kP
	k2 = kQ
	k3 = kR
	k4 = kS
	k5 = kT
	k6 = kU
	k7 = H
	goto a4
N:
	fb = 0
	kN = fb
	kO = 706
	kP = fb
	kQ = fb
	kR = j
	kS = o
	kT = t
	kU = w
	goto a8
a9:
	f8 = d
	f9 = kH
	ga = kI
	gb = kJ
	gc = j
	gd = kK
	ge = kL
	gf = kM
	gg = H
	gh = F
	gi = v
	gj = q
	goto I
ba:
	kH = kD
	kI = kE
	kJ = kF
	kK = o
	kL = t
	kM = kG
	goto a9
f:
	kD = bZ
	kE = I
	kF = b0
	kG = w
	goto ba
bb:
	kN = kw
	kO = kx
	kP = ky
	kQ = kz
	kR = kA
	kS = kB
	kT = kC
	kU = y
	goto a8
O:
	fa = 0
	kw = fa
	kx = 707
	ky = fa
	kz = fa
	kA = j
	kB = o
	kC = t
	goto bb
bc:
	kw = kq
	kx = kr
	ky = ks
	kz = kt
	kA = ku
	kB = kv
	kC = J
	goto bb
bd:
	kq = kl
	kr = km
	ks = kn
	kt = ko
	ku = kp
	kv = p
	goto bc
be:
	kk = 0
	kl = ki
	km = kj
	kn = kk
	ko = kk
	kp = ai
	goto bd
g:
	ki = 0
	kj = 710
	goto be
P:
	cp = d
	cq = e1
	cr = e2
	cs = e3
	ct = e4
	cu = e5
	cv = e6
	cw = e7
	cx = e8
	cy = e9
	cz = J
	cA = y
	cB = H
	cC = F
	cD = v
	cE = q
	goto H
bf:
	e0 = 0
	e1 = e0
	e2 = 710
	e3 = 0
	e4 = bm
	e5 = kh
	e6 = e0
	e7 = e0
	e8 = ai
	e9 = p
	goto P
bg:
	k8 = d
	k9 = j7
	la = j8
	lb = j9
	lc = ka
	ld = kb
	le = kc
	lf = kd
	lg = ke
	lh = kf
	li = kg
	lj = H
	lk = F
	ll = v
	goto cX
bh:
	eZ = 0
	j7 = eZ
	j8 = 710
	j9 = j5
	ka = j6
	kb = eZ
	kc = eZ
	kd = ai
	ke = p
	kf = J
	kg = y
	goto bg
c7:
	if 1073741823 < dz {
		bZ = dy
		b0 = bP
		goto f
	}
	j4 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j4
	if j4 != 0 {
		bZ = dy
		b0 = bP
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bZ = dy
	b0 = bP
	goto f
c8:
	dD = 0
	j2 = Fn3827(m, J, l2, dD)
	a = m.M
	if j2 == dD {
		goto c9
	}
	j3 = 0
	c9 = c
	da = b
	db = d
	dc = dD
	dd = j2
	de = j3
	df = j3
	dg = ai
	dh = p
	di = J
	dj = y
	dk = H
	dl = F
	dm = v
	dn = q
	goto aw
da:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
db:
	qW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qX = m.G28
	if qW == qX {
		goto dc
	}
	dw = -2147483648
	ao = 0
	dx = bI
	az = c
Q:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	x = Fn3687(m, az, dx, dw)
	a = m.M
	if ao == iq {
		goto R
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ir {
		goto R
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = is
	if is != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	it = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < it {
		goto bi
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iu
	if iu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bi:
	if x != 0 {
		goto dd
	}
	kW = 0
	kX = 705
	goto a5
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = h5 + 1
de:
	h6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6 + 1
df:
	eE = 1
	eF = b + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		dt = eE
		an = bK
		du = eF
		ay = bJ
		goto L
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		dt = eE
		an = bK
		du = eF
		ay = bJ
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dt = eE
	an = bK
	du = eF
	ay = bJ
	goto L
c6:
	if G == 0 {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	qI = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[26])))
	qJ = m.G5
	if dv == qJ {
		goto bj
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qK = m.G22
	if ih != qK {
		goto dg
	}
	ti = *(*float64)(unsafe.Add(a, uint32(dv)+8))
	tj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_lt(ti, tj) == 0 {
		G = d
		goto e
	}
dh:
	qP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[27])))
	qQ = m.G5
	if bL == qQ {
		goto bk
	}
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qR = m.G22
	if ij != qR {
		goto di
	}
	tk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	tl = *(*float64)(unsafe.Add(a, uint32(bL)+8))
	if base.F64_lt(tk, tl) == 0 {
		G = d
		goto e
	}
dj:
	goto da
bl:
	ii = 0
	if eH < ii {
		kV = ii
		goto a6
	}
	if eH == 0 {
		G = d
		goto e
	}
	goto dh
bj:
	qN = m.Env.PyObject_RichCompare(m, dv, d, int32(0))
	a = m.M
	qO = Fn3792(m, qN)
	a = m.M
	eH = qO
	goto bl
dg:
	qL = m.G25
	if ih != qL {
		goto bj
	}
	qM = Fn3837(m, dv, d)
	a = m.M
	eH = qM
	goto bl
bm:
	ik = 0
	if eI < ik {
		kV = ik
		goto a6
	}
	if eI == 0 {
		G = d
		goto e
	}
	goto dj
bk:
	qU = m.Env.PyObject_RichCompare(m, d, bL, int32(0))
	a = m.M
	qV = Fn3792(m, qU)
	a = m.M
	eI = qV
	goto bm
di:
	qS = m.G25
	if ij != qS {
		goto bk
	}
	if d == bL {
		G = d
		goto e
	}
	qT = Fn3842(m, d, bL)
	a = m.M
	eI = qT
	goto bm
dc:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	im = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < im {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = im + 1
dk:
	in = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < in {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = in + 1
dl:
	eJ = 1
	eK = b + 8
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < io {
		dw = eJ
		ao = bN
		dx = eK
		az = bM
		goto Q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ip
	if ip != 0 {
		dw = eJ
		ao = bN
		dx = eK
		az = bM
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dw = eJ
	ao = bN
	dx = eK
	az = bM
	goto Q
dd:
	iv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qY = m.G22
	qZ = m.G1
	if iv != qY {
		goto dm
	}
	tm = *(*float64)(unsafe.Add(a, uint32(x)+8))
	dp = tm
k:
	q5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dp))
	a = m.M
	H = q5
dn:
	if H == 0 {
		goto a7
	}
	iw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iw {
		goto bn
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ix
	if ix != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bn:
	if am == 0 {
		goto T
	}
	iy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iy {
		goto T
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iz
	if iz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	iA = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[22])))
	eM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[28])))
	q7 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, q6, eM, q7)
	a = m.M
	if bO == 0 {
		goto do
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iB {
		I = bO
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = iB + 1
	I = bO
bo:
	iE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rb = m.G22
	rc = m.G1
	if iE != rb {
		goto dp
	}
	tn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dq = tn
l:
	ri = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), dq))
	a = m.M
	ap = ri
dq:
	dy = 706
	bP = 0
	if ap == bP {
		bZ = dy
		b0 = bP
		goto f
	}
	bQ = m.Env.PyNumber_TrueDivide(m, d, ap)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bQ == 0 {
		goto c7
	}
	if 1073741823 < dz {
		goto bp
	}
	iF = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iF
	if iF != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	rj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	rk = m.G28
	if rj == rk {
		goto dr
	}
	iK = -2147483647
	bf = 0
	iL = bI
	bR = I
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = Fn3687(m, bR, iL, iK)
	a = m.M
	if bf == 0 {
		goto U
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iM {
		goto U
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iN
	if iN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
U:
	iO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iO {
		goto bq
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iP
	if iP != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bq:
	iQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iQ {
		goto br
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iR
	if iR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
br:
	if bg == 0 {
		goto N
	}
	y = m.Env.PyNumber_TrueDivide(m, bg, q)
	a = m.M
	if y != 0 {
		goto dt
	}
	dA = 0
	j7 = dA
	j8 = 706
	j9 = dA
	ka = bg
	kb = dA
	kc = dA
	kd = j
	ke = o
	kf = t
	kg = w
	goto bg
dm:
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[21])))
	q1 = m.G25
	if iv != q1 {
		goto du
	}
	eL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if eL&1 == 0 {
		goto dv
	}
	dp = float64(0)
	goto k
dw:
	dp = float64(-1)
	goto k
du:
	q4 = m.Env.PyNumber_Subtract(m, q0, x)
	a = m.M
	H = q4
	goto dn
dv:
	if !(15 < uint32(eL)) {
		q2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
		dp = base.F64_convert_i32_s(q2 * (1 - eL&2))
		goto k
	}
	pF = m.Env.PyLong_AsDouble(m, x)
	a = m.M
	if base.F64_ne(pF, float64(-1)) != 0 {
		dp = pF
		goto k
	}
	q3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q3 == 0 {
		goto dw
	}
	goto a7
do:
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC == 0 {
		goto dx
	}
	q8 = m.G17
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, iC, q9)
	a = m.M
	if ra == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	iD = Fn3704(m, eM)
	a = m.M
	if iD == 0 {
		goto N
	}
	I = iD
	goto bo
dp:
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[21])))
	re = m.G25
	if iE != re {
		goto dy
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eN&1 == 0 {
		goto dz
	}
	dq = float64(0)
	goto l
dA:
	dq = float64(-1)
	goto l
dy:
	rh = m.Env.PyNumber_Subtract(m, rd, d)
	a = m.M
	ap = rh
	goto dq
dz:
	if !(15 < uint32(eN)) {
		rf = *(*int32)(unsafe.Add(a, uint32(d)+12))
		dq = base.F64_convert_i32_s(rf * (1 - eN&2))
		goto l
	}
	pG = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(pG, float64(-1)) != 0 {
		dq = pG
		goto l
	}
	rg = m.Env.PyErr_Occurred(m)
	a = m.M
	if rg == 0 {
		goto dA
	}
	bZ = 706
	b0 = 0
	goto f
dr:
	eO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < iG {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = iG + 1
dB:
	iH = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iH {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = iH + 1
dC:
	iI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iI {
		goto bs
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iJ
	if iJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	iK = 2
	bf = eP
	iL = b + 8
	bR = eO
	goto ds
dt:
	iS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iS {
		goto bt
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iT
	if iT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bt:
	if w == 0 {
		goto V
	}
	iU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iU {
		goto V
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iV
	if iV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	iW = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[22])))
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[29])))
	rm = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, rl, eQ, rm)
	a = m.M
	if bS == 0 {
		goto dD
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iX {
		ah = bS
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = iX + 1
	ah = bS
bu:
	rq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rr = m.G28
	if rq == rr {
		goto dE
	}
	bT = ah
	bh = 0
	i4 = bI
	i5 = -2147483647
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	bi = Fn3687(m, bT, i4, i5)
	a = m.M
	if bh == 0 {
		goto W
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i6 {
		goto W
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i7
	if i7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	i8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < i8 {
		goto bv
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = i9
	if i9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bv:
	if bi == 0 {
		goto O
	}
	ja = 0
	J = Fn3827(m, l1, bi, ja)
	a = m.M
	if J != 0 {
		goto dG
	}
	kD = 707
	kE = bi
	kF = ja
	kG = y
	goto ba
dD:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto dH
	}
	rn = m.G17
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	rp = m.Env.PyErr_GivenExceptionMatches(m, iY, ro)
	a = m.M
	if rp == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	iZ = Fn3704(m, eQ)
	a = m.M
	if iZ == 0 {
		goto O
	}
	ah = iZ
	goto bu
dE:
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = i0 + 1
dI:
	i1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < i1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = i1 + 1
dJ:
	i2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i2 {
		goto bw
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i3
	if i3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bw:
	bT = eR
	bh = eS
	i4 = b + 8
	i5 = 2
	goto dF
dG:
	jb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jb {
		goto bx
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jc
	if jc != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bx:
	if t == 0 {
		goto X
	}
	jd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jd {
		goto X
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = je
	if je != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	jf = 0
	bj = Fn3827(m, d, d, jf)
	a = m.M
	if bj == 0 {
		jg = 0
		kq = jf
		kr = 708
		ks = jg
		kt = jg
		ku = j
		kv = o
		goto bc
	}
	jh = 0
	p = Fn3827(m, bj, H, jh)
	a = m.M
	if p == 0 {
		dB = 0
		e1 = dB
		e2 = 708
		e3 = jh
		e4 = bj
		e5 = dB
		e6 = dB
		e7 = dB
		e8 = j
		e9 = o
		goto P
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ji {
		goto by
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jj
	if jj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
by:
	if o == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	jm = 0
	bk = Fn3827(m, F, y, jm)
	a = m.M
	if bk == 0 {
		jn = 0
		kl = jm
		km = 709
		kn = jn
		ko = jn
		kp = j
		goto bd
	}
	jo = 0
	bl = Fn3798(m, v, bk, jo)
	a = m.M
	if bl == 0 {
		kH = 709
		kI = bk
		kJ = jo
		kK = p
		kL = J
		kM = y
		goto a9
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jp {
		goto bz
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jq
	if jq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bz:
	ai = Fn3828(m, bl, J)
	a = m.M
	if ai == 0 {
		bU = 0
		e1 = bU
		e2 = 709
		e3 = bU
		e4 = bl
		e5 = bU
		e6 = bU
		e7 = bU
		e8 = j
		e9 = p
		goto P
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jr {
		goto bA
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = js
	if js != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bA:
	if j == 0 {
		goto Z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jt {
		goto Z
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ju
	if ju != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	jv = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[22])))
	eT = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[30])))
	rt = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, rs, eT, rt)
	a = m.M
	if bV == 0 {
		goto dK
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jw {
		aA = bV
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = jw + 1
	aA = bV
bB:
	jz = 0
	bm = Fn3798(m, ai, aA, jz)
	a = m.M
	if bm != 0 {
		goto dL
	}
	f8 = d
	f9 = 710
	ga = aA
	gb = jz
	gc = ai
	gd = p
	ge = J
	gf = y
	gg = H
	gh = F
	gi = v
	gj = q
	goto I
dK:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto dM
	}
	ru = m.G17
	rv = *(*int32)(unsafe.Add(a, uint32(ru)))
	rw = m.Env.PyErr_GivenExceptionMatches(m, jx, rv)
	a = m.M
	if rw == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	jy = Fn3704(m, eT)
	a = m.M
	if jy == 0 {
		goto g
	}
	aA = jy
	goto bB
dL:
	jA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jA {
		goto bC
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jB
	if jB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bC:
	rx = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[31])))
	ry = m.G5
	if eU == ry {
		goto dN
	}
	rz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rA = m.G22
	if rz != rA {
		goto dO
	}
	to = *(*float64)(unsafe.Add(a, uint32(p)+8))
	tp = *(*float64)(unsafe.Add(a, uint32(eU)+8))
	rB = m.Env.PyFloat_FromDouble(m, base.F64_mul(to, tp))
	a = m.M
	aq = rB
bD:
	if aq != 0 {
		goto dP
	}
	kh = 0
	goto bf
dN:
	rD = m.G5
	rE = m.Env.PyNumber_Multiply(m, rD, p)
	a = m.M
	aq = rE
	goto bD
dO:
	rC = Fn3829(m, eU, p, 0)
	a = m.M
	aq = rC
	goto bD
dP:
	K = Fn3828(m, bm, aq)
	a = m.M
	if K == 0 {
		kh = aq
		goto bf
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jC {
		goto bE
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jD
	if jD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bE:
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jE {
		goto bF
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	if jF != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bF:
	rF = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[18])))
	rG = m.G5
	if bW == rG {
		goto bG
	}
	jG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rH = m.G22
	if jG != rH {
		goto dQ
	}
	tq = *(*float64)(unsafe.Add(a, uint32(K)+8))
	tr = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	if base.F64_ge(tq, tr) == 0 {
		goto dR
	}
	dC = 1
aa:
	jI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jI {
		goto bH
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	if jJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	if dC != 0 {
		goto dS
	}
	jK = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[22])))
	eW = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[28])))
	rN = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, rM, eW, rN)
	a = m.M
	if bX == 0 {
		goto dT
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jL {
		aj = bX
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jL + 1
	aj = bX
bI:
	rR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rS = m.G28
	if rR == rS {
		goto dU
	}
	bY = aj
	bn = 0
	jS = bI
	jT = -2147483647
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = Fn3687(m, bY, jS, jT)
	a = m.M
	if bn == 0 {
		goto ab
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jU {
		goto ab
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jV
	if jV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	jW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jW {
		goto bJ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jX
	if jX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bJ:
	if bo == 0 {
		goto g
	}
	jY = 0
	jZ = Fn3820(m, ai, bo)
	a = m.M
	if jZ < jY {
		j5 = jY
		j6 = bo
		goto bh
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j0 {
		goto bK
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = j1
	if j1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bK:
	if jZ == 0 {
		h3 = d
		j = ai
		o = p
		t = J
		w = y
		am = H
		goto c3
	}
dS:
	goto c8
dR:
	dC = 0
	goto aa
bL:
	jH = 0
	if jH <= eV {
		dC = eV
		goto aa
	}
	j5 = jH
	j6 = K
	goto bh
dW:
	rL = Fn3821(m, K, bW)
	a = m.M
	eV = rL
	goto bL
bG:
	rJ = m.Env.PyObject_RichCompare(m, K, bW, int32(5))
	a = m.M
	rK = Fn3792(m, rJ)
	a = m.M
	eV = rK
	goto bL
dQ:
	rI = m.G25
	if jG != rI {
		goto bG
	}
	if K != bW {
		goto dW
	}
	dC = 1
	goto aa
dT:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto dX
	}
	rO = m.G17
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_GivenExceptionMatches(m, jM, rP)
	a = m.M
	if rQ == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	jN = Fn3704(m, eW)
	a = m.M
	if jN == 0 {
		goto g
	}
	aj = jN
	goto bI
dU:
	eX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jO {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jO + 1
dY:
	jP = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < jP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = jP + 1
dZ:
	jQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jQ {
		goto bM
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jR
	if jR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bM:
	bY = eX
	bn = eY
	jS = b + 8
	jT = 2
	goto dV
c9:
	ki = dD
	kj = 711
	goto be
ac:
	gD = f7
	gE = 715
	gF = 0
	goto F
bN:
	d4 = D
	d5 = 715
	d6 = 0
	d7 = C
	goto i
ad:
	E = 0
	c9 = c
	da = b
	db = E
	dc = E
	dd = oc
	de = E
	df = E
	dg = E
	dh = E
	di = E
	dj = E
	dk = E
	dl = E
	dm = E
	dn = 0
	goto aw
ae:
	f6 = 0
	dP = fU
	dQ = fV
	dR = fW
	dS = fX
	dT = fY
	dU = fZ
	dV = f0
	dW = f1
	dX = f2
	dY = f3
	dZ = f4
	d0 = f5
	d1 = f6
	d2 = f6
	d3 = f6
	goto aS
aF:
	nG = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[22])))
	fO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[28])))
	sT = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, sS, fO, sT)
	a = m.M
	if cl == 0 {
		goto d0
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nH {
		C = cl
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nH + 1
	C = cl
bO:
	nK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nK {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nK + 1
d1:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sY = m.G28
	if sX == sY {
		goto d2
	}
	aJ = c
	dN = -2147483648
	dO = b + 12
	av = 0
af:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	D = Fn3687(m, aJ, dO, dN)
	a = m.M
	if av == nP {
		goto ag
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nQ {
		goto ag
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nR
	if nR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	nS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < nS {
		goto bP
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = nT
	if nT != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bP:
	if D != 0 {
		goto d3
	}
	od = 715
	oe = C
	of = 0
d4:
	ak = 0
	f8 = ak
	f9 = od
	ga = oe
	gb = ak
	gc = ak
	gd = ak
	ge = ak
	gf = ak
	gg = ak
	gh = ak
	gi = ak
	gj = of
	goto I
bQ:
	lo = 0
	lp = Fn3792(m, ln)
	a = m.M
	if lo <= lp {
		lq = lp
		goto cH
	}
	oU = 713
	oV = lo
	goto aM
d5:
	rZ = m.Env.PyObject_RichCompare(m, l1, b2, int32(2))
	a = m.M
	ln = rZ
	goto bQ
d6:
	rW = m.G22
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+100))
	rY = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, b2, l1, 2)
	a = m.M
	ln = rY
	goto bQ
cG:
	rU = m.G25
	if lm != rU {
		goto d5
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fd&1 != 0 {
		hn = float64(0)
		goto aG
	}
	if 15 < uint32(fd) {
		goto d6
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hn = base.F64_convert_i32_s(rV * (1 - fd&2))
	goto aG
bR:
	fC = A
	fD = 722
	fE = N
	fF = k
	fG = lB
	goto aJ
bS:
	fB = 0
	d9 = nv
	ea = b
	eb = c
	ec = nw
	ed = nx
	ee = ny
	ef = nz
	eg = k
	eh = nA
	ei = nB
	ej = nC
	ek = nD
	el = nE
	em = fB
	en = fB
	eo = fB
	goto aN
bT:
	fA = 0
	nv = z
	nw = nq
	nx = nr
	ny = ns
	nz = nt
	nA = nu
	nB = fA
	nC = l
	nD = fA
	nE = fA
	goto bS
bU:
	nq = A
	nr = 722
	ns = aE
	nt = N
	nu = 0
	goto bT
bV:
	fz = 0
	fU = z
	fV = nk
	fW = nl
	fX = nm
	fY = nn
	fZ = no
	f0 = k
	f1 = np
	f2 = fz
	f3 = l
	f4 = fz
	f5 = fz
	goto ae
ah:
	fC = fw
	fD = fx
	fE = g
	fF = k
	fG = fy
	goto aJ
ai:
	fw = e
	fx = 727
	fy = fv
	goto ah
bW:
	nj = 0
	gG = O
	gH = e
	gI = ng
	gJ = g
	gK = k
	gL = nh
	gM = ni
	gN = h
	gO = nj
	gP = nj
	goto aL
m:
	ng = dL
	nh = dM
	ni = 0
	goto bW
bX:
	ck = 0
	ok = O
	ol = nd
	om = e
	on = ne
	oo = ck
	op = nf
	oq = g
	or = k
	os = ck
	ot = ck
	ou = h
	ov = ck
	ow = ck
	goto aR
bY:
	dL = 732
	dM = fp
	goto m
d7:
	dK = 0
	nc = Fn3827(m, h, l2, dK)
	a = m.M
	if nc == dK {
		goto d8
	}
	bx = 0
	g8 = c
	g9 = b
	ha = O
	hb = e
	hc = nc
	hd = g
	he = k
	hf = dK
	hg = bx
	hh = h
	hi = bx
	hj = bx
	hk = bx
	hl = bx
	hm = bx
	goto cz
cJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ls {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ls + 1
d9:
	lt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lt {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = lt + 1
ea:
	fe = 1
	ff = b + 8
	lu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lu {
		aC = b4
		ar = b5
		dF = fe
		dG = ff
		goto D
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lv
	if lv != 0 {
		aC = b4
		ar = b5
		dF = fe
		dG = ff
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = b4
	ar = b5
	dF = fe
	dG = ff
	goto D
cK:
	if aB == 0 {
		goto aj
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lC {
		goto aj
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lD
	if lD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	lE = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[22])))
	fg = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[32])))
	r3 = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, r2, fg, r3)
	a = m.M
	if b6 == 0 {
		goto eb
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lF {
		aD = b6
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = lF + 1
	aD = b6
bZ:
	lI = 0
	aE = Fn3798(m, aD, l1, lI)
	a = m.M
	if aE != 0 {
		goto ec
	}
	lP = 0
	lQ = aD
ed:
	nk = A
	nl = 722
	nm = lP
	nn = lQ
	no = N
	np = lI
	goto bV
eb:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto ee
	}
	r4 = m.G17
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, lG, r5)
	a = m.M
	if r6 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	lH = Fn3704(m, fg)
	a = m.M
	if lH == 0 {
		goto bR
	}
	aD = lH
	goto bZ
ef:
	lR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lR {
		goto b0
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lS
	if lS != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b0:
	lT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lT {
		goto b1
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lU
	if lU != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b1:
	if N == 0 {
		goto ak
	}
	lV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lV {
		goto ak
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lW
	if lW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	b8 = 0
	e = Fn3827(m, g, k, b8)
	a = m.M
	if e != 0 {
		goto eg
	}
	fw = A
	fx = 723
	fy = b8
	goto ah
ec:
	lJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lJ {
		goto b2
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lK
	if lK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	lL = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[22])))
	fh = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[32])))
	r8 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, r7, fh, r8)
	a = m.M
	if b7 == 0 {
		goto eh
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lM {
		aF = b7
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = lM + 1
	aF = b7
b3:
	g = m.Env.PyNumber_TrueDivide(m, aE, aF)
	a = m.M
	if g != 0 {
		goto ef
	}
	lP = aE
	lQ = aF
	goto ed
eh:
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN == 0 {
		goto ei
	}
	r9 = m.G17
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, lN, sa)
	a = m.M
	if sb == 0 {
		goto bU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	lO = Fn3704(m, fh)
	a = m.M
	if lO == 0 {
		goto bU
	}
	aF = lO
	goto b3
eg:
	if A == 0 {
		goto al
	}
	lX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lX {
		goto al
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lY
	if lY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	sc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[21])))
	sd = m.G5
	if aG == sd {
		goto b4
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	se = m.G22
	if lZ != se {
		goto ej
	}
	tt = *(*float64)(unsafe.Add(a, uint32(e)+8))
	tu = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	if base.F64_le(tt, tu) != 0 {
		fj = aG
		goto am
	}
ek:
	l8 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[22])))
	fk = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[28])))
	sn = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, sm, fk, sn)
	a = m.M
	if ca == 0 {
		goto el
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < l9 {
		B = ca
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = l9 + 1
	B = ca
b5:
	bq = Fn3828(m, g, e)
	a = m.M
	if bq != 0 {
		goto em
	}
	nq = e
	nr = 727
	ns = B
	nt = g
	nu = 0
	goto bT
b:
	mw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mw {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mw + 1
en:
	st = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = m.G28
	if st == su {
		goto eo
	}
	dH = -2147483648
	au = 0
	dI = dE
	aH = c
an:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	O = Fn3687(m, aH, dI, dH)
	a = m.M
	if au == mB {
		goto ao
	}
	mC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mC {
		goto ao
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mD
	if mD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	mE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mE {
		goto b6
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mF
	if mF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b6:
	fp = 0
	if O != 0 {
		goto ep
	}
	fH = e
	fI = 728
	fJ = g
	fK = k
	fL = fp
	fM = 0
	fN = h
	goto aK
b7:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = mv
	goto b
am:
	bp = Fn3887(m, fj, l1, float64(1))
	a = m.M
	if bp != 0 {
		goto eq
	}
	fw = e
	fx = 725
	fy = b8
	goto ah
b8:
	l3 = 0
	if l3 <= fi {
		goto er
	}
	fH = e
	fI = 724
	fJ = g
	fK = k
	fL = 0
	fM = l3
	fN = l
	goto aK
b4:
	sh = m.Env.PyObject_RichCompare(m, e, aG, int32(1))
	a = m.M
	si = Fn3792(m, sh)
	a = m.M
	fi = si
	goto b8
ej:
	sf = m.G25
	if lZ != sf {
		goto b4
	}
	if e == aG {
		fj = aG
		goto am
	}
	sg = Fn3858(m, e, aG)
	a = m.M
	fi = sg
	goto b8
er:
	if fi == 0 {
		goto ek
	}
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[21])))
	fj = sk
	goto am
eq:
	sl = m.G5
	b9 = m.Env.PyNumber_Power(m, e, bp, sl)
	a = m.M
	if b9 == 0 {
		as = 0
		cU = z
		cV = e
		cW = 725
		cX = as
		cY = bp
		cZ = g
		c0 = k
		c1 = as
		c2 = as
		c3 = l
		c4 = as
		c5 = as
		c6 = as
		c7 = as
		c8 = as
		goto G
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < l4 {
		goto b9
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = l5
	if l5 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b9:
	if l == 0 {
		h = b9
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < l6 {
		h = b9
		goto b
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = l7
	if l7 == 0 {
		mv = b9
		goto b7
	}
	h = b9
	goto b
el:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto es
	}
	so = m.G17
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	sq = m.Env.PyErr_GivenExceptionMatches(m, ma, sp)
	a = m.M
	if sq == 0 {
		fv = b8
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	mb = Fn3704(m, fk)
	a = m.M
	if mb == 0 {
		fv = b8
		goto ai
	}
	B = mb
	goto b5
em:
	cb = m.Env.PyNumber_TrueDivide(m, bq, l1)
	a = m.M
	if cb == 0 {
		at = 0
		cp = z
		cq = e
		cr = 727
		cs = B
		ct = bq
		cu = at
		cv = g
		cw = k
		cx = at
		cy = at
		cz = l
		cA = at
		cB = at
		cC = at
		cD = at
		cE = at
		goto H
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mc {
		goto ca
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = md
	if md != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ca:
	sr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ss = m.G28
	if sr == ss {
		goto et
	}
	br = 0
	cc = B
	mi = -2147483647
	mj = dE
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	bs = Fn3687(m, cc, mj, mi)
	a = m.M
	if br == 0 {
		goto ap
	}
	mk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mk {
		goto ap
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ml
	if ml != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ap:
	mm = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mm {
		goto cb
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mn
	if mn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cb:
	mo = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < mo {
		goto cc
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = mp
	if mp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cc:
	if bs != 0 {
		goto ev
	}
	fv = 0
	goto ai
et:
	fl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	me = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < me {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = me + 1
ew:
	mf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mf {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = mf + 1
ex:
	mg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mg {
		goto cd
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mh
	if mh != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cd:
	br = fm
	cc = fl
	mi = 2
	mj = b + 8
	goto eu
ev:
	cd = m.Env.PyNumber_Negative(m, bs)
	a = m.M
	if cd == 0 {
		mq = 0
		nk = e
		nl = 727
		nm = mq
		nn = bs
		no = g
		np = mq
		goto bV
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mr {
		goto ce
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ms
	if ms != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ce:
	if l == 0 {
		h = cd
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mt {
		h = cd
		goto b
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mu
	if mu != 0 {
		h = cd
		goto b
	}
	mv = cd
	goto b7
eo:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mx {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mx + 1
ey:
	my = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < my {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = my + 1
ez:
	fn = 1
	fo = b + 8
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		dH = fn
		au = cf
		dI = fo
		aH = ce
		goto an
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mA
	if mA != 0 {
		dH = fn
		au = cf
		dI = fo
		aH = ce
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dH = fn
	au = cf
	dI = fo
	aH = ce
	goto an
ep:
	if z == 0 {
		goto aq
	}
	mG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mG {
		goto aq
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mH
	if mH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	sv = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[21])))
	sw = m.G5
	if bt == sw {
		goto cf
	}
	mI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sx = m.G22
	if mI != sx {
		goto eA
	}
	tv = *(*float64)(unsafe.Add(a, uint32(e)+8))
	tw = *(*float64)(unsafe.Add(a, uint32(bt)+8))
	if base.F64_gt(tv, tw) != 0 {
		mK = bt
		goto cg
	}
ch:
	mS = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[22])))
	fs = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[29])))
	sM = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sL, fs, sM)
	a = m.M
	if cg == 0 {
		goto eB
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mT {
		P = cg
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = mT + 1
	P = cg
ci:
	ch = m.Env.PyNumber_Negative(m, h)
	a = m.M
	if ch != 0 {
		goto eC
	}
	ci = 0
	fU = O
	fV = e
	fW = 732
	fX = ci
	fY = P
	fZ = g
	f0 = k
	f1 = ci
	f2 = ci
	f3 = h
	f4 = ci
	f5 = ci
	goto ae
cj:
	goto d7
cg:
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sE = m.G22
	if mL != sE {
		goto eD
	}
	tx = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	dr = tx
n:
	sJ = m.Env.PyFloat_FromDouble(m, base.F64_add(dr, float64(-1)))
	a = m.M
	aI = sJ
eE:
	if aI == 0 {
		goto ck
	}
	sK = m.G5
	bu = m.Env.PyNumber_Power(m, h, aI, sK)
	a = m.M
	if bu != 0 {
		goto eF
	}
	dJ = 0
	nv = O
	nw = e
	nx = 730
	ny = aI
	nz = g
	nA = dJ
	nB = dJ
	nC = h
	nD = dJ
	nE = dJ
	goto bS
cl:
	mJ = 0
	if mJ <= fq {
		goto eG
	}
	ng = 729
	nh = 0
	ni = mJ
	goto bW
cf:
	sA = m.Env.PyObject_RichCompare(m, e, bt, int32(4))
	a = m.M
	sB = Fn3792(m, sA)
	a = m.M
	fq = sB
	goto cl
eA:
	sy = m.G25
	if mI != sy {
		goto cf
	}
	if e == bt {
		goto ch
	}
	sz = Fn3870(m, e, bt)
	a = m.M
	fq = sz
	goto cl
eG:
	if fq == 0 {
		goto ch
	}
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[21])))
	mK = sD
	goto cg
ck:
	dL = 730
	dM = fp
	goto m
eD:
	sF = m.G25
	if mL != sF {
		goto eH
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fr&1 == 0 {
		goto eI
	}
	dr = float64(0)
	goto n
eJ:
	dr = float64(-1)
	goto n
eH:
	sI = m.Env.PyNumber_Subtract(m, l1, mK)
	a = m.M
	aI = sI
	goto eE
eI:
	if !(15 < uint32(fr)) {
		sG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		dr = base.F64_convert_i32_s(sG * (1 - fr&2))
		goto n
	}
	pH = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(pH, float64(-1)) != 0 {
		dr = pH
		goto n
	}
	sH = m.Env.PyErr_Occurred(m)
	a = m.M
	if sH == 0 {
		goto eJ
	}
	goto ck
eF:
	mM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mM {
		goto cm
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mN
	if mN != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cm:
	mO = 0
	mP = Fn3877(m, O, bu)
	a = m.M
	if !(mO <= mP) {
		nd = bu
		ne = 730
		nf = mO
		goto bX
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mQ {
		goto cn
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mR
	if mR != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cn:
	if mP == 0 {
		z = O
		A = e
		N = g
		aB = k
		l = h
		goto aH
	}
	goto cj
eB:
	mU = m.Env.PyErr_Occurred(m)
	a = m.M
	if mU == 0 {
		goto eK
	}
	sN = m.G17
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, mU, sO)
	a = m.M
	if sP == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	mV = Fn3704(m, fs)
	a = m.M
	if mV == 0 {
		goto bY
	}
	P = mV
	goto ci
eC:
	sQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	sR = m.G28
	if sQ == sR {
		goto eL
	}
	m0 = -2147483647
	bv = 0
	cj = P
	m1 = dE
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = Fn3687(m, cj, m1, m0)
	a = m.M
	if bv == 0 {
		goto ar
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < m2 {
		goto ar
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = m3
	if m3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	m4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < m4 {
		goto co
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = m5
	if m5 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
co:
	m6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m6 {
		goto cp
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = m7
	if m7 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cp:
	if bw != 0 {
		goto eN
	}
	dL = 732
	dM = 0
	goto m
eL:
	ft = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	mW = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mW {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mW + 1
eO:
	mX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mX {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mX + 1
eP:
	mY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mY {
		goto cq
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mZ
	if mZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cq:
	m0 = 2
	bv = fu
	cj = ft
	m1 = b + 8
	goto eM
eN:
	m8 = 0
	m9 = Fn3877(m, O, bw)
	a = m.M
	if !(m8 <= m9) {
		nd = bw
		ne = 732
		nf = m8
		goto bX
	}
	na = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < na {
		goto cr
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nb
	if nb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cr:
	if m9 == 0 {
		z = O
		A = e
		N = g
		aB = k
		l = h
		goto aH
	}
	goto cj
d8:
	dL = 734
	dM = dK
	goto m
d0:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI == 0 {
		goto eQ
	}
	sU = m.G17
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = m.Env.PyErr_GivenExceptionMatches(m, nI, sV)
	a = m.M
	if sW == 0 {
		f7 = bE
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	nJ = Fn3704(m, fO)
	a = m.M
	if nJ == 0 {
		f7 = bE
		goto ac
	}
	C = nJ
	goto bO
d2:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nL {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = nL + 1
eR:
	nM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nM {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = nM + 1
eS:
	fP = 1
	fQ = b + 8
	nN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nN {
		aJ = cm
		dN = fP
		dO = fQ
		av = cn
		goto af
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nO
	if nO != 0 {
		aJ = cm
		dN = fP
		dO = fQ
		av = cn
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = cm
	dN = fP
	dO = fQ
	av = cn
	goto af
eT:
	og = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < og {
		goto ad
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = oh
	if oh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto ad
d3:
	nU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	sZ = m.G22
	s0 = m.G1
	if nU != sZ {
		goto eU
	}
	ty = *(*float64)(unsafe.Add(a, uint32(D)+8))
	ds = ty
o:
	s6 = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), ds))
	a = m.M
	by = s6
eV:
	if by == 0 {
		goto bN
	}
	nV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nV {
		goto cs
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nW
	if nW != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cs:
	s7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	s8 = m.G28
	if s7 == s8 {
		goto eW
	}
	n1 = -2147483647
	bz = 0
	n2 = b + 12
	co = C
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	bA = Fn3687(m, co, n2, n1)
	a = m.M
	if bz == 0 {
		goto as
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < n3 {
		goto as
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = n4
	if n4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	n5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < n5 {
		goto ct
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = n6
	if n6 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ct:
	n7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < n7 {
		goto cu
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = n8
	if n8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cu:
	if bA != 0 {
		goto eY
	}
	f7 = 0
	goto ac
eU:
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[21])))
	s2 = m.G25
	if nU != s2 {
		goto eZ
	}
	fR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fR&1 != 0 {
		ds = float64(0)
		goto o
	}
	if 15 < uint32(fR) {
		goto e0
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ds = base.F64_convert_i32_s(s3 * (1 - fR&2))
	goto o
eZ:
	s5 = m.Env.PyNumber_Subtract(m, s1, D)
	a = m.M
	by = s5
	goto eV
e0:
	pI = m.Env.PyLong_AsDouble(m, D)
	a = m.M
	if base.F64_ne(pI, float64(-1)) != 0 {
		ds = pI
		goto o
	}
	s4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s4 == 0 {
		ds = float64(-1)
		goto o
	}
	goto bN
eW:
	fS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	nX = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nX {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = nX + 1
e1:
	nY = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nY {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = nY + 1
e2:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nZ {
		goto cv
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = n0
	if n0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cv:
	n1 = 2
	bz = fT
	n2 = b + 8
	co = fS
	goto eX
eY:
	bB = m.Env.PyNumber_Negative(m, bA)
	a = m.M
	if bB == 0 {
		Q = 0
		fU = Q
		fV = Q
		fW = 715
		fX = Q
		fY = bA
		fZ = Q
		f0 = Q
		f1 = Q
		f2 = Q
		f3 = Q
		f4 = Q
		f5 = Q
		goto ae
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n9 {
		goto cw
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oa
	if oa != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cw:
	ob = 0
	oc = Fn3827(m, bB, l2, ob)
	a = m.M
	if oc != 0 {
		goto eT
	}
	od = 715
	oe = bB
	of = ob
	goto d4
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66500)
	a = m.M
	return 0
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var oW, b, gF, oX, oY, oZ, o0, o1, o2, o3, gG, gH, o4, W, o5, o6 int32
	var o7, o8, o9, pa, gI, gJ, gK, pb, pc, gL, pd, pe, gM, pf, fa, pg int32
	var cY, gN, gO, ph, pi, pj, gP, ay, pk, pl, fb, fc, gQ, gR, gS, gT int32
	var gU, cZ, bO, gV, pm, pn, gW, aV, gX, gY, gZ, g0, po, g1, pp, g2 int32
	var pq, pr, ap, N, g3, g4, a2, X, ps, g5, pt, g6, fd, fe, pu, pv int32
	var g7, pw, px, py, pz, g8, aW, g9, ha, hb, hc, pA, hd, pB, he, pC int32
	var pD, aj, Q, hf, hg, hh, ff, pE, pF, d7, hi, fg, hj, hk, hl, hm int32
	var Y, hn, n, d8, d9, S, ho, pG, pH, hp, pI, pJ, hq, pK, pL, pM int32
	var pN, pO, hr, pP, pQ, pR, hs, pS, ht, pT, pU, az, fh, pV, hu, pW int32
	var hv, fi, pX, pY, hw, fj, hx, pZ, p0, p1, p2, hy, hz, c, hA, hB int32
	var p3, hC, p4, hD, p5, p6, ak, al, p7, hE, p8, hF, p9, qa, fk, hG int32
	var hH, qb, hI, hJ, hK, hL, T, e, hM, hN, hO, qc, qd, hP, qe, qf int32
	var qg, aA, aq, qh, hQ, qi, hR, qj, qk, ab, hS, hT, hU, ql, hV, qm int32
	var hW, qn, qo, hX, hY, hZ, qp, fl, h0, aX, h1, h2, qq, h3, qr, h4 int32
	var qs, qt, ac, h5, h6, qu, h7, qv, h8, qw, qx, h9, ia, ib, qy, fm int32
	var ic, aY, id, ie, qz, ig, qA, ih, qB, qC, ad, ii, ij, qD, ik, qE int32
	var il, qF, qG, im, in, io, qH, fn, ip, d, iq, ir, qI, is, qJ, it int32
	var qK, qL, ar, iu, aB, qM, iv, qN, iw, fo, qO, qP, fp, ix, qQ, qR int32
	var qS, qT, iy, iz, f, iA, iB, qU, iC, qV, iD, qW, qX, iE, qY, qZ int32
	var q0, Z, q1, a3, iF, q2, q3, iG, iH, iI, q4, ea, am, q5, iJ, q6 int32
	var fq, q7, fr, eb, ec, ed, iK, u, ee, c0, iL, ae, a4, af, q8, q9 int32
	var iM, ra, fs, iN, ft, iO, iP, fu, fv, iQ, iR, rb, rc, rd, re, iS int32
	var rf, iT, rg, rh, O, iU, iV, ri, rj, iW, iX, ef, iY, rk, iZ, fw int32
	var i0, i1, c1, rl, rm, rn, ro, rp, fx, i2, rq, i3, i4, rr, rs, rt int32
	var ru, eg, i5, fy, i6, i7, i8, fz, c2, c3, i9, ja, fA, rv, ag, jb int32
	var jc, rw, fB, a5, c4, jd, rx, ry, rz, bP, je, jf, jg, jh, ji, P int32
	var U, jj, jk, jl, jm, rA, a6, rB, rC, fC, rD, rE, rF, fD, fE, rG int32
	var rH, rI, jn, rJ, rK, aC, rL, rM, rN, rO, rP, fF, jo, jp, jq, rQ int32
	var jr, js, eh, jt, ju, rR, rS, jv, jw, jx, jy, rT, bQ, rU, jz, rV int32
	var jA, rW, jB, jC, j, k, i, jD, rX, fG, rY, c5, jE, jF, rZ, r0 int32
	var r1, jG, aD, r2, r3, c6, c7, jH, jI, fH, fI, jJ, jK, a7, aZ, ei int32
	var ej, jL, g, jM, jN, jO, jP, c8, r4, r5, jQ, r6, jR, r7, r8, an int32
	var r9, sa, sb, sc, jS, jT, jU, jV, jW, sd, jX, se, jY, sf, sg, fJ int32
	var jZ, fK, sh, j0, si, sj, j1, j2, ek, j3, sk, j4, el, j5, j6, c9 int32
	var sl, sm, sn, so, fL, j7, j8, j9, sp, sq, sr, em, ka, en, kb, ah int32
	var ss, fM, bR, fN, kc, st, su, bS, kd, ke, o, l, fO, kf, sv, sw int32
	var kg, kh, ki, sx, fP, sy, as, sz, sA, sB, sC, kj, kk, eo, kl, km int32
	var kn, fQ, ko, kp, kq, kr, fR, sD, ks, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, ep, aE, kt, sP, sQ, sR, ku, kv, eq, da, kw, kx int32
	var ky, kz, p, at, kA, kB, sS, sT, sU, kC, kD, sV, sW, sX, kE, kF int32
	var sY, sZ, s0, fS, kG, s1, s2, s3, au, kH, kI, fT, kJ, kK, kL, fU int32
	var s4, kM, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, er, av, fV int32
	var tg, kN, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, es, aF, ts int32
	var tt, kO, tu, tv, kP, kQ, kR, kS, kT, et, kU, kV, kW, kX, q, r int32
	var s, R, t, kY, kZ, tw, tx, h, k0, k1, ty, k2, tz, fW, tA, db int32
	var k3, k4, tB, tC, tD, k5, k6, k7, tE, tF, aw, k8, k9, tG, tH, tI int32
	var tJ, tK, la, lb, tL, lc, ld, le, lf, lg, lh, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, bT, tV, tW, tX, li, lj, lk, ll, lm, v, tY, tZ int32
	var t0, t1, ln, t2, lo, fX, t3, lp, t4, t5, t6, t7, t8, t9, ua, ub int32
	var uc, ud, ue, eu, uf, lq, ax, fY, ug, lr, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, ev, us, aG, ut, uu, ls, lt, uv, uw, ux, lu int32
	var lv, lw, lx, ew, ly, lz, lA, lB, lC, a8, lD, uy, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, aH, uz, uA, fZ, f0, lM, lN, lO, lP, a9, lQ, bU int32
	var lR, lS, uB, ba, lT, a0, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7 int32
	var l8, uC, uD, ex, l9, ma, mb, mc, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, ao, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, uE, md, uF, me, uG, uH, mf, mg, mh, mi, mj, dc int32
	var mk, ml, mm, mn, mo, mp, uI, mq, mr, uJ, uK, uL, gf, gg, gh, dd int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, de, bV, bW int32
	var gi, bX, bY, bZ, b0, b1, ms, df, mt, mu, mv, uM, uN, mw, mx, uO int32
	var uP, uQ, uR, my, b2, eL, eM, eN, mz, mA, mB, mC, mD, mE, mF, eO int32
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, gj, gk, gl, gm, gn int32
	var dg, dh, di, aa, gp, eP, eQ, eR, uS, uT, uU, mR, mS, mT, V, gq int32
	var gr, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int32
	var dj, b3, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, of, og, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, oh, oi, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, gE, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, oj, ok, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ol, om, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a1, on, oo, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var op, oq, bM, bN, ai, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, L, or, e9, os, ot, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int32
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, oV int32
	_, _, _, _, _, _, _ = ro, rt, so, sr, tQ, uL, uQ
	oW = m.G0
	b = oW - 160
	m.G0 = b
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
bS:
	oX = m.G5
	if l2 == oX {
		goto bT
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[33])))
	if oZ == 0 {
		goto A
	}
	o0 = m.G23
	if l1 == o0 {
		goto ai
	}
	o1 = m.G24
	if l1 == o1 {
		goto ai
	}
	o2 = m.G5
	if l1 != o2 {
		goto bU
	}
ai:
	o3 = m.G23
	ho = base.B2i32(l1 == o3)
bV:
	if ho == 0 {
		goto bW
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[34])))
	hp = 0
	pI = m.G44
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	Fn5824(m, pJ, pH, hp)
	a = m.M
	hq = hp
bX:
	bM = hq
	bN = 35
c:
	ai = 0
	w = l1
	x = b
	y = bM
	z = ai
	A = ai
	B = ai
	C = ai
	D = ai
	E = ai
	F = ai
	G = ai
	H = ai
	I = ai
	J = ai
	K = ai
	L = bN
a:
	or = m.G1
	Fn5790(m, or+78311, L, or+1713)
	a = m.M
	e9 = w
	os = x
	ot = 0
	dU = y
	dV = z
	dW = A
	dX = B
	dY = C
	dZ = D
	d0 = E
	d1 = F
	d2 = G
	d3 = H
	d4 = I
	d5 = J
	d6 = K
bY:
	if d6 == 0 {
		goto B
	}
	ou = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ou {
		goto B
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ov
	if ov != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
B:
	if d5 == 0 {
		goto C
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ow {
		goto C
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ox
	if ox != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
C:
	if d4 == 0 {
		goto D
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < oy {
		goto D
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = oz
	if oz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d3 == 0 {
		goto E
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < oA {
		goto E
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = oB
	if oB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
E:
	if d2 == 0 {
		goto F
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oC {
		goto F
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oD
	if oD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
F:
	if d1 == 0 {
		goto G
	}
	oE = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oE {
		goto G
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oF
	if oF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
G:
	if d0 == 0 {
		goto H
	}
	oG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oG {
		goto H
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oH
	if oH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
H:
	if dZ == 0 {
		goto I
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oI {
		goto I
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oJ
	if oJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
I:
	if dY == 0 {
		goto J
	}
	oK = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oK {
		goto J
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oL
	if oL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
J:
	if dX == 0 {
		goto K
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oM {
		goto K
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oN
	if oN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
K:
	if dW == 0 {
		goto L
	}
	oO = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oO {
		goto L
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oP
	if oP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
L:
	if dV == 0 {
		goto M
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < oQ {
		goto M
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = oR
	if oR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
M:
	if dU == 0 {
		goto N
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oS {
		goto N
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = oT
	if oT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
N:
	oU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < oU {
		goto aj
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = oV
	if oV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
aj:
	m.G0 = os + 160
	return ot
ak:
	op = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < op {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = oq
	if oq != 0 {
		w = eS
		x = eT
		y = eV
		z = eW
		A = eX
		B = eY
		C = eZ
		D = e0
		E = e1
		F = e2
		G = e3
		H = e4
		I = e5
		J = e6
		K = e7
		L = e8
		goto a
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	w = eS
	x = eT
	y = eV
	z = eW
	A = eX
	B = eY
	C = eZ
	D = e0
	E = e1
	F = e2
	G = e3
	H = e4
	I = e5
	J = e6
	K = e7
	L = e8
	goto a
h:
	if a1 == 0 {
		goto O
	}
	on = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < on {
		goto O
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = oo
	if oo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	if cJ == 0 {
		w = cH
		x = cI
		y = cK
		z = cL
		A = cM
		B = cN
		C = cO
		D = cP
		E = cQ
		F = cR
		G = cS
		H = cT
		I = cU
		J = cV
		K = cW
		L = cX
		goto a
	}
	eS = cH
	eT = cI
	eU = cJ
	eV = cK
	eW = cL
	eX = cM
	eY = cN
	eZ = cO
	e0 = cP
	e1 = cQ
	e2 = cR
	e3 = cS
	e4 = cT
	e5 = cU
	e6 = cV
	e7 = cW
	e8 = cX
	goto ak
o:
	ol = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ol {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = om
	if om != 0 {
		cH = co
		cI = cp
		cJ = cq
		cK = cr
		cL = cs
		cM = ct
		cN = cu
		cO = cv
		cP = cw
		cQ = cx
		cR = cy
		cS = cz
		cT = cA
		cU = cB
		cV = cC
		cW = cD
		cX = cE
		a1 = cG
		goto h
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	cH = co
	cI = cp
	cJ = cq
	cK = cr
	cL = cs
	cM = ct
	cN = cu
	cO = cv
	cP = cw
	cQ = cx
	cR = cy
	cS = cz
	cT = cA
	cU = cB
	cV = cC
	cW = cD
	cX = cE
	a1 = cG
	goto h
d:
	if bK == 0 {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bH
		cW = bI
		cX = bJ
		a1 = bL
		goto h
	}
	co = bt
	cp = bu
	cq = bv
	cr = bw
	cs = bx
	ct = by
	cu = bz
	cv = bA
	cw = bB
	cx = bC
	cy = bD
	cz = bE
	cA = bF
	cB = bG
	cC = bH
	cD = bI
	cE = bJ
	cF = bK
	cG = bL
	goto o
p:
	oj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oj {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ok
	if ok != 0 {
		bt = b4
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		bB = cd
		bC = ce
		bD = cf
		bE = cg
		bF = ch
		bG = ci
		bH = cj
		bI = ck
		bJ = cl
		bK = cm
		bL = cn
		goto d
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bt = b4
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	bB = cd
	bC = ce
	bD = cf
	bE = cg
	bF = ch
	bG = ci
	bH = cj
	bI = ck
	bJ = cl
	bK = cm
	bL = cn
	goto d
q:
	gE = 0
	if dC == gE {
		bt = dB
		bu = dD
		bv = gE
		bw = dE
		bx = dF
		by = dG
		bz = dH
		bA = dI
		bB = dJ
		bC = dK
		bD = dL
		bE = dM
		bF = dN
		bG = dO
		bH = dP
		bI = dQ
		bJ = dR
		bK = dS
		bL = dT
		goto d
	}
	b4 = dB
	b5 = dC
	b6 = dD
	b7 = gE
	b8 = dE
	b9 = dF
	ca = dG
	cb = dH
	cc = dI
	cd = dJ
	ce = dK
	cf = dL
	cg = dM
	ch = dN
	ci = dO
	cj = dP
	ck = dQ
	cl = dR
	cm = dS
	cn = dT
	goto p
i:
	oh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oh {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = oi
	if oi != 0 {
		dB = l1
		dC = bb
		dD = b
		dE = bd
		dF = be
		dG = bf
		dH = bg
		dI = bh
		dJ = bi
		dK = bj
		dL = bk
		dM = bl
		dN = bm
		dO = bn
		dP = bo
		dQ = bp
		dR = bq
		dS = br
		dT = bs
		goto q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	dB = l1
	dC = bb
	dD = b
	dE = bd
	dF = be
	dG = bf
	dH = bg
	dI = bh
	dJ = bi
	dK = bj
	dL = bk
	dM = bl
	dN = bm
	dO = bn
	dP = bo
	dQ = bp
	dR = bq
	dS = br
	dT = bs
	goto q
r:
	of = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < of {
		goto al
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = og
	if og != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
al:
	if dk == 0 {
		dB = l1
		dC = dj
		dD = b
		dE = dl
		dF = dm
		dG = dn
		dH = do
		dI = dp
		dJ = dq
		dK = dr
		dL = ds
		dM = dt
		dN = du
		dO = dv
		dP = dw
		dQ = dx
		dR = dy
		dS = dz
		dT = dA
		goto q
	}
	bb = dj
	bc = dk
	bd = dl
	be = dm
	bf = dn
	bg = do
	bh = dp
	bi = dq
	bj = dr
	bk = ds
	bl = dt
	bm = du
	bn = dv
	bo = dw
	bp = dx
	bq = dy
	br = dz
	bs = dA
	goto i
am:
	oe = 0
	dj = nX
	b3 = nY
	dk = nZ
	dl = n0
	dm = n1
	dn = n2
	do = n3
	dp = n4
	dq = n5
	dr = n6
	ds = n7
	dt = n8
	du = n9
	dv = oa
	dw = ob
	dx = oc
	dy = od
	dz = oe
	dA = oe
	goto r
an:
	nX = 0
	nY = nH
	nZ = nI
	n0 = nJ
	n1 = nK
	n2 = nL
	n3 = nM
	n4 = nN
	n5 = nO
	n6 = nP
	n7 = nQ
	n8 = nR
	n9 = nS
	oa = nT
	ob = nU
	oc = nV
	od = nW
	goto am
ao:
	nG = 0
	nH = ns
	nI = nG
	nJ = nG
	nK = nt
	nL = nu
	nM = nv
	nN = nw
	nO = nx
	nP = ny
	nQ = nz
	nR = nA
	nS = nB
	nT = nC
	nU = nD
	nV = nE
	nW = nF
	goto an
ap:
	ns = nf
	nt = 0
	nu = ng
	nv = nh
	nw = ni
	nx = nj
	ny = nk
	nz = nl
	nA = nm
	nB = nn
	nC = no
	nD = np
	nE = nq
	nF = nr
	goto ao
P:
	gD = 0
	nf = gt
	ng = gD
	nh = gD
	ni = gD
	nj = gu
	nk = gv
	nl = gw
	nm = gx
	nn = gy
	no = gz
	np = gA
	nq = gB
	nr = gC
	goto ap
aq:
	gs = 0
	gt = m8
	gu = gs
	gv = gs
	gw = gs
	gx = m9
	gy = na
	gz = nb
	gA = nc
	gB = nd
	gC = ne
	goto P
ar:
	m8 = m2
	m9 = 0
	na = m3
	nb = m4
	nc = m5
	nd = m6
	ne = m7
	goto aq
as:
	m2 = mX
	m3 = 0
	m4 = mY
	m5 = mZ
	m6 = m0
	m7 = m1
	goto ar
at:
	mX = az
	mY = 0
	mZ = mU
	m0 = mV
	m1 = mW
	goto as
Q:
	mU = gq
	mV = 0
	mW = gr
	goto at
au:
	V = 0
	bb = V
	bc = mR
	bd = V
	be = V
	bf = V
	bg = V
	bh = V
	bi = V
	bj = V
	bk = V
	bl = V
	bm = V
	bn = V
	bo = mS
	bp = c
	bq = mT
	br = V
	bs = V
	goto i
s:
	uS = m.G1
	uT = m.G16
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	m.Env.PyErr_SetString(m, uU, uS+42561)
	a = m.M
	mR = eP
	mS = eQ
	mT = eR
	goto au
R:
	mX = gp
	mY = hS
	mZ = e
	m0 = c
	m1 = 39
	goto as
j:
	aa = 0
	bb = aa
	bc = dg
	bd = aa
	be = aa
	bf = aa
	bg = aa
	bh = aa
	bi = aa
	bj = aa
	bk = aa
	bl = aa
	bm = aa
	bn = aa
	bo = e
	bp = c
	bq = dh
	br = aa
	bs = di
	goto i
S:
	dg = gn
	dh = 39
	di = 0
	goto j
T:
	dg = gl
	dh = 39
	di = gm
	goto j
U:
	m8 = ar
	m9 = gj
	na = 0
	nb = d
	nc = e
	nd = c
	ne = gk
	goto aq
av:
	nH = mG
	nI = mH
	nJ = 0
	nK = mI
	nL = mJ
	nM = mK
	nN = mL
	nO = mM
	nP = mN
	nQ = mO
	nR = mP
	nS = f
	nT = d
	nU = e
	nV = c
	nW = mQ
	goto an
aw:
	eO = 0
	mG = mz
	mH = mA
	mI = eO
	mJ = eO
	mK = eO
	mL = eO
	mM = mB
	mN = mC
	mO = mD
	mP = mE
	mQ = mF
	goto av
t:
	mz = u
	mA = O
	mB = eL
	mC = af
	mD = ae
	mE = eM
	mF = eN
	goto aw
ax:
	mu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mu {
		goto ay
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mv
	if mv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	uM = m.G5
	uN = Fn5917(m)
	a = m.M
	if uN != 0 {
		my = uM
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mt
	mw = m.G1
	if a5 != 0 {
		goto b0
	}
	mx = 21592
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mw + mx
	uO = m.G35
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, mw+44210, b+96)
	a = m.M
	uR = m.G5
	my = uR
bZ:
	b2 = 0
	nX = a5
	nY = u
	nZ = b2
	n0 = b2
	n1 = b2
	n2 = b2
	n3 = b2
	n4 = b2
	n5 = 0
	n6 = af
	n7 = ae
	n8 = my
	n9 = f
	oa = d
	ob = e
	oc = c
	od = fA
	goto am
az:
	df = 0
	w = l1
	x = b
	y = ms
	z = df
	A = df
	B = df
	C = df
	D = df
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = 48
	goto a
aA:
	ms = 0
	goto az
e:
	w = l1
	x = b
	y = bX
	z = bY
	A = bZ
	B = b0
	C = 0
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = e
	K = c
	L = b1
	goto a
f:
	gi = 0
	bX = bV
	bY = gi
	bZ = gi
	b0 = gi
	b1 = bW
	goto e
V:
	de = 0
	if ey == de {
		cH = l1
		cI = b
		cJ = de
		cK = ez
		cL = eA
		cM = eB
		cN = eC
		cO = eD
		cP = eE
		cQ = eF
		cR = eG
		cS = eH
		cT = f
		cU = d
		cV = eI
		cW = c
		cX = eJ
		a1 = eK
		goto h
	}
	dj = de
	b3 = ey
	dk = de
	dl = ez
	dm = eA
	dn = eB
	do = eC
	dp = eD
	dq = eE
	dr = eF
	ds = eG
	dt = eH
	du = f
	dv = d
	dw = eI
	dx = c
	dy = eJ
	dz = de
	dA = eK
	goto r
W:
	dd = 0
	ey = gf
	ez = dd
	eA = dd
	eB = dd
	eC = dd
	eD = dd
	eE = g
	eF = j
	eG = k
	eH = i
	eI = e
	eJ = gg
	eK = gh
	goto V
aB:
	mm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mm {
		goto aC
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mn
	if mn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	mo = 52
	mp = 0
	uI = Fn5917(m)
	a = m.M
	if uI != 0 {
		gf = bR
		gg = mo
		gh = mp
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ml
	mq = m.G1
	if bR != 0 {
		goto b2
	}
	mr = 21592
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mq + mr
	uJ = m.G35
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_Format(m, uK, mq+44210, b+48)
	a = m.M
	gf = bR
	gg = mo
	gh = mp
	goto W
aD:
	bX = fP
	bY = 0
	bZ = l
	b0 = o
	b1 = mk
	goto e
k:
	nf = at
	ng = l
	nh = p
	ni = dc
	nj = g
	nk = j
	nl = k
	nm = i
	nn = f
	no = d
	np = e
	nq = c
	nr = 55
	goto ap
b:
	uE = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[35])))
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(uF)+76))
	if me == 0 {
		goto b4
	}
	uG = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, l0, md, ao)
	a = m.M
	mf = uG
b5:
	if 0 <= mf {
		goto b6
	}
	w = ao
	x = b
	y = aI
	z = aJ
	A = aK
	B = aL
	C = aM
	D = aN
	E = aO
	F = aP
	G = aQ
	H = aR
	I = aS
	J = aT
	K = aU
	L = 72
	goto a
X:
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ao = f1
	aI = f2
	aJ = f3
	aK = f4
	aL = f5
	aM = f6
	aN = f7
	aO = f8
	aP = f9
	aQ = ga
	aR = gb
	aS = gc
	aT = gd
	aU = ge
	goto b
A:
	pR = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[36])))
	pS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ht == 0 {
		goto b7
	}
	pT = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l2, hs)
	a = m.M
	az = pT
b8:
	fh = 0
	if az != 0 {
		goto b9
	}
	bM = fh
	bN = 37
	goto c
bW:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[33])))
	if pL == 0 {
		goto A
	}
	pM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pM == 0 {
		goto A
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[37])))
	hr = 0
	pP = m.G44
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	Fn5824(m, pQ, pO, hr)
	a = m.M
	bM = hr
	bN = 36
	goto c
bT:
	o4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o4 != 0 {
		goto ca
	}
	W = 0
	ao = l1
	aI = W
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	aO = W
	aP = W
	aQ = W
	aR = W
	aS = W
	aT = W
	aU = W
	goto b
bU:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gG <= gH {
		ho = gH
		goto bV
	}
	hq = gG
	goto bX
ca:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[33])))
	if o6 == 0 {
		goto cb
	}
	o7 = m.G23
	if l1 == o7 {
		goto aE
	}
	o8 = m.G24
	if l1 == o8 {
		goto aE
	}
	o9 = m.G5
	if l1 != o9 {
		goto cc
	}
aE:
	pa = m.G23
	gK = base.B2i32(l1 == pa)
cd:
	if gK != 0 {
		pb = m.G1
		pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[38])))
		gL = 0
		pd = m.G44
		pe = *(*int32)(unsafe.Add(a, uint32(pd)))
		Fn5824(m, pe, pc, gL)
		a = m.M
		bM = gL
		bN = 69
		goto c
	}
cb:
	gM = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[39])))
	fa = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[40])))
	pg = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, pf, fa, pg)
	a = m.M
	if cY == 0 {
		goto ce
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gN {
		ay = cY
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gN + 1
	ay = cY
aF:
	pk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pl = m.G28
	if pk == pl {
		goto cf
	}
	gU = b + 116
	cZ = ay
	bO = 0
	gV = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pn
	gW = 0
	aV = Fn5785(m, cZ, gU, gV, gW)
	a = m.M
	if bO == gW {
		goto Y
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto Y
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	gZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gZ {
		goto aG
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = g0
	if g0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aG:
	if aV == 0 {
		goto Z
	}
	po = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[42])))
	pp = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if g2 == 0 {
		goto ch
	}
	pq = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, aV, g1)
	a = m.M
	ap = pq
ci:
	if ap != 0 {
		goto cj
	}
	N = 0
	b4 = l1
	b5 = aV
	b6 = b
	b7 = N
	b8 = N
	b9 = N
	ca = N
	cb = N
	cc = N
	cd = N
	ce = N
	cf = N
	cg = N
	ch = N
	ci = N
	cj = N
	ck = N
	cl = 70
	cm = N
	cn = N
	goto p
cc:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cd
	}
	bM = gI
	bN = 69
	goto c
Z:
	bM = 0
	bN = 70
	goto c
ce:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto ck
	}
	ph = m.G17
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, gO, pi)
	a = m.M
	if pj == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gP = Fn5793(m, fa)
	a = m.M
	if gP == 0 {
		goto Z
	}
	ay = gP
	goto aF
cf:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < gQ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = gQ + 1
cl:
	gR = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < gR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = gR + 1
cm:
	gS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gS {
		goto aH
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gT
	if gT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aH:
	gU = b + 112
	cZ = fb
	bO = fc
	gV = 2
	goto cg
ch:
	pr = m.Env.PyObject_GetAttr(m, aV, g1)
	a = m.M
	ap = pr
	goto ci
cj:
	g3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g3 {
		goto aI
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g4
	if g4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aI:
	a2 = m.Env.PyDict_Copy(m, l3)
	a = m.M
	if a2 == 0 {
		X = 0
		eS = l1
		eT = b
		eU = ap
		eV = X
		eW = X
		eX = X
		eY = X
		eZ = X
		e0 = X
		e1 = X
		e2 = X
		e3 = X
		e4 = X
		e5 = X
		e6 = X
		e7 = X
		e8 = 70
		goto ak
	}
	ps = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[43])))
	pt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pt)+64))
	if g6 == 0 {
		goto cn
	}
	fd = 70
	fe = 0
	pu = m.G1
	pv = m.Env.Py_EnterRecursiveCall(m, pu+10679)
	a = m.M
	if pv != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, ap, g5, a2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		aW = g7
		goto aJ
	}
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		d8 = fe
		d9 = fd
		goto aa
	}
	px = m.G1
	py = m.G16
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+42561)
	a = m.M
	d8 = fe
	d9 = fd
aa:
	S = 0
	b4 = l1
	b5 = a2
	b6 = b
	b7 = ap
	b8 = S
	b9 = S
	ca = S
	cb = S
	cc = S
	cd = S
	ce = S
	cf = S
	cg = S
	ch = S
	ci = S
	cj = S
	ck = d8
	cl = d9
	cm = S
	cn = S
	goto p
aJ:
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g9 {
		goto aK
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ha
	if ha != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	hb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hb {
		goto aL
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hc
	if hc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aL:
	pA = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[44])))
	pB = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	he = *(*int32)(unsafe.Add(a, uint32(pB)+72))
	if he == 0 {
		goto co
	}
	pC = m.T0[he].(func(*base.Module, int32, int32) int32)(m, aW, hd)
	a = m.M
	aj = pC
cp:
	if aj != 0 {
		goto cq
	}
	Q = 0
	co = l1
	cp = b
	cq = Q
	cr = Q
	cs = Q
	ct = Q
	cu = Q
	cv = Q
	cw = Q
	cx = Q
	cy = Q
	cz = Q
	cA = Q
	cB = Q
	cC = Q
	cD = Q
	cE = 70
	cF = aW
	cG = Q
	goto o
cn:
	g8 = m.Env.PyObject_Call(m, ap, g5, a2)
	a = m.M
	if g8 != 0 {
		aW = g8
		goto aJ
	}
	d8 = 0
	d9 = 70
	goto aa
co:
	pD = m.Env.PyObject_GetAttr(m, aW, hd)
	a = m.M
	aj = pD
	goto cp
cq:
	hf = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh + 1
cr:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	d7 = m.Env.PyObject_VectorcallMethod(m, pF, b+112, int32(-2147483647), ff)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hi {
		goto ab
	}
	fg = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fg
	if fg != 0 {
		hk = fg
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj
cs:
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	if d7 == 0 {
		bM = ff
		bN = 70
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(hm <= 1073741823) {
		Y = 0
		ao = d7
		aI = Y
		aJ = Y
		aK = Y
		aL = Y
		aM = Y
		aN = Y
		aO = Y
		aP = Y
		aQ = Y
		aR = Y
		aS = Y
		aT = Y
		aU = Y
		goto b
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hn
	n = 0
	if hn != 0 {
		ao = d7
		aI = n
		aJ = n
		aK = n
		aL = n
		aM = n
		aN = n
		aO = n
		aP = n
		aQ = n
		aR = n
		aS = n
		aT = n
		aU = n
		goto b
	}
	f1 = d7
	f2 = n
	f3 = n
	f4 = n
	f5 = n
	f6 = n
	f7 = n
	f8 = n
	f9 = n
	ga = n
	gb = n
	gc = n
	gd = n
	ge = n
	goto X
b7:
	pU = m.Env.PyObject_GetAttr(m, l2, hs)
	a = m.M
	az = pU
	goto b8
b9:
	pV = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[46])))
	pW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(pW)+64))
	if hv == 0 {
		goto ct
	}
	fi = 37
	pX = m.G1
	pY = m.Env.Py_EnterRecursiveCall(m, pX+10679)
	a = m.M
	if pY == 0 {
		goto cu
	}
	hw = 0
	mU = hw
	mV = hw
	mW = fi
	goto at
aN:
	hA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hA {
		goto aO
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hB
	if hB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	p3 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[36])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if hD == 0 {
		goto cv
	}
	p5 = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l2, hC)
	a = m.M
	ak = p5
cw:
	if ak != 0 {
		goto cx
	}
	al = 0
	w = l1
	x = b
	y = fh
	z = al
	A = al
	B = al
	C = al
	D = al
	E = al
	F = al
	G = al
	H = al
	I = al
	J = al
	K = c
	L = 38
	goto a
ct:
	hy = 0
	hz = m.Env.PyObject_Call(m, az, hu, hy)
	a = m.M
	if hz != 0 {
		c = hz
		goto aN
	}
	gq = hy
	gr = 37
	goto Q
cu:
	fj = 0
	hx = m.T0[hv].(func(*base.Module, int32, int32, int32) int32)(m, az, hu, fj)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		c = hx
		goto aN
	}
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		gq = fj
		gr = fi
		goto Q
	}
	p0 = m.G1
	p1 = m.G16
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+42561)
	a = m.M
	gq = fj
	gr = fi
	goto Q
cv:
	p6 = m.Env.PyObject_GetAttr(m, l2, hC)
	a = m.M
	ak = p6
	goto cw
cx:
	p7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[47])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(p8)+64))
	if hF == 0 {
		goto cy
	}
	p9 = m.G1
	qa = m.Env.Py_EnterRecursiveCall(m, p9+10679)
	a = m.M
	if qa == 0 {
		goto cz
	}
	hK = 38
	hL = 0
cA:
	T = 0
	bb = T
	bc = ak
	bd = T
	be = T
	bf = T
	bg = T
	bh = T
	bi = T
	bj = T
	bk = T
	bl = T
	bm = T
	bn = T
	bo = T
	bp = c
	bq = hK
	br = T
	bs = hL
	goto i
aP:
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto aQ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	hO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qc = m.G9
	qd = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[48])))
	if hO == qc {
		goto cB
	}
	qe = m.G33
	if hO != qe {
		goto cC
	}
cB:
	qf = Fn5913(m, l2, hP)
	a = m.M
	aA = qf
cD:
	if aA != 0 {
		goto cE
	}
	aq = 0
	w = l1
	x = b
	y = fh
	z = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	G = aq
	H = aq
	I = aq
	J = e
	K = c
	L = 39
	goto a
cy:
	hI = 0
	hJ = m.Env.PyObject_Call(m, ak, hE, hI)
	a = m.M
	if hJ != 0 {
		e = hJ
		goto aP
	}
	hK = 38
	hL = hI
	goto cA
cz:
	fk = 0
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, ak, hE, fk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hG != 0 {
		e = hG
		goto aP
	}
	hH = 38
	qb = m.Env.PyErr_Occurred(m)
	a = m.M
	if qb != 0 {
		mR = ak
		mS = fk
		mT = hH
		goto au
	}
	eP = ak
	eQ = fk
	eR = hH
	goto s
cC:
	qg = m.Env.PyObject_GetItem(m, l2, hP)
	a = m.M
	aA = qg
	goto cD
cE:
	qh = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[42])))
	qi = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if hR == 0 {
		goto cF
	}
	qj = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, aA, hQ)
	a = m.M
	ab = qj
cG:
	hS = 0
	if ab == hS {
		gp = aA
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hT {
		goto aR
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hU
	if hU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	ql = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[49])))
	qm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(qm)+64))
	if hW == 0 {
		goto cH
	}
	qn = m.G1
	qo = m.Env.Py_EnterRecursiveCall(m, qn+10679)
	a = m.M
	if qo != 0 {
		gn = ab
		goto S
	}
	hX = 0
	hY = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, ab, hV, hX)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		aX = hY
		goto aS
	}
	hZ = 39
	qp = m.Env.PyErr_Occurred(m)
	a = m.M
	if qp == 0 {
		eP = ab
		eQ = e
		eR = hZ
		goto s
	}
	dg = ab
	dh = hZ
	di = hX
	goto j
cF:
	qk = m.Env.PyObject_GetAttr(m, aA, hQ)
	a = m.M
	ab = qk
	goto cG
aS:
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		goto aT
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aT:
	qq = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[42])))
	qr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if h4 == 0 {
		goto cI
	}
	qs = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, aX, h3)
	a = m.M
	ac = qs
cJ:
	if ac == 0 {
		gp = aX
		goto R
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto aU
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aU:
	qu = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[50])))
	qv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(qv)+64))
	if h8 == 0 {
		goto cK
	}
	qw = m.G1
	qx = m.Env.Py_EnterRecursiveCall(m, qw+10679)
	a = m.M
	if qx != 0 {
		gn = ac
		goto S
	}
	h9 = 0
	ia = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, ac, h7, h9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ia != 0 {
		aY = ia
		goto aV
	}
	ib = 39
	qy = m.Env.PyErr_Occurred(m)
	a = m.M
	if qy == 0 {
		eP = ac
		eQ = e
		eR = ib
		goto s
	}
	dg = ac
	dh = ib
	di = h9
	goto j
cH:
	fl = 0
	h0 = m.Env.PyObject_Call(m, ab, hV, fl)
	a = m.M
	if h0 == fl {
		gl = ab
		gm = fl
		goto T
	}
	aX = h0
	goto aS
cI:
	qt = m.Env.PyObject_GetAttr(m, aX, h3)
	a = m.M
	ac = qt
	goto cJ
aV:
	id = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < id {
		goto aW
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ie
	if ie != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	qz = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[42])))
	qA = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(qA)+72))
	if ih == 0 {
		goto cL
	}
	qB = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, aY, ig)
	a = m.M
	ad = qB
cM:
	if ad == 0 {
		gp = aY
		goto R
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ii {
		goto aX
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ij
	if ij != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aX:
	qD = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[51])))
	qE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	il = *(*int32)(unsafe.Add(a, uint32(qE)+64))
	if il == 0 {
		goto cN
	}
	qF = m.G1
	qG = m.Env.Py_EnterRecursiveCall(m, qF+10679)
	a = m.M
	if qG != 0 {
		gn = ad
		goto S
	}
	im = 0
	in = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, ad, ik, im)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if in != 0 {
		d = in
		goto aY
	}
	io = 39
	qH = m.Env.PyErr_Occurred(m)
	a = m.M
	if qH == 0 {
		eP = ad
		eQ = e
		eR = io
		goto s
	}
	dg = ad
	dh = io
	di = im
	goto j
cK:
	fm = 0
	ic = m.Env.PyObject_Call(m, ac, h7, fm)
	a = m.M
	if ic == fm {
		gl = ac
		gm = fm
		goto T
	}
	aY = ic
	goto aV
cL:
	qC = m.Env.PyObject_GetAttr(m, aY, ig)
	a = m.M
	ad = qC
	goto cM
aY:
	iq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iq {
		goto aZ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ir
	if ir != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	qI = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[36])))
	qJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if it == 0 {
		goto cO
	}
	qK = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l2, is)
	a = m.M
	ar = qK
cP:
	iu = 0
	if ar != 0 {
		goto cQ
	}
	aB = 0
	w = l1
	x = b
	y = iu
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = aB
	G = aB
	H = aB
	I = d
	J = e
	K = c
	L = 40
	goto a
cN:
	fn = 0
	ip = m.Env.PyObject_Call(m, ad, ik, fn)
	a = m.M
	if ip == fn {
		gl = ad
		gm = fn
		goto T
	}
	d = ip
	goto aY
cO:
	qL = m.Env.PyObject_GetAttr(m, l2, is)
	a = m.M
	ar = qL
	goto cP
cQ:
	qM = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[52])))
	qN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(qN)+64))
	if iw == 0 {
		goto cR
	}
	fo = 40
	qO = m.G1
	qP = m.Env.Py_EnterRecursiveCall(m, qO+10679)
	a = m.M
	if qP == 0 {
		goto cS
	}
	m2 = ar
	m3 = 0
	m4 = d
	m5 = e
	m6 = c
	m7 = fo
	goto ar
a0:
	iA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iA {
		goto a1
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iB
	if iB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	qU = m.G5
	iC = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 1073741823 < iC {
		goto cT
	}
	qV = m.G5
	*(*int32)(unsafe.Add(a, uint32(qV))) = iC + 1
cT:
	iD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G9
	qX = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[53])))
	if iD == qW {
		goto cU
	}
	qY = m.G33
	if iD != qY {
		goto cV
	}
cU:
	qZ = Fn5913(m, l2, iE)
	a = m.M
	Z = qZ
cW:
	q1 = m.G5
	if Z != 0 {
		goto cX
	}
	a3 = 0
	w = l1
	x = b
	y = iu
	z = a3
	A = a3
	B = a3
	C = a3
	D = a3
	E = a3
	F = a3
	G = q1
	H = f
	I = d
	J = e
	K = c
	L = 43
	goto a
cR:
	iy = 0
	iz = m.Env.PyObject_Call(m, ar, iv, iy)
	a = m.M
	if iz != 0 {
		f = iz
		goto a0
	}
	gj = iy
	gk = 40
	goto U
cS:
	fp = 0
	ix = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, ar, iv, fp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ix != 0 {
		f = ix
		goto a0
	}
	qQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qQ != 0 {
		gj = fp
		gk = fo
		goto U
	}
	qR = m.G1
	qS = m.G16
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	m.Env.PyErr_SetString(m, qT, qR+42561)
	a = m.M
	gj = fp
	gk = fo
	goto U
cV:
	q0 = m.Env.PyObject_GetItem(m, l2, iE)
	a = m.M
	Z = q0
	goto cW
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q2 = m.G12
	if iF == q2 {
		goto cY
	}
	q3 = m.G29
	if iF != q3 {
		goto cZ
	}
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if iG <= 1073741823 {
		goto c0
	}
	u = Z
	ee = 0
	c0 = 0
ac:
	iL = 0
	ae = iL
	a4 = ee
	af = iL
c1:
	if c0 != 0 {
		goto c2
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q9 = m.G12
	iM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if q8 != q9 {
		goto c3
	}
	if iM <= a4 {
		goto u
	}
	ra = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(ra+a4<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if iN < 1073741824 {
		iP = iN
		fu = fs
		goto a2
	}
	fv = fs
a3:
	O = fv
	iU = a4 + 1
c4:
	iV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ri = m.G29
	if iV == ri {
		goto c5
	}
	rj = m.G12
	if iV != rj {
		goto c6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if iW != 2 {
		c1 = iW
		goto a4
	}
	iX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iY {
		iZ = iX
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iY + 1
	rk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iZ = rk
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(fw)))
	if i0 <= 1073741823 {
		i7 = ef
		i8 = i0
		fz = fw
		goto a5
	}
	c2 = ef
	c3 = fw
a6:
	i9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i9 {
		P = c2
		U = c3
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ja
	if ja == 0 {
		jg = c2
		jh = O
		ji = c3
		goto a7
	}
	P = c2
	U = c3
v:
	if ae == 0 {
		goto ad
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jj {
		goto ad
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jk
	if jk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	if af == 0 {
		goto ae
	}
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto ae
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	rA = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[54])))
	rB = m.G5
	if a6 != rB {
		goto c8
	}
	rC = m.G5
	if P != rC {
		goto w
	}
l:
	jt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jt {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = jt + 1
c9:
	ju = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	jv = 0
	jw = m.Env.PyObject_VectorcallMethod(m, rS, b+112, int32(-2147483646), jv)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jx {
		goto a8
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jy
	if jy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	rT = m.G5
	if jw != 0 {
		goto da
	}
	bQ = 0
	ey = u
	ez = bQ
	eA = bQ
	eB = bQ
	eC = bQ
	eD = bQ
	eE = bQ
	eF = U
	eG = P
	eH = rT
	eI = e
	eJ = 45
	eK = jv
	goto V
a9:
	if 1073741823 < fr {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	iK = fr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iK
	if iK != 0 {
		u = eb
		ee = ec
		c0 = ed
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	u = eb
	ee = ec
	c0 = ed
	goto ac
cZ:
	q4 = m.G5
	ea = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if ea != 0 {
		goto db
	}
	am = 0
	bb = am
	bc = Z
	bd = am
	be = am
	bf = am
	bg = am
	bh = am
	bi = am
	bj = am
	bk = am
	bl = q4
	bm = f
	bn = d
	bo = e
	bp = c
	bq = 43
	br = am
	bs = am
	goto i
c0:
	iH = iG + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iH
	iI = 0
	fr = iH
	eb = Z
	ec = iI
	ed = iI
	goto a9
db:
	q5 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(q5)+112))
	q6 = m.G5
	if iJ == 0 {
		fq = 0
		mz = ea
		mA = Z
		mB = fq
		mC = fq
		mD = fq
		mE = q6
		mF = 43
		goto aw
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	fr = q7
	eb = ea
	ec = -1
	ed = iJ
	goto a9
x:
	jD = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[39])))
	fG = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[57])))
	rY = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	c5 = m.Env.X_PyDict_GetItem_KnownHash(m, rX, fG, rY)
	a = m.M
	if c5 == 0 {
		goto dc
	}
	jE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jE {
		aD = c5
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = jE + 1
	aD = c5
ba:
	r2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	r3 = m.G28
	if r2 == r3 {
		goto dd
	}
	a7 = aD
	aZ = 0
	ei = -2147483647
	ej = b + 116
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	jL = 0
	g = Fn5785(m, a7, ej, ei, jL)
	a = m.M
	if aZ == jL {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jM {
		goto ag
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jN
	if jN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ag:
	jO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jO {
		goto bb
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jP
	if jP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	c8 = 0
	if g == c8 {
		ms = c8
		goto az
	}
	r4 = m.G5
	if g == r4 {
		goto bc
	}
	r5 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[58])))
	r6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if jR == 0 {
		goto de
	}
	r7 = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, g, jQ)
	a = m.M
	an = r7
df:
	if an != 0 {
		goto dg
	}
	bV = c8
	bW = 49
	goto f
u:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	rf = m.G5
	if 1073741823 < iS {
		j = af
		k = ae
		i = rf
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	rg = m.G5
	if iT != 0 {
		j = af
		k = ae
		i = rg
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	rh = m.G5
	j = af
	k = ae
	i = rh
	goto x
c2:
	iQ = m.T0[c0].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iQ != 0 {
		O = iQ
		iU = a4
		goto c4
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto u
	}
	rb = m.G30
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.G5
	re = Fn5825(m, iR, rc)
	a = m.M
	if re != 0 {
		goto dh
	}
	gt = u
	gu = 0
	gv = af
	gw = ae
	gx = rd
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 43
	goto P
a2:
	*(*int32)(unsafe.Add(a, uint32(fu))) = iP + 1
	fv = fu
	goto a3
c3:
	if iM <= a4 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u+16+a4<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < iO {
		fv = ft
		goto a3
	}
	iP = iO
	fu = ft
	goto a2
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
a7:
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
	P = jg
	U = ji
	goto v
c6:
	fA = 43
	rv = m.G5
	ag = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if ag != 0 {
		goto di
	}
	eL = 0
	eM = rv
	eN = fA
	goto t
a5:
	*(*int32)(unsafe.Add(a, uint32(fz))) = i8 + 1
	c2 = i7
	c3 = fz
	goto a6
dj:
	eg = *(*int32)(unsafe.Add(a, uint32(O)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < i5 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = i5 + 1
dk:
	fy = *(*int32)(unsafe.Add(a, uint32(O)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741824 <= i6 {
		c2 = eg
		c3 = fy
		goto a6
	}
	i7 = eg
	i8 = i6
	fz = fy
	goto a5
a4:
	if c1 < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rl = m.G1
	rm = m.G35
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	ro = m.Env.PyErr_Format(m, rn, rl+102482, b+64)
	a = m.M
	rp = m.G5
	eL = 0
	eM = rp
	eN = 43
	goto t
c5:
	i1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if i1 == 2 {
		goto dj
	}
	c1 = i1
	goto a4
dl:
	fx = 0
	i2 = 43
	rq = m.G5
	if c1 < fx {
		eL = fx
		eM = rq
		eN = i2
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c1
	i3 = m.G1
	if c1 == 1 {
		goto dm
	}
	i4 = 21592
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3 + i4
	rr = m.G35
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	rt = m.Env.PyErr_Format(m, rs, i3+44210, b+80)
	a = m.M
	ru = m.G5
	eL = fx
	eM = ru
	eN = i2
	goto t
dm:
	i4 = 102944
	goto dn
di:
	jb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jb {
		goto bd
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jc
	if jc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	rw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(rw)+112))
	a5 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if a5 == 0 {
		mt = 0
		goto ax
	}
	c4 = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	if c4 == 0 {
		mt = 1
		goto ax
	}
	jd = 0
	rx = m.T0[fB].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	ry = Fn5914(m, rx, 2)
	a = m.M
	rz = m.G5
	if !(jd <= ry) {
		bP = 0
		dj = a5
		b3 = u
		dk = bP
		dl = bP
		dm = bP
		dn = bP
		do = bP
		dp = bP
		dq = jd
		dr = af
		ds = ae
		dt = rz
		du = f
		dv = d
		dw = e
		dx = c
		dy = fA
		dz = c4
		dA = ag
		goto r
	}
	je = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < je {
		P = a5
		U = c4
		goto v
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jf
	if jf != 0 {
		P = a5
		U = c4
		goto v
	}
	jg = a5
	jh = ag
	ji = c4
	goto a7
y:
	if eh == 0 {
		ae = P
		a4 = iU
		af = U
		goto c1
	}
	goto l
w:
	rK = m.G5
	aC = m.Env.PyObject_RichCompare(m, P, a6, int32(2))
	a = m.M
	if aC != 0 {
		goto do
	}
	jr = 0
	js = rK
dp:
	gt = u
	gu = jr
	gv = U
	gw = P
	gx = js
	gy = f
	gz = d
	gA = e
	gB = c
	gC = 44
	goto P
c8:
	fC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	rD = m.G22
	if fC == rD {
		goto w
	}
	rE = m.G25
	if fC != rE {
		goto dq
	}
	if P == a6 {
		goto l
	}
	goto w
dq:
	rF = m.G10
	if fC != rF {
		goto w
	}
	if P == a6 {
		goto l
	}
	fD = 0
	fE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	rG = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if fE != rG {
		eh = fD
		goto y
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if rH != rI {
		eh = fD
		goto y
	}
	if fE == 1 {
		goto l
	}
	jn = 16
	rJ = m.Env.Memcmp(m, P+jn, a6+jn, fE)
	a = m.M
	if rJ == 0 {
		goto l
	}
	eh = fD
	goto y
do:
	rL = m.G23
	if aC == rL {
		goto be
	}
	rM = m.G24
	if aC == rM {
		goto be
	}
	rN = m.G5
	if aC != rN {
		goto dr
	}
be:
	rO = m.G23
	fF = base.B2i32(aC == rO)
ds:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bf
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bf:
	jq = 0
	rQ = m.G5
	if jq <= fF {
		eh = fF
		goto y
	}
	jr = jq
	js = rQ
	goto dp
dr:
	rP = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	fF = rP
	goto ds
da:
	rU = m.G5
	jz = *(*int32)(unsafe.Add(a, uint32(rU)))
	if 1073741823 < jz {
		goto bg
	}
	rV = m.G5
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = jA
	if jA != 0 {
		goto bg
	}
	rW = m.G5
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
bg:
	jB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jB {
		goto bh
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jC
	if jC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	j = U
	k = P
	i = jw
	goto x
dc:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF == 0 {
		goto dt
	}
	rZ = m.G17
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	r1 = m.Env.PyErr_GivenExceptionMatches(m, jF, r0)
	a = m.M
	if r1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	jG = Fn5793(m, fG)
	a = m.M
	if jG == 0 {
		goto aA
	}
	aD = jG
	goto ba
dd:
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jH {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = jH + 1
du:
	jI = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jI {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = jI + 1
dv:
	fH = 2
	fI = b + 112
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jJ {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jK
	if jK != 0 {
		a7 = c6
		aZ = c7
		ei = fH
		ej = fI
		goto af
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	a7 = c6
	aZ = c7
	ei = fH
	ej = fI
	goto af
g:
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kY {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kY + 1
dw:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kZ
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, tx, b+112, int32(-2147483647), kZ)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k0 {
		goto bi
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k1
	if k1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	if h != 0 {
		goto dx
	}
	w = l1
	x = b
	y = 0
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 60
	goto a
bc:
	sh = m.G5
	if e == sh {
		goto dy
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	si = m.G29
	if j0 == si {
		goto dz
	}
	sj = m.G12
	if j0 != sj {
		goto dA
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j1 != 2 {
		c9 = j1
		goto bj
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < j3 {
		j4 = j2
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = j3 + 1
	sk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j4 = sk
dB:
	el = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < j5 {
		o = ek
		l = el
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = j5 + 1
	o = ek
	l = el
z:
	fO = 0
	kf = 53
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[59])))
	kg = m.Env.PySequence_Contains(m, o, sw)
	a = m.M
	if fO <= kg {
		goto dC
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = o
	b1 = kf
	goto e
de:
	r8 = m.Env.PyObject_GetAttr(m, g, jQ)
	a = m.M
	an = r8
	goto df
dg:
	r9 = m.G23
	if an == r9 {
		goto bk
	}
	sa = m.G24
	if an == sa {
		goto bk
	}
	sb = m.G5
	if an != sb {
		goto dD
	}
bk:
	sc = m.G23
	jU = base.B2i32(an == sc)
dE:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bl
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bl:
	if jU == 0 {
		goto bc
	}
	sd = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[60])))
	se = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if jY == 0 {
		goto dF
	}
	sf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, g, jX)
	a = m.M
	fJ = sf
dG:
	jZ = 0
	if fJ == jZ {
		goto dH
	}
	fK = 0
	q = fK
	r = fK
	s = fK
	R = fJ
	t = e
	goto g
dD:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if jS <= jT {
		jU = jT
		goto dE
	}
	gf = an
	gg = 49
	gh = jS
	goto W
dF:
	sg = m.Env.PyObject_GetAttr(m, g, jX)
	a = m.M
	fJ = sg
	goto dG
dH:
	bV = jZ
	bW = 50
	goto f
m:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at != 0 {
		goto dI
	}
	bX = 0
	bY = fO
	bZ = l
	b0 = p
	b1 = 55
	goto e
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	if kp == 0 {
		goto dJ
	}
	p = o
	goto m
dy:
	kl = m.G5
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < km {
		fQ = kl
		goto dK
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = km + 1
	fQ = kn
dK:
	ko = 0
	q = 0
	r = ko
	s = ko
	R = fQ
	t = fQ
	goto g
dA:
	ah = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ah != 0 {
		goto dL
	}
	bV = c8
	bW = 52
	goto f
dM:
	em = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ka {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ka + 1
dN:
	en = *(*int32)(unsafe.Add(a, uint32(e)+20))
	kb = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < kb {
		o = em
		l = en
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = kb + 1
	o = em
	l = en
	goto z
bj:
	if c9 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sl = m.G1
	sm = m.G35
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+102482, b+16)
	a = m.M
	bV = c8
	bW = 52
	goto f
dz:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 2 {
		goto dM
	}
	c9 = j6
	goto bj
dO:
	fL = 0
	j7 = 52
	if c9 < fL {
		bV = fL
		bW = j7
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	j8 = m.G1
	if c9 == 1 {
		goto dP
	}
	j9 = 21592
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j8 + j9
	sp = m.G35
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, j8+44210, b+32)
	a = m.M
	bV = fL
	bW = j7
	goto f
dP:
	j9 = 102944
	goto dQ
dL:
	ss = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ss)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if bR == 0 {
		ml = 0
		goto aB
	}
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	if fN == 0 {
		ml = 1
		goto aB
	}
	kc = 0
	st = m.T0[fM].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	su = Fn5914(m, st, 2)
	a = m.M
	if !(kc <= su) {
		bS = 0
		dj = bS
		b3 = bR
		dk = ah
		dl = bS
		dm = bS
		dn = bS
		do = bS
		dp = kc
		dq = g
		dr = j
		ds = k
		dt = i
		du = f
		dv = d
		dw = e
		dx = c
		dy = 52
		dz = fN
		dA = bS
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kd {
		goto bo
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ke
	if ke != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	o = bR
	l = fN
	goto z
dC:
	if kg != 1 {
		p = o
		goto m
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kh + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ki = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sx
	fP = 0
	sy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[62])))
	as = m.Env.PyObject_VectorcallMethod(m, sy, b+112, int32(-2147483646), fP)
	a = m.M
	Fn5765(m, o)
	a = m.M
	if as == fP {
		mk = kf
		goto aD
	}
	sz = m.G23
	if as == sz {
		goto bp
	}
	sA = m.G24
	if as == sA {
		goto bp
	}
	sB = m.G5
	if as != sB {
		goto dS
	}
bp:
	sC = m.G23
	kp = base.B2i32(as == sC)
	goto bm
dS:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if kj <= kk {
		kp = kk
		goto bm
	}
	eo = 0
	bt = l1
	bu = b
	bv = eo
	bw = eo
	bx = eo
	by = l
	bz = o
	bA = kj
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = e
	bI = c
	bJ = 53
	bK = as
	bL = eo
	goto d
dJ:
	fR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sD = m.G11
	if fR != sD {
		goto dT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ks {
		aE = o
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ks + 1
	aE = o
bq:
	kt = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sQ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	sR = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ku = 2
	kv = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	eq = Fn5915(m, b+148, 3, sR+ku, kv<<25>>31+int32(uint32(kv)>>(uint(ku)%32))&7)
	a = m.M
	if eq != 0 {
		goto dU
	}
	da = 0
	co = l1
	cp = b
	cq = da
	cr = da
	cs = da
	ct = l
	cu = o
	cv = da
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = d
	cC = e
	cD = c
	cE = 54
	cF = aE
	cG = da
	goto o
dT:
	sE = m.G25
	if fR != sE {
		goto dV
	}
	sF = m.G25
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+44))
	sH = m.T0[sG].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ep = sH
br:
	if ep != 0 {
		aE = ep
		goto bq
	}
	mk = 54
	goto aD
dV:
	sI = m.G22
	if fR == sI {
		sJ = m.G22
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)+44))
		sL = m.T0[sK].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ep = sL
		goto br
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[64])))
	sO = m.Env.PyObject_Format(m, o, sN)
	a = m.M
	ep = sO
	goto br
dU:
	kw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kw {
		goto bs
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kx
	if kx != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bs:
	ky = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ky {
		p = eq
		goto m
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kz
	if kz != 0 {
		p = eq
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = eq
	goto m
dI:
	kA = 0
	kB = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[65])))
	sT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[66])))
	sU = m.Env.PyDict_SetItem(m, at, sS, sT)
	a = m.M
	if sU < kA {
		dc = kA
		goto k
	}
	kC = 0
	kD = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[67])))
	sW = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[68])))
	sX = m.Env.PyDict_SetItem(m, at, sV, sW)
	a = m.M
	if sX < kC {
		dc = kC
		goto k
	}
	kE = 0
	kF = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[69])))
	sZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[66])))
	s0 = m.Env.PyDict_SetItem(m, at, sY, sZ)
	a = m.M
	if s0 < kE {
		dc = kE
		goto k
	}
	fS = 0
	kG = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[70])))
	s2 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[68])))
	s3 = m.Env.PyDict_SetItem(m, at, s1, s2)
	a = m.M
	if s3 < fS {
		dc = fS
		goto k
	}
	au = Fn5913(m, at, c)
	a = m.M
	if au == 0 {
		dc = fS
		goto k
	}
	kH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kH {
		goto bt
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kI
	if kI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	fT = 0
	kJ = 56
	kK = Fn5916(m, l, au)
	a = m.M
	if kK < fT {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	if kK == 0 {
		goto dW
	}
	kL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kL {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kL + 1
dX:
	q = au
	r = l
	s = p
	R = p
	t = e
	goto g
dW:
	fU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	s4 = m.G11
	if fU != s4 {
		goto dY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		av = p
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kM + 1
	av = p
bu:
	fV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	tg = m.G11
	if fV != tg {
		goto dZ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		aF = l
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kN + 1
	aF = l
bv:
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	kO = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	tu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	kQ = 25
	kR = 31
	kS = 2
	kT = 7
	et = Fn5915(m, b+148, 3, tu+tv+1, kP<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kP)>>(uint(kS)%32))&kT|(kO<<(uint(kQ)%32)>>(uint(kR)%32)+int32(uint32(kO)>>(uint(kS)%32))&kT))
	a = m.M
	if et != 0 {
		goto d0
	}
	mG = av
	mH = aF
	mI = au
	mJ = l
	mK = p
	mL = 0
	mM = g
	mN = j
	mO = k
	mP = i
	mQ = 56
	goto av
dY:
	s5 = m.G25
	if fU != s5 {
		goto d1
	}
	s6 = m.G25
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+44))
	s8 = m.T0[s7].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	er = s8
bw:
	if er == 0 {
		bX = fT
		bY = au
		bZ = l
		b0 = p
		b1 = kJ
		goto e
	}
	av = er
	goto bu
d1:
	s9 = m.G22
	if fU == s9 {
		ta = m.G22
		tb = *(*int32)(unsafe.Add(a, uint32(ta)+44))
		tc = m.T0[tb].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		er = tc
		goto bw
	}
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[64])))
	tf = m.Env.PyObject_Format(m, p, te)
	a = m.M
	er = tf
	goto bw
dZ:
	th = m.G25
	if fV != th {
		goto d2
	}
	ti = m.G25
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+44))
	tk = m.T0[tj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	es = tk
bx:
	if es != 0 {
		aF = es
		goto bv
	}
	ns = av
	nt = au
	nu = l
	nv = p
	nw = 0
	nx = g
	ny = j
	nz = k
	nA = i
	nB = f
	nC = d
	nD = e
	nE = c
	nF = 56
	goto ao
d2:
	tl = m.G22
	if fV == tl {
		tm = m.G22
		tn = *(*int32)(unsafe.Add(a, uint32(tm)+44))
		to = m.T0[tn].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		es = to
		goto bx
	}
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[64])))
	tr = m.Env.PyObject_Format(m, l, tq)
	a = m.M
	es = tr
	goto bx
d0:
	kU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if !(kW <= 1073741823) {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kX
	if kX != 0 {
		q = au
		r = l
		s = p
		R = et
		t = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = au
	r = l
	s = p
	R = et
	t = e
	goto g
dx:
	ty = m.G5
	if R == ty {
		goto d3
	}
	k2 = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[39])))
	fW = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[71])))
	tA = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, tz, fW, tA)
	a = m.M
	if db == 0 {
		goto d4
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < k3 {
		aH = db
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = k3 + 1
	aH = db
bz:
	uz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	uA = m.G28
	if uz == uA {
		goto d5
	}
	a9 = 0
	lQ = -2147483648
	bU = aH
	lR = b + 112 | 4
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	lS = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = uB
	ba = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[72])))
	if ba == 0 {
		l5 = a9
		l6 = bU
		goto d7
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = lT + 1
d8:
	a0 = m.Env.PyObject_Vectorcall(m, bU, lR, lQ, ba)
	a = m.M
	if a9 == 0 {
		goto ah
	}
	lU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lU {
		goto ah
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lV
	if lV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	lW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < lW {
		goto bA
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lX
	if lX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	lY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lY {
		goto bB
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lZ
	if lZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bB:
	if a0 != 0 {
		goto d9
	}
	l4 = 0
	l5 = l4
	l6 = l4
d7:
	ey = l5
	ez = h
	eA = q
	eB = r
	eC = s
	eD = R
	eE = g
	eF = j
	eG = k
	eH = i
	eI = t
	eJ = 62
	eK = l6
	goto V
d3:
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k6 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 1
ea:
	k7 = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, tF, b+112, int32(-2147483646), int32(0))
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		goto bC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k9
	if k9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bC:
	tG = m.G5
	if aw != 0 {
		goto eb
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = tG
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 64
	goto a
d4:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto bD
	}
	tB = m.G17
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, k4, tC)
	a = m.M
	if tD != 0 {
		goto ec
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
bD:
	k5 = Fn5793(m, fW)
	a = m.M
	if k5 != 0 {
		aH = k5
		goto bz
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = R
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 62
	goto a
ec:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eb:
	tH = m.G23
	if aw == tH {
		goto bE
	}
	tI = m.G24
	if aw == tI {
		goto bE
	}
	tJ = m.G5
	if aw != tJ {
		goto ed
	}
bE:
	tK = m.G23
	lc = base.B2i32(aw == tK)
ee:
	ld = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ld {
		goto bF
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = le
	if le != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bF:
	if lc == 0 {
		v = d
		goto bG
	}
	lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+56))
	if lg == 0 {
		goto ef
	}
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	if lh != 0 {
		goto eg
	}
ef:
	tM = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = tM
	tN = m.G1
	tO = m.G15
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_Format(m, tP, tN+60018, b)
	a = m.M
	tR = m.G5
	lL = tR
eh:
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = lL
	D = g
	E = j
	F = k
	G = i
	H = f
	I = d
	J = t
	K = c
	L = 66
	goto a
ed:
	la = 0
	lb = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	tL = m.G5
	if la <= lb {
		lc = lb
		goto ee
	}
	bt = l1
	bu = b
	bv = la
	bw = h
	bx = q
	by = r
	bz = s
	bA = tL
	bB = g
	bC = j
	bD = k
	bE = i
	bF = f
	bG = d
	bH = t
	bI = c
	bJ = 64
	bK = aw
	bL = 0
	goto d
bH:
	lK = 0
	co = l1
	cp = b
	cq = lK
	cr = h
	cs = q
	ct = r
	cu = s
	cv = lG
	cw = g
	cx = j
	cy = k
	cz = i
	cA = f
	cB = lH
	cC = t
	cD = c
	cE = lI
	cF = lJ
	cG = lK
	goto o
bG:
	tY = m.G23
	if h == tY {
		goto bI
	}
	tZ = m.G24
	if h == tZ {
		goto bI
	}
	t0 = m.G5
	if h != t0 {
		goto ei
	}
bI:
	t1 = m.G23
	lo = base.B2i32(h == t1)
ej:
	if lo == 0 {
		goto ek
	}
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t3 = m.G11
	if fX != t3 {
		goto el
	}
	lp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lp {
		ax = v
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lp + 1
	ax = v
bJ:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ug = m.G11
	if fY != ug {
		goto em
	}
	lr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lr {
		aG = h
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lr + 1
	aG = h
bK:
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	lt = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	uv = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	uw = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ux = m.G5
	lu = 25
	lv = 31
	lw = 2
	lx = 7
	ew = Fn5915(m, b+148, 3, uw+uv+1, lt<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(lt)>>(uint(lw)%32))&lx|(ls<<(uint(lu)%32)>>(uint(lv)%32)+int32(uint32(ls)>>(uint(lw)%32))&lx))
	a = m.M
	if ew != 0 {
		goto en
	}
	ly = 0
	b4 = l1
	b5 = aG
	b6 = b
	b7 = ly
	b8 = h
	b9 = q
	ca = r
	cb = s
	cc = ux
	cd = g
	ce = j
	cf = k
	cg = i
	ch = f
	ci = v
	cj = t
	ck = c
	cl = 67
	cm = ax
	cn = ly
	goto p
eg:
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[75])))
	tU = m.G5
	bT = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, d, tT)
	a = m.M
	if bT == 0 {
		lL = tU
		goto eh
	}
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[76])))
	tX = m.G5
	li = m.Env.PyNumber_Add(m, tW, bT)
	a = m.M
	if li == 0 {
		lG = tX
		lH = d
		lI = 66
		lJ = bT
		goto bH
	}
	lj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bL:
	ll = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bM:
	v = li
	goto bG
ei:
	ln = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	t2 = m.G5
	if 0 <= ln {
		lo = ln
		goto ej
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = t2
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
n:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	uy = m.G5
	if 1073741823 < lD {
		ao = a8
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = uy
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = v
		aT = t
		aU = c
		goto b
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = lE
	lF = m.G5
	if lE == 0 {
		f1 = a8
		f2 = h
		f3 = q
		f4 = r
		f5 = s
		f6 = lF
		f7 = g
		f8 = j
		f9 = k
		ga = i
		gb = f
		gc = v
		gd = t
		ge = c
		goto X
	}
	ao = a8
	aI = h
	aJ = q
	aK = r
	aL = s
	aM = lF
	aN = g
	aO = j
	aP = k
	aQ = i
	aR = f
	aS = v
	aT = t
	aU = c
	goto b
ek:
	lq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lq {
		a8 = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = lq + 1
	a8 = v
	goto n
el:
	t4 = m.G25
	if fX != t4 {
		goto eo
	}
	t5 = m.G25
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+44))
	t7 = m.T0[t6].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	eu = t7
bN:
	uf = m.G5
	if eu != 0 {
		ax = eu
		goto bJ
	}
	w = l1
	x = b
	y = h
	z = q
	A = r
	B = s
	C = uf
	D = g
	E = j
	F = k
	G = i
	H = f
	I = v
	J = t
	K = c
	L = 67
	goto a
eo:
	t8 = m.G22
	if fX == t8 {
		t9 = m.G22
		ua = *(*int32)(unsafe.Add(a, uint32(t9)+44))
		ub = m.T0[ua].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		eu = ub
		goto bN
	}
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[64])))
	ue = m.Env.PyObject_Format(m, v, ud)
	a = m.M
	eu = ue
	goto bN
em:
	uh = m.G25
	if fY != uh {
		goto ep
	}
	ui = m.G25
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+44))
	uk = m.T0[uj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ev = uk
bO:
	us = m.G5
	if ev != 0 {
		aG = ev
		goto bK
	}
	lG = us
	lH = v
	lI = 67
	lJ = ax
	goto bH
ep:
	ul = m.G22
	if fY == ul {
		um = m.G22
		un = *(*int32)(unsafe.Add(a, uint32(um)+44))
		uo = m.T0[un].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ev = uo
		goto bO
	}
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[64])))
	ur = m.Env.PyObject_Format(m, h, uq)
	a = m.M
	ev = ur
	goto bO
en:
	lz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lz {
		goto bP
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lA
	if lA != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bP:
	lB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lB {
		a8 = ew
		goto n
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lC
	if lC != 0 {
		a8 = ew
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	a8 = ew
	goto n
d5:
	fZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < lM {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = lM + 1
eq:
	lN = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < lN {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = lN + 1
er:
	lO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lO {
		goto bQ
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lP
	if lP != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bQ:
	a9 = f0
	lQ = 1
	bU = fZ
	lR = b + 112
	goto d6
d9:
	l7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l7 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = l7 + 1
es:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[45])))
	ex = m.Env.PyObject_VectorcallMethod(m, uD, b+112, int32(-2147483647), l8)
	a = m.M
	Fn5765(m, a0)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < l9 {
		goto bR
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ma
	if ma != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bR:
	if ex == 0 {
		w = l1
		x = b
		y = h
		z = q
		A = r
		B = s
		C = R
		D = g
		E = j
		F = k
		G = i
		H = f
		I = d
		J = t
		K = c
		L = 62
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < mb {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = mc
	if mc != 0 {
		ao = ex
		aI = h
		aJ = q
		aK = r
		aL = s
		aM = R
		aN = g
		aO = j
		aP = k
		aQ = i
		aR = f
		aS = d
		aT = t
		aU = c
		goto b
	}
	f1 = ex
	f2 = h
	f3 = q
	f4 = r
	f5 = s
	f6 = R
	f7 = g
	f8 = j
	f9 = k
	ga = i
	gb = f
	gc = d
	gd = t
	ge = c
	goto X
b4:
	uH = m.Env.PyObject_SetAttr(m, l0, md, ao)
	a = m.M
	mf = uH
	goto b5
b6:
	mg = m.G5
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < mh {
		mj = mg
		goto et
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = mh + 1
	mj = mi
et:
	e9 = ao
	os = b
	ot = mj
	dU = aI
	dV = aJ
	dW = aK
	dX = aL
	dY = aM
	dZ = aN
	d0 = aO
	d1 = aP
	d2 = aQ
	d3 = aR
	d4 = aS
	d5 = aT
	d6 = aU
	goto bY
b2:
	mr = 102944
	goto b3
b0:
	mx = 102944
	goto b1
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ne, b, b0, nf, er, es, fO, et, fP, eu, fQ, ev, ng, nh, fR, ni int32
	var fS, nj, fT, b1, fU, nk, fV, nl, fW, b2, fX, nm, fY, nn, fZ, b3 int32
	var f0, no, f1, np, f2, b4, f3, nq, f4, nr, f5, b5, ns, ew, nt, ex int32
	var nu, ey, f6, ez, f7, eA, f8, nv, cS, nw, f9, nx, ny, nz, ga, nA int32
	var nB, nC, cT, nD, gb, nE, b6, nF, cU, nG, nH, nI, bg, i, S, bh int32
	var bi, T, U, c, gc, nJ, nK, gd, ge, nL, nM, gf, N, gg, gh, gi int32
	var nN, nO, nP, nQ, gj, gk, ao, gl, gm, gn, nR, nS, gp, nT, nU, nV int32
	var gq, nW, gr, nX, nY, gs, gt, nZ, gu, n0, gv, n1, n2, gw, eB, n3 int32
	var gx, n4, eC, n5, b7, gy, gz, n6, n7, n8, gA, V, n9, oa, eD, eE int32
	var gB, gC, gD, gE, bj, gF, b8, gG, gH, gI, gJ, gK, gL, gM, gN, ai int32
	var ob, gO, oc, gP, od, oe, gQ, gR, cV, gS, gT, of, gU, og, gV, oh int32
	var oi, gW, eF, gX, b9, d, gY, oj, eG, ok, ca, gZ, g0, ol, om, on int32
	var g1, W, oo, g2, op, g3, oq, or, ap, g4, g5, g6, g7, g8, os, g9 int32
	var ot, ha, ou, ov, cb, hb, hc, hd, ow, eH, ox, cc, he, hf, oy, oz int32
	var oA, hg, X, oB, hh, oC, hi, oD, oE, Y, cd, hj, hk, oF, oG, ce int32
	var cf, hl, hm, eI, eJ, hn, ho, aq, aj, cW, cX, hp, O, hq, hr, hs int32
	var ht, cg, eK, oH, oI, oJ, oK, hu, hv, hw, hx, hy, hz, oL, eL, oM int32
	var ch, hA, hB, oN, oO, oP, hC, Z, oQ, hD, oR, hE, oS, oT, aa, hF int32
	var hG, oU, oV, ci, cj, hH, hI, eM, eN, hJ, hK, ar, ak, cY, cZ, hL int32
	var P, hM, hN, hO, hP, oW, oX, oY, oZ, hQ, hR, hS, hT, hU, hV, o0 int32
	var eO, o1, ck, hW, hX, o2, o3, o4, hY, ab, o5, o6, cl, cm, hZ, h0 int32
	var eP, eQ, h1, h2, c0, al, as, c1, h3, at, h4, h5, h6, h7, o7, h8 int32
	var o8, h9, o9, pa, ia, ib, ic, id, pb, pc, eR, pd, eS, ie, pe, pf int32
	var ig, pg, ph, ih, pi, ii, pj, pk, ij, pl, ik, pm, pn, il, im, e int32
	var po, eT, eU, pp, pq, D, in, pr, ps, io, ip, iq, ir, is, c2, eV int32
	var eW, eX, eY, eZ, pt, it, iu, iv, iw, ix, iy, iz, iA, iB, e0, pu int32
	var e1, c3, c4, c5, iC, j, c6, cn, e2, q, r, s, ac, pv, pw, iD int32
	var px, e3, iE, e4, iF, e5, iG, e6, iH, iI, py, pz, pA, iJ, iK, n int32
	var c7, iL, pB, pC, iM, iN, c8, iO, pD, e7, c9, iP, pE, iQ, e8, iR int32
	var iS, co, pF, pG, pH, pI, e9, iT, iU, iV, pJ, pK, pL, da, iW, db int32
	var iX, fa, iY, iZ, i0, i1, fb, cp, cq, cr, i2, i3, u, i4, i5, pM int32
	var i6, pN, dc, bk, pO, bl, pP, cs, i7, pQ, pR, i8, i9, ja, jb, jc int32
	var jd, l, p, o, je, jf, jg, jh, ji, jj, pS, jk, pT, jl, pU, pV int32
	var dd, jm, jn, am, pW, pX, jo, jp, au, Q, jq, jr, js, jt, ju, jv int32
	var pY, pZ, p0, p1, p2, jw, fc, p3, jx, jy, jz, ad, p4, jA, p5, p6 int32
	var jB, p7, p8, p9, jC, av, jD, jE, jF, jG, qa, jH, qb, jI, qc, qd int32
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, f, g, h, qe, qf, qg, ae int32
	var qh, jS, qi, jT, qj, qk, aw, de, ql, qm, fd, fe, jU, jV, jW, jX int32
	var bm, jY, df, jZ, qn, ax, j0, ay, j1, j2, j3, j4, j5, j6, ff, j7 int32
	var j8, j9, ka, qo, kb, qp, kc, qq, qr, kd, ke, kf, kg, qs, qt, kh int32
	var qu, ki, qv, qw, qx, qy, kj, qz, bn, af, kk, qA, qB, kl, km, kn int32
	var dg, dh, fg, qC, ko, fh, E, di, ag, ah, qD, qE, kp, qF, fi, kq int32
	var fj, kr, ks, fk, fl, kt, ku, qG, qH, qI, kv, kw, qJ, kx, qK, ky int32
	var qL, qM, kz, kA, kB, kC, qN, kD, qO, kE, qP, qQ, az, kF, qR, qS int32
	var kG, kH, kI, qT, kJ, qU, kK, qV, qW, G, kL, kM, kN, qX, qY, dj int32
	var kO, fm, kP, kQ, kR, kS, kT, H, dk, kU, kV, kW, kX, qZ, q0, bo int32
	var kY, kZ, q1, k0, k1, k2, k3, q2, q3, an, q4, q5, ct, cu, k4, k5 int32
	var fn, fo, k6, k7, aA, dl, cv, dm, k, k8, k9, la, q6, q7, lb, lc int32
	var dn, ld, q8, fp, do, le, q9, lf, fq, lg, lh, cw, ra, rb, rc, rd int32
	var fr, li, lj, lk, re, rf, rg, dp, ll, dq, lm, fs, ln, lo, ft, lp int32
	var lq, cx, cy, cz, lr, ls, v, lt, lu, rh, ri, dr, aB, lv, rj, bp int32
	var rk, cA, lw, rl, rm, lx, ly, lz, lA, lB, lC, R, F, I, rn, lD int32
	var ro, lE, rp, rq, lF, lG, fu, lH, lI, rr, lJ, rs, lK, rt, ru, lL int32
	var lM, lN, lO, rv, lP, rw, lQ, rx, ry, lR, lS, lT, lU, lV, lW, lX int32
	var fv, ds, fw, lY, lZ, l4, fx, rz, rA, rB, rC, rD, aC, aD, aE, aF int32
	var aG, aH, l5, cB, cC, cD, l6, l7, l8, l9, rE, fy, fz, fA, ma, mb int32
	var rF, rG, rH, rI, rJ, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var fB, fC, fD, mc, md, me, cE, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var mf, mg, dN, fE, fF, fG, fH, fI, fJ, fK, fL, mh, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, mi, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, mj, mk, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ml, mm, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var dX, dY, mn, mo, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, mp, mq, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, mr, ms, mt, mu, J, K, L, mv, be, bf, fM, w, x int32
	var y, z, A, B, C, mw, bV, bW, t, bX, bY, cP, bZ, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, mG, d9, mH, mI, ea, mJ, mK, eb, mL, mM int32
	var ec, mN, mO, ed, mP, mQ, ee, mR, mS, ef, mT, mU, eg, mV, mW, fN int32
	var eh, rK, rL, rM, ei, mX, mY, ej, mZ, m0, ek, m1, m2, el, m3, m4 int32
	var em, m5, m6, en, m7, m8, eo, m9, na, ep, nb, nc, nd, cQ, cR int32
	var eq, rN, rO, rP, rQ int64
	_, _, _, _, _, _, _, _ = nI, pI, pL, rd, rg, rD, rJ, rM
	ne = m.G0
	b = ne - 240
	m.G0 = b
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eq
	b0 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nf
	rN = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rQ
	if l3 == 0 {
		goto as
	}
	er = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if er < 0 {
		goto y
	}
	if er == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU + 21592
	nG = m.G15
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_Format(m, nH, cU+102398, b+96)
	a = m.M
m:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ej == 0 {
		goto z
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mZ {
		goto z
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = m0
	if m0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
z:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ek == 0 {
		goto A
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < m1 {
		goto A
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = m2
	if m2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
A:
	el = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if el == 0 {
		goto B
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < m3 {
		goto B
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = m4
	if m4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
B:
	em = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if em == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < m5 {
		goto C
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = m6
	if m6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
C:
	en = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if en == 0 {
		goto D
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m7 {
		goto D
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m8
	if m8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
D:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eo == 0 {
		goto E
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < m9 {
		goto E
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = na
	if na != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ep == 0 {
		goto F
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nb {
		goto F
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = nc
	if nc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
F:
	nd = m.G1
	Fn8113(m, nd+76487, 221, nd+2298)
	a = m.M
	cQ = b
	cR = 0
n:
	m.G0 = cQ + 240
	return cR
y:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ei == 0 {
		goto m
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < mX {
		goto m
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = mY
	if mY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	eh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eh + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh + 21592
	rK = m.G15
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_Format(m, rL, eh+102398, b+128)
	a = m.M
	goto y
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+216))
	U = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gc + 1
bQ:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[82])))
	if nK == 0 {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gd {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gd + 1
bR:
	ge = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	gf = 0
	N = m.Env.PyObject_VectorcallMethod(m, nM, b+160, int32(-2147483646), gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	gi = 232
	if N == 0 {
		be = gf
		bf = gi
		goto d
	}
	nN = m.G23
	if N == nN {
		goto ay
	}
	nO = m.G24
	if N == nO {
		goto ay
	}
	nP = m.G5
	if N != nP {
		goto bS
	}
ay:
	nQ = m.G23
	gl = base.B2i32(N == nQ)
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if gl != 0 {
		goto aw
	}
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[85])))
	gp = 0
	nT = m.G44
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	Fn8148(m, nU, nS, gp)
	a = m.M
	be = gp
	bf = gi
d:
	fM = 0
	w = fM
	x = fM
	y = b
	z = be
	A = i
	B = fM
	C = bf
a:
	mw = m.G1
	Fn8113(m, mw+76487, C, mw+2298)
	a = m.M
	bV = w
	bW = x
	t = y
	bX = 0
	bY = z
	cP = A
	bZ = B
aA:
	if bV == 0 {
		goto H
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < mx {
		goto H
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = my
	if my != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	if bW == 0 {
		goto I
	}
	mz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mz {
		goto I
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = mA
	if mA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if bZ == 0 {
		goto J
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mB {
		goto J
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mC
	if mC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
J:
	if bY == 0 {
		goto K
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < mD {
		goto K
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = mE
	if mE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
K:
	mF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mF {
		goto aB
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = mG
	if mG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+208))
	if d9 == 0 {
		goto L
	}
	mH = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mH {
		goto L
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = mI
	if mI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if ea == 0 {
		goto M
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mJ {
		goto M
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mK
	if mK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
M:
	eb = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if eb == 0 {
		goto N
	}
	mL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mL {
		goto N
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = mM
	if mM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
N:
	ec = *(*int32)(unsafe.Add(a, uint32(t)+220))
	if ec == 0 {
		goto O
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mN {
		goto O
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mO
	if mO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
O:
	ed = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if ed == 0 {
		goto P
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mP {
		goto P
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mQ
	if mQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
P:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+228))
	if ee == 0 {
		goto Q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mR {
		goto Q
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mS
	if mS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+232))
	if ef == 0 {
		goto R
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mT {
		goto R
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = mU
	if mU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
R:
	eg = *(*int32)(unsafe.Add(a, uint32(t)+236))
	if eg == 0 {
		cQ = t
		cR = bX
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < mV {
		cQ = t
		cR = bX
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = mW
	if mW != 0 {
		cQ = t
		cR = bX
		goto n
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	cQ = t
	cR = bX
	goto n
as:
	if l2 != 3 {
		goto bP
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	f6 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < f6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = f6 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < f7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = f7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < f8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = f8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eA
	nv = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(nv)))
	if cS < 1073741824 {
		goto bX
	}
	nw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nw
aC:
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ny
	nz = m.G23
	ga = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < ga {
		goto bY
	}
	nA = m.G23
	*(*int32)(unsafe.Add(a, uint32(nA))) = ga + 1
bY:
	nB = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	nC = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(nC)))
	if cT < 1073741824 {
		goto bZ
	}
	nD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nD
aD:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b6
	nF = m.G23
	bg = nF
	i = b6
	S = b6
	bh = b6
	bi = b6
	goto f
at:
	ev = 0
	ng = m.G1
	nh = Fn8310(m, l3, l1+l2<<2, b+160, ev, b+208, l2, er, ng+78734, ev)
	a = m.M
	if nh < ev {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if fR != 0 {
		b1 = fR
		goto b0
	}
	ni = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fS {
		goto b1
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fS + 1
b1:
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fT
	b1 = fT
b0:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fU != 0 {
		b2 = fU
		goto b2
	}
	nk = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < fV {
		goto b3
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = fV + 1
b3:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fW
	b2 = fW
b2:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if fX != 0 {
		b3 = fX
		goto b4
	}
	nm = m.G23
	fY = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < fY {
		goto b5
	}
	nn = m.G23
	*(*int32)(unsafe.Add(a, uint32(nn))) = fY + 1
b5:
	fZ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fZ
	b3 = fZ
b4:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if f0 != 0 {
		b4 = f0
		goto b6
	}
	no = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < f1 {
		goto b7
	}
	np = m.G5
	*(*int32)(unsafe.Add(a, uint32(np))) = f1 + 1
b7:
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = f2
	b4 = f2
b6:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if f3 != 0 {
		b5 = f3
		goto b8
	}
	nq = m.G5
	f4 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < f4 {
		goto b9
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = f4 + 1
b9:
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = f5
	b5 = f5
b8:
	if 2 < uint32(l2) {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b+208+l2<<2)))
	if ns != 0 {
		goto ca
	}
	fN = l2
	goto G
au:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	fQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < fQ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = fQ + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eu
	goto at
av:
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < fP {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = fP + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et
	goto au
bO:
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < fO {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = fO + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = es
	goto av
ca:
	ew = l2 + 1
	if ew == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b+208+ew<<2)))
	if nt == 0 {
		fN = ew
		goto G
	}
	ex = l2 + 2
	if ex == 3 {
		bg = b3
		i = b1
		S = b2
		bh = b4
		bi = b5
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b+208+ex<<2)))
	if nu == 0 {
		fN = ex
		goto G
	}
	bg = b3
	i = b1
	S = b2
	bh = b4
	bi = b5
	goto f
bX:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f9
	if cS == 1073741823 {
		goto aC
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = cS + 2
	goto aC
bZ:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gb
	if cT == 1073741823 {
		goto aD
	}
	nE = m.G5
	*(*int32)(unsafe.Add(a, uint32(nE))) = cT + 2
	goto aD
aE:
	be = eB
	bf = 235
	goto d
b:
	mv = 0
	w = d
	x = mv
	y = b
	z = J
	A = K
	B = mv
	C = L
	goto a
aF:
	J = eF
	K = i
	L = 239
	goto b
o:
	if bc == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	if bd == 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mt {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mu
	if mu != 0 {
		w = a5
		x = a6
		y = a7
		z = a8
		A = a9
		B = ba
		C = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	w = a5
	x = a6
	y = a7
	z = a8
	A = a9
	B = ba
	C = bb
	goto a
aG:
	mp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < mp {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = mq
	if mq != 0 {
		a5 = dZ
		a6 = d0
		a7 = d1
		a8 = d2
		a9 = d3
		ba = d5
		bb = d6
		bc = d7
		bd = d8
		goto o
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	a5 = dZ
	a6 = d0
	a7 = d1
	a8 = d2
	a9 = d3
	ba = d5
	bb = d6
	bc = d7
	bd = d8
	goto o
p:
	if cK == 0 {
		a5 = cF
		a6 = cG
		a7 = cH
		a8 = cI
		a9 = cJ
		ba = cL
		bb = cM
		bc = cN
		bd = cO
		goto o
	}
	dZ = cF
	d0 = cG
	d1 = cH
	d2 = cI
	d3 = cJ
	d4 = cK
	d5 = cL
	d6 = cM
	d7 = cN
	d8 = cO
	goto aG
aH:
	mn = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mn {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mo
	if mo != 0 {
		cF = dO
		cG = dP
		cH = dQ
		cI = dR
		cJ = dS
		cK = dT
		cL = dV
		cM = dW
		cN = dX
		cO = dY
		goto p
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	cF = dO
	cG = dP
	cH = dQ
	cI = dR
	cJ = dS
	cK = dT
	cL = dV
	cM = dW
	cN = dX
	cO = dY
	goto p
g:
	if bQ == 0 {
		cF = bL
		cG = bM
		cH = b
		cI = bN
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bT
		cO = bU
		goto p
	}
	dO = bL
	dP = bM
	dQ = b
	dR = bN
	dS = bO
	dT = bP
	dU = bQ
	dV = bR
	dW = bS
	dX = bT
	dY = bU
	goto aH
h:
	ml = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ml {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mm
	if mm != 0 {
		bL = aU
		bM = aW
		bN = aX
		bO = aY
		bP = aZ
		bQ = a0
		bR = a1
		bS = a2
		bT = a3
		bU = a4
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bL = aU
	bM = aW
	bN = aX
	bO = aY
	bP = aZ
	bQ = a0
	bR = a1
	bS = a2
	bT = a3
	bU = a4
	goto g
i:
	if bB == 0 {
		bL = bA
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		bT = bJ
		bU = bK
		goto g
	}
	aU = bA
	aV = bB
	aW = bC
	aX = bD
	aY = bE
	aZ = bF
	a0 = bG
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	goto h
j:
	mj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mj {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mk
	if mk != 0 {
		bA = aI
		bB = aJ
		bC = aK
		bD = aM
		bE = aN
		bF = aO
		bG = aP
		bH = aQ
		bI = aR
		bJ = aS
		bK = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bA = aI
	bB = aJ
	bC = aK
	bD = aM
	bE = aN
	bF = aO
	bG = aP
	bH = aQ
	bI = aR
	bJ = aS
	bK = aT
	goto i
e:
	mi = 0
	aI = bq
	aJ = br
	aK = bs
	aL = bt
	aM = bu
	aN = bv
	aO = bw
	aP = bx
	aQ = by
	aR = bz
	aS = mi
	aT = mi
	goto j
T:
	mh = 0
	bq = fE
	br = fF
	bs = fG
	bt = fH
	bu = fI
	bv = fJ
	bw = mh
	bx = mh
	by = fK
	bz = fL
	goto e
aI:
	dN = 0
	fE = d
	fF = dN
	fG = dN
	fH = mf
	fI = dN
	fJ = i
	fK = dN
	fL = mg
	goto T
U:
	J = 0
	K = i
	L = 241
	goto b
q:
	bA = d
	bB = dE
	bC = dF
	bD = dG
	bE = dH
	bF = dI
	bG = dJ
	bH = dK
	bI = dL
	bJ = dM
	bK = 0
	goto i
aJ:
	cE = 0
	dE = md
	dF = me
	dG = cE
	dH = i
	dI = cE
	dJ = cE
	dK = cE
	dL = 241
	dM = cE
	goto q
aK:
	J = cg
	K = i
	L = 243
	goto b
V:
	mc = 0
	aU = d
	aV = n
	aW = q
	aX = r
	aY = e
	aZ = mc
	a0 = j
	a1 = s
	a2 = fC
	a3 = mc
	a4 = fD
	goto h
W:
	fB = 0
	if dw == fB {
		bA = dt
		bB = du
		bC = dv
		bD = dx
		bE = dy
		bF = dz
		bG = dA
		bH = dB
		bI = dC
		bJ = dD
		bK = fB
		goto i
	}
	aI = dt
	aJ = du
	aK = dv
	aL = dw
	aM = dx
	aN = dy
	aO = dz
	aP = dA
	aQ = dB
	aR = dC
	aS = dD
	aT = fB
	goto j
aw:
	nV = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[86])))
	nW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if gr == 0 {
		goto ce
	}
	nX = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, c, gq, U)
	a = m.M
	gs = nX
cf:
	gt = 0
	if gt <= gs {
		goto cg
	}
	be = gt
	bf = 233
	goto d
bS:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gj <= gk {
		gl = gk
		goto bT
	}
	ao = 0
	dt = ao
	du = ao
	dv = ao
	dw = N
	dx = ao
	dy = i
	dz = ao
	dA = ao
	dB = ao
	dC = 232
	dD = gj
	goto W
ce:
	nY = m.Env.PyObject_SetAttr(m, c, gq, U)
	a = m.M
	gs = nY
	goto cf
cg:
	nZ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[87])))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if gv == 0 {
		goto ch
	}
	n1 = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, c, gu, T)
	a = m.M
	gw = n1
ci:
	eB = 0
	if eB <= gw {
		goto cj
	}
	be = eB
	bf = 234
	goto d
ch:
	n2 = m.Env.PyObject_SetAttr(m, c, gu, T)
	a = m.M
	gw = n2
	goto ci
cj:
	n3 = m.G5
	if S != n3 {
		goto ck
	}
	gx = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[88])))
	eC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[89])))
	n5 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, n4, eC, n5)
	a = m.M
	if b7 == 0 {
		goto cl
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		V = b7
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gy + 1
	V = b7
aL:
	n9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oa = m.G28
	if n9 == oa {
		goto cm
	}
	bj = 0
	gF = b + 164
	b8 = V
	gG = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	gH = 0
	gI = Fn8111(m, b8, gF, gG, gH)
	a = m.M
	if bj == gH {
		goto X
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gJ {
		goto X
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gK
	if gK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
X:
	gL = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aM:
	if gI != 0 {
		ai = gI
		goto Y
	}
	be = 0
	bf = 235
	goto d
Y:
	ob = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[90])))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oc)+76))
	if gP == 0 {
		goto co
	}
	od = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, c, gO, ai)
	a = m.M
	gQ = od
cp:
	gR = 0
	if gR <= gQ {
		goto cq
	}
	cV = 0
	fE = gR
	fF = cV
	fG = cV
	fH = ai
	fI = cV
	fJ = i
	fK = cV
	fL = 235
	goto T
ck:
	gN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gN {
		ai = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gN + 1
	ai = S
	goto Y
cl:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cr
	}
	n6 = m.G17
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gz, n7)
	a = m.M
	if n8 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	gA = Fn8120(m, eC)
	a = m.M
	if gA == 0 {
		goto aE
	}
	V = gA
	goto aL
cm:
	eD = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gB {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gB + 1
cs:
	gC = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gC {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gC + 1
ct:
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto aN
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gE
	if gE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bj = eE
	gF = b + 160
	b8 = eD
	gG = 2
	goto cn
co:
	oe = m.Env.PyObject_SetAttr(m, c, gO, ai)
	a = m.M
	gQ = oe
	goto cp
cq:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	of = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[91])))
	og = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(og)+76))
	if gV == 0 {
		goto cu
	}
	oh = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c, gU, bg)
	a = m.M
	gW = oh
cv:
	eF = 0
	if eF <= gW {
		goto cw
	}
	be = eF
	bf = 236
	goto d
cu:
	oi = m.Env.PyObject_SetAttr(m, c, gU, bg)
	a = m.M
	gW = oi
	goto cv
cw:
	gX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gX + 1
cx:
	b9 = b + 164
	d = T
Z:
	gY = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[88])))
	eG = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[92])))
	ok = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eG, ok)
	a = m.M
	if ca == 0 {
		goto cy
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		W = ca
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gZ + 1
	W = ca
aP:
	oo = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[93])))
	op = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if g3 == 0 {
		goto cz
	}
	oq = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, W, g2)
	a = m.M
	ap = oq
cA:
	if ap != 0 {
		goto cB
	}
	mf = W
	mg = 239
	goto aI
aa:
	ma = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ma {
		goto aQ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mb
	if mb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	rF = Fn8344(m)
	a = m.M
	if rF != 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	rG = m.G1
	rH = m.G35
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_Format(m, rI, rG+44210, b+80)
	a = m.M
cC:
	dt = d
	du = 0
	dv = q
	dw = fy
	dx = r
	dy = e
	dz = bk
	dA = j
	dB = s
	dC = 251
	dD = 0
	goto W
aR:
	rE = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, rE, l9)
	a = m.M
	bq = d
	br = l7
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
aS:
	l6 = 0
	aI = d
	aJ = ad
	aK = p
	aL = Q
	aM = o
	aN = e
	aO = l6
	aP = j
	aQ = l
	aR = 252
	aS = l6
	aT = 0
	goto j
k:
	Fn8074(m, cD)
	a = m.M
	dE = cB
	dF = f
	dG = g
	dH = e
	dI = cC
	dJ = af
	dK = h
	dL = 259
	dM = bn
	goto q
c:
	l5 = 0
	dO = d
	dP = aC
	dQ = b
	dR = aD
	dS = e
	dT = aE
	dU = aF
	dV = aG
	dW = aH
	dX = l5
	dY = l5
	goto aH
r:
	qe = m.G5
	if bi == qe {
		goto s
	}
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[94])))
	ae = Fn8110(m, qg)
	a = m.M
	if ae != 0 {
		goto cD
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 254
	goto a
t:
	e2 = 0
	q = e2
	r = e2
	s = e2
	ac = c6
ab:
	if cn != 0 {
		goto cE
	}
	pv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pw = m.G12
	iD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if pv != pw {
		goto cF
	}
	if iD <= ac {
		goto u
	}
	px = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(px+ac<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(e3)))
	if iE < 1073741824 {
		e5 = e3
		iG = iE
		goto aT
	}
	e6 = e3
aU:
	n = e6
	c7 = ac + 1
cG:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pB = m.G29
	if iL == pB {
		goto cH
	}
	pC = m.G12
	if iL != pC {
		goto cI
	}
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iM != 3 {
		co = iM
		goto aV
	}
	iN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iO {
		e7 = iN
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iO + 1
	pD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e7 = pD
cJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iP {
		iQ = e7
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iP + 1
	pE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iQ = pE
cK:
	e8 = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(e8)))
	if iR <= 1073741823 {
		iZ = iR
		i0 = c9
		i1 = c8
		fb = e8
		goto aW
	}
	cp = c9
	cq = c8
	cr = e8
aX:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		l = cp
		p = cq
		o = cr
		goto v
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 == 0 {
		ja = n
		jb = cp
		jc = cq
		jd = cr
		goto aY
	}
	l = cp
	p = cq
	o = cr
v:
	if q == 0 {
		goto ac
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < je {
		goto ac
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jf
	if jf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	if s == 0 {
		goto ad
	}
	jg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jg {
		goto ad
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jh
	if jh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if r == 0 {
		goto ae
	}
	ji = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ji {
		goto ae
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jj
	if jj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	pS = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[95])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if jl == 0 {
		goto cL
	}
	pU = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, c, jk)
	a = m.M
	dd = pU
cM:
	jm = 0
	jn = 252
	if dd != 0 {
		goto cN
	}
	jN = jn
	jO = 0
	jP = jm
cO:
	bL = d
	bM = p
	bN = o
	bO = e
	bP = 0
	bQ = j
	bR = l
	bS = jN
	bT = jO
	bU = jP
	goto g
aZ:
	if 1073741823 < e1 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	iC = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iC
	if iC != 0 {
		j = c3
		c6 = c4
		cn = c5
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = c3
	c6 = c4
	cn = c5
	goto t
cP:
	pu = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = pu
	c3 = c2
	c4 = -1
	c5 = it
	goto aZ
a0:
	e0 = 0
	aU = d
	aV = iv
	aW = e0
	aX = e0
	aY = iw
	aZ = ix
	a0 = iy
	a1 = e0
	a2 = iz
	a3 = iA
	a4 = iB
	goto h
cQ:
	pt = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pt)+112))
	if it != 0 {
		goto cP
	}
	iu = 0
	iv = D
	iw = e
	ix = iu
	iy = c2
	iz = is
	iA = iu
	iB = ir
	goto a0
af:
	eZ = 0
	iv = eV
	iw = eW
	ix = eZ
	iy = eZ
	iz = eX
	iA = eZ
	iB = eY
	goto a0
cR:
	hd = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[88])))
	eH = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[96])))
	ox = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, ow, eH, ox)
	a = m.M
	if cc == 0 {
		goto cS
	}
	he = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < he {
		X = cc
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = he + 1
	X = cc
a1:
	oB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[97])))
	oC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hi == 0 {
		goto cT
	}
	oD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, X, hh)
	a = m.M
	Y = oD
cU:
	if Y != 0 {
		goto cV
	}
	cd = 0
	dZ = d
	d0 = cd
	d1 = b
	d2 = cd
	d3 = i
	d4 = X
	d5 = cd
	d6 = 241
	d7 = cd
	d8 = cd
	goto aG
cy:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 == 0 {
		goto cW
	}
	ol = m.G17
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, g0, om)
	a = m.M
	if on == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g1 = Fn8120(m, eG)
	a = m.M
	if g1 == 0 {
		goto aF
	}
	W = g1
	goto aP
cz:
	or = m.Env.PyObject_GetAttr(m, W, g2)
	a = m.M
	ap = or
	goto cA
cB:
	g4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g4 {
		goto a2
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g5
	if g5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	g6 = m.Env.PyObject_IsInstance(m, d, ap)
	a = m.M
	if g6 == -1 {
		eV = ap
		eW = i
		eX = 239
		eY = 0
		goto af
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g7 {
		goto a3
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g8
	if g8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	if g6 == 0 {
		goto cR
	}
	os = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[98])))
	ot = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if ha == 0 {
		goto cX
	}
	ou = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	cb = ou
cY:
	if cb != 0 {
		goto cZ
	}
	J = 0
	K = i
	L = 240
	goto b
cX:
	ov = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	cb = ov
	goto cY
cZ:
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hb {
		d = cb
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hc
	if hc != 0 {
		d = cb
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = cb
	goto Z
cS:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto c0
	}
	oy = m.G17
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, hf, oz)
	a = m.M
	if oA == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	hg = Fn8120(m, eH)
	a = m.M
	if hg == 0 {
		goto U
	}
	X = hg
	goto a1
cT:
	oE = m.Env.PyObject_GetAttr(m, X, hh)
	a = m.M
	Y = oE
	goto cU
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hj {
		goto a4
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hk
	if hk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	oF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	oG = m.G28
	if oF == oG {
		goto c1
	}
	aq = Y
	aj = 0
	cW = -2147483647
	cX = b9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	hp = 0
	O = Fn8111(m, aq, cX, cW, hp)
	a = m.M
	if aj == hp {
		goto ah
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto ah
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a5:
	cg = 0
	eK = 241
	if O == cg {
		J = cg
		K = i
		L = eK
		goto b
	}
	oH = m.G23
	if O == oH {
		goto a6
	}
	oI = m.G24
	if O == oI {
		goto a6
	}
	oJ = m.G5
	if O != oJ {
		goto c2
	}
a6:
	oK = m.G23
	hw = base.B2i32(O == oK)
c3:
	hx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hx {
		goto a7
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hy
	if hy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	if hw != 0 {
		goto a8
	}
	hz = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[88])))
	eL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[96])))
	oM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, oL, eL, oM)
	a = m.M
	if ch == 0 {
		goto c4
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hA {
		Z = ch
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hA + 1
	Z = ch
a9:
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[99])))
	oR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hE == 0 {
		goto c5
	}
	oS = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, Z, hD)
	a = m.M
	aa = oS
c6:
	if aa != 0 {
		goto c7
	}
	mf = Z
	mg = 241
	goto aI
c1:
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hl + 1
c8:
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hm {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hm + 1
c9:
	eI = 2
	eJ = b + 160
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		aq = ce
		aj = cf
		cW = eI
		cX = eJ
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aq = ce
	aj = cf
	cW = eI
	cX = eJ
	goto ag
c2:
	hu = 0
	hv = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if hv < hu {
		md = O
		me = hu
		goto aJ
	}
	hw = hv
	goto c3
ai:
	po = m.G5
	if bh != po {
		goto da
	}
	eT = 0
	f = eT
	g = eT
	h = eT
	goto r
db:
	pk = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[95])))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(pl)+76))
	if ik == 0 {
		goto dc
	}
	pm = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, c, ij, T)
	a = m.M
	il = pm
dd:
	im = 0
	if im <= il {
		e = i
		goto ai
	}
	J = im
	K = i
	L = 248
	goto b
a8:
	hV = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[88])))
	eO = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[100])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eO, o1)
	a = m.M
	if ck == 0 {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hW {
		ab = ck
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hW + 1
	ab = ck
ba:
	o5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o6 = m.G28
	if o5 == o6 {
		goto df
	}
	c0 = -2147483647
	al = 0
	as = ab
	c1 = b9
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	h3 = 0
	at = Fn8111(m, as, c1, c0, h3)
	a = m.M
	if al == h3 {
		goto ak
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h4 {
		goto ak
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h5
	if h5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	if at != 0 {
		goto dg
	}
	J = 0
	K = i
	L = 243
	goto b
c4:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dh
	}
	oN = m.G17
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hB, oO)
	a = m.M
	if oP == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	hC = Fn8120(m, eL)
	a = m.M
	if hC == 0 {
		J = cg
		K = i
		L = eK
		goto b
	}
	Z = hC
	goto a9
c5:
	oT = m.Env.PyObject_GetAttr(m, Z, hD)
	a = m.M
	aa = oT
	goto c6
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hF {
		goto bc
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hG
	if hG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bc:
	oU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oV = m.G28
	if oU == oV {
		goto di
	}
	ar = aa
	ak = 0
	cY = -2147483647
	cZ = b9
al:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ak
	hL = 0
	P = Fn8111(m, ar, cZ, cY, hL)
	a = m.M
	if ak == hL {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hO {
		goto bd
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hP
	if hP != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	if P == 0 {
		goto U
	}
	oW = m.G23
	if P == oW {
		goto be
	}
	oX = m.G24
	if P == oX {
		goto be
	}
	oY = m.G5
	if P != oY {
		goto dj
	}
be:
	oZ = m.G23
	hS = base.B2i32(P == oZ)
dk:
	hT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hT {
		goto bf
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hU
	if hU != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	if hS == 0 {
		goto db
	}
	goto a8
di:
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hH + 1
dl:
	hI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hI + 1
dm:
	eM = 2
	eN = b + 160
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hJ {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hK
	if hK != 0 {
		ar = ci
		ak = cj
		cY = eM
		cZ = eN
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ar = ci
	ak = cj
	cY = eM
	cZ = eN
	goto al
dj:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hR < hQ {
		md = P
		me = hQ
		goto aJ
	}
	hS = hR
	goto dk
de:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto dn
	}
	o2 = m.G17
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hX, o3)
	a = m.M
	if o4 == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hY = Fn8120(m, eO)
	a = m.M
	if hY == 0 {
		goto aK
	}
	ab = hY
	goto ba
df:
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hZ + 1
do:
	h0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = h0 + 1
dp:
	eP = 2
	eQ = b + 160
	h1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h1 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h2
	if h2 != 0 {
		c0 = eP
		al = cm
		as = cl
		c1 = eQ
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c0 = eP
	al = cm
	as = cl
	c1 = eQ
	goto aj
dg:
	o7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[95])))
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(o8)+76))
	if h9 == 0 {
		goto dq
	}
	o9 = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, c, h8, at)
	a = m.M
	ia = o9
dr:
	ib = 0
	if ib <= ia {
		goto ds
	}
	eV = at
	eW = i
	eX = 243
	eY = ib
	goto af
dq:
	pa = m.Env.PyObject_SetAttr(m, c, h8, at)
	a = m.M
	ia = pa
	goto dr
ds:
	ic = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ic {
		goto bg
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = id
	if id != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	pb = m.G5
	if i != pb {
		e = i
		goto ai
	}
	pc = m.G5
	eR = m.Env.PyList_New(m, int32(1))
	a = m.M
	if eR == 0 {
		J = 0
		K = pc
		L = 245
		goto b
	}
	pd = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[101])))
	ie = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ie {
		ig = eS
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = ie + 1
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[101])))
	ig = pf
dt:
	pg = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	*(*int32)(unsafe.Add(a, uint32(pg))) = ig
	ph = m.G5
	ih = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < ih {
		goto bh
	}
	pi = m.G5
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(pi))) = ii
	if ii != 0 {
		goto bh
	}
	pj = m.G5
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
bh:
	e = eR
	goto ai
dc:
	pn = m.Env.PyObject_SetAttr(m, c, ij, T)
	a = m.M
	il = pn
	goto dd
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[102])))
	D = Fn8111(m, pq, b+164, -2147483647, eU)
	a = m.M
	if D == 0 {
		J = eU
		K = e
		L = 251
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pr = m.G12
	if in == pr {
		goto du
	}
	ps = m.G29
	if in != ps {
		goto dv
	}
du:
	io = *(*int32)(unsafe.Add(a, uint32(D)))
	if io <= 1073741823 {
		goto dw
	}
	j = D
	c6 = 0
	cn = 0
	goto t
dv:
	ir = 0
	is = 251
	c2 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if c2 != 0 {
		goto cQ
	}
	eV = D
	eW = e
	eX = is
	eY = ir
	goto af
dw:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ip
	iq = 0
	e1 = ip
	c3 = D
	c4 = iq
	c5 = iq
	goto aZ
u:
	iJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iJ {
		f = q
		g = r
		h = s
		goto r
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iK
	if iK != 0 {
		f = q
		g = r
		h = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = q
	g = r
	h = s
	goto r
cE:
	iH = m.T0[cn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if iH != 0 {
		n = iH
		c7 = ac
		goto cG
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto u
	}
	py = m.G30
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn8149(m, iI, pz)
	a = m.M
	if pA != 0 {
		goto dx
	}
	aC = q
	aD = r
	aE = 0
	aF = j
	aG = s
	aH = 251
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(e5))) = iG + 1
	e6 = e5
	goto aU
cF:
	if iD <= ac {
		goto u
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(j+16+ac<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iF {
		e6 = e4
		goto aU
	}
	e5 = e4
	iG = iF
	goto aT
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aY:
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
	l = jb
	p = jc
	o = jd
	goto v
dy:
	i4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i4 {
		goto bi
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i5
	if i5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bi:
	pM = m.G1
	i6 = 0
	pN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(pN)+112))
	bk = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bk != 0 {
		goto dz
	}
	fy = i6
	fz = pM + 21592
	fA = 0
	goto aa
bj:
	fC = 251
	fD = 0
	goto V
cI:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dy
	}
	goto bj
aW:
	*(*int32)(unsafe.Add(a, uint32(fb))) = iZ + 1
	cp = i0
	cq = i1
	cr = fb
	goto aX
dA:
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iW {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iW + 1
dB:
	db = *(*int32)(unsafe.Add(a, uint32(n)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iX {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iX + 1
dC:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741824 <= iY {
		cp = db
		cq = da
		cr = fa
		goto aX
	}
	iZ = iY
	i0 = db
	i1 = da
	fb = fa
	goto aW
aV:
	if co < 4 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	pF = m.G1
	pG = m.G35
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_Format(m, pH, pF+102482, b+48)
	a = m.M
	goto bj
cH:
	iS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iS == 3 {
		goto dA
	}
	co = iS
	goto aV
dD:
	e9 = 0
	iT = 251
	if co < e9 {
		fC = iT
		fD = e9
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	iU = m.G1
	if co == 1 {
		goto dE
	}
	iV = 21592
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iU + iV
	pJ = m.G35
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = m.Env.PyErr_Format(m, pK, iU+44210, b+64)
	a = m.M
	fC = iT
	fD = e9
	goto V
dE:
	iV = 102944
	goto dF
dz:
	pO = m.G1
	bl = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bl == 0 {
		fy = i6
		fz = pO + 102944
		fA = 1
		goto aa
	}
	pP = m.G1
	cs = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if cs == 0 {
		fy = bl
		fz = pP + 21592
		fA = 2
		goto aa
	}
	i7 = 0
	pQ = m.T0[dc].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	pR = Fn8343(m, pQ, 3)
	a = m.M
	if !(i7 <= pR) {
		aI = d
		aJ = i7
		aK = q
		aL = bl
		aM = r
		aN = e
		aO = bk
		aP = j
		aQ = s
		aR = 251
		aS = cs
		aT = u
		goto j
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i8 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i9
	if i9 != 0 {
		l = bl
		p = bk
		o = cs
		goto v
	}
	ja = u
	jb = bl
	jc = bk
	jd = cs
	goto aY
cL:
	pV = m.Env.PyObject_GetAttr(m, c, jk)
	a = m.M
	dd = pV
	goto cM
dG:
	jQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jQ {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jR
	if jR != 0 {
		q = p
		r = o
		s = l
		ac = c7
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	q = p
	r = o
	s = l
	ac = c7
	goto ab
cN:
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am != 0 {
		goto dH
	}
	jq = dd
	jr = 0
dI:
	aU = d
	aV = jq
	aW = p
	aX = o
	aY = e
	aZ = 0
	a0 = j
	a1 = l
	a2 = jn
	a3 = jr
	a4 = jm
	goto h
bk:
	jN = 252
	jO = jL
	jP = jM
	goto cO
dJ:
	js = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < js {
		goto bl
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jt
	if jt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ju {
		goto bm
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jv
	if jv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	pY = m.G1
	pZ = m.G5
	p0 = m.G15
	if o != pZ {
		goto dK
	}
	l7 = 0
	l8 = p0
	l9 = pY + 55479
	goto aR
dH:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = dd
	pW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pX = m.G29
	if pW != pX {
		goto dL
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jo {
		au = l
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jo + 1
	au = l
bn:
	Q = m.Env.PyNumber_Add(m, am, au)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	jq = au
	jr = am
	goto dI
dL:
	jp = m.Env.PySequence_Tuple(m, l)
	a = m.M
	if jp != 0 {
		au = jp
		goto bn
	}
	jL = am
	jM = 0
	goto bk
dK:
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p2 = m.G9
	if p1 != p2 {
		goto dM
	}
	jw = m.Env.PyDict_Copy(m, o)
	a = m.M
	if jw != 0 {
		ad = jw
		goto bo
	}
	jy = 0
	jz = 252
dN:
	bq = d
	br = jy
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = jz
	goto e
bo:
	p4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(p4)+64))
	if jA == 0 {
		goto dO
	}
	p5 = m.G1
	p6 = m.Env.Py_EnterRecursiveCall(m, p5+10679)
	a = m.M
	if p6 != 0 {
		goto aS
	}
	jB = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, p, Q, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jB != 0 {
		av = jB
		goto bp
	}
	p7 = m.G1
	p8 = m.G16
	p9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p9 != 0 {
		goto aS
	}
	l7 = ad
	l8 = p8
	l9 = p7 + 42561
	goto aR
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fc
	p3 = m.G9
	jx = Fn8111(m, p3, b+164, -2147483647, fc)
	a = m.M
	if jx != 0 {
		ad = jx
		goto bo
	}
	jy = fc
	jz = 252
	goto dN
bp:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jD {
		goto bq
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jE
	if jE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bq:
	jF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jF {
		goto br
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jG
	if jG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	qa = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[95])))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(qb)+76))
	if jI == 0 {
		goto dP
	}
	qc = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, c, jH, av)
	a = m.M
	jJ = qc
dQ:
	jK = 0
	if jK <= jJ {
		goto dG
	}
	jL = av
	jM = jK
	goto bk
dO:
	jC = m.Env.PyObject_Call(m, p, Q, ad)
	a = m.M
	if jC != 0 {
		av = jC
		goto bp
	}
	bq = d
	br = ad
	bs = p
	bt = Q
	bu = o
	bv = e
	bw = 0
	bx = j
	by = l
	bz = 252
	goto e
dP:
	qd = m.Env.PyObject_SetAttr(m, c, jH, av)
	a = m.M
	jJ = qd
	goto dQ
s:
	qs = m.G5
	if e != qs {
		goto dR
	}
	qt = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[103])))
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+76))
	if ki == 0 {
		goto dS
	}
	qv = m.G5
	qw = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, c, kh, qv)
	a = m.M
	kj = qw
dT:
	qz = m.G5
	if 0 <= kj {
		goto l
	}
	w = d
	x = f
	y = b
	z = g
	A = qz
	B = h
	C = 257
	goto a
cD:
	qh = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[95])))
	qi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jT == 0 {
		goto dU
	}
	qj = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, c, jS)
	a = m.M
	aw = qj
dV:
	if aw != 0 {
		goto dW
	}
	de = 0
	aU = d
	aV = ae
	aW = f
	aX = g
	aY = e
	aZ = de
	a0 = de
	a1 = h
	a2 = 254
	a3 = de
	a4 = de
	goto h
dU:
	qk = m.Env.PyObject_GetAttr(m, c, jS)
	a = m.M
	aw = qk
	goto dV
dW:
	ql = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qm = m.G28
	if ql == qm {
		goto dX
	}
	bm = ae
	jY = -2147483647
	df = 0
	jZ = b9
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	qn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[104])))
	if ax == 0 {
		j7 = bm
		j8 = aw
		j9 = df
		goto dZ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j0 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0 + 1
d0:
	ay = m.Env.PyObject_Vectorcall(m, bm, jZ, jY, ax)
	a = m.M
	Fn8074(m, df)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < j1 {
		goto bs
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = j2
	if j2 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	j3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j3 {
		goto bt
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j4
	if j4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bt:
	j5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j5 {
		goto bu
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = j6
	if j6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bu:
	if ay != 0 {
		goto d1
	}
	ff = 0
	j7 = ff
	j8 = ff
	j9 = ff
dZ:
	ka = 0
	dt = d
	du = j7
	dv = f
	dw = j8
	dx = g
	dy = e
	dz = ka
	dA = ka
	dB = h
	dC = 254
	dD = j9
	goto W
dX:
	fd = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < jU {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = jU + 1
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < jV {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = jV + 1
d3:
	jW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jW {
		goto bv
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jX
	if jX != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bv:
	bm = fd
	jY = 2
	df = fe
	jZ = b + 160
	goto dY
d1:
	qo = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[95])))
	qp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(qp)+76))
	if kc == 0 {
		goto d4
	}
	qq = m.T0[kc].(func(*base.Module, int32, int32, int32) int32)(m, c, kb, ay)
	a = m.M
	kd = qq
d5:
	ke = 0
	if ke <= kd {
		goto d6
	}
	aC = f
	aD = g
	aE = ke
	aF = ay
	aG = h
	aH = 254
	goto c
d4:
	qr = m.Env.PyObject_SetAttr(m, c, kb, ay)
	a = m.M
	kd = qr
	goto d5
d6:
	kf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kf {
		goto s
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kg
	if kg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto s
l:
	k3 = 263
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[105])))
	an = Fn8110(m, q3)
	a = m.M
	if an == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	q5 = m.G28
	if q4 == q5 {
		goto d7
	}
	aA = an
	dl = -2147483647
	cv = 0
	dm = b9
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	k = Fn8111(m, aA, dm, dl, 0)
	a = m.M
	Fn8074(m, cv)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k8 {
		goto bw
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k9
	if k9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	if k == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = k3
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q6 = m.G29
	if la == q6 {
		goto d8
	}
	q7 = m.G12
	if la != q7 {
		goto d9
	}
	lb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lb != 3 {
		cw = lb
		goto bx
	}
	lc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ld {
		fp = lc
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ld + 1
	q8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fp = q8
ea:
	do = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	le = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < le {
		lf = fp
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = le + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	lf = q9
eb:
	fq = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	lg = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lg <= 1073741823 {
		lo = dn
		ft = fq
		lp = do
		lq = lg
		goto by
	}
	cx = dn
	cy = fq
	cz = do
bz:
	lr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lr {
		R = cx
		F = cy
		I = cz
		goto w
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ls
	if ls == 0 {
		lz = cx
		lA = cy
		lB = cz
		lC = k
		goto bA
	}
	R = cx
	F = cy
	I = cz
w:
	rn = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[106])))
	ro = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(ro)+76))
	if lE == 0 {
		goto ec
	}
	rp = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, c, lD, R)
	a = m.M
	lF = rp
ed:
	lG = 0
	fu = 263
	if lF < lG {
		bq = d
		br = R
		bs = f
		bt = F
		bu = g
		bv = e
		bw = I
		bx = lG
		by = h
		bz = fu
		goto e
	}
	lH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lH {
		goto bB
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = lI
	if lI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bB:
	rr = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[107])))
	rs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(rs)+76))
	if lK == 0 {
		goto ee
	}
	rt = m.T0[lK].(func(*base.Module, int32, int32, int32) int32)(m, c, lJ, I)
	a = m.M
	lL = rt
ef:
	lM = 0
	if lM <= lL {
		goto eg
	}
	bq = d
	br = lM
	bs = f
	bt = F
	bu = g
	bv = e
	bw = I
	bx = 0
	by = h
	bz = fu
	goto e
dR:
	bn = 0
	af = m.Env.PySet_New(m, bn)
	a = m.M
	if af == bn {
		cB = bn
		cC = bn
		cD = bn
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qA = m.G12
	if kk == qA {
		goto eh
	}
	qB = m.G29
	if kk != qB {
		goto ei
	}
eh:
	kl = 0
	km = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < km {
		fh = kl
		E = e
		di = kl
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = km + 1
	kn = 0
	fh = kn
	E = e
	di = kn
bC:
	ag = fh
	ah = 0
ao:
	if di != 0 {
		goto ej
	}
	qD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	qE = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if qD != qE {
		goto ek
	}
	if kp <= ag {
		goto x
	}
	qF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(qF+ag<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(fi)))
	if kq < 1073741824 {
		ks = kq
		fk = fi
		goto bD
	}
	fl = fi
bE:
	H = fl
	dk = ag + 1
el:
	if ah == 0 {
		goto ap
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kU {
		goto ap
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kV
	if kV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	kW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kW {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kW + 1
em:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kX
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	bo = m.Env.PyObject_VectorcallMethod(m, q0, b+160, int32(-2147483647), kX)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kY {
		goto bF
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kZ
	if kZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bF:
	if bo != 0 {
		goto en
	}
	k0 = 0
eo:
	cB = E
	cC = k0
	cD = H
	goto k
dS:
	qx = m.G5
	qy = m.Env.PyObject_SetAttr(m, c, kh, qx)
	a = m.M
	kj = qy
	goto dT
ei:
	dg = 0
	dh = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dh == dg {
		cB = dg
		cC = dg
		cD = dg
		goto k
	}
	fg = 0
	qC = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(qC)+112))
	if ko == fg {
		cB = dh
		cC = fg
		cD = fg
		goto k
	}
	fh = -1
	E = dh
	di = ko
	goto bC
x:
	kv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kv {
		goto bG
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kw
	if kw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bG:
	Fn8074(m, ah)
	a = m.M
	qJ = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[103])))
	qK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if ky == 0 {
		goto ep
	}
	qL = m.T0[ky].(func(*base.Module, int32, int32, int32) int32)(m, c, kx, af)
	a = m.M
	kz = qL
eq:
	kA = 0
	if kA <= kz {
		goto er
	}
	aC = f
	aD = g
	aE = kA
	aF = af
	aG = h
	aH = 259
	goto c
ej:
	kt = m.T0[di].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if kt != 0 {
		H = kt
		dk = ag
		goto el
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto x
	}
	qG = m.G30
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	qI = Fn8149(m, ku, qH)
	a = m.M
	if qI != 0 {
		goto es
	}
	cB = E
	cC = 0
	cD = ah
	goto k
bD:
	*(*int32)(unsafe.Add(a, uint32(fk))) = ks + 1
	fl = fk
	goto bE
ek:
	if kp <= ag {
		goto x
	}
	fj = *(*int32)(unsafe.Add(a, uint32(E+16+ag<<2)))
	kr = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kr {
		fl = fj
		goto bE
	}
	ks = kr
	fk = fj
	goto bD
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ep:
	qM = m.Env.PyObject_SetAttr(m, c, kx, af)
	a = m.M
	kz = qM
	goto eq
er:
	kB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kB {
		goto bH
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kC
	if kC != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bH:
	qN = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[103])))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(qO)+72))
	if kE == 0 {
		goto et
	}
	qP = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	az = qP
eu:
	if az != 0 {
		goto ev
	}
	w = d
	x = f
	y = b
	z = g
	A = e
	B = h
	C = 260
	goto a
et:
	qQ = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	az = qQ
	goto eu
ev:
	kF = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[101])))
	kG = m.Env.PySequence_Contains(m, az, qS)
	a = m.M
	if !(kF <= kG) {
		aC = f
		aD = g
		aE = kF
		aF = az
		aG = h
		aH = 260
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		goto bI
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bI:
	if kG != 1 {
		goto l
	}
	qT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[103])))
	qU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if kK == 0 {
		goto ew
	}
	qV = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, c, kJ)
	a = m.M
	G = qV
ex:
	kL = 261
	if G == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kM {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kM + 1
ey:
	kN = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	dj = m.Env.PyObject_VectorcallMethod(m, qY, b+160, int32(-2147483646), int32(0))
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kO {
		goto aq
	}
	fm = kO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		kQ = fm
		goto ez
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aq
	}
	kQ = kP
ez:
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kR
	if kR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	if dj == 0 {
		w = d
		x = f
		y = b
		z = g
		A = e
		B = h
		C = kL
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kS {
		goto l
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kT
	if kT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto l
ew:
	qW = m.Env.PyObject_GetAttr(m, c, kJ)
	a = m.M
	G = qW
	goto ex
eA:
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < k1 {
		ag = dk
		ah = H
		goto ao
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = k2
	if k2 != 0 {
		ag = dk
		ah = H
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ag = dk
	ah = H
	goto ao
en:
	q1 = m.Env.PySet_Add(m, af, bo)
	a = m.M
	if q1 == 0 {
		goto eA
	}
	k0 = bo
	goto eo
d7:
	ct = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k4 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k4 + 1
eB:
	k5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k5 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = k5 + 1
eC:
	fn = 2
	fo = b + 160
	k6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k6 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k7
	if k7 != 0 {
		aA = ct
		dl = fn
		cv = cu
		dm = fo
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aA = ct
	dl = fn
	cv = cu
	dm = fo
	goto an
ar:
	lY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lY {
		goto bJ
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lZ
	if lZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bJ:
	l4 = 263
	fx = 0
	rz = Fn8344(m)
	a = m.M
	if rz == fx {
		goto eD
	}
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
bA:
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	R = lz
	F = lA
	I = lB
	goto w
eE:
	lt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lt {
		goto bK
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lu
	if lu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bK:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ri)+112))
	aB = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aB != 0 {
		goto eF
	}
	lv = 0
	fv = rh + 21592
	ds = lv
	fw = lv
	goto ar
bL:
	aC = f
	aD = g
	aE = 0
	aF = k
	aG = h
	aH = 263
	goto c
d9:
	v = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if v != 0 {
		goto eE
	}
	goto bL
by:
	*(*int32)(unsafe.Add(a, uint32(ft))) = lq + 1
	cx = lo
	cy = ft
	cz = lp
	goto bz
eG:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ll = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ll {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = ll + 1
eH:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	lm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lm {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lm + 1
eI:
	fs = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ln = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741824 <= ln {
		cx = dp
		cy = fs
		cz = dq
		goto bz
	}
	lo = dp
	ft = fs
	lp = dq
	lq = ln
	goto by
bx:
	if cw < 4 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	ra = m.G1
	rb = m.G35
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+102482, b)
	a = m.M
	goto bL
d8:
	lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if lh == 3 {
		goto eG
	}
	cw = lh
	goto bx
eJ:
	fr = 0
	li = 263
	if cw < fr {
		aC = f
		aD = g
		aE = fr
		aF = k
		aG = h
		aH = li
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw
	lj = m.G1
	if cw == 1 {
		goto eK
	}
	lk = 21592
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lj + lk
	re = m.G35
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, lj+44210, b+16)
	a = m.M
	aC = f
	aD = g
	aE = fr
	aF = k
	aG = h
	aH = li
	goto c
eK:
	lk = 102944
	goto eL
eF:
	rj = m.G1
	bp = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bp == 0 {
		fv = rj + 102944
		ds = 0
		fw = 1
		goto ar
	}
	rk = m.G1
	cA = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cA == 0 {
		fv = rk + 21592
		ds = bp
		fw = 2
		goto ar
	}
	lw = 0
	rl = m.T0[dr].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rm = Fn8343(m, rl, 3)
	a = m.M
	if !(lw <= rm) {
		aI = d
		aJ = aB
		aK = f
		aL = cA
		aM = g
		aN = e
		aO = bp
		aP = lw
		aQ = h
		aR = 263
		aS = v
		aT = 0
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lx {
		R = aB
		F = cA
		I = bp
		goto w
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ly
	if ly != 0 {
		R = aB
		F = cA
		I = bp
		goto w
	}
	lz = aB
	lA = cA
	lB = bp
	lC = v
	goto bA
ec:
	rq = m.Env.PyObject_SetAttr(m, c, lD, R)
	a = m.M
	lF = rq
	goto ed
ee:
	ru = m.Env.PyObject_SetAttr(m, c, lJ, I)
	a = m.M
	lL = ru
	goto ef
eg:
	lN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lN {
		goto bM
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lO
	if lO != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	rv = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[111])))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rw)+76))
	if lQ == 0 {
		goto eM
	}
	rx = m.T0[lQ].(func(*base.Module, int32, int32, int32) int32)(m, c, lP, F)
	a = m.M
	lR = rx
eN:
	lS = 0
	if lR < lS {
		fE = d
		fF = lS
		fG = f
		fH = F
		fI = g
		fJ = e
		fK = h
		fL = fu
		goto T
	}
	lT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lT {
		goto bN
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lU
	if lU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	lV = m.G5
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < lW {
		bV = d
		bW = f
		t = b
		bX = lV
		bY = g
		cP = e
		bZ = h
		goto aA
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = lW + 1
	bV = d
	bW = f
	t = b
	bX = lX
	bY = g
	cP = e
	bZ = h
	goto aA
eM:
	ry = m.Env.PyObject_SetAttr(m, c, lP, F)
	a = m.M
	lR = ry
	goto eN
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv
	rA = m.G1
	rB = m.G35
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+44210, b+32)
	a = m.M
	dE = aB
	dF = f
	dG = g
	dH = e
	dI = ds
	dJ = fx
	dK = h
	dL = l4
	dM = 0
	goto q
}
func Fn10550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fP, qQ, b, hQ, hR, qR, qS, qT, qU, hS, hT, hU, qV, qW, qX, qY int32
	var hV, hW, hX, hY, hZ, qZ, fQ, q0, cg, h0, h1, q1, q2, q3, h2, ac int32
	var q4, q5, fR, fS, h3, h4, h5, h6, h7, ch, h8, bc, y, h9, ia, ib int32
	var ic, id, q6, q7, ie, ig, eq, ih, q8, fT, er, ii, q9, ij, fU, ik int32
	var il, ci, ra, rb, rc, rd, fV, im, in, io, re, rf, rg, es, ip, et int32
	var iq, fW, ir, is, fX, it, iu, cj, ck, cl, iv, iw, F, ix, iy, rh int32
	var ri, eu, bd, iz, rj, be, rk, cm, iA, rl, rm, I, iB, iC, iD, iE int32
	var iF, iG, c, p, o, iH, iI, iJ, iK, iL, rn, fY, ro, cn, iM, iN int32
	var rp, rq, rr, iO, ad, rs, rt, fZ, f0, iP, iQ, iR, iS, co, bf, iT int32
	var iU, ru, t, iV, iW, iX, iY, ev, iZ, rv, rw, i0, i1, ew, i2, rx int32
	var f1, ex, i3, ry, f2, ey, i4, rz, f3, ez, i5, rA, i6, f4, i7, i8 int32
	var cp, rB, rC, rD, rE, f5, i9, ja, jb, rF, rG, rH, eA, jc, eB, jd int32
	var eC, je, eD, jf, f6, jg, jh, ji, f7, jj, jk, jl, cq, cr, cs, ct int32
	var cu, jm, jn, C, jo, jp, rI, rJ, bg, bh, eE, rK, f8, ai, jq, rL int32
	var aq, rM, bi, rN, cv, jr, rO, rP, ae, js, jt, ju, jv, jw, jx, jy int32
	var jz, g, i, j, e, h, jA, rQ, f9, rR, cw, jB, jC, rS, rT, rU int32
	var jD, af, rV, rW, ga, gb, jE, jF, jG, jH, cx, bj, jI, jJ, rX, u int32
	var jK, jL, jM, jN, jO, rY, rZ, jP, jQ, eF, jR, r0, gc, eG, jS, r1 int32
	var gd, eH, jT, r2, ge, eI, jU, r3, jV, gf, jW, jX, cy, r4, r5, r6 int32
	var r7, gg, jY, jZ, j0, r8, r9, sa, eJ, j1, eK, j2, eL, j3, eM, j4 int32
	var gh, j5, j6, j7, j8, j9, ka, gi, cz, cA, cB, cC, cD, kb, kc, D int32
	var kd, ke, sb, sc, bk, bl, eN, sd, gj, aj, kf, se, ar, sf, bm, sg int32
	var cE, kg, sh, si, eO, kh, ki, kj, kk, kl, km, kn, ko, d, bn, z int32
	var l, k, sj, kp, sk, kq, sl, kr, sm, f, ks, gk, kt, sn, so, sp int32
	var ku, sq, kv, kw, kx, sr, ss, bo, ky, kz, kA, kB, kC, st, su, cF int32
	var cG, kD, kE, gl, gm, kF, kG, as, cH, eP, eQ, kH, kI, kJ, kK, sv int32
	var kL, kM, kN, sw, sx, bp, kO, kP, kQ, kR, sy, sz, sA, sB, kS, kT int32
	var kU, kV, sC, sD, ak, sE, sF, gn, gp, kW, kX, kY, kZ, cI, k0, gq int32
	var k1, cJ, k2, k3, sG, sH, cK, cL, k4, k5, gr, gs, k6, k7, at, eR int32
	var cM, eS, k8, k9, la, lb, lc, ld, le, lf, lg, q, sI, sJ, sK, sL int32
	var lh, li, lj, eT, lk, ll, sM, lm, sN, ln, sO, lo, sP, sQ, lp, sR int32
	var lq, sS, lr, sT, al, am, ls, sU, sV, an, sW, sX, gt, gu, lt, lu int32
	var lv, lw, cN, lx, gv, ly, cO, lz, lA, sY, sZ, cP, cQ, lB, lC, gw int32
	var gx, lD, lE, au, eU, eV, cR, lF, lG, lH, lI, lJ, gy, gz, lK, s0 int32
	var gA, s1, r, bq, lL, s2, s3, lM, lN, lO, lP, s4, lQ, gB, lR, lS int32
	var lT, s5, s6, A, s7, lU, s8, s9, ta, tb, cS, gC, lV, lW, tc, lX int32
	var td, te, tf, tg, th, lY, ti, lZ, tj, cT, l3, l4, tk, l5, eW, l6 int32
	var l7, eX, l8, tl, l9, tm, ma, mb, tn, mc, to, br, md, J, me, mf int32
	var mg, gD, mh, mi, mj, tp, tq, cU, mk, tr, ml, ts, tt, bs, mm, mn int32
	var mo, tu, mp, mq, mr, s, gE, w, ms, tv, tw, mt, mu, mv, eY, tx int32
	var mw, gF, gG, eZ, G, aa, E, ty, tz, tA, tB, gH, mx, tC, gI, my int32
	var mz, gJ, gK, mA, mB, tD, tE, tF, mC, mD, v, tG, mE, tH, tI, tJ int32
	var tK, cV, gL, mF, mG, tL, mH, tM, tN, tO, tP, tQ, mI, tR, mJ, tS int32
	var cW, mK, mL, tT, mM, gM, mN, mO, tU, tV, mP, mQ, mR, mS, gN, mT int32
	var mU, mV, mW, tW, tX, tY, mX, gO, tZ, t0, ab, t1, t2, B, mY, t3 int32
	var t4, t5, t6, mZ, m0, av, m1, t7, gP, m2, t8, t9, ag, ua, ub, gQ int32
	var gR, m3, m4, m5, m6, m7, gS, cX, m8, cY, m9, na, nb, nc, uc, ud int32
	var cZ, c0, nd, ne, gT, gU, nf, ng, aw, e0, c1, e1, nh, ni, nj, nk int32
	var nl, bt, x, nm, ue, uf, nn, bu, no, ug, np, uh, ui, uj, c2, bv int32
	var uk, ul, um, e2, nq, nr, ns, un, uo, up, nt, nu, uq, gV, ur, us int32
	var ut, uu, uv, uw, nv, ux, uy, uz, uA, c3, gW, nw, nx, uB, ny, uC int32
	var uD, uE, uF, uG, nz, uH, nA, uI, c4, nB, nC, uJ, nD, nE, uK, gX int32
	var nF, nG, nH, nI, e3, e4, e5, uL, uM, uN, uO, uP, nJ, nK, nL, gY int32
	var gZ, g0, e6, e7, nM, nN, nO, g1, c5, nP, nQ, nR, nS, nT, nU, nV int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, c6 int32
	var ob, oc, od, oe, of, og, oh, oi, g2, oj, ok, ol, g3, bw, bx, by int32
	var om, c7, c8, c9, da, db, on, oo, uQ, uR, uS, uT, uU, ah, g4, g5 int32
	var g6, ao, dc, dd, de, df, dg, op, oq, uV, uW, uX, uY, uZ, g7, g8 int32
	var or, H, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, os, g9, ha, hb, ot, ou, u0, u1, u2, u3, u4, ov, hc, hd, he int32
	var hf, hg, hh, hi, hj, n, dh, di, dj, ax, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, ow, ox, hk, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, oy, oz, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, hl, oA, oB, hm, hn, ho, oC, oD, oE, oF, oG, oH, dX int32
	var oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, dY, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int32
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, hp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, pK, pL, e8, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, e9, fa, aU, fb, fc, aV, fd, aW, aX int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, p9, qa, qb int32
	var qc, qd, qe, qf, qg, fr, fs, ft, fu, fv, fw, fx, fy, hM, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, qh, hN, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, qi, qj, aY, fI int32
	var fJ, aZ, a0, a1, a2, fK, fL, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, ek, qM, cf, el int32
	var em, en, u5, hO, fM, fN, fO, hP, qN, ap, eo, ep, qO, qP int32
	_, _, _, _, _, _, _, _, _, _ = rd, rg, rE, rH, r7, sa, uP, uU, uZ, u4
	fP = 0
	qQ = m.G0
	b = qQ - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fP
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ + 1
bT:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hR + 1
bU:
	qR = m.G23
	if l0 == qR {
		goto ao
	}
	qS = m.G24
	if l0 == qS {
		goto ao
	}
	qT = m.G5
	if l0 != qT {
		goto bV
	}
ao:
	qU = m.G23
	hT = base.B2i32(l0 == qU)
bW:
	if hT != 0 {
		goto bX
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hU <= 1073741823 {
		goto bY
	}
	cf = l0
	el = l1
	em = b
	en = l1
y:
	if cf == 0 {
		ap = el
		eo = em
		ep = en
		goto i
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	hO = cf
	fM = el
	fN = em
	fO = en
	hP = u5
bZ:
	if 1073741823 < hP {
		ap = fM
		eo = fN
		ep = fO
		goto i
	}
	qN = hP + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qN
	if qN != 0 {
		ap = fM
		eo = fN
		ep = fO
		goto i
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	ap = fM
	eo = fN
	ep = fO
i:
	if ap == 0 {
		goto z
	}
	qO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qO {
		goto z
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qP
	if qP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	m.G0 = eo + 208
	return ep
c:
	qM = m.G1
	Fn10340(m, qM+39966, ek, qM+2409)
	a = m.M
	cf = l0
	el = l1
	em = b
	en = 0
	goto y
bV:
	hS = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if 0 <= hS {
		hT = hS
		goto bW
	}
	ek = 700
	goto c
bX:
	qV = m.G23
	if l1 == qV {
		goto ap
	}
	qW = m.G24
	if l1 == qW {
		goto ap
	}
	qX = m.G5
	if l1 != qX {
		goto b0
	}
ap:
	qY = m.G23
	hW = base.B2i32(l1 == qY)
b1:
	if hW != 0 {
		goto b2
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hX <= 1073741823 {
		goto b3
	}
	ap = l1
	eo = b
	ep = l0
	goto i
bY:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hU + 1
	cf = l0
	el = l1
	em = b
	en = l1
	goto y
b0:
	hV = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto b1
	}
	ek = 702
	goto c
b2:
	hZ = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[112])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[113])))
	q0 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, qZ, fQ, q0)
	a = m.M
	if cg == 0 {
		goto b4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h0 {
		ac = cg
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = h0 + 1
	ac = cg
aq:
	q4 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q5 = m.G28
	if q4 == q5 {
		goto b5
	}
	h7 = b + 164
	ch = ac
	h8 = -2147483646
	bc = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	y = Fn10330(m, ch, h7, h8)
	a = m.M
	if bc == 0 {
		goto A
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h9 {
		goto A
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ia
	if ia != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	ib = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ib {
		goto ar
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ic
	if ic != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ar:
	if y != 0 {
		goto b7
	}
	ek = 705
	goto c
b3:
	hY = hX + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
	hO = l0
	fM = l1
	fN = b
	fO = l0
	hP = hY
	goto bZ
b4:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto as
	}
	q1 = m.G17
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, h1, q2)
	a = m.M
	if q3 != 0 {
		goto b8
	}
	ek = 705
	goto c
as:
	h2 = Fn10347(m, fQ)
	a = m.M
	if h2 != 0 {
		ac = h2
		goto aq
	}
	ek = 705
	goto c
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < h3 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = h3 + 1
b9:
	h4 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < h4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = h4 + 1
ca:
	h5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h5 {
		goto at
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h6
	if h6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	h7 = b + 160
	ch = fR
	h8 = 3
	bc = fS
	goto b6
b7:
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q6 = m.G29
	if id == q6 {
		goto cb
	}
	q7 = m.G12
	if id != q7 {
		goto cc
	}
	ie = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ie != 3 {
		ci = ie
		goto au
	}
	ig = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ih {
		fT = ig
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = ih + 1
	q8 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fT = q8
cd:
	er = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ii {
		ij = fT
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ii + 1
	q9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ij = q9
ce:
	fU = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(fU)))
	if ik <= 1073741823 {
		is = ik
		fX = fU
		it = eq
		iu = er
		goto av
	}
	cj = fU
	ck = eq
	cl = er
aw:
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		c = cj
		p = ck
		o = cl
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	if iw == 0 {
		iD = y
		iE = cj
		iF = ck
		iG = cl
		goto ax
	}
	c = cj
	p = ck
	o = cl
j:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iH {
		goto ay
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI
	if iI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iJ {
		goto az
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iK
	if iK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
az:
	iL = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[112])))
	fY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[114])))
	ro = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, rn, fY, ro)
	a = m.M
	if cn == 0 {
		goto cf
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iM {
		ad = cn
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iM + 1
	ad = cn
aA:
	rs = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	rt = m.G28
	if rs == rt {
		goto cg
	}
	co = ad
	bf = 0
	iT = b + 160 | 4
	iU = -2147483645
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	ru = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bf
	t = Fn10330(m, co, iT, iU)
	a = m.M
	if bf == 0 {
		goto B
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iV {
		goto B
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iW
	if iW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	iX = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iX {
		goto aB
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iY
	if iY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aB:
	ev = 0
	if t == ev {
		or = ev
		goto aC
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rv = m.G29
	if iZ == rv {
		goto ci
	}
	rw = m.G12
	if iZ != rw {
		goto cj
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if i0 != 5 {
		cp = i0
		goto aD
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < i2 {
		f1 = i1
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = i2 + 1
	rx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f1 = rx
ck:
	ex = *(*int32)(unsafe.Add(a, uint32(f1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < i3 {
		f2 = f1
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = i3 + 1
	ry = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f2 = ry
cl:
	ey = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < i4 {
		f3 = f2
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = i4 + 1
	rz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f3 = rz
cm:
	ez = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i5 {
		i6 = f3
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i5 + 1
	rA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i6 = rA
cn:
	f4 = *(*int32)(unsafe.Add(a, uint32(i6)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if i7 <= 1073741823 {
		jh = i7
		ji = ew
		f7 = f4
		jj = ex
		jk = ey
		jl = ez
		goto aE
	}
	cq = ew
	cr = f4
	cs = ex
	ct = ey
	cu = ez
aF:
	jm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jm {
		g = cq
		i = cr
		j = cs
		e = ct
		h = cu
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jn
	if jn == 0 {
		ju = t
		jv = cq
		jw = cr
		jx = cs
		jy = ct
		jz = cu
		goto aG
	}
	g = cq
	i = cr
	j = cs
	e = ct
	h = cu
k:
	jA = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[112])))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[114])))
	rR = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, rQ, f9, rR)
	a = m.M
	if cw == 0 {
		goto co
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jB {
		af = cw
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jB + 1
	af = cw
aH:
	rV = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rW = m.G28
	if rV == rW {
		goto cp
	}
	cx = af
	bj = 0
	jI = b + 160 | 4
	jJ = -2147483645
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	rX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	u = Fn10330(m, cx, jI, jJ)
	a = m.M
	if bj == 0 {
		goto C
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jK {
		goto C
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jL
	if jL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	jM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jM {
		goto aI
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jN
	if jN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aI:
	if u != 0 {
		goto cr
	}
	g6 = 0
aJ:
	ao = 0
	K = 709
	L = ao
	N = ao
	O = g6
	P = g
	Q = ao
	R = i
	S = j
	T = e
	U = h
	V = ao
	W = ao
	X = ao
	Y = ao
	Z = ao
a:
	os = m.G1
	Fn10340(m, os+39966, K, os+2409)
	a = m.M
	bW = L
	bX = b
	bY = 0
	bZ = N
	b0 = c
	b1 = O
	b2 = P
	b3 = Q
	b4 = p
	b5 = o
	b6 = R
	b7 = S
	b8 = T
	b9 = U
	ca = V
	cb = W
	cc = X
	cd = Y
	ce = Z
D:
	qi = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qi {
		aY = bW
		fI = bX
		fJ = bY
		aZ = bZ
		a0 = b1
		a1 = b2
		a2 = b3
		fK = b4
		fL = b5
		a3 = b6
		a4 = b7
		a5 = b8
		a6 = b9
		a7 = ca
		a8 = cb
		a9 = cc
		ba = cd
		bb = ce
		goto E
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qj
	if qj != 0 {
		aY = bW
		fI = bX
		fJ = bY
		aZ = bZ
		a0 = b1
		a1 = b2
		a2 = b3
		fK = b4
		fL = b5
		a3 = b6
		a4 = b7
		a5 = b8
		a6 = b9
		a7 = ca
		a8 = cb
		a9 = cc
		ba = cd
		bb = ce
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aY = bW
	fI = bX
	fJ = bY
	aZ = bZ
	a0 = b1
	a1 = b2
	a2 = b3
	fK = b4
	fL = b5
	a3 = b6
	a4 = b7
	a5 = b8
	a6 = b9
	a7 = ca
	a8 = cb
	a9 = cc
	ba = cd
	bb = ce
E:
	if a1 == 0 {
		goto F
	}
	qk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < qk {
		goto F
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ql
	if ql != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	qm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < qm {
		goto G
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = qn
	if qn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a5 == 0 {
		goto H
	}
	qo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < qo {
		goto H
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = qp
	if qp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
H:
	if a6 == 0 {
		goto I
	}
	qq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < qq {
		goto I
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = qr
	if qr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
I:
	if a3 == 0 {
		goto J
	}
	qs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qs {
		goto J
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qt
	if qt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if aZ == 0 {
		goto K
	}
	qu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qu {
		goto K
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qv
	if qv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	if ba == 0 {
		goto L
	}
	qw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < qw {
		goto L
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = qx
	if qx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qy {
		goto M
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qz
	if qz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	qA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < qA {
		goto N
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = qB
	if qB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	if a8 == 0 {
		goto O
	}
	qC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < qC {
		goto O
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = qD
	if qD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	if bb == 0 {
		goto P
	}
	qE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < qE {
		goto P
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = qF
	if qF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	if a9 == 0 {
		goto Q
	}
	qG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qG {
		goto Q
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qH
	if qH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	if a2 == 0 {
		goto R
	}
	qI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < qI {
		goto R
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qJ
	if qJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
R:
	if a0 == 0 {
		goto S
	}
	qK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < qK {
		goto S
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = qL
	if qL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
S:
	cf = fK
	el = fL
	em = fI
	en = fJ
	goto y
T:
	qh = m.G1
	Fn10340(m, qh+39966, hM, qh+2409)
	a = m.M
	hN = 0
	if ft == hN {
		aY = fr
		fI = b
		fJ = hN
		aZ = fs
		a0 = fu
		a1 = fv
		a2 = fw
		fK = fx
		fL = fy
		a3 = fz
		a4 = fA
		a5 = fB
		a6 = fC
		a7 = fD
		a8 = fE
		a9 = fF
		ba = fG
		bb = fH
		goto E
	}
	bW = fr
	bX = b
	bY = hN
	bZ = fs
	b0 = ft
	b1 = fu
	b2 = fv
	b3 = fw
	b4 = fx
	b5 = fy
	b6 = fz
	b7 = fA
	b8 = fB
	b9 = fC
	ca = fD
	cb = fE
	cc = fF
	cd = fG
	ce = fH
	goto D
l:
	if aV == 0 {
		goto U
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < p9 {
		goto U
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qa
	if qa != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	if aU == 0 {
		goto V
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qb {
		goto V
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qc
	if qc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
V:
	if aW == 0 {
		goto W
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qd {
		goto W
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qe
	if qe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
W:
	if aX == 0 {
		goto X
	}
	qf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < qf {
		goto X
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = qg
	if qg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	fr = fq
	fs = fp
	ft = fe
	fu = fb
	fv = fn
	fw = fc
	fx = e9
	fy = fa
	hM = fd
	fz = fo
	fA = ff
	fB = fg
	fC = fh
	fD = fi
	fE = fj
	fF = fk
	fG = fl
	fH = fm
	goto T
Y:
	e9 = hq
	fa = hr
	aU = hC
	fb = hs
	fc = ht
	aV = hu
	fd = hv
	aW = hw
	aX = hx
	fe = hy
	ff = hz
	fg = hA
	fh = hB
	fi = hD
	fj = hE
	fk = hF
	fl = hG
	fm = hH
	fn = hI
	fo = hJ
	fp = hK
	fq = hL
	goto l
aK:
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
	hq = pM
	hr = pN
	hs = pP
	ht = pQ
	hu = pR
	hv = pS
	hw = pT
	hx = pU
	hy = pV
	hz = pW
	hA = pX
	hB = pY
	hC = pZ
	hD = p0
	hE = p1
	hF = p2
	hG = p3
	hH = p4
	hI = p5
	hJ = p6
	hK = p7
	hL = p8
	goto Y
Z:
	pK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if pK <= 1073741823 {
		goto cs
	}
	e9 = dZ
	fa = d0
	aU = 0
	fb = d2
	fc = d3
	aV = d4
	fd = d5
	aW = 0
	aX = d6
	fe = d7
	ff = d8
	fg = d9
	fh = ea
	fi = eb
	fj = ec
	fk = ed
	fl = ee
	fm = ef
	fn = eg
	fo = eh
	fp = ei
	fq = ej
	goto l
aL:
	dZ = pq
	d0 = pr
	d1 = ps
	d2 = pt
	d3 = pu
	d4 = pv
	d5 = pw
	d6 = 0
	d7 = px
	d8 = py
	d9 = pz
	ea = pA
	eb = pB
	ec = pC
	ed = pD
	ee = pE
	ef = pF
	eg = pG
	eh = pH
	ei = pI
	ej = pJ
	goto Z
aM:
	hp = 0
	pq = o9
	pr = pa
	ps = pb
	pt = hp
	pu = hp
	pv = pc
	pw = pd
	px = pe
	py = pf
	pz = pg
	pA = ph
	pB = pi
	pC = pj
	pD = hp
	pE = pk
	pF = pl
	pG = pm
	pH = pn
	pI = po
	pJ = pp
	goto aL
aN:
	o9 = oT
	pa = oU
	pb = oV
	pc = oW
	pd = oX
	pe = oY
	pf = oZ
	pg = o0
	ph = o1
	pi = o2
	pj = o3
	pk = o4
	pl = 0
	pm = o5
	pn = o6
	po = o7
	pp = o8
	goto aM
aO:
	dY = 0
	oT = oI
	oU = oJ
	oV = oK
	oW = oL
	oX = oM
	oY = oN
	oZ = oO
	o0 = oP
	o1 = oQ
	o2 = dY
	o3 = dY
	o4 = dY
	o5 = oR
	o6 = oS
	o7 = dY
	o8 = dY
	goto aN
aP:
	dX = 0
	oI = oC
	oJ = oD
	oK = oE
	oL = oF
	oM = oG
	oN = oH
	oO = dX
	oP = dX
	oQ = dX
	oR = dX
	oS = dX
	goto aO
aa:
	oC = l0
	oD = l1
	oE = y
	oF = hn
	oG = ho
	oH = 0
	goto aP
m:
	hl = 0
	if aA == hl {
		hq = ay
		hr = az
		hs = aB
		ht = aC
		hu = aD
		hv = aE
		hw = aF
		hx = hl
		hy = aG
		hz = aH
		hA = aI
		hB = aJ
		hC = aK
		hD = aL
		hE = aM
		hF = aN
		hG = aO
		hH = aP
		hI = aQ
		hJ = aR
		hK = aS
		hL = aT
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oA {
		hq = ay
		hr = az
		hs = aB
		ht = aC
		hu = aD
		hv = aE
		hw = aF
		hx = hl
		hy = aG
		hz = aH
		hA = aI
		hB = aJ
		hC = aK
		hD = aL
		hE = aM
		hF = aN
		hG = aO
		hH = aP
		hI = aQ
		hJ = aR
		hK = aS
		hL = aT
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oB
	hm = 0
	if oB == hm {
		pM = ay
		pN = az
		pO = aA
		pP = aB
		pQ = aC
		pR = aD
		pS = aE
		pT = aF
		pU = hm
		pV = aG
		pW = aH
		pX = aI
		pY = aJ
		pZ = aK
		p0 = aL
		p1 = aM
		p2 = aN
		p3 = aO
		p4 = aP
		p5 = aQ
		p6 = aR
		p7 = aS
		p8 = aT
		goto aK
	}
	e9 = ay
	fa = az
	aU = aK
	fb = aB
	fc = aC
	aV = aD
	fd = aE
	aW = aF
	aX = hm
	fe = aG
	ff = aH
	fg = aI
	fh = aJ
	fi = aL
	fj = aM
	fk = aN
	fl = aO
	fm = aP
	fn = aQ
	fo = aR
	fp = aS
	fq = aT
	goto l
n:
	oy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oy {
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		aE = bF
		aF = bG
		aG = bH
		aH = bJ
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		goto m
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oz
	if oz != 0 {
		ay = bz
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		aE = bF
		aF = bG
		aG = bH
		aH = bJ
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ay = bz
	az = bA
	aA = bB
	aB = bC
	aC = bD
	aD = bE
	aE = bF
	aF = bG
	aG = bH
	aH = bJ
	aI = bK
	aJ = bL
	aK = bM
	aL = bN
	aM = bO
	aN = bP
	aO = bQ
	aP = bR
	aQ = bS
	aR = bT
	aS = bU
	aT = bV
	goto m
o:
	if dJ == 0 {
		ay = dA
		az = dB
		aA = dC
		aB = dD
		aC = dE
		aD = dF
		aE = dG
		aF = dH
		aG = dI
		aH = dK
		aI = dL
		aJ = dM
		aK = dN
		aL = dO
		aM = dP
		aN = dQ
		aO = dR
		aP = dS
		aQ = dT
		aR = dU
		aS = dV
		aT = dW
		goto m
	}
	bz = dA
	bA = dB
	bB = dC
	bC = dD
	bD = dE
	bE = dF
	bF = dG
	bG = dH
	bH = dI
	bI = dJ
	bJ = dK
	bK = dL
	bL = dM
	bM = dN
	bN = dO
	bO = dP
	bP = dQ
	bQ = dR
	bR = dS
	bS = dT
	bT = dU
	bU = dV
	bV = dW
	goto n
d:
	ow = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ow {
		goto aQ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ox
	if ox != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aQ:
	hk = 0
	dA = dh
	dB = di
	dC = dj
	dD = 0
	dE = hk
	dF = dk
	dG = dl
	dH = dm
	dI = dx
	dJ = dy
	dK = dv
	dL = du
	dM = dt
	dN = dz
	dO = do
	dP = dn
	dQ = hk
	dR = dq
	dS = hk
	dT = dw
	dU = ds
	dV = dr
	dW = dp
	goto o
aR:
	n = 0
	if hf == n {
		dA = hc
		dB = hd
		dC = he
		dD = n
		dE = n
		dF = hg
		dG = hh
		dH = n
		dI = hi
		dJ = hj
		dK = n
		dL = n
		dM = n
		dN = n
		dO = n
		dP = n
		dQ = n
		dR = n
		dS = n
		dT = n
		dU = n
		dV = n
		dW = n
		goto o
	}
	dh = hc
	di = hd
	dj = he
	ax = hf
	dk = hg
	dl = hh
	dm = n
	dn = n
	do = n
	dp = n
	dq = n
	dr = n
	ds = n
	dt = n
	du = n
	dv = n
	dw = n
	dx = hi
	dy = hj
	dz = n
	goto d
ab:
	ot = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ot {
		goto aS
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ou
	if ou != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aS:
	u0 = Fn10502(m)
	a = m.M
	if u0 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g9
	u1 = m.G1
	u2 = m.G35
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, u1+44210, b+144)
	a = m.M
ct:
	ov = 0
	hc = l0
	hd = l1
	he = ov
	hf = hb
	hg = 0
	hh = 705
	hi = ov
	hj = bd
	goto aR
ax:
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	c = iE
	p = iF
	o = iG
	goto j
cu:
	ix = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ix {
		goto aT
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iy
	if iy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aT:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(ri)+112))
	bd = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bd != 0 {
		goto cv
	}
	iz = 0
	g9 = rh + 21592
	ha = iz
	hb = iz
	goto ab
aU:
	hn = 0
	ho = 705
	goto aa
cc:
	F = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if F != 0 {
		goto cu
	}
	goto aU
av:
	*(*int32)(unsafe.Add(a, uint32(fX))) = is + 1
	cj = fX
	ck = it
	cl = iu
	goto aw
cw:
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ip {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ip + 1
cx:
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iq {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iq + 1
cy:
	fW = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ir = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741824 <= ir {
		cj = fW
		ck = es
		cl = et
		goto aw
	}
	is = ir
	fX = fW
	it = es
	iu = et
	goto av
au:
	if ci < 4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	ra = m.G1
	rb = m.G35
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	rd = m.Env.PyErr_Format(m, rc, ra+102482, b+112)
	a = m.M
	goto aU
cb:
	il = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if il == 3 {
		goto cw
	}
	ci = il
	goto au
cz:
	fV = 0
	im = 705
	if ci < fV {
		hn = fV
		ho = im
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ci
	in = m.G1
	if ci == 1 {
		goto cA
	}
	io = 21592
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = in + io
	re = m.G35
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.Env.PyErr_Format(m, rf, in+44210, b+128)
	a = m.M
	hn = fV
	ho = im
	goto aa
cA:
	io = 102944
	goto cB
cv:
	rj = m.G1
	be = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if be == 0 {
		g9 = rj + 102944
		ha = 1
		hb = 0
		goto ab
	}
	rk = m.G1
	cm = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if cm == 0 {
		g9 = rk + 21592
		ha = 2
		hb = be
		goto ab
	}
	iA = 0
	rl = m.T0[eu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	rm = Fn10500(m, rl, 3)
	a = m.M
	if !(iA <= rm) {
		I = 0
		dh = l0
		di = l1
		dj = cm
		ax = be
		dk = F
		dl = 705
		dm = iA
		dn = I
		do = I
		dp = I
		dq = I
		dr = I
		ds = I
		dt = I
		du = I
		dv = I
		dw = I
		dx = I
		dy = bd
		dz = I
		goto d
	}
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iB {
		c = cm
		p = bd
		o = be
		goto j
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iC
	if iC != 0 {
		c = cm
		p = bd
		o = be
		goto j
	}
	iD = F
	iE = cm
	iF = bd
	iG = be
	goto ax
aC:
	H = 0
	K = 707
	L = H
	N = H
	O = or
	P = H
	Q = H
	R = H
	S = H
	T = H
	U = H
	V = H
	W = H
	X = H
	Y = H
	Z = H
	goto a
aV:
	or = 0
	goto aC
cf:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto cC
	}
	rp = m.G17
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	rr = m.Env.PyErr_GivenExceptionMatches(m, iN, rq)
	a = m.M
	if rr == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	iO = Fn10347(m, fY)
	a = m.M
	if iO == 0 {
		goto aV
	}
	ad = iO
	goto aA
cg:
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < iP {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = iP + 1
cD:
	iQ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < iQ {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = iQ + 1
cE:
	iR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iR {
		goto aW
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iS
	if iS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aW:
	co = fZ
	bf = f0
	iT = b + 160
	iU = 4
	goto ch
ac:
	oC = p
	oD = o
	oE = t
	oF = g7
	oG = g8
	oH = c
	goto aP
e:
	op = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < op {
		goto aX
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oq
	if oq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	uV = Fn10502(m)
	a = m.M
	if uV != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	uW = m.G1
	uX = m.G35
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_Format(m, uY, uW+44210, b+96)
	a = m.M
cF:
	hc = p
	hd = o
	he = df
	hf = bh
	hg = de
	hh = 706
	hi = c
	hj = dg
	goto aR
aG:
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
	g = jv
	i = jw
	j = jx
	e = jy
	h = jz
	goto k
cG:
	jo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aY:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(rJ)+112))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bh != 0 {
		goto cH
	}
	eE = 0
	dc = rI + 21592
	dd = eE
	de = eE
	df = eE
	dg = eE
	goto e
aZ:
	g7 = 0
	g8 = 706
	goto ac
cj:
	C = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if C != 0 {
		goto cG
	}
	goto aZ
aE:
	*(*int32)(unsafe.Add(a, uint32(f7))) = jh + 1
	cq = ji
	cr = f7
	cs = jj
	ct = jk
	cu = jl
	goto aF
cI:
	eA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jc {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jc + 1
cJ:
	eB = *(*int32)(unsafe.Add(a, uint32(t)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jd {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jd + 1
cK:
	eC = *(*int32)(unsafe.Add(a, uint32(t)+24))
	je = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < je {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = je + 1
cL:
	eD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	jf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jf {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jf + 1
cM:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	jg = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741824 <= jg {
		cq = eA
		cr = f6
		cs = eB
		ct = eC
		cu = eD
		goto aF
	}
	jh = jg
	ji = eA
	f7 = f6
	jj = eB
	jk = eC
	jl = eD
	goto aE
aD:
	if cp < 6 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	rB = m.G1
	rC = m.G35
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_Format(m, rD, rB+102482, b+64)
	a = m.M
	goto aZ
ci:
	i8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if i8 == 5 {
		goto cI
	}
	cp = i8
	goto aD
cN:
	f5 = 0
	i9 = 706
	if cp < f5 {
		g7 = f5
		g8 = i9
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	ja = m.G1
	if cp == 1 {
		goto cO
	}
	jb = 21592
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ja + jb
	rF = m.G35
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, ja+44210, b+80)
	a = m.M
	g7 = f5
	g8 = i9
	goto ac
cO:
	jb = 102944
	goto cP
cH:
	rK = m.G1
	f8 = 0
	ai = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if ai == 0 {
		jq = 0
		dc = rK + 102944
		dd = 1
		de = f8
		df = jq
		dg = jq
		goto e
	}
	rL = m.G1
	aq = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aq == 0 {
		dc = rL + 21592
		dd = 2
		de = f8
		df = ai
		dg = 0
		goto e
	}
	rM = m.G1
	bi = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bi == 0 {
		dc = rM + 21592
		dd = 3
		de = f8
		df = ai
		dg = aq
		goto e
	}
	rN = m.G1
	cv = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cv == 0 {
		dc = rN + 21592
		dd = 4
		de = bi
		df = ai
		dg = aq
		goto e
	}
	jr = 0
	rO = m.T0[bg].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	rP = Fn10500(m, rO, 5)
	a = m.M
	if !(jr <= rP) {
		ae = 0
		dh = p
		di = o
		dj = ai
		ax = bh
		dk = bi
		dl = 706
		dm = C
		dn = jr
		do = ae
		dp = ae
		dq = ae
		dr = ae
		ds = ae
		dt = ae
		du = ae
		dv = ae
		dw = ae
		dx = c
		dy = aq
		dz = cv
		goto d
	}
	js = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < js {
		g = bh
		i = cv
		j = ai
		e = aq
		h = bi
		goto k
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jt
	if jt != 0 {
		g = bh
		i = cv
		j = ai
		e = aq
		h = bi
		goto k
	}
	ju = C
	jv = bh
	jw = cv
	jx = ai
	jy = aq
	jz = bi
	goto aG
co:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto cQ
	}
	rS = m.G17
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_GivenExceptionMatches(m, jC, rT)
	a = m.M
	if rU == 0 {
		g6 = ev
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	jD = Fn10347(m, f9)
	a = m.M
	if jD == 0 {
		g6 = ev
		goto aJ
	}
	af = jD
	goto aH
cp:
	ga = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < jE {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = jE + 1
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < jF {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = jF + 1
cS:
	jG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	cx = ga
	bj = gb
	jI = b + 160
	jJ = 4
	goto cq
cr:
	jO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rY = m.G29
	if jO == rY {
		goto cT
	}
	rZ = m.G12
	if jO != rZ {
		goto cU
	}
	jP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if jP != 5 {
		cy = jP
		goto a1
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jR {
		gc = jQ
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jR + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gc = r0
cV:
	eG = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jS {
		gd = gc
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jS + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gd = r1
cW:
	eH = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jT {
		ge = gd
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jT + 1
	r2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ge = r2
cX:
	eI = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jU {
		jV = ge
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = jU + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jV = r3
cY:
	gf = *(*int32)(unsafe.Add(a, uint32(jV)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(gf)))
	if jW <= 1073741823 {
		j6 = jW
		j7 = eH
		j8 = eF
		j9 = eG
		ka = eI
		gi = gf
		goto a2
	}
	cz = eH
	cA = eF
	cB = eG
	cC = eI
	cD = gf
a3:
	kb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kb {
		d = cz
		bn = cA
		z = cB
		l = cC
		k = cD
		goto p
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kc
	if kc == 0 {
		kj = cz
		kk = u
		kl = cA
		km = cB
		kn = cC
		ko = cD
		goto a4
	}
	d = cz
	bn = cA
	z = cB
	l = cC
	k = cD
p:
	sj = m.G5
	if bn != sj {
		f = bn
		goto ad
	}
	kp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kp {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kp + 1
cZ:
	sk = m.G5
	kq = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < kq {
		f = g
		goto ad
	}
	sl = m.G5
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = kr
	if kr != 0 {
		f = g
		goto ad
	}
	sm = m.G5
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
	f = g
ad:
	ks = 0
	gk = 713
	kt = Fn10551(m, f, g)
	a = m.M
	if kt < ks {
		g3 = gk
		goto ae
	}
	if kt != 0 {
		goto a5
	}
	sn = m.G5
	so = m.G24
	sp = m.G23
	ku = base.B2i32(f == sp) | (base.B2i32(f == so) | base.B2i32(f == sn))
	if ku != 1 {
		goto c0
	}
	sq = m.G23
	kx = base.B2i32(f == sq)
c1:
	if kx == 0 {
		goto a6
	}
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[115])))
	bo = Fn10323(m, ss)
	a = m.M
	if bo == 0 {
		g3 = gk
		goto ae
	}
	ky = 0
	kz = m.Env.PySequence_Contains(m, bo, f)
	a = m.M
	if ky <= kz {
		goto c2
	}
	oj = bo
	ok = ky
	ol = 713
c3:
	oT = p
	oU = o
	oV = oj
	oW = ok
	oX = ol
	oY = c
	oZ = j
	o0 = e
	o1 = h
	o2 = l
	o3 = k
	o4 = z
	o5 = g
	o6 = i
	o7 = f
	o8 = d
	goto aN
af:
	oI = p
	oJ = o
	oK = u
	oL = g4
	oM = g5
	oN = c
	oO = j
	oP = e
	oQ = h
	oR = g
	oS = i
	goto aO
f:
	on = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < on {
		goto a7
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oo
	if oo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	uQ = Fn10502(m)
	a = m.M
	if uQ != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uR = m.G1
	uS = m.G35
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_Format(m, uT, uR+44210, b+48)
	a = m.M
c4:
	ah = 0
	dA = p
	dB = o
	dC = c9
	dD = ah
	dE = ah
	dF = bl
	dG = 708
	dH = 0
	dI = c
	dJ = c8
	dK = j
	dL = e
	dM = h
	dN = db
	dO = ah
	dP = ah
	dQ = ah
	dR = ah
	dS = ah
	dT = g
	dU = i
	dV = ah
	dW = ah
	goto o
a4:
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
	d = kj
	bn = kl
	z = km
	l = kn
	k = ko
	goto p
c5:
	kd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kd {
		goto a8
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ke
	if ke != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bl != 0 {
		goto c6
	}
	eN = 0
	c7 = sb + 21592
	c8 = eN
	c9 = eN
	da = eN
	db = eN
	goto f
a9:
	g4 = 0
	g5 = 708
	goto af
cU:
	D = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if D != 0 {
		goto c5
	}
	goto a9
a2:
	*(*int32)(unsafe.Add(a, uint32(gi))) = j6 + 1
	cz = j7
	cA = j8
	cB = j9
	cC = ka
	cD = gi
	goto a3
c7:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < j1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j1 + 1
c8:
	eK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j2 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = j2 + 1
c9:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = j3 + 1
da:
	eM = *(*int32)(unsafe.Add(a, uint32(u)+28))
	j4 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < j4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = j4 + 1
db:
	gh = *(*int32)(unsafe.Add(a, uint32(u)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741824 <= j5 {
		cz = eL
		cA = eJ
		cB = eK
		cC = eM
		cD = gh
		goto a3
	}
	j6 = j5
	j7 = eL
	j8 = eJ
	j9 = eK
	ka = eM
	gi = gh
	goto a2
a1:
	if cy < 6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	r4 = m.G1
	r5 = m.G35
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_Format(m, r6, r4+102482, b+16)
	a = m.M
	goto a9
cT:
	jX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if jX == 5 {
		goto c7
	}
	cy = jX
	goto a1
dc:
	gg = 0
	jY = 708
	if cy < gg {
		g4 = gg
		g5 = jY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	jZ = m.G1
	if cy == 1 {
		goto dd
	}
	j0 = 21592
de:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jZ + j0
	r8 = m.G35
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = m.Env.PyErr_Format(m, r9, jZ+44210, b+32)
	a = m.M
	g4 = gg
	g5 = jY
	goto af
dd:
	j0 = 102944
	goto de
c6:
	sd = m.G1
	gj = 0
	aj = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aj == 0 {
		kf = 0
		c7 = sd + 102944
		c8 = kf
		c9 = gj
		da = 1
		db = kf
		goto f
	}
	se = m.G1
	ar = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ar == 0 {
		c7 = se + 21592
		c8 = 0
		c9 = gj
		da = 2
		db = aj
		goto f
	}
	sf = m.G1
	bm = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bm == 0 {
		c7 = sf + 21592
		c8 = ar
		c9 = gj
		da = 3
		db = aj
		goto f
	}
	sg = m.G1
	cE = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if cE == 0 {
		c7 = sg + 21592
		c8 = ar
		c9 = bm
		da = 4
		db = aj
		goto f
	}
	kg = 0
	sh = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	si = Fn10500(m, sh, 5)
	a = m.M
	if !(kg <= si) {
		eO = 0
		dh = p
		di = o
		dj = bm
		ax = cE
		dk = bl
		dl = 708
		dm = D
		dn = kg
		do = eO
		dp = eO
		dq = eO
		dr = eO
		ds = i
		dt = h
		du = e
		dv = j
		dw = g
		dx = c
		dy = ar
		dz = aj
		goto d
	}
	kh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kh {
		d = ar
		bn = bl
		z = aj
		l = bm
		k = cE
		goto p
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ki
	if ki != 0 {
		d = ar
		bn = bl
		z = aj
		l = bm
		k = cE
		goto p
	}
	kj = ar
	kk = D
	kl = bl
	km = aj
	kn = bm
	ko = cE
	goto a4
b:
	om = 0
	K = bw
	L = d
	N = f
	O = bx
	P = g
	Q = by
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = om
	Y = z
	Z = om
	goto a
ae:
	bw = g3
	bx = 0
	by = ks
	goto b
ba:
	g2 = 0
	bW = od
	bX = b
	bY = oe
	bZ = f
	b0 = c
	b1 = of
	b2 = g
	b3 = g2
	b4 = p
	b5 = o
	b6 = i
	b7 = j
	b8 = e
	b9 = h
	ca = og
	cb = oh
	cc = g2
	cd = oi
	ce = g2
	goto D
bb:
	od = d
	oe = ob
	of = oc
	og = l
	oh = k
	oi = z
	goto ba
a6:
	if ku == 0 {
		goto df
	}
	sv = m.G23
	kN = base.B2i32(f == sv)
dg:
	if kN == 0 {
		goto bc
	}
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[116])))
	bp = Fn10323(m, sx)
	a = m.M
	if bp != 0 {
		goto dh
	}
	g3 = 715
	goto ae
a5:
	kC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kC {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kC + 1
di:
	st = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = m.G28
	if st == su {
		goto dj
	}
	as = c
	cH = 0
	eP = b + 164
	eQ = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	kH = Fn10330(m, as, eP, eQ)
	a = m.M
	Fn10302(m, cH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kI {
		goto bd
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kJ
	if kJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bd:
	kK = 0
	if kH != 0 {
		ob = kH
		oc = kK
		goto bb
	}
	bw = 714
	bx = kK
	by = 0
	goto b
c0:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c1
	}
	bw = gk
	bx = kv
	by = 0
	goto b
c2:
	kA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kA {
		goto be
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kB
	if kB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
be:
	if kz != 0 {
		goto a6
	}
	goto a5
dj:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = kD + 1
dk:
	kE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = kE + 1
dl:
	gl = 2
	gm = b + 160
	kF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kF {
		as = cF
		cH = cG
		eP = gm
		eQ = gl
		goto ag
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kG
	if kG != 0 {
		as = cF
		cH = cG
		eP = gm
		eQ = gl
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = cF
	cH = cG
	eP = gm
	eQ = gl
	goto ag
df:
	kL = 0
	kM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if kL <= kM {
		kN = kM
		goto dg
	}
	bw = 715
	bx = kL
	by = 0
	goto b
bf:
	c6 = 0
	dh = p
	di = o
	dj = c6
	ax = c
	dk = c6
	dl = 717
	dm = c6
	dn = k
	do = l
	dp = d
	dq = z
	dr = f
	ds = i
	dt = h
	du = e
	dv = j
	dw = g
	dx = c
	dy = c6
	dz = c6
	goto d
q:
	sI = m.G23
	if d == sI {
		goto bg
	}
	sJ = m.G24
	if d == sJ {
		goto bg
	}
	sK = m.G5
	if d != sK {
		goto dm
	}
bg:
	sL = m.G23
	lj = base.B2i32(d == sL)
dn:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if lj != 0 {
		goto do
	}
	if 1073741823 < eT {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
dp:
	lk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lk {
		goto bh
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ll
	if ll != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	sM = m.G5
	if l != sM {
		al = l
		am = k
		goto r
	}
	lm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lm {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lm + 1
dq:
	sN = m.G5
	ln = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < ln {
		goto bi
	}
	sO = m.G5
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(sO))) = lo
	if lo != 0 {
		goto bi
	}
	sP = m.G5
	m.Env.X_Py_Dealloc(m, sP)
	a = m.M
bi:
	sQ = m.G5
	if k != sQ {
		al = h
		am = k
		goto r
	}
	lp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lp {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lp + 1
dr:
	sR = m.G5
	lq = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < lq {
		al = h
		am = i
		goto r
	}
	sS = m.G5
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = lr
	if lr != 0 {
		al = h
		am = i
		goto r
	}
	sT = m.G5
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
	al = h
	am = i
r:
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ls {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ls + 1
ds:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[117])))
	an = Fn10323(m, sV)
	a = m.M
	if an == 0 {
		goto bj
	}
	sW = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sX = m.G28
	if sW == sX {
		goto dt
	}
	cN = an
	lx = b + 160 | 4
	gv = 0
	ly = -2147483643
du:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gv
	cO = Fn10330(m, cN, lx, ly)
	a = m.M
	Fn10302(m, gv)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lz {
		goto bk
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lA
	if lA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bk:
	if cO == 0 {
		goto bj
	}
	sY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sZ = m.G28
	if sY == sZ {
		goto dv
	}
	au = c
	eU = -2147483647
	eV = b + 164
	cR = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	lF = Fn10330(m, au, eV, eU)
	a = m.M
	Fn10302(m, cR)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lG {
		goto bl
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lH
	if lH != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bl:
	lI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lI {
		goto bm
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lJ
	if lJ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	gy = 0
	if lF == gy {
		goto dw
	}
	od = e
	oe = lF
	of = gy
	og = al
	oh = am
	oi = q
	goto ba
bc:
	sy = m.G23
	if z == sy {
		goto bn
	}
	sz = m.G24
	if z == sz {
		goto bn
	}
	sA = m.G5
	if z != sA {
		goto dx
	}
bn:
	sB = m.G23
	kU = base.B2i32(z == sB)
dy:
	if kU == 0 {
		goto dz
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kV {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kV + 1
dA:
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[117])))
	ak = Fn10323(m, sD)
	a = m.M
	if ak == 0 {
		goto bf
	}
	sE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sF = m.G28
	if sE == sF {
		goto dB
	}
	cI = ak
	k0 = b + 160 | 4
	gq = 0
	k1 = -2147483643
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gq
	cJ = Fn10330(m, cI, k0, k1)
	a = m.M
	Fn10302(m, gq)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k2 {
		goto bo
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k3
	if k3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bo:
	if cJ == 0 {
		goto bf
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G28
	if sG == sH {
		goto dD
	}
	at = c
	eR = b + 164
	cM = 0
	eS = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cJ
	k8 = Fn10330(m, at, eR, eS)
	a = m.M
	Fn10302(m, cM)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < k9 {
		goto bp
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = la
	if la != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bp:
	lb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lb {
		goto bq
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lc
	if lc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	ld = 0
	if k8 != 0 {
		ob = k8
		oc = ld
		goto bb
	}
	bw = 717
	bx = ld
	by = 0
	goto b
dh:
	kO = 0
	kP = m.Env.PySequence_Contains(m, bp, f)
	a = m.M
	if !(kO <= kP) {
		oj = bp
		ok = kO
		ol = 715
		goto c3
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kQ {
		goto br
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kR
	if kR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	if kP == 1 {
		goto bc
	}
	q = z
	goto q
dx:
	kS = 0
	kT = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if kS <= kT {
		kU = kT
		goto dy
	}
	bw = 716
	bx = kS
	by = 0
	goto b
dz:
	le = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < le {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = le + 1
dE:
	lf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lf {
		q = j
		goto q
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lg
	if lg != 0 {
		q = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	q = j
	goto q
dB:
	gn = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kW {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kW + 1
dF:
	kX = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kX {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = kX + 1
dG:
	kY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kY {
		goto bs
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kZ
	if kZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	cI = gn
	k0 = b + 160
	gq = gp
	k1 = 6
	goto dC
dD:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < k4 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = k4 + 1
dH:
	k5 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = k5 + 1
dI:
	gr = 2
	gs = b + 160
	k6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k6 {
		at = cK
		eR = gs
		cM = cL
		eS = gr
		goto ai
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k7
	if k7 != 0 {
		at = cK
		eR = gs
		cM = cL
		eS = gr
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	at = cK
	eR = gs
	cM = cL
	eS = gr
	goto ai
bt:
	oa = 0
	bz = p
	bA = o
	bB = nZ
	bC = oa
	bD = n0
	bE = n1
	bF = n2
	bG = oa
	bH = c
	bI = n3
	bJ = j
	bK = e
	bL = h
	bM = n4
	bN = n5
	bO = n6
	bP = n7
	bQ = q
	bR = n8
	bS = g
	bT = i
	bU = f
	bV = n9
	goto n
bu:
	nZ = nP
	n0 = 0
	n1 = nQ
	n2 = nR
	n3 = nS
	n4 = nT
	n5 = nU
	n6 = nV
	n7 = nW
	n8 = nX
	n9 = nY
	goto bt
bj:
	c5 = 0
	nP = c5
	nQ = c5
	nR = 727
	nS = c
	nT = c5
	nU = al
	nV = am
	nW = c5
	nX = c5
	nY = e
	goto bu
bv:
	g1 = 0
	K = nN
	L = d
	N = f
	O = nO
	P = g
	Q = g1
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = g1
	Y = q
	Z = g1
	goto a
dm:
	lh = 0
	li = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if lh <= li {
		lj = li
		goto dn
	}
	nN = 721
	nO = lh
	goto bv
do:
	if 1073741823 < eT {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	lK = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s0
	gA = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[119])))
	r = m.Env.PyObject_VectorcallMethod(m, s1, b+160, int32(-2147483646), gA)
	a = m.M
	Fn10302(m, e)
	a = m.M
	if r != 0 {
		goto dK
	}
	nN = 730
	nO = gA
	goto bv
dt:
	gt = *(*int32)(unsafe.Add(a, uint32(an)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < lt {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = lt + 1
dL:
	lu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < lu {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = lu + 1
dM:
	lv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bw:
	cN = gt
	lx = b + 160
	gv = gu
	ly = 6
	goto du
dv:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lB {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lB + 1
dN:
	lC = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lC {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lC + 1
dO:
	gw = 2
	gx = b + 160
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lD {
		au = cP
		eU = gw
		eV = gx
		cR = cQ
		goto ah
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lE
	if lE != 0 {
		au = cP
		eU = gw
		eV = gx
		cR = cQ
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = cP
	eU = gw
	eV = gx
	cR = cQ
	goto ah
dw:
	gz = 0
	K = 727
	L = e
	N = f
	O = gy
	P = g
	Q = gz
	R = i
	S = j
	T = e
	U = h
	V = al
	W = am
	X = gz
	Y = q
	Z = gz
	goto a
dK:
	bq = Fn10494(m, r, -1, 1)
	a = m.M
	if bq != 0 {
		goto dP
	}
	e6 = 731
	e7 = gA
aj:
	nM = 0
	K = e6
	L = d
	N = f
	O = e7
	P = g
	Q = nM
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = nM
	Y = q
	Z = r
	goto a
dP:
	lL = 0
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[120])))
	lM = Fn10552(m, bq, s3)
	a = m.M
	if lL <= lM {
		goto dQ
	}
	gY = bq
	gZ = lL
	g0 = 731
bx:
	o9 = p
	pa = o
	pb = gY
	pc = gZ
	pd = g0
	pe = c
	pf = j
	pg = e
	ph = h
	pi = l
	pj = k
	pk = q
	pl = r
	pm = g
	pn = i
	po = f
	pp = d
	goto aM
dQ:
	lN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lN {
		goto by
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lO
	if lO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	if lM == 0 {
		goto dR
	}
	lP = 0
	s4 = Fn10553(m, r)
	a = m.M
	if !(lP <= s4) {
		e6 = 734
		e7 = lP
		goto aj
	}
dR:
	lQ = 737
	gB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if lR != 0 {
		goto dS
	}
	e3 = lQ
	e4 = gB
	e5 = 0
ak:
	uL = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = uL
	uM = m.G1
	uN = m.G15
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+60018, b)
	a = m.M
	nJ = e3
	nK = 0
	nL = e5
dT:
	K = nJ
	L = d
	N = f
	O = nK
	P = g
	Q = 0
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = nL
	Y = q
	Z = r
	goto a
dS:
	lS = 0
	lT = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	if lT == lS {
		e3 = lQ
		e4 = gB
		e5 = lS
		goto ak
	}
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[121])))
	A = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, d, s6)
	a = m.M
	if A == 0 {
		e6 = 737
		e7 = 0
		goto aj
	}
	s7 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[118])))
	if A != lU {
		goto dU
	}
	eW = 1
al:
	l6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < l6 {
		goto bz
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = l7
	if l7 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(d)))
	if eW == 0 {
		goto dV
	}
	if 1073741823 < eX {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eX + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	l8 = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tl
	l9 = 0
	tm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[119])))
	ma = m.Env.PyObject_VectorcallMethod(m, tm, b+160, int32(-2147483646), l9)
	a = m.M
	Fn10302(m, d)
	a = m.M
	if ma != 0 {
		s = ma
		goto s
	}
	e6 = 738
	e7 = l9
	goto aj
dU:
	s8 = m.G5
	if A == s8 {
		eW = 0
		goto al
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ta = m.G11
	if s9 != ta {
		goto dX
	}
	tb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if tb != 1 {
		goto dY
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gC = cS & 32
	lV = int32(uint32(cS)>>2) & 7
	if lV == 1 {
		goto dZ
	}
	if lV != 2 {
		goto d0
	}
	if gC == 0 {
		goto d1
	}
	if cS&64 != 0 {
		goto d2
	}
	lW = 28
d3:
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(A+lW))))
	cT = tc
t:
	if cT == 47 {
		l3 = 2
		goto d4
	}
dY:
	l3 = 3
d4:
	eW = base.B2i32(2 == l3)
	goto al
dX:
	l4 = 0
	tk = m.Env.PyObject_RichCompare(m, A, lU, int32(2))
	a = m.M
	l5 = Fn10484(m, tk)
	a = m.M
	if l4 <= l5 {
		eW = l5
		goto al
	}
	gY = A
	gZ = l4
	g0 = 737
	goto bx
d0:
	if gC == 0 {
		goto d5
	}
	if cS&64 != 0 {
		goto d6
	}
	lY = 28
d7:
	lZ = A + lY
d8:
	tj = *(*int32)(unsafe.Add(a, uint32(lZ)))
	cT = tj
	goto t
d1:
	tg = *(*int32)(unsafe.Add(a, uint32(A)+28))
	th = int32(*(*uint16)(unsafe.Add(a, uint32(tg))))
	cT = th
	goto t
dZ:
	if gC == 0 {
		goto d9
	}
	if cS&64 != 0 {
		goto ea
	}
	lX = 28
eb:
	td = int32(*(*uint8)(unsafe.Add(a, uint32(A+lX))))
	cT = td
	goto t
d2:
	lW = 20
	goto d3
d9:
	te = *(*int32)(unsafe.Add(a, uint32(A)+28))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te))))
	cT = tf
	goto t
ea:
	lX = 20
	goto eb
d5:
	ti = *(*int32)(unsafe.Add(a, uint32(A)+28))
	lZ = ti
	goto d8
d6:
	lY = 20
	goto d7
s:
	gE = 0
	w = m.Env.PyList_New(m, gE)
	a = m.M
	if w != 0 {
		goto ec
	}
	K = 745
	L = d
	N = f
	O = gE
	P = g
	Q = 0
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = s
	Y = q
	Z = r
	goto a
dV:
	if 1073741823 < eX {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eX + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	mb = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tn
	mc = 0
	to = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[119])))
	br = m.Env.PyObject_VectorcallMethod(m, to, b+160, int32(-2147483646), mc)
	a = m.M
	Fn10302(m, d)
	a = m.M
	if br == 0 {
		md = 0
		K = 740
		L = d
		N = f
		O = md
		P = g
		Q = mc
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = md
		Y = q
		Z = r
		goto a
	}
	J = Fn10501(m, r, br)
	a = m.M
	if J == 0 {
		gY = br
		gZ = 0
		g0 = 740
		goto bx
	}
	me = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < me {
		goto bA
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mf
	if mf != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bA:
	mg = 743
	gD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(gD)+56))
	if mh == 0 {
		e3 = mg
		e4 = gD
		e5 = J
		goto ak
	}
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	if mi == 0 {
		e3 = mg
		e4 = gD
		e5 = J
		goto ak
	}
	mj = 743
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[122])))
	cU = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, J, tq)
	a = m.M
	if cU == 0 {
		mk = 0
		K = mj
		L = d
		N = f
		O = mk
		P = g
		Q = mk
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = J
		Y = q
		Z = r
		goto a
	}
	tr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tr
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ml
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bs = Fn10330(m, tt, b+164, -2147483646)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mm {
		goto bB
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mn
	if mn != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bB:
	if bs == 0 {
		nJ = mj
		nK = ml
		nL = J
		goto dT
	}
	mo = 0
	tu = Fn10554(m, J, bs)
	a = m.M
	if !(mo <= tu) {
		mp = 0
		nP = mp
		nQ = mo
		nR = 743
		nS = bs
		nT = mp
		nU = l
		nV = k
		nW = J
		nX = r
		nY = d
		goto bu
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mq {
		s = J
		goto s
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mr
	if mr != 0 {
		s = J
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	s = J
	goto s
ec:
	ms = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tv = m.G12
	if ms == tv {
		goto ee
	}
	tw = m.G29
	if ms != tw {
		goto ef
	}
ee:
	mt = 0
	mu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mu {
		gG = mt
		eZ = mt
		G = s
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = mu + 1
	mv = 0
	gG = mv
	eZ = mv
	G = s
bC:
	aa = gG
	E = 0
g:
	if eZ != 0 {
		goto eg
	}
	ty = *(*int32)(unsafe.Add(a, uint32(G)+4))
	tz = m.G12
	if ty != tz {
		goto eh
	}
	tA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tA <= aa {
		goto u
	}
	tB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(tB+aa<<2)))
	mx = *(*int32)(unsafe.Add(a, uint32(gH)))
	if mx < 1073741824 {
		mz = mx
		gJ = gH
		goto bD
	}
	gK = gH
bE:
	bt = aa + 1
	x = gK
ei:
	Fn10302(m, E)
	a = m.M
	nm = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[124])))
	nn = Fn10543(m, x, uf)
	a = m.M
	if nm <= nn {
		goto ej
	}
	gX = 748
bF:
	nF = nm
	nG = gX
	nH = 0
ek:
	nI = 0
	bz = p
	bA = o
	bB = nI
	bC = x
	bD = w
	bE = nF
	bF = nG
	bG = nI
	bH = c
	bI = G
	bJ = j
	bK = e
	bL = h
	bM = nH
	bN = l
	bO = k
	bP = s
	bQ = q
	bR = r
	bS = g
	bT = i
	bU = f
	bV = d
	goto n
ef:
	eY = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if eY == 0 {
		K = 747
		L = d
		N = f
		O = gE
		P = g
		Q = w
		R = i
		S = j
		T = e
		U = h
		V = l
		W = k
		X = s
		Y = q
		Z = r
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(eY)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(tx)+112))
	if mw != 0 {
		gG = -1
		eZ = mw
		G = eY
		goto bC
	}
	gF = 0
	nZ = gF
	n0 = w
	n1 = gF
	n2 = 747
	n3 = eY
	n4 = gF
	n5 = l
	n6 = k
	n7 = s
	n8 = r
	n9 = d
	goto bt
el:
	gX = 758
	goto bF
bG:
	mX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mX {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mX + 1
em:
	gO = 765
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[117])))
	ab = Fn10323(m, t0)
	a = m.M
	if ab != 0 {
		goto en
	}
	mY = 0
eo:
	dZ = p
	d0 = o
	d1 = c
	d2 = E
	d3 = w
	d4 = mY
	d5 = gO
	d6 = 0
	d7 = c
	d8 = j
	d9 = e
	ea = h
	eb = l
	ec = k
	ed = s
	ee = q
	ef = r
	eg = g
	eh = i
	ei = f
	ej = d
	goto Z
v:
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[120])))
	tY = Fn10555(m, w, tX)
	a = m.M
	if tY != -1 {
		goto bG
	}
	fr = d
	fs = f
	ft = c
	fu = E
	fv = g
	fw = w
	fx = p
	fy = o
	hM = 763
	fz = i
	fA = j
	fB = e
	fC = h
	fD = l
	fE = k
	fF = s
	fG = q
	fH = r
	goto T
bH:
	mV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mV {
		goto v
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mW
	if mW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto v
ep:
	mT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mT {
		goto bI
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mU
	if mU != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bI:
	if mP != 0 {
		goto v
	}
	goto bG
bJ:
	gN = 0
	bz = p
	bA = o
	bB = gN
	bC = E
	bD = w
	bE = mQ
	bF = mR
	bG = gN
	bH = c
	bI = mS
	bJ = j
	bK = e
	bL = h
	bM = gN
	bN = l
	bO = k
	bP = s
	bQ = q
	bR = r
	bS = g
	bT = i
	bU = f
	bV = d
	goto n
u:
	mC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mC {
		goto bK
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mD
	if mD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bK:
	v = Fn10494(m, s, -1, 1)
	a = m.M
	if v != 0 {
		goto eq
	}
	fr = d
	fs = f
	ft = c
	fu = E
	fv = g
	fw = w
	fx = p
	fy = o
	hM = 760
	fz = i
	fA = j
	fB = e
	fC = h
	fD = l
	fE = k
	fF = s
	fG = q
	fH = r
	goto T
eg:
	mA = m.T0[eZ].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if mA != 0 {
		bt = aa
		x = mA
		goto ei
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto u
	}
	tD = m.G30
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = Fn10362(m, mB, tE)
	a = m.M
	if tF != 0 {
		goto er
	}
	mQ = 0
	mR = 747
	mS = G
	goto bJ
bD:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = mz + 1
	gK = gJ
	goto bE
eh:
	tC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if tC <= aa {
		goto u
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G+16+aa<<2)))
	my = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < my {
		gK = gI
		goto bE
	}
	mz = my
	gJ = gI
	goto bD
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
eq:
	tG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[125])))
	if v == mE {
		goto bH
	}
	tH = m.G5
	if v == tH {
		goto es
	}
	tI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	tJ = m.G11
	if tI != tJ {
		goto et
	}
	tK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if tK != 1 {
		goto eu
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gL = cV & 32
	mF = int32(uint32(cV)>>2) & 7
	if mF == 1 {
		goto ev
	}
	if mF != 2 {
		goto ew
	}
	if gL == 0 {
		goto ex
	}
	if cV&64 != 0 {
		goto ey
	}
	mG = 28
ez:
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(v+mG))))
	cW = tL
w:
	if cW == 46 {
		mK = 2
		goto eA
	}
eu:
	mK = 3
eA:
	mN = base.B2i32(2 == mK)
eB:
	if mN != 0 {
		goto bH
	}
es:
	mO = 0
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[124])))
	mP = Fn10543(m, v, tV)
	a = m.M
	if mO <= mP {
		goto ep
	}
	mQ = mO
	mR = 760
	mS = v
	goto bJ
et:
	mL = 0
	tT = m.Env.PyObject_RichCompare(m, v, mE, int32(2))
	a = m.M
	mM = Fn10484(m, tT)
	a = m.M
	if mL <= mM {
		mN = mM
		goto eB
	}
	gM = 0
	dA = p
	dB = o
	dC = gM
	dD = E
	dE = w
	dF = gM
	dG = 760
	dH = mL
	dI = c
	dJ = v
	dK = j
	dL = e
	dM = h
	dN = gM
	dO = l
	dP = k
	dQ = s
	dR = q
	dS = r
	dT = g
	dU = i
	dV = f
	dW = d
	goto o
ew:
	if gL == 0 {
		goto eC
	}
	if cV&64 != 0 {
		goto eD
	}
	mI = 28
eE:
	mJ = v + mI
eF:
	tS = *(*int32)(unsafe.Add(a, uint32(mJ)))
	cW = tS
	goto w
ex:
	tP = *(*int32)(unsafe.Add(a, uint32(v)+28))
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(tP))))
	cW = tQ
	goto w
ev:
	if gL == 0 {
		goto eG
	}
	if cV&64 != 0 {
		goto eH
	}
	mH = 28
eI:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(v+mH))))
	cW = tM
	goto w
ey:
	mG = 20
	goto ez
eG:
	tN = *(*int32)(unsafe.Add(a, uint32(v)+28))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(tN))))
	cW = tO
	goto w
eH:
	mH = 20
	goto eI
eC:
	tR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	mJ = tR
	goto eF
eD:
	mI = 20
	goto eE
eJ:
	t3 = m.G23
	if B == t3 {
		goto bL
	}
	t4 = m.G24
	if B == t4 {
		goto bL
	}
	t5 = m.G5
	if B != t5 {
		goto eK
	}
bL:
	t6 = m.G23
	m0 = base.B2i32(B == t6)
eL:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if m0 != 0 {
		goto eM
	}
	if 1073741823 < av {
		goto bM
	}
	m1 = av + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m1
	if m1 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	t7 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[118])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < m2 {
		ag = gP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = m2 + 1
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[118])))
	ag = t9
h:
	ua = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ub = m.G28
	if ua == ub {
		goto eN
	}
	m7 = -2147483643
	gS = 0
	cX = ab
	m8 = b + 160 | 4
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ag
	cY = Fn10330(m, cX, m8, m7)
	a = m.M
	Fn10302(m, gS)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m9 {
		goto bN
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = na
	if na != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bN:
	nb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nb {
		goto bO
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nc
	if nc != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bO:
	if cY != 0 {
		goto eP
	}
	pq = p
	pr = o
	ps = c
	pt = E
	pu = w
	pv = 0
	pw = gO
	px = c
	py = j
	pz = e
	pA = h
	pB = l
	pC = k
	pD = s
	pE = q
	pF = r
	pG = g
	pH = i
	pI = f
	pJ = d
	goto aL
en:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[118])))
	B = m.Env.PyUnicode_Join(m, t2, w)
	a = m.M
	if B != 0 {
		goto eJ
	}
	mY = ab
	goto eo
eK:
	mZ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= mZ {
		m0 = mZ
		goto eL
	}
	dZ = p
	d0 = o
	d1 = c
	d2 = E
	d3 = w
	d4 = ab
	d5 = gO
	d6 = B
	d7 = c
	d8 = j
	d9 = e
	ea = h
	eb = l
	ec = k
	ed = s
	ee = q
	ef = r
	eg = g
	eh = i
	ei = f
	ej = d
	goto Z
eM:
	if 1073741823 < av {
		ag = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	if av == 1073741823 {
		ag = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		ag = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = B
	goto h
eN:
	gQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < m3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = m3 + 1
eQ:
	m4 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < m4 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = m4 + 1
eR:
	m5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < m5 {
		goto bP
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = m6
	if m6 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bP:
	m7 = 6
	gS = gR
	cX = gQ
	m8 = b + 160
	goto eO
eP:
	uc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ud = m.G28
	if uc == ud {
		goto eS
	}
	aw = c
	e0 = -2147483647
	c1 = 0
	e1 = b + 164
am:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	nh = Fn10330(m, aw, e1, e0)
	a = m.M
	Fn10302(m, c1)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ni {
		goto bQ
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nj
	if nj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bQ:
	nk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nk {
		goto bR
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nl
	if nl != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bR:
	if nh != 0 {
		bW = d
		bX = b
		bY = nh
		bZ = f
		b0 = c
		b1 = E
		b2 = g
		b3 = w
		b4 = p
		b5 = o
		b6 = i
		b7 = j
		b8 = e
		b9 = h
		ca = l
		cb = k
		cc = s
		cd = q
		ce = r
		goto D
	}
	K = 765
	L = d
	N = f
	O = E
	P = g
	Q = w
	R = i
	S = j
	T = e
	U = h
	V = l
	W = k
	X = s
	Y = q
	Z = r
	goto a
eS:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nd {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = nd + 1
eT:
	ne = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ne {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ne + 1
eU:
	gT = 2
	gU = b + 160
	nf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nf {
		aw = cZ
		e0 = gT
		c1 = c0
		e1 = gU
		goto am
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ng
	if ng != 0 {
		aw = cZ
		e0 = gT
		c1 = c0
		e1 = gU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aw = cZ
	e0 = gT
	c1 = c0
	e1 = gU
	goto am
ej:
	if nn == 0 {
		goto eV
	}
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10488(m, bu, b+204, b+200, b+196)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ug = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if no <= ug>>1 {
		goto eW
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = np
	uh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(uh+np<<2)))
	c2 = ui
eX:
	if c2 != 0 {
		goto eY
	}
	bv = 0
	Fn10302(m, bv)
	a = m.M
	Fn10302(m, bv)
	a = m.M
	Fn10302(m, bv)
	a = m.M
	Fn10302(m, bv)
	a = m.M
	Fn10302(m, bv)
	a = m.M
	uk = m.G34
	ul = *(*int32)(unsafe.Add(a, uint32(uk)))
	um = Fn10489(m, bu, ul)
	a = m.M
	if um == bv {
		goto eZ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = nq
	if e2 == nq {
		goto an
	}
	nr = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nr {
		goto an
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ns
	if ns != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
an:
	un = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	up = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn10490(m, bu, un, uo, up)
	a = m.M
	aa = bt
	E = x
	goto g
eV:
	uw = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[125])))
	if x == nv {
		aa = bt
		E = x
		goto g
	}
	ux = m.G5
	if x == ux {
		goto e0
	}
	uy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	uz = m.G11
	if uy != uz {
		goto e1
	}
	uA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uA != 1 {
		goto e2
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	gW = c3 & 32
	nw = int32(uint32(c3)>>2) & 7
	if nw == 1 {
		goto e3
	}
	if nw != 2 {
		goto e4
	}
	if gW == 0 {
		goto e5
	}
	if c3&64 != 0 {
		goto e6
	}
	nx = 28
e7:
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(x+nx))))
	c4 = uB
x:
	if c4 == 46 {
		nB = 2
		goto e8
	}
e2:
	nB = 3
e8:
	nE = base.B2i32(2 == nB)
e9:
	if nE != 0 {
		aa = bt
		E = x
		goto g
	}
e0:
	uK = Fn10555(m, w, x)
	a = m.M
	if uK != -1 {
		aa = bt
		E = x
		goto g
	}
	goto el
eZ:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	uv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn10490(m, bu, ut, uu, uv)
	a = m.M
	gX = 750
	goto bF
eY:
	nt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < nt {
		goto bS
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = nu
	if nu != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bS:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn10302(m, uq)
	a = m.M
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gV
	ur = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10302(m, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gV
	us = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn10302(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gV
	aa = bt
	E = x
	goto g
eW:
	uj = Fn10563(m, w)
	a = m.M
	c2 = uj
	goto eX
e1:
	nC = 0
	uJ = m.Env.PyObject_RichCompare(m, x, nv, int32(2))
	a = m.M
	nD = Fn10484(m, uJ)
	a = m.M
	if nC <= nD {
		nE = nD
		goto e9
	}
	nF = 0
	nG = 755
	nH = nC
	goto ek
e4:
	if gW == 0 {
		goto fa
	}
	if c3&64 != 0 {
		goto fb
	}
	nz = 28
fc:
	nA = x + nz
fd:
	uI = *(*int32)(unsafe.Add(a, uint32(nA)))
	c4 = uI
	goto x
e5:
	uF = *(*int32)(unsafe.Add(a, uint32(x)+28))
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(uF))))
	c4 = uG
	goto x
e3:
	if gW == 0 {
		goto fe
	}
	if c3&64 != 0 {
		goto ff
	}
	ny = 28
fg:
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(x+ny))))
	c4 = uC
	goto x
e6:
	nx = 20
	goto e7
fe:
	uD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(uD))))
	c4 = uE
	goto x
ff:
	ny = 20
	goto fg
fa:
	uH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	nA = uH
	goto fd
fb:
	nz = 20
	goto fc
cs:
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pL
	e8 = 0
	if pL != 0 {
		e9 = dZ
		fa = d0
		aU = e8
		fb = d2
		fc = d3
		aV = d4
		fd = d5
		aW = e8
		aX = d6
		fe = d7
		ff = d8
		fg = d9
		fh = ea
		fi = eb
		fj = ec
		fk = ed
		fl = ee
		fm = ef
		fn = eg
		fo = eh
		fp = ei
		fq = ej
		goto l
	}
	pM = dZ
	pN = d0
	pO = d1
	pP = d2
	pQ = d3
	pR = d4
	pS = d5
	pT = e8
	pU = d6
	pV = d7
	pW = d8
	pX = d9
	pY = ea
	pZ = e8
	p0 = eb
	p1 = ec
	p2 = ed
	p3 = ee
	p4 = ef
	p5 = eg
	p6 = eh
	p7 = ei
	p8 = ej
	goto aK
}
