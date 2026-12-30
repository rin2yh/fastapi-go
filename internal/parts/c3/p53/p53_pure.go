//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p52"
	"unsafe"
)

func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 17343
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 20997
	iq = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto bp
	}
	c8 = av + 4790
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
	it = m.Env.PyErr_Format(m, is, av+99579, b)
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
	Fn1341(m, ie+17324, 559, ie+2240)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 17343
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 20997
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, by+99579, b+32)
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
	Fn1341(m, hJ+17324, cT, hJ+2240)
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
	ij = Fn1439(m, l3, l1+l2<<2, b+64, b+96, l2, bG, ii+17343)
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
	c8 = av + 5543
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
	iA = m.G18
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
	bY = Fn1353(m, bW)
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
	iJ = m.G18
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
	b1 = Fn1353(m, b0)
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
		iW = Fn1358(m, s, F)
		a = m.M
		v = iW
		goto aD
	}
cb:
	iX = Fn1359(m, s, F)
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
	jd = m.G21
	ef = base.B2i32(c == jd)
	d = 0
	i = ed
d:
	if b5 != 0 {
		goto ce
	}
	je = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jf = m.G31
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
	j9 = m.G23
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
	ja = m.G31
	if d5 == ja {
		goto cv
	}
	jb = m.G32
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
	jn = m.G10
	jo = m.G9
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
	jx = m.G23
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
	jy = Fn1347(m, aD, eK, eL)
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
	jS = Fn1351(m, ab, c)
	a = m.M
	cy = jS
a3:
	if cy == 0 {
		goto k
	}
Y:
	fY = m.G1
	Fn1341(m, fY+17324, 591, fY+2240)
	a = m.M
	Fn1342(m, aG, b+124, b+116, b+120)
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
	jZ = Fn1476(m)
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
	jh = m.G27
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = Fn1374(m, ek, ji)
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
	jt = m.G18
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eD, ju)
	a = m.M
	if jv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eE = Fn1353(m, ch)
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
	jB = m.G18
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
	ck = Fn1353(m, cj)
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
	jJ = m.G18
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
	cp = Fn1353(m, co)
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
	jN = m.G23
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
	aJ = Fn1347(m, aI, fm, fl)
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
	j5 = m.G18
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, gE, j6)
	a = m.M
	if j7 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	cN = Fn1353(m, cM)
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
	kc = Fn1351(m, ah, c)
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
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g3, c, cA, g4, a8, cB, bE, cC, bF, cD, g5, g6, bG, cE, bH, cF int32
	var a9, g7, g8, g9, ha, hb, cG, bI, bJ, cH, hc, cI, cJ, bK, aj, ak int32
	var hd, he, hf, hg, cK, hh, cL, b, bL, hi, cM, hj, hk, d, hl, cN int32
	var hm, cO, hn, ho, al, am, w, cP, cQ, hp, hq, cR, hr, cS, hs, ht int32
	var g, aJ, hu, cT, hv, hw, bM, cU, hx, cV, cW, hy, cX, hz, aK, bN int32
	var cY, bO, cZ, c0, c1, c2, aL, bP, c3, bQ, bR, bS, hA, hB, bT, c4 int32
	var hC, hD, hE, hF, hG, c5, hH, hI, c6, hJ, hK, hL, hM, hN, c7, hO int32
	var hP, hQ, hR, x, hS, hT, hU, hV, hW, ba, c8, c9, da, hX, hY, aM int32
	var db, bb, y, hZ, h0, h1, h2, h3, bc, dc, dd, I, de, n, df, dg int32
	var S, h4, h5, J, h6, dh, h7, di, h8, h9, s, dj, dk, ia, dl, ib int32
	var dm, ic, id, T, ie, ig, bU, bV, dn, do, dp, dq, an, bd, dr, ds int32
	var ih, U, dt, aN, du, dv, dw, dx, dy, dz, bW, dA, dB, dC, aO, dD int32
	var dE, ii, dF, ij, dG, ik, il, ao, V, dH, dI, im, in, dJ, io, dK int32
	var ip, iq, e, aP, ir, dL, is, it, bX, dM, iu, dN, dO, iv, be, dP int32
	var iw, aQ, bY, dQ, bZ, dR, dS, dT, dU, aR, dV, b0, b1, b2, ix, iy int32
	var b3, dW, iz, b4, dX, iA, dY, dZ, z, iB, iC, iD, iE, iF, bf, d0 int32
	var d1, iG, iH, iI, d2, iJ, iK, d3, iL, iM, iN, iO, iP, d4, iQ, iR int32
	var iS, iT, A, iU, iV, iW, iX, iY, bg, d5, d6, iZ, i0, aS, d7, bh int32
	var B, i1, i2, i3, i4, i5, bi, d8, d9, b5, b6, K, ea, i, eb, ec int32
	var L, i6, i7, N, i8, ed, i9, ee, ja, jb, t, ef, eg, jc, eh, jd int32
	var ei, je, jf, W, jg, jh, b7, b8, ej, ek, el, em, ap, bj, en, eo int32
	var ji, X, ep, aT, eq, er, es, et, eu, ev, aU, ew, ex, ey, jj, ez int32
	var jk, eA, jl, jm, aq, ar, eB, eC, jn, jo, eD, jp, eE, jq, jr, h int32
	var aV, js, eF, jt, ju, b9, eG, jv, eH, eI, ca, C, jw, jx, jy, jz int32
	var jA, bk, eJ, eK, jB, eL, jC, aW, cb, eM, cc, eN, eO, eP, eQ, aX int32
	var cd, eR, ce, cf, cg, jD, jE, ch, eS, jF, jG, jH, jI, jJ, eT, jK int32
	var jL, eU, jM, jN, jO, jP, jQ, eV, jR, jS, jT, jU, ci, D, jV, jW int32
	var jX, jY, jZ, bl, eW, eX, O, eY, j0, j1, aY, eZ, bm, o, e0, e1 int32
	var Y, j2, j3, P, j4, e2, j5, e3, j6, j7, u, e4, e5, j8, e6, j9 int32
	var e7, ka, kb, Z, kc, kd, cj, ck, e8, e9, fa, fb, bn, fc, as, fd int32
	var ke, aa, fe, aZ, ff, fg, fh, fi, fj, fk, bo, fl, fm, fn, fo, fp int32
	var fq, fr, kf, fs, kg, ft, kh, ki, at, ab, fu, fv, kj, kk, fw, kl int32
	var fx, km, kn, f, a0, ko, fy, kp, kq, cl, fz, kr, fA, fB, E, ks int32
	var kt, ku, kv, kw, bp, fC, fD, kx, bq, fE, ky, a1, cm, fF, cn, fG int32
	var fH, fI, fJ, a2, fK, co, cp, cq, kz, kA, cr, fL, kB, cs, fM, kC int32
	var fN, fO, F, kD, kE, kF, kG, kH, br, fP, fQ, kI, kJ, kK, fR, kL int32
	var kM, fS, kN, kO, kP, kQ, kR, fT, kS, kT, kU, kV, G, kW, kX, kY int32
	var kZ, k0, bs, fU, fV, ct, cu, Q, fW, k1, k2, a3, fX, bt, j, fY int32
	var fZ, ac, k3, k4, R, k5, f0, k6, f1, k7, k8, v, f2, f3, k9, f4 int32
	var la, f5, lb, lc, ad, ld, le, cv, cw, f6, f7, f8, f9, ga, au, bu int32
	var gb, lf, ae, gc, a4, gd, ge, gf, gg, gh, gi, bv, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, cx, gu, gv, gw, gx, cy, p, q, af, ag int32
	var ah, cz, r, k, l, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, av int32
	var aw, ax, ay, az, aA, aB, aC, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, bw, bx, by, gS, gT, H, ai, bz, gU, gV, bA, gW, gX, a5, bB int32
	var lg, lh, li, bC, gY, gZ, bD, g0, g1, g2, a6, a7 int32
	var lj int64
	var lk, ll, aD, lm, ln, aE, aF, lo, lp, aG, lq, lr, aH, aI float64
	_, _ = g9, li
	g3 = m.G0
	c = g3 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	cA = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g4
	lj = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lj
	if l3 == 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto w
	}
	if a8 == 0 {
		goto N
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto O
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 28084
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9 + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 20997
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a9+99579, c)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bD == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	g2 = m.G1
	Fn1806(m, g2+28061, 188, g2+1136)
	a = m.M
	a6 = c
	a7 = 0
y:
	m.G0 = a6 + 80
	return a7
w:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bC == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto x
u:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bB + 28084
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bB + 2893
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bB + 20997
	lg = m.G15
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_Format(m, lh, bB+99579, c+32)
	a = m.M
	goto w
aQ:
	a5 = aj + 2
	goto u
aR:
	a5 = aj + 3
	goto u
z:
	hh = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[20])))
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hi = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if cM == 0 {
		goto aS
	}
	hj = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bL, cL)
	a = m.M
	d = hj
aT:
	if d == 0 {
		goto aU
	}
	hl = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[21])))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cO == 0 {
		goto aV
	}
	hn = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, d, cN)
	a = m.M
	al = hn
aW:
	am = 190
	w = 0
	if al == w {
		r = am
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	hp = m.G5
	if al == hp {
		goto Q
	}
	hq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[21])))
	hr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cS == 0 {
		goto aX
	}
	hs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	g = hs
aY:
	if g == 0 {
		r = am
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hu = m.G34
	if aJ != hu {
		goto aZ
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G34
	if cT != hv {
		goto a0
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ll = *(*float64)(unsafe.Add(a, uint32(g)+8))
	if base.F64_gt(lk, ll) == 0 {
		goto h
	}
	n = 1
d:
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if n != 0 {
		goto Q
	}
	S = 191
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[22])))
	J = Fn1799(m, h5)
	a = m.M
	if J == 0 {
		r = S
		goto f
	}
	h6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[23])))
	h7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	di = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if di == 0 {
		goto a1
	}
	h8 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, J, dh)
	a = m.M
	s = h8
a2:
	if s == 0 {
		gw = S
		gx = J
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto T
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dk
	if dk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	ia = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[21])))
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dm == 0 {
		goto a3
	}
	ic = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, d, dl)
	a = m.M
	T = ic
a4:
	if T == 0 {
		gu = S
		gv = s
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ig = m.G23
	if ie == ig {
		goto a5
	}
	an = s
	bd = 0
	dr = c + 60
	ds = -2147483648
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bd
	ih = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[24])))
	if U == 0 {
		dA = T
		dB = an
		dC = bd
		goto a7
	}
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dt + 1
a8:
	aN = m.Env.PyObject_Vectorcall(m, an, dr, ds, U)
	a = m.M
	Fn1782(m, bd)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < du {
		goto V
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dv
	if dv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto W
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dy {
		goto X
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	if aN != 0 {
		goto a9
	}
	bW = 0
	dA = bW
	dB = bW
	dC = bW
a7:
	av = S
	aw = d
	ax = c
	ay = dA
	az = w
	aA = dB
	aB = dC
	aC = 0
v:
	gI = 0
	gJ = av
	gK = aw
	gL = ax
	gM = ay
	gN = az
	gO = aA
	gP = aB
	gQ = aC
ba:
	Fn1782(m, gI)
	a = m.M
	Fn1782(m, gP)
	a = m.M
	Fn1782(m, gM)
	a = m.M
	Fn1782(m, gO)
	a = m.M
	Fn1782(m, gQ)
	a = m.M
	gR = m.G1
	Fn1806(m, gR+28061, gJ, gR+1136)
	a = m.M
	bw = gK
	bx = gL
	by = gN
bb:
	gS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gS {
		H = bx
		ai = by
		goto F
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gT
	if gT != 0 {
		H = bx
		ai = by
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	H = bx
	ai = by
F:
	bz = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if bz == 0 {
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gU {
		goto G
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gV
	if gV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+76))
	if bA == 0 {
		a6 = H
		a7 = ai
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gW {
		a6 = H
		a7 = ai
		goto y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gX
	if gX != 0 {
		a6 = H
		a7 = ai
		goto y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a6 = H
	a7 = ai
	goto y
Y:
	cG = (2 - l2) & 3
	if cG == 0 {
		bK = l2
		goto bc
	}
	bI = l2
	bJ = c + 72 + l2<<2
	cH = cG
bd:
	hc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hc == 0 {
		a5 = bI
		goto u
	}
	cI = bI + 1
	cJ = cH + -1
	if cJ != 0 {
		bI = cI
		bJ = bJ + 4
		cH = cJ
		goto bd
	}
	bK = cI
bc:
	if uint32(l2+1) < 3 {
		goto z
	}
	aj = bK
	ak = c + 72 + bK<<2
be:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hd == 0 {
		a5 = aj
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if he != 0 {
		goto bf
	}
	a5 = aj + 1
	goto u
aN:
	ha = m.G1
	hb = Fn1933(m, l3, cB, c+56, c+72, l2, a8, ha+28084)
	a = m.M
	if hb < 0 {
		goto w
	}
	goto Y
N:
	if l2 != 2 {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cE + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cF {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cF + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bH
	goto z
O:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cD + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bF
	g5 = m.G1
	g6 = Fn1933(m, l3, cB, c+56, c+72, l2, a8, g5+28084)
	a = m.M
	if g6 < 0 {
		goto w
	}
	if 1 < uint32(l2) {
		goto z
	}
	goto Y
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cC {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cC + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bE
	goto O
bf:
	hf = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if hf == 0 {
		goto aQ
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if hg == 0 {
		goto aR
	}
	cK = aj + 4
	if cK != 2 {
		aj = cK
		ak = ak + 16
		goto be
	}
	goto z
aS:
	hk = m.Env.PyObject_GetAttr(m, bL, cL)
	a = m.M
	d = hk
	goto aT
Z:
	av = gB
	aw = gC
	ax = gD
	ay = gE
	az = gF
	aA = gG
	aB = 0
	aC = gH
	goto v
aa:
	gB = gy
	gC = d
	gD = c
	gE = 0
	gF = w
	gG = gz
	gH = gA
	goto Z
c:
	gy = k
	gz = 0
	gA = l
	goto aa
f:
	k = r
	l = 0
	goto c
l:
	cz = 0
	gI = af
	gJ = ag
	gK = d
	gL = c
	gM = cz
	gN = w
	gO = cz
	gP = cz
	gQ = ah
	goto ba
g:
	af = p
	ag = q
	ah = 0
	goto l
S:
	cy = 0
	av = gw
	aw = d
	ax = c
	ay = gx
	az = w
	aA = cy
	aB = cy
	aC = cy
	goto v
U:
	gy = gu
	gz = gv
	gA = 0
	goto aa
Q:
	ii = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[25])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dG == 0 {
		goto bk
	}
	ik = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	ao = ik
bl:
	V = 192
	if ao == 0 {
		r = V
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	im = m.G5
	if ao == im {
		goto ac
	}
	in = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[25])))
	io = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dK == 0 {
		goto bm
	}
	ip = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, d, dJ)
	a = m.M
	e = ip
bn:
	if e == 0 {
		r = V
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ir = m.G34
	if aP != ir {
		goto bo
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = m.G34
	if dL != is {
		goto bp
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ln = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ge(lm, ln) == 0 {
		goto i
	}
	i = 1
a:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto ad
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	if ec != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if i != 0 {
		goto ac
	}
	L = 193
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[22])))
	N = Fn1799(m, i7)
	a = m.M
	if N == 0 {
		r = L
		goto f
	}
	i8 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[26])))
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ee == 0 {
		goto bq
	}
	ja = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, N, ed)
	a = m.M
	t = ja
br:
	if t == 0 {
		k = L
		l = N
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	jc = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[25])))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ei == 0 {
		goto bs
	}
	je = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	W = je
bt:
	if W == 0 {
		gw = L
		gx = t
		goto S
	}
	jg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jh = m.G23
	if jg == jh {
		goto bu
	}
	ap = t
	bj = 0
	en = c + 60
	eo = -2147483648
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	ji = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[24])))
	if X == 0 {
		gB = L
		gC = d
		gD = c
		gE = ap
		gF = w
		gG = bj
		gH = W
		goto Z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ep + 1
bw:
	aT = m.Env.PyObject_Vectorcall(m, ap, en, eo, X)
	a = m.M
	Fn1782(m, bj)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto af
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	es = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < es {
		goto ag
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = et
	if et != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	eu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eu {
		goto ah
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ev
	if ev != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	aU = 0
	if aT == aU {
		k = L
		l = aU
		goto c
	}
	ew = 0
	Fn1843(m, aT, ew, ew)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		k = L
		l = aU
		goto c
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		k = L
		l = aU
		goto c
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	k = L
	l = aU
	goto c
h:
	n = 0
	goto d
m:
	de = 0
	if I < de {
		af = g
		ag = am
		ah = de
		goto l
	}
	n = I
	goto d
ai:
	y = m.Env.PyObject_RichCompare(m, b, g, int32(4))
	a = m.M
	if y == 0 {
		p = g
		q = am
		goto g
	}
	hZ = m.G9
	if y == hZ {
		goto aj
	}
	h0 = m.G10
	if y == h0 {
		goto aj
	}
	h1 = m.G5
	if y != h1 {
		goto bx
	}
aj:
	h2 = m.G9
	bc = base.B2i32(y == h2)
by:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		I = bc
		goto m
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		I = bc
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	I = bc
	goto m
A:
	n = base.B2i32(0 < bb)
	goto d
H:
	if aM == 0 {
		n = bP
		goto d
	}
	if aK&2 != 0 {
		goto bz
	}
	db = aM
bA:
	bb = db
	goto A
bB:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aM = hX - hY
	goto H
aU:
	da = m.G1
	Fn1806(m, da+28061, 189, da+1136)
	a = m.M
	H = c
	ai = 0
	goto F
aV:
	ho = m.Env.PyObject_GetAttr(m, d, cN)
	a = m.M
	al = ho
	goto aW
aX:
	ht = m.Env.PyObject_GetAttr(m, d, cR)
	a = m.M
	g = ht
	goto aY
q:
	x = m.Env.PyObject_RichCompare(m, b, g, int32(4))
	a = m.M
	if x == 0 {
		p = g
		q = am
		goto g
	}
	hS = m.G9
	if x == hS {
		goto ak
	}
	hT = m.G10
	if x == hT {
		goto ak
	}
	hU = m.G5
	if x != hU {
		goto bC
	}
ak:
	hV = m.G9
	ba = base.B2i32(x == hV)
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c8 {
		I = ba
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c9
	if c9 != 0 {
		I = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	I = ba
	goto m
aZ:
	hy = m.G12
	if aJ != hy {
		goto bE
	}
	if b == g {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G12
	if cX != hz {
		goto bF
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK != bN {
		goto bG
	}
	aL = int32(uint32(aK) >> 3)
bH:
	bP = 0
	if aL == bP {
		n = bP
		goto d
	}
	if aL == 1 {
		goto bB
	}
	c3 = aL<<2 + 8
	bQ = aL
	bR = b + c3
	bS = g + c3
bI:
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	hB = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = hA - hB
	if uint32(bQ) < 2 {
		aM = bT
		goto H
	}
	c4 = -4
	if bT == 0 {
		bQ = bQ + -1
		bR = bR + c4
		bS = bS + c4
		goto bI
	}
	aM = bT
	goto H
a0:
	hw = m.G12
	if cT != hw {
		goto q
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bM) {
		goto bJ
	}
	cU = 1
	hx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_gt(aD, base.F64_convert_i32_s(hx*(cU-bM&3))) != 0 {
		n = cU
		goto d
	}
	goto h
bJ:
	if uint64(base.I64_reinterpret_f64(aD)<<1) < 18437736874454810624 {
		goto bK
	}
	if base.F64_gt(aD, float64(0)) == 0 {
		goto h
	}
	n = 1
	goto d
bK:
	cV = bM & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bL
	}
	cW = 1
	if uint32(cW) < uint32(cV) {
		n = cW
		goto d
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) != 0 {
		goto h
	}
	goto ai
bL:
	if cV == 0 {
		goto h
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) == 0 {
		goto ai
	}
	n = 1
	goto d
bE:
	hE = m.G14
	if aJ != hE {
		goto bM
	}
	if b == g {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hG = m.G14
	if hF != hG {
		goto q
	}
	c5 = m.Env.PyUnicode_Compare(m, b, g)
	a = m.M
	if c5 != -1 {
		goto bN
	}
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH != 0 {
		p = g
		q = am
		goto g
	}
bN:
	n = base.B2i32(0 < c5)
	goto d
bF:
	hC = m.G34
	if cX != hC {
		goto q
	}
	hD = Fn1949(m, b, g)
	a = m.M
	I = hD
	goto m
bG:
	cY = 3
	bO = aK & cY
	cZ = bN & cY
	if !(uint32(bO) <= uint32(cZ)) {
		bb = -1
		goto A
	}
	if !(uint32(cZ) <= uint32(bO)) {
		bb = 1
		goto A
	}
	c0 = 3
	c1 = int32(uint32(aK) >> (uint(c0) % 32))
	c2 = (c1 - int32(uint32(bN)>>(uint(c0)%32))) * (1 - bO)
	if c2 != 0 {
		bb = c2
		goto A
	}
	aL = c1
	goto bH
bM:
	hI = m.G13
	if aJ != hI {
		goto bO
	}
	if b == g {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G13
	if c6 != hJ {
		goto bP
	}
	hK = Fn1963(m, b, g)
	a = m.M
	n = hK
	goto d
bO:
	hN = m.G36
	if aJ != hN {
		goto q
	}
	if b == g {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hO = m.G36
	if c7 != hO {
		goto bQ
	}
	hP = Fn1965(m, b, g)
	a = m.M
	n = hP
	goto d
bP:
	hL = m.G36
	if c6 != hL {
		goto q
	}
	hM = Fn1964(m, b, g)
	a = m.M
	n = hM
	goto d
bQ:
	hQ = m.G13
	if c7 != hQ {
		goto q
	}
	hR = Fn1966(m, b, g)
	a = m.M
	n = hR
	goto d
bC:
	hW = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ba = hW
	goto bD
bz:
	db = 0 - aM
	goto bA
bx:
	h3 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bc = h3
	goto by
a1:
	h9 = m.Env.PyObject_GetAttr(m, J, dh)
	a = m.M
	s = h9
	goto a2
a3:
	id = m.Env.PyObject_GetAttr(m, d, dl)
	a = m.M
	T = id
	goto a4
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dn {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dn + 1
bR:
	do = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < do {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = do + 1
bS:
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	an = bU
	bd = bV
	dr = c + 56
	ds = 1
	goto a6
a9:
	aO = 0
	Fn1843(m, aN, aO, aO)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		k = S
		l = aO
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		k = S
		l = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	k = S
	l = aO
	goto c
bk:
	il = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	ao = il
	goto bl
ac:
	jj = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[27])))
	jk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eA == 0 {
		goto bT
	}
	jl = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, d, ez)
	a = m.M
	aq = jl
bU:
	ar = 195
	if aq == 0 {
		r = ar
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	jn = m.G5
	if aq == jn {
		goto an
	}
	jo = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[27])))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eE == 0 {
		goto bV
	}
	jq = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, d, eD)
	a = m.M
	h = jq
bW:
	if h == 0 {
		r = ar
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	js = m.G34
	if aV != js {
		goto bX
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G34
	if eF != jt {
		goto bY
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lp = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_lt(lo, lp) == 0 {
		goto j
	}
	o = 1
e:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	if o != 0 {
		goto an
	}
	Y = 196
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[22])))
	P = Fn1799(m, j3)
	a = m.M
	if P == 0 {
		r = Y
		goto f
	}
	j4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[28])))
	j5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if e3 == 0 {
		goto bZ
	}
	j6 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, P, e2)
	a = m.M
	u = j6
b0:
	if u == 0 {
		gs = Y
		gt = P
		goto ap
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto aq
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aq:
	j8 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[27])))
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if e7 == 0 {
		goto b1
	}
	ka = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, d, e6)
	a = m.M
	Z = ka
b2:
	if Z == 0 {
		k = Y
		l = u
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kd = m.G23
	if kc == kd {
		goto b3
	}
	bn = 0
	fc = c + 60
	as = u
	fd = -2147483648
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bn
	ke = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[24])))
	if aa == 0 {
		fm = bn
		fn = Z
		fo = as
		goto b5
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fe + 1
b6:
	aZ = m.Env.PyObject_Vectorcall(m, as, fc, fd, aa)
	a = m.M
	Fn1782(m, bn)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	bo = 0
	if aZ != 0 {
		goto b7
	}
	fl = 0
	fm = fl
	fn = fl
	fo = bo
b5:
	av = Y
	aw = d
	ax = c
	ay = fm
	az = w
	aA = 0
	aB = fn
	aC = fo
	goto v
bm:
	iq = m.Env.PyObject_GetAttr(m, d, dJ)
	a = m.M
	e = iq
	goto bn
n:
	ea = 0
	if K < ea {
		af = e
		ag = V
		ah = ea
		goto l
	}
	i = K
	goto a
I:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	K = b5
	goto n
au:
	B = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if B == 0 {
		p = e
		q = V
		goto g
	}
	i1 = m.G9
	if B == i1 {
		goto av
	}
	i2 = m.G10
	if B == i2 {
		goto av
	}
	i3 = m.G5
	if B != i3 {
		goto b8
	}
av:
	i4 = m.G9
	bi = base.B2i32(B == i4)
b9:
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		K = bi
		goto n
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		K = bi
		goto n
	}
	b5 = bi
	b6 = B
	goto I
B:
	i = int32(uint32(bh^-1) >> 31)
	goto a
J:
	if aS != 0 {
		goto ca
	}
	i = 1
	goto a
i:
	i = 0
	goto a
cb:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = iZ - i0
	goto J
r:
	A = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if A == 0 {
		p = e
		q = V
		goto g
	}
	iU = m.G9
	if A == iU {
		goto aw
	}
	iV = m.G10
	if A == iV {
		goto aw
	}
	iW = m.G5
	if A != iW {
		goto cc
	}
aw:
	iX = m.G9
	bg = base.B2i32(A == iX)
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d5 {
		K = bg
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d6
	if d6 != 0 {
		K = bg
		goto n
	}
	b5 = bg
	b6 = A
	goto I
bo:
	iv = m.G12
	if aP != iv {
		goto ce
	}
	be = 1
	if b == e {
		i = be
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G12
	if dP != iw {
		goto cf
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ != bY {
		goto cg
	}
	aR = int32(uint32(aQ) >> 3)
ch:
	if aR == 0 {
		i = be
		goto a
	}
	if aR == 1 {
		goto cb
	}
	dV = aR<<2 + 8
	b0 = aR
	b1 = b + dV
	b2 = e + dV
ci:
	ix = *(*int32)(unsafe.Add(a, uint32(b1)))
	iy = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = ix - iy
	if uint32(b0) < 2 {
		aS = b3
		goto J
	}
	dW = -4
	if b3 == 0 {
		b0 = b0 + -1
		b1 = b1 + dW
		b2 = b2 + dW
		goto ci
	}
	aS = b3
	goto J
bp:
	it = m.G12
	if dL != it {
		goto r
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bX) {
		goto cj
	}
	dM = 1
	iu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ge(aE, base.F64_convert_i32_s(iu*(dM-bX&3))) == 0 {
		goto i
	}
	i = dM
	goto a
cj:
	if uint64(base.I64_reinterpret_f64(aE)<<1) < 18437736874454810624 {
		goto ck
	}
	if base.F64_ge(aE, float64(0)) == 0 {
		goto i
	}
	i = 1
	goto a
ck:
	dN = bX & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto cl
	}
	dO = 1
	if uint32(dO) < uint32(dN) {
		i = dO
		goto a
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		goto i
	}
	goto au
cl:
	if dN == 0 {
		goto i
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) == 0 {
		goto au
	}
	i = 1
	goto a
ce:
	iG = m.G14
	if aP != iG {
		goto cm
	}
	if b != e {
		goto cn
	}
	i = 1
	goto a
cf:
	iz = m.G34
	if dP != iz {
		goto r
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(b4) {
		goto co
	}
	dX = 1
	iA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_le(aF, base.F64_convert_i32_s(iA*(dX-b4&3))) != 0 {
		i = dX
		goto a
	}
	goto i
cg:
	dQ = 3
	bZ = aQ & dQ
	dR = bY & dQ
	if !(uint32(bZ) <= uint32(dR)) {
		bh = -1
		goto B
	}
	if !(uint32(dR) <= uint32(bZ)) {
		bh = 1
		goto B
	}
	dS = 3
	dT = int32(uint32(aQ) >> (uint(dS) % 32))
	dU = (dT - int32(uint32(bY)>>(uint(dS)%32))) * (1 - bZ)
	if dU != 0 {
		bh = dU
		goto B
	}
	aR = dT
	goto ch
co:
	if uint64(base.I64_reinterpret_f64(aF)<<1) < 18437736874454810624 {
		goto cp
	}
	if base.F64_le(aF, float64(0)) == 0 {
		goto i
	}
	i = be
	goto a
cp:
	dY = b4 & 3
	if base.F64_ge(aF, float64(0)) == 0 {
		goto cq
	}
	dZ = 1
	if uint32(dZ) < uint32(dY) {
		goto i
	}
	if base.F64_lt(aF, float64(1.073741824e+09)) != 0 {
		i = dZ
		goto a
	}
cr:
	z = m.Env.PyObject_RichCompare(m, b, e, int32(5))
	a = m.M
	if z == 0 {
		p = e
		q = V
		goto g
	}
	iB = m.G9
	if z == iB {
		goto ax
	}
	iC = m.G10
	if z == iC {
		goto ax
	}
	iD = m.G5
	if z != iD {
		goto cs
	}
ax:
	iE = m.G9
	bf = base.B2i32(z == iE)
ct:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		K = bf
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 == 0 {
		b5 = bf
		b6 = z
		goto I
	}
	K = bf
	goto n
cq:
	if dY == 0 {
		i = be
		goto a
	}
	if base.F64_gt(aF, float64(-1.073741824e+09)) != 0 {
		goto i
	}
	goto cr
cs:
	iF = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	bf = iF
	goto ct
cm:
	iK = m.G13
	if aP != iK {
		goto cu
	}
	if b != e {
		goto cv
	}
	i = 1
	goto a
cn:
	iH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iI = m.G14
	if iH != iI {
		goto r
	}
	d2 = m.Env.PyUnicode_Compare(m, b, e)
	a = m.M
	if d2 != -1 {
		goto cw
	}
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		p = e
		q = V
		goto g
	}
cw:
	i = int32(uint32(d2^-1) >> 31)
	goto a
cu:
	iP = m.G36
	if aP != iP {
		goto r
	}
	if b != e {
		goto cx
	}
	i = 1
	goto a
cv:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iL = m.G13
	if d3 == iL {
		iM = Fn1967(m, b, e)
		a = m.M
		i = iM
		goto a
	}
	iN = m.G36
	if d3 != iN {
		goto r
	}
	iO = Fn1968(m, b, e)
	a = m.M
	i = iO
	goto a
cx:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G36
	if d4 == iQ {
		iR = Fn1969(m, b, e)
		a = m.M
		i = iR
		goto a
	}
	iS = m.G13
	if d4 != iS {
		goto r
	}
	iT = Fn1970(m, b, e)
	a = m.M
	i = iT
	goto a
cc:
	iY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bg = iY
	goto cd
ca:
	if aQ&2 != 0 {
		goto cy
	}
	d7 = aS
cz:
	bh = d7
	goto B
cy:
	d7 = 0 - aS
	goto cz
b8:
	i5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bi = i5
	goto b9
bq:
	jb = m.Env.PyObject_GetAttr(m, N, ed)
	a = m.M
	t = jb
	goto br
bs:
	jf = m.Env.PyObject_GetAttr(m, d, eh)
	a = m.M
	W = jf
	goto bt
bu:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ej {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ej + 1
cA:
	ek = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ek {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ek + 1
cB:
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto ay
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	ap = b7
	bj = b8
	en = c + 56
	eo = 1
	goto bv
bT:
	jm = m.Env.PyObject_GetAttr(m, d, ez)
	a = m.M
	aq = jm
	goto bU
ap:
	cx = 0
	av = gs
	aw = d
	ax = c
	ay = cx
	az = w
	aA = cx
	aB = gt
	aC = cx
	goto v
an:
	kf = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[29])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if ft == 0 {
		goto cC
	}
	kh = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, d, fs)
	a = m.M
	at = kh
cD:
	ab = 197
	if at == 0 {
		r = ab
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fu {
		goto az
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fv
	if fv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	kj = m.G5
	if at == kj {
		goto aA
	}
	kk = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[29])))
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fx == 0 {
		goto cE
	}
	km = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, d, fw)
	a = m.M
	f = km
cF:
	if f == 0 {
		r = ab
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ko = m.G34
	if a0 != ko {
		goto cG
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kp = m.G34
	if fy != kp {
		goto cH
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lr = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_le(lq, lr) == 0 {
		goto k
	}
	j = 1
b:
	fY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fY {
		goto aB
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fZ
	if fZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	if j != 0 {
		goto aA
	}
	ac = 198
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[22])))
	R = Fn1799(m, k4)
	a = m.M
	if R == 0 {
		r = ac
		goto f
	}
	k5 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[30])))
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if f1 == 0 {
		goto cI
	}
	k7 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, R, f0)
	a = m.M
	v = k7
cJ:
	if v == 0 {
		gu = ac
		gv = R
		goto U
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f2 {
		goto aC
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f3
	if f3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	k9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[29])))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if f5 == 0 {
		goto cK
	}
	lb = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, d, f4)
	a = m.M
	ad = lb
cL:
	if ad == 0 {
		gs = ac
		gt = v
		goto ap
	}
	ld = *(*int32)(unsafe.Add(a, uint32(v)+4))
	le = m.G23
	if ld == le {
		goto cM
	}
	ga = c + 60
	au = v
	bu = 0
	gb = -2147483648
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bu
	lf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[24])))
	if ae == 0 {
		gk = ad
		gl = au
		gm = bu
		goto cO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gc + 1
cP:
	a4 = m.Env.PyObject_Vectorcall(m, au, ga, gb, ae)
	a = m.M
	Fn1782(m, bu)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ge
	if ge != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	gh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gh {
		goto aF
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gi
	if gi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	bv = 0
	if a4 != 0 {
		goto cQ
	}
	gj = 0
	gk = gj
	gl = gj
	gm = bv
cO:
	av = ac
	aw = d
	ax = c
	ay = 0
	az = w
	aA = gk
	aB = gl
	aC = gm
	goto v
bV:
	jr = m.Env.PyObject_GetAttr(m, d, eD)
	a = m.M
	h = jr
	goto bW
j:
	o = 0
	goto e
C:
	o = int32(uint32(bm) >> 31)
	goto e
K:
	if aY == 0 {
		o = cd
		goto e
	}
	if aW&2 != 0 {
		goto cR
	}
	eZ = aY
cS:
	bm = eZ
	goto C
cT:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = j0 - j1
	goto K
o:
	eY = 0
	if O < eY {
		af = h
		ag = ar
		ah = eY
		goto l
	}
	o = O
	goto e
s:
	ci = 0
	D = m.Env.PyObject_RichCompare(m, b, h, ci)
	a = m.M
	if D == ci {
		af = h
		ag = ar
		ah = ci
		goto l
	}
	jV = m.G9
	if D == jV {
		goto aG
	}
	jW = m.G10
	if D == jW {
		goto aG
	}
	jX = m.G5
	if D != jX {
		goto cU
	}
aG:
	jY = m.G9
	bl = base.B2i32(D == jY)
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		O = bl
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		O = bl
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = bl
	goto o
bX:
	jB = m.G12
	if aV != jB {
		goto cW
	}
	if b == h {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jC = m.G12
	if eL != jC {
		goto cX
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aW != cb {
		goto cY
	}
	aX = int32(uint32(aW) >> 3)
cZ:
	cd = 0
	if aX == cd {
		o = cd
		goto e
	}
	if aX == 1 {
		goto cT
	}
	eR = aX<<2 + 8
	ce = aX
	cf = b + eR
	cg = h + eR
c0:
	jD = *(*int32)(unsafe.Add(a, uint32(cf)))
	jE = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = jD - jE
	if uint32(ce) < 2 {
		aY = ch
		goto K
	}
	eS = -4
	if ch == 0 {
		ce = ce + -1
		cf = cf + eS
		cg = cg + eS
		goto c0
	}
	aY = ch
	goto K
bY:
	ju = m.G12
	if eF != ju {
		goto s
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(b9) {
		goto c1
	}
	eG = 1
	jv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_lt(aG, base.F64_convert_i32_s(jv*(eG-b9&3))) != 0 {
		o = eG
		goto e
	}
	goto j
c1:
	if uint64(base.I64_reinterpret_f64(aG)<<1) < 18437736874454810624 {
		goto c2
	}
	if base.F64_lt(aG, float64(0)) == 0 {
		goto j
	}
	o = 1
	goto e
c2:
	eH = b9 & 3
	if base.F64_ge(aG, float64(0)) == 0 {
		goto c3
	}
	eI = 1
	if uint32(eI) < uint32(eH) {
		goto j
	}
	if base.F64_lt(aG, float64(1.073741824e+09)) != 0 {
		o = eI
		goto e
	}
c4:
	ca = 0
	C = m.Env.PyObject_RichCompare(m, b, h, ca)
	a = m.M
	if C == ca {
		af = h
		ag = ar
		ah = ca
		goto l
	}
	jw = m.G9
	if C == jw {
		goto aH
	}
	jx = m.G10
	if C == jx {
		goto aH
	}
	jy = m.G5
	if C != jy {
		goto c5
	}
aH:
	jz = m.G9
	bk = base.B2i32(C == jz)
c6:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		O = bk
		goto o
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		O = bk
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = bk
	goto o
c3:
	if eH == 0 {
		o = 1
		goto e
	}
	if base.F64_gt(aG, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto c4
c5:
	jA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bk = jA
	goto c6
cW:
	jH = m.G14
	if aV != jH {
		goto c7
	}
	if b == h {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G14
	if jI != jJ {
		goto s
	}
	eT = m.Env.PyUnicode_Compare(m, b, h)
	a = m.M
	if eT != -1 {
		goto c8
	}
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		p = h
		q = ar
		goto g
	}
c8:
	o = int32(uint32(eT) >> 31)
	goto e
cX:
	jF = m.G34
	if eL != jF {
		goto s
	}
	jG = Fn1971(m, b, h)
	a = m.M
	O = jG
	goto o
cY:
	eM = 3
	cc = aW & eM
	eN = cb & eM
	if !(uint32(cc) <= uint32(eN)) {
		bm = -1
		goto C
	}
	if !(uint32(eN) <= uint32(cc)) {
		bm = 1
		goto C
	}
	eO = 3
	eP = int32(uint32(aW) >> (uint(eO) % 32))
	eQ = (eP - int32(uint32(cb)>>(uint(eO)%32))) * (1 - cc)
	if eQ != 0 {
		bm = eQ
		goto C
	}
	aX = eP
	goto cZ
c7:
	jL = m.G13
	if aV != jL {
		goto c9
	}
	if b == h {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jM = m.G13
	if eU != jM {
		goto da
	}
	jN = Fn1972(m, b, h)
	a = m.M
	o = jN
	goto e
c9:
	jQ = m.G36
	if aV != jQ {
		goto s
	}
	if b == h {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jR = m.G36
	if eV != jR {
		goto db
	}
	jS = Fn1974(m, b, h)
	a = m.M
	o = jS
	goto e
da:
	jO = m.G36
	if eU != jO {
		goto s
	}
	jP = Fn1973(m, b, h)
	a = m.M
	o = jP
	goto e
db:
	jT = m.G13
	if eV != jT {
		goto s
	}
	jU = Fn1975(m, b, h)
	a = m.M
	o = jU
	goto e
cU:
	jZ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	bl = jZ
	goto cV
cR:
	eZ = 0 - aY
	goto cS
bZ:
	j7 = m.Env.PyObject_GetAttr(m, P, e2)
	a = m.M
	u = j7
	goto b0
b1:
	kb = m.Env.PyObject_GetAttr(m, d, e6)
	a = m.M
	Z = kb
	goto b2
b3:
	cj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(u)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = e8 + 1
dc:
	e9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < e9 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = e9 + 1
dd:
	fa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	bn = ck
	fc = c + 56
	as = cj
	fd = 1
	goto b4
b7:
	fp = 0
	Fn1843(m, aZ, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fq {
		k = Y
		l = bo
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fr
	if fr != 0 {
		k = Y
		l = bo
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	k = Y
	l = bo
	goto c
cC:
	ki = m.Env.PyObject_GetAttr(m, d, fs)
	a = m.M
	at = ki
	goto cD
aA:
	gr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gr {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = gr + 1
de:
	bw = d
	bx = c
	by = b
	goto bb
cE:
	kn = m.Env.PyObject_GetAttr(m, d, fw)
	a = m.M
	f = kn
	goto cF
D:
	j = base.B2i32(bt < 1)
	goto b
L:
	if a3 != 0 {
		goto df
	}
	j = 1
	goto b
k:
	j = 0
	goto b
dg:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = k1 - k2
	goto L
p:
	fW = 0
	if Q < fW {
		af = f
		ag = ab
		ah = fW
		goto l
	}
	j = Q
	goto b
M:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	Q = ct
	goto p
t:
	G = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if G == 0 {
		p = f
		q = ab
		goto g
	}
	kW = m.G9
	if G == kW {
		goto aJ
	}
	kX = m.G10
	if G == kX {
		goto aJ
	}
	kY = m.G5
	if G != kY {
		goto dh
	}
aJ:
	kZ = m.G9
	bs = base.B2i32(G == kZ)
di:
	fU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fU {
		Q = bs
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fV
	if fV != 0 {
		Q = bs
		goto p
	}
	ct = bs
	cu = G
	goto M
cG:
	kx = m.G12
	if a0 != kx {
		goto dj
	}
	bq = 1
	if b == f {
		j = bq
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = m.G12
	if fE != ky {
		goto dk
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a1 != cm {
		goto dl
	}
	a2 = int32(uint32(a1) >> 3)
dm:
	if a2 == 0 {
		j = bq
		goto b
	}
	if a2 == 1 {
		goto dg
	}
	fK = a2<<2 + 8
	co = a2
	cp = b + fK
	cq = f + fK
dn:
	kz = *(*int32)(unsafe.Add(a, uint32(cp)))
	kA = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = kz - kA
	if uint32(co) < 2 {
		a3 = cr
		goto L
	}
	fL = -4
	if cr == 0 {
		co = co + -1
		cp = cp + fL
		cq = cq + fL
		goto dn
	}
	a3 = cr
	goto L
cH:
	kq = m.G12
	if fy != kq {
		goto t
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cl) {
		goto do
	}
	fz = 1
	kr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_le(aH, base.F64_convert_i32_s(kr*(fz-cl&3))) == 0 {
		goto k
	}
	j = fz
	goto b
do:
	if uint64(base.I64_reinterpret_f64(aH)<<1) < 18437736874454810624 {
		goto dp
	}
	if base.F64_le(aH, float64(0)) == 0 {
		goto k
	}
	j = 1
	goto b
dp:
	fA = cl & 3
	if base.F64_ge(aH, float64(0)) == 0 {
		goto dq
	}
	fB = 1
	if uint32(fB) < uint32(fA) {
		goto k
	}
	if base.F64_lt(aH, float64(1.073741824e+09)) != 0 {
		j = fB
		goto b
	}
dr:
	E = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if E == 0 {
		p = f
		q = ab
		goto g
	}
	ks = m.G9
	if E == ks {
		goto aK
	}
	kt = m.G10
	if E == kt {
		goto aK
	}
	ku = m.G5
	if E != ku {
		goto ds
	}
aK:
	kv = m.G9
	bp = base.B2i32(E == kv)
dt:
	fC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fC {
		Q = bp
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fD
	if fD == 0 {
		ct = bp
		cu = E
		goto M
	}
	Q = bp
	goto p
dq:
	if fA == 0 {
		j = 1
		goto b
	}
	if base.F64_gt(aH, float64(-1.073741824e+09)) != 0 {
		goto k
	}
	goto dr
ds:
	kw = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bp = kw
	goto dt
dj:
	kI = m.G14
	if a0 != kI {
		goto du
	}
	if b != f {
		goto dv
	}
	j = 1
	goto b
dk:
	kB = m.G34
	if fE != kB {
		goto t
	}
	aI = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(cs) {
		goto dw
	}
	fM = 1
	kC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if base.F64_ge(aI, base.F64_convert_i32_s(kC*(fM-cs&3))) != 0 {
		j = fM
		goto b
	}
	goto k
dl:
	fF = 3
	cn = a1 & fF
	fG = cm & fF
	if !(uint32(cn) <= uint32(fG)) {
		bt = -1
		goto D
	}
	if !(uint32(fG) <= uint32(cn)) {
		bt = 1
		goto D
	}
	fH = 3
	fI = int32(uint32(a1) >> (uint(fH) % 32))
	fJ = (fI - int32(uint32(cm)>>(uint(fH)%32))) * (1 - cn)
	if fJ != 0 {
		bt = fJ
		goto D
	}
	a2 = fI
	goto dm
dw:
	if uint64(base.I64_reinterpret_f64(aI)<<1) < 18437736874454810624 {
		goto dx
	}
	if base.F64_ge(aI, float64(0)) == 0 {
		goto k
	}
	j = bq
	goto b
dx:
	fN = cs & 3
	if base.F64_ge(aI, float64(0)) == 0 {
		goto dy
	}
	fO = 1
	if uint32(fO) < uint32(fN) {
		j = fO
		goto b
	}
	if base.F64_lt(aI, float64(1.073741824e+09)) != 0 {
		goto k
	}
dz:
	F = m.Env.PyObject_RichCompare(m, b, f, int32(1))
	a = m.M
	if F == 0 {
		p = f
		q = ab
		goto g
	}
	kD = m.G9
	if F == kD {
		goto aL
	}
	kE = m.G10
	if F == kE {
		goto aL
	}
	kF = m.G5
	if F != kF {
		goto dA
	}
aL:
	kG = m.G9
	br = base.B2i32(F == kG)
dB:
	fP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fP {
		Q = br
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fQ
	if fQ == 0 {
		ct = br
		cu = F
		goto M
	}
	Q = br
	goto p
dy:
	if fN == 0 {
		goto k
	}
	if base.F64_gt(aI, float64(-1.073741824e+09)) != 0 {
		j = bq
		goto b
	}
	goto dz
dA:
	kH = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	br = kH
	goto dB
du:
	kM = m.G13
	if a0 != kM {
		goto dC
	}
	if b != f {
		goto dD
	}
	j = 1
	goto b
dv:
	kJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kK = m.G14
	if kJ != kK {
		goto t
	}
	fR = m.Env.PyUnicode_Compare(m, b, f)
	a = m.M
	if fR != -1 {
		goto dE
	}
	kL = m.Env.PyErr_Occurred(m)
	a = m.M
	if kL != 0 {
		p = f
		q = ab
		goto g
	}
dE:
	j = base.B2i32(fR < 1)
	goto b
dC:
	kR = m.G36
	if a0 != kR {
		goto t
	}
	if b != f {
		goto dF
	}
	j = 1
	goto b
dD:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = m.G13
	if fS == kN {
		kO = Fn1976(m, b, f)
		a = m.M
		j = kO
		goto b
	}
	kP = m.G36
	if fS != kP {
		goto t
	}
	kQ = Fn1977(m, b, f)
	a = m.M
	j = kQ
	goto b
dF:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kS = m.G36
	if fT == kS {
		kT = Fn1978(m, b, f)
		a = m.M
		j = kT
		goto b
	}
	kU = m.G13
	if fT != kU {
		goto t
	}
	kV = Fn1979(m, b, f)
	a = m.M
	j = kV
	goto b
dh:
	k0 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bs = k0
	goto di
df:
	if a1&2 != 0 {
		goto dG
	}
	fX = a3
dH:
	bt = fX
	goto D
dG:
	fX = 0 - a3
	goto dH
cI:
	k8 = m.Env.PyObject_GetAttr(m, R, f0)
	a = m.M
	v = k8
	goto cJ
cK:
	lc = m.Env.PyObject_GetAttr(m, d, f4)
	a = m.M
	ad = lc
	goto cL
cM:
	cv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < f6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = f6 + 1
dI:
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f7 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f7 + 1
dJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f8 {
		goto aM
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f9
	if f9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	ga = c + 56
	au = cv
	bu = cw
	gb = 1
	goto cN
cQ:
	gn = 0
	Fn1843(m, a4, gn, gn)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gp {
		k = ac
		l = bv
		goto c
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gq
	if gq != 0 {
		k = ac
		l = bv
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	k = ac
	l = bv
	goto c
}
func Fn3891(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, gp, b, gq, b7, gr, gs, gt, b8, b9, aR, z, ca, cb, cc, cd int32
	var ce, cf, bg, gu, gv, gw, gx, bh, cg, bi, ch, gy, bj, gz, ci, gA int32
	var cj, ck, cl, cm, cn, co, cp, cq, j, an, cr, cs, bk, gB, gC, Y int32
	var aS, L, gD, gE, ct, cu, gF, cv, cw, bl, ao, gG, gH, bm, aT, bn int32
	var bo, aU, aV, bp, bq, aW, br, gI, gJ, cx, cy, aX, gK, aY, cz, cA int32
	var gL, cB, cC, bs, aZ, cD, gM, cE, cF, bt, cG, cH, cI, cJ, cK, cL int32
	var bu, bv, gN, gO, gP, cM, cN, gQ, cO, gR, cP, a0, gS, cQ, gT, cR int32
	var gU, cS, bw, gV, gW, cT, ap, cU, cV, cW, cX, gX, gY, cY, gZ, g0 int32
	var bx, cZ, g1, c0, g2, g3, g4, c1, by, g5, g6, g7, g8, bz, g9, ha int32
	var c2, c3, hb, hc, c4, hd, c5, he, c6, hf, c7, hg, c8, c9, hh, bA int32
	var hi, hj, N, da, db, hk, hl, hm, dc, dd, de, df, hn, dg, ho, O int32
	var hp, dh, Z, hq, hr, hs, di, dj, dk, dl, a1, ht, hu, hv, hw, aa int32
	var bB, dm, hx, hy, hz, dn, do, dp, dq, hA, f, g, dr, aq, hB, hC int32
	var hD, hE, r, hF, hG, bC, ds, hH, hI, hJ, dt, hK, hL, du, dv, dw int32
	var bD, ar, hM, hN, hO, hP, P, bE, hQ, bF, hR, hS, Q, dx, dy, dz int32
	var hT, hU, hV, dA, hW, hX, dB, dC, dD, dE, as, hY, hZ, h0, h1, A int32
	var h2, h3, h4, h5, dF, h6, h7, dG, dH, dI, dJ, at, h8, h9, ia, ib int32
	var s, ic, id, bG, dK, ie, ig, ih, dL, ii, ij, dM, dN, dO, dP, au int32
	var ik, il, im, in, B, io, ip, iq, ir, dQ, is, it, dR, dS, dT, dU int32
	var av, iu, iv, iw, ix, C, iy, iz, iA, iB, dV, iC, iD, dW, dX, dY int32
	var dZ, aw, iE, iF, iG, iH, D, iI, iJ, iK, iL, d0, iM, iN, d1, d2 int32
	var d3, d4, ax, iO, iP, iQ, iR, E, iS, iT, iU, iV, d5, iW, iX, d6 int32
	var d7, d8, d9, ay, iY, iZ, i0, i1, t, i2, i3, bH, ea, i4, i5, i6 int32
	var eb, i7, i8, ec, ed, ee, ef, az, i9, ja, jb, jc, F, jd, je, jf int32
	var jg, eg, jh, ji, eh, ei, ej, ek, aA, jj, jk, jl, jm, G, jn, jo int32
	var jp, jq, el, jr, js, em, en, eo, ep, eq, jt, ju, R, jv, er, jw int32
	var jx, jy, es, et, eu, ev, aB, jz, jA, jB, jC, H, jD, jE, bI, ew int32
	var ex, ey, jF, jG, jH, ez, eA, aC, jI, jJ, jK, jL, S, jM, eB, eC int32
	var jN, jO, jP, eD, eE, aD, jQ, jR, jS, jT, T, jU, eF, eG, jV, jW int32
	var jX, eH, eI, aE, jY, jZ, j0, j1, U, j2, eJ, eK, j3, j4, j5, eL int32
	var eM, j6, j7, ab, eN, j8, j9, eO, eP, eQ, eR, ka, kb, I, kc, eS int32
	var kd, eT, ke, kf, V, eU, eV, eW, eX, eY, bJ, bK, kg, kh, ac, bL int32
	var bM, ki, kj, aF, ad, eZ, e0, bN, a2, e1, e2, e3, e4, bO, e5, e6 int32
	var a3, bP, kk, kl, J, km, e7, kn, e8, ko, kp, W, e9, fa, o, ae int32
	var fb, fc, fd, kq, kr, fe, ks, ff, fg, bQ, kt, ku, af, ag, bR, kv int32
	var kw, p, fh, fi, fj, kx, ky, n, fk, kz, kA, ah, K, fl, fm, fn int32
	var fo, fp, fq, a4, fr, kB, kC, kD, fs, ft, ai, a5, kE, kF, u, kG int32
	var kH, X, kI, kJ, aj, kK, kL, aG, ak, fu, fv, fw, fx, fy, fz, aH int32
	var fA, fB, fC, fD, al, fE, fF, a6, kM, kN, kO, kP, kQ, aI, fG, fH int32
	var fI, fJ, fK, fL, a7, a8, a9, fM, fN, fO, fP, bS, bT, bU, bV, bW int32
	var bX, fQ, bY, bZ, b0, aJ, v, fR, fS, fT, fU, kR, kS, kT, kU, kV int32
	var b1, fV, fW, kW, b2, kX, kY, kZ, h, i, fX, k0, k1, k2, am, fY int32
	var fZ, k3, k4, k5, f0, f1, f2, q, f3, k6, k7, k8, b3, f4, f5, f6 int32
	var f7, f8, w, f9, c, d, e, ga, aK, aL, aM, aN, gb, gc, aO, aP int32
	var aQ, ba, bb, bc, gd, ge, k, l, bd, gf, gg, be, gh, gi, k9, gj int32
	var la, lb, b4, gk, bf, lc, gl, gm, ld, le, lf, lg, x, lh, li, gn int32
	var b5, b6 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, hF, hQ, h2, ic, io, iy, iI, iS, i2, jd, jn, jv, jD, jM, jU
	_ = j2
	y = 0
	gp = m.G0
	b = gp - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	gq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[31])))
	if b7 == y {
		goto at
	}
	if b7 == l0 {
		b5 = b
		b6 = y
		goto m
	}
	gr = m.G1
	gs = m.G6
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	m.Env.PyErr_SetString(m, gt, gr+94058)
	a = m.M
	b5 = b
	b6 = -1
m:
	m.G0 = b5 + 272
	return b6
at:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
au:
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[31]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[32]))) = aR
	z = 1
	if aR == 0 {
		w = z
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
av:
	cb = m.G1
	cc = m.Env.PyImport_AddModuleRef(m, cb+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33]))) = cc
	if cc == 0 {
		w = z
		goto e
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[34]))) = ce
	if ce == 0 {
		w = z
		goto e
	}
	cf = 0
	bg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[33])))
	gw = m.Env.PyObject_SetAttrString(m, gu, bg+80526, gv)
	a = m.M
	if cf <= gw {
		goto aw
	}
	c = cf
	d = z
	e = 0
a:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ga == 0 {
		aO = c
		aP = d
		aQ = e
		goto h
	}
	aK = c
	aL = d
	aM = ga
	aN = e
n:
	gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gb {
		aO = aK
		aP = aL
		aQ = aN
		goto h
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gc
	if gc != 0 {
		aO = aK
		aP = aL
		aQ = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aO = aK
	aP = aL
	aQ = aN
h:
	if aO == 0 {
		k = aP
		l = aQ
		goto c
	}
	ba = aO
	bb = aP
	bc = aQ
ax:
	gd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gd {
		k = bb
		l = bc
		goto c
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ge
	if ge != 0 {
		k = bb
		l = bc
		goto c
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	k = bb
	l = bc
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bd == 0 {
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gf {
		goto i
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gg
	if gg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == 0 {
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gh {
		goto j
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gi
	if gi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j:
	k9 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[31])))
	if gj == 0 {
		goto ay
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[32])))
	if l^1|base.B2i32(lb == 0) != 0 {
		bf = gj
		goto az
	}
	b4 = m.G1
	Fn3911(m, b4+3489, k, b4+720)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[31])))
	if gk == 0 {
		x = b
		goto f
	}
	bf = gk
az:
	lc = m.G1
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[31]))) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gl {
		x = b
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gm
	if gm != 0 {
		x = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	x = b
f:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[31])))
	if li != 0 {
		goto aA
	}
	gn = -1
aB:
	b5 = x
	b6 = gn
	goto m
e:
	f9 = 0
	c = f9
	d = w
	e = f9
	goto a
aw:
	gx = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(gx)))
	if bh&-65536 == 51314688 {
		goto aC
	}
	cg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bh)>>(uint(cg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi + 3494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 43845
	ch = b + 64
	gy = m.Env.PyOS_snprintf(m, ch, int32(200), bi+65154, b+cg)
	a = m.M
	bj = 0
	gz = m.Env.PyErr_WarnEx(m, bj, ch, int32(1))
	a = m.M
	if gz < bj {
		f8 = bj
		goto o
	}
aC:
	ci = 0
	gA = m.G1
	cj = m.Env.PyTuple_New(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[35]))) = cj
	if cj != 0 {
		goto aD
	}
	c = ci
	d = z
	e = 0
	goto a
o:
	c = f8
	d = 1
	e = 0
	goto a
aD:
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+100125, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[36]))) = cm
	if cm == 0 {
		c = ck
		d = z
		e = 0
		goto a
	}
	cn = 0
	co = m.G1
	cp = m.Env.PyUnicode_FromStringAndSize(m, co+100125, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[37]))) = cp
	if cp == 0 {
		c = cn
		d = z
		e = 0
		goto a
	}
	cq = 0
	j = m.Env.PyBytes_FromStringAndSize(m, cq, int32(4177))
	a = m.M
	if j == 0 {
		c = cq
		d = z
		e = 0
		goto a
	}
	an = j + 16
	cr = 0
	cs = cr
	bk = cr
aE:
	gB = m.G1
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+344752+bk))))
	Y = cs
	aS = gC | 65280
	L = bk + 1
aF:
	if aS&1 == 0 {
		goto aG
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+344752+L))))
	*(*uint8)(unsafe.Add(a, uint32(an+Y))) = uint8(gE)
	ct = 1
	aU = Y + ct
	aV = L + ct
aH:
	if 4177 <= uint32(aU) {
		goto aI
	}
	if aS&512 == 0 {
		cs = aU
		bk = aV
		goto aE
	}
	Y = aU
	aS = int32(uint32(aS) >> 1)
	L = aV
	goto aF
aI:
	if aV != 2890 {
		goto aJ
	}
	bp = 0
	bq = bp
	aW = bp
	br = bp
aK:
	gI = m.G1
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+343968+aW))))
	cx = gJ & 127
	cy = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, an+bq, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	if aX == cy {
		aY = aX
		goto p
	}
	if uint32(br) < 45 {
		aY = aX
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = gK
p:
	if aY != 0 {
		goto aL
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	f8 = 0
	goto o
aG:
	cu = L + 2
	gF = m.G1
	cv = gF + 344752 + L
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	bl = cw & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	if cw <= -1 {
		goto aM
	}
	bm = cu
	aT = ao
	bn = bl
r:
	bo = aT + 3
	if bo == 0 {
		goto aN
	}
	base.MemoryCopy(m, an+Y, an+(Y-(bn+aT))+-3, bo)
aN:
	aU = bo + Y
	aV = bm
	goto aH
aM:
	if !(base.I32_extend8_s(ao) < 0) {
		bm = cu
		aT = ao & 31
		bn = ao<<2&384 + bl
		goto r
	}
	gG = m.G1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+344752+L+2))))
	bm = L + 3
	aT = gH
	bn = ao<<7&16256 + bl
	goto r
s:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = f7
	goto e
aJ:
	k6 = m.G1
	k7 = m.G6
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetString(m, k8, k6+64376)
	a = m.M
	b3 = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if f4 <= 1073741823 {
		goto aO
	}
	c = 0
	d = b3
	e = 0
	goto a
aP:
	bs = cB
	aZ = -68
aQ:
	cD = m.G1
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+344672+aZ+68))))
	cE = gM & 2047
	cF = m.Env.PyBytes_FromStringAndSize(m, an+bs, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD+870660+aZ+976))) = cF
	if cF != 0 {
		goto aR
	}
	bt = 1
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if cG <= 1073741823 {
		goto aS
	}
	c = 0
	d = bt
	e = 0
	goto a
aL:
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL+870660+aW+212))) = aY
	cB = bq + cx
	cC = br + 1
	if cC != 174 {
		bq = cB
		aW = aW + 4
		br = cC
		goto aK
	}
	goto aP
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bu = 212
aU:
	bv = 1
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN+870660+bu)))
	gP = m.Env.PyObject_Hash(m, gO)
	a = m.M
	if gP == -1 {
		w = bv
		goto e
	}
	cM = bu + 4
	if cM != 976 {
		bu = cM
		goto aU
	}
	cN = 0
	gQ = m.G1
	cO = m.Env.PyLong_FromLong(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[38]))) = cO
	if cO != 0 {
		goto aV
	}
	c = cN
	d = bv
	e = 0
	goto a
aR:
	cJ = aZ + 4
	if cJ != 0 {
		bs = bs + cE
		aZ = cJ
		goto aQ
	}
	goto aT
aS:
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	cI = 0
	if cH == cI {
		f7 = bt
		goto s
	}
	c = cI
	d = bt
	e = 0
	goto a
aV:
	gR = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[39]))) = cP
	if cP == 0 {
		w = bv
		goto e
	}
	a0 = 1
	gS = m.G1
	cQ = m.Env.PyLong_FromLong(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[40]))) = cQ
	if cQ == 0 {
		w = a0
		goto e
	}
	gT = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[41]))) = cR
	if cR == 0 {
		w = a0
		goto e
	}
	gU = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[42]))) = cS
	if cS == 0 {
		w = a0
		goto e
	}
	bw = 0
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		q = bw
		goto d
	}
	gW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	cT = 1
	ap = m.Env.PyTuple_Pack(m, cT, b)
	a = m.M
	if ap == 0 {
		goto aW
	}
	cU = m.G1
	cV = Fn3892(m, 0, cU+708368, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[43]))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		cY = cV
		goto aX
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[43])))
	cY = gY
aX:
	if cY != 0 {
		goto u
	}
aW:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto u
	}
	c = bw
	d = cT
	e = 1
	goto a
d:
	f3 = 1
	c = q
	d = f3
	e = f3
	goto a
u:
	g0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g0 != 0 {
		q = bw
		goto d
	}
	bx = m.G1
	cZ = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	c0 = Fn3892(m, g1, bx+708456, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44]))) = c0
	if c0 != 0 {
		goto aZ
	}
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 != 0 {
		q = cZ
		goto d
	}
aZ:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[45])))
	if g4 == 0 {
		goto a0
	}
	c1 = 0
	by = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[31])))
	g6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	g7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[47])))
	g8 = m.Env.PyObject_SetAttr(m, g5, g6, g7)
	a = m.M
	if g8 < c1 {
		q = c1
		goto d
	}
a0:
	bz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bz == 0 {
		goto v
	}
	g9 = m.G1
	ha = m.Env.PyDict_GetItemString(m, bz, g9+3494)
	a = m.M
	if ha != 0 {
		goto a1
	}
	c2 = 0
	c3 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[31])))
	hc = m.Env.PyDict_SetItemString(m, bz, c3+3494, hb)
	a = m.M
	if hc < c2 {
		q = c2
		goto d
	}
a1:
	c4 = 0
	hd = Fn3893(m)
	a = m.M
	if hd < c4 {
		q = c4
		goto d
	}
	c5 = 0
	he = Fn3894(m)
	a = m.M
	if he < c5 {
		q = c5
		goto d
	}
	c6 = 0
	hf = Fn3895(m)
	a = m.M
	if hf < c6 {
		q = c6
		goto d
	}
	c7 = 0
	hg = Fn3896(m)
	a = m.M
	if hg < c7 {
		q = c7
		goto d
	}
	c8 = 0
	c9 = 1
	hh = Fn3897(m)
	a = m.M
	if c8 <= hh {
		goto a2
	}
	c = c8
	d = 1
	e = c9
	goto a
v:
	f2 = 1
	c = 0
	d = f2
	e = f2
	goto a
a2:
	bA = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[48])))
	N = Fn3898(m, hj, bA, bA)
	a = m.M
	if N == 0 {
		c = bA
		d = 10
		e = c9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	da = 0
	db = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[32])))
	hl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	hm = m.Env.PyDict_SetItem(m, hk, hl, N)
	a = m.M
	if !(da <= hm) {
		aK = da
		aL = 10
		aM = N
		aN = 1
		goto n
	}
	dc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = de
	df = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hn
	dg = 1
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[50])))
	O = Fn3898(m, ho, b+64, dg)
	a = m.M
	if O == 0 {
		c = de
		d = 11
		e = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	hp = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[49])))
	Z = Fn3899(m, O, dh)
	a = m.M
	if Z == 0 {
		aK = 0
		aL = 11
		aM = O
		aN = 1
		goto n
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[32])))
	hs = m.Env.PyDict_SetItem(m, hr, dh, Z)
	a = m.M
	if !(0 <= hs) {
		c = Z
		d = 11
		e = 1
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto x
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	a1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hw
	aa = Fn3900(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	if aa == 0 {
		k = 13
		l = 1
		goto c
	}
	bB = 0
	dm = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[32])))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[55])))
	hz = m.Env.PyDict_SetItem(m, hx, hy, aa)
	a = m.M
	if !(bB <= hz) {
		c = bB
		d = 13
		e = 1
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[51])))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[56])))
	f = Fn3901(m, dq, dq, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == 0 {
		k = 15
		l = 1
		goto c
	}
	g = 1
	dr = 17
	aq = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	hE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	r = Fn3902(m, aq+708128, hB, hC, hD, hE)
	a = m.M
	if r == 0 {
		c = bB
		d = dr
		e = g
		goto a
	}
	hF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	hG = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bC
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ds {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds + 1
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G11
	hJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[60])))
	if hH != hI {
		goto a4
	}
	hK = m.Env.PyDict_SetItem(m, f, dt, r)
	a = m.M
	du = hK
a5:
	if 0 <= du {
		goto a6
	}
	c = r
	d = dr
	e = g
	goto a
a4:
	hL = m.Env.PyObject_SetItem(m, f, dt, r)
	a = m.M
	du = hL
	goto a5
a6:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		goto A
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	ar = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[62])))
	P = Fn3902(m, ar+708144, hM, hN, hO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	bE = 66
	if P == bD {
		c = bD
		d = bE
		e = g
		goto a
	}
	hQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[63])))
	Q = Fn3903(m, hS, b+68, -2147483647)
	a = m.M
	Fn3890(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	dx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if Q == dz {
		h = bE
		i = g
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hU = m.G11
	hV = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[64])))
	if hT != hU {
		goto a7
	}
	hW = m.Env.PyDict_SetItem(m, f, dA, Q)
	a = m.M
	dB = hW
a8:
	if dB < 0 {
		c = Q
		d = bE
		e = g
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	dE = 70
	as = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	A = Fn3902(m, as+708160, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		h = dE
		i = g
		goto b
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h4 = m.G11
	h5 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[67])))
	if h3 != h4 {
		goto a9
	}
	h6 = m.Env.PyDict_SetItem(m, f, dF, A)
	a = m.M
	dG = h6
ba:
	if dG < 0 {
		c = A
		d = dE
		e = g
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dJ = 76
	at = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[68])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[69])))
	s = Fn3902(m, at+708176, h8, h9, ia, ib)
	a = m.M
	if s == 0 {
		h = dJ
		i = g
		goto b
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	id = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bG
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dK + 1
bb:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G11
	ih = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[71])))
	if ie != ig {
		goto bc
	}
	ii = m.Env.PyDict_SetItem(m, f, dL, s)
	a = m.M
	dM = ii
bd:
	if dM < 0 {
		c = s
		d = dJ
		e = g
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto E
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	dP = 90
	au = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[72])))
	il = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[51])))
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	B = Fn3902(m, au+708192, ik, il, im, in)
	a = m.M
	if B == 0 {
		h = dP
		i = g
		goto b
	}
	io = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iq = m.G11
	ir = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[74])))
	if ip != iq {
		goto be
	}
	is = m.Env.PyDict_SetItem(m, f, dQ, B)
	a = m.M
	dR = is
bf:
	if dR < 0 {
		c = B
		d = dP
		e = g
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto F
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	dU = 99
	av = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[75])))
	iv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[51])))
	iw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	ix = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[76])))
	C = Fn3902(m, av+708208, iu, iv, iw, ix)
	a = m.M
	if C == 0 {
		h = dU
		i = g
		goto b
	}
	iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G11
	iB = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[77])))
	if iz != iA {
		goto bg
	}
	iC = m.Env.PyDict_SetItem(m, f, dV, C)
	a = m.M
	dW = iC
bh:
	if dW < 0 {
		c = C
		d = dU
		e = g
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	dZ = 131
	aw = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	iF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	D = Fn3902(m, aw+708224, iE, iF, iG, iH)
	a = m.M
	if D == 0 {
		h = dZ
		i = g
		goto b
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iK = m.G11
	iL = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[80])))
	if iJ != iK {
		goto bi
	}
	iM = m.Env.PyDict_SetItem(m, f, d0, D)
	a = m.M
	d1 = iM
bj:
	if d1 < 0 {
		c = D
		d = dZ
		e = g
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	d4 = 277
	ax = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[81])))
	iP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	iR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	E = Fn3902(m, ax+708240, iO, iP, iQ, iR)
	a = m.M
	if E == 0 {
		h = d4
		i = g
		goto b
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iU = m.G11
	iV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[83])))
	if iT != iU {
		goto bk
	}
	iW = m.Env.PyDict_SetItem(m, f, d5, E)
	a = m.M
	d6 = iW
bl:
	if d6 < 0 {
		c = E
		d = d4
		e = g
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto I
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	d9 = 287
	ay = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[84])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[51])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[85])))
	t = Fn3902(m, ay+708256, iY, iZ, i0, i1)
	a = m.M
	if t == 0 {
		h = d9
		i = g
		goto b
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i3 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bH
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ea {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ea + 1
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i5 = m.G11
	i6 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[87])))
	if i4 != i5 {
		goto bn
	}
	i7 = m.Env.PyDict_SetItem(m, f, eb, t)
	a = m.M
	ec = i7
bo:
	if ec < 0 {
		c = t
		d = d9
		e = g
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto J
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	ef = 295
	az = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[88])))
	ja = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[51])))
	jb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	jc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	F = Fn3902(m, az+708272, i9, ja, jb, jc)
	a = m.M
	if F == 0 {
		h = ef
		i = g
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jf = m.G11
	jg = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[90])))
	if je != jf {
		goto bp
	}
	jh = m.Env.PyDict_SetItem(m, f, eg, F)
	a = m.M
	eh = jh
bq:
	if eh < 0 {
		c = F
		d = ef
		e = g
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ei {
		goto K
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ej
	if ej != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	ek = 298
	aA = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[51])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	jm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[92])))
	G = Fn3902(m, aA+708288, jj, jk, jl, jm)
	a = m.M
	if G == 0 {
		h = ek
		i = g
		goto b
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jp = m.G11
	jq = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[93])))
	if jo != jp {
		goto br
	}
	jr = m.Env.PyDict_SetItem(m, f, el, G)
	a = m.M
	em = jr
bs:
	if em < 0 {
		c = G
		d = ek
		e = g
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	ep = 15
	eq = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[51])))
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[35])))
	R = Fn3904(m, jt, ju, f)
	a = m.M
	if R == 0 {
		h = ep
		i = g
		goto b
	}
	jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	er = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[32])))
	jx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[51])))
	jy = m.Env.PyDict_SetItem(m, jw, jx, R)
	a = m.M
	if jy < 0 {
		c = R
		d = ep
		e = g
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < es {
		goto M
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = et
	if et != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto N
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	aB = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[52])))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[51])))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	H = Fn3902(m, aB+708304, jz, jA, jB, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	if H != 0 {
		goto bt
	}
	k = 304
	l = 1
	goto c
g:
	am = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am == 0 {
		goto v
	}
	fY = 0
	fZ = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[32])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[95])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, am)
	a = m.M
	if k5 < fY {
		q = fY
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f0 {
		x = b
		goto f
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f1
	if f1 != 0 {
		x = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	x = b
	goto f
bu:
	Fn3890(m, bY)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	Fn3890(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn3890(m, b0)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3914(m, a4, k0, k1, k2)
	a = m.M
	goto g
b:
	c = 0
	d = h
	e = i
	goto a
a7:
	hX = m.Env.PyObject_SetItem(m, f, dA, Q)
	a = m.M
	dB = hX
	goto a8
a9:
	h7 = m.Env.PyObject_SetItem(m, f, dF, A)
	a = m.M
	dG = h7
	goto ba
bc:
	ij = m.Env.PyObject_SetItem(m, f, dL, s)
	a = m.M
	dM = ij
	goto bd
be:
	it = m.Env.PyObject_SetItem(m, f, dQ, B)
	a = m.M
	dR = it
	goto bf
bg:
	iD = m.Env.PyObject_SetItem(m, f, dV, C)
	a = m.M
	dW = iD
	goto bh
bi:
	iN = m.Env.PyObject_SetItem(m, f, d0, D)
	a = m.M
	d1 = iN
	goto bj
bk:
	iX = m.Env.PyObject_SetItem(m, f, d5, E)
	a = m.M
	d6 = iX
	goto bl
bn:
	i8 = m.Env.PyObject_SetItem(m, f, eb, t)
	a = m.M
	ec = i8
	goto bo
bp:
	ji = m.Env.PyObject_SetItem(m, f, eg, F)
	a = m.M
	eh = ji
	goto bq
br:
	js = m.Env.PyObject_SetItem(m, f, el, G)
	a = m.M
	em = js
	goto bs
bt:
	jD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	jE = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bI
	ew = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ew {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ew + 1
bv:
	ex = 0
	ey = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[32])))
	jG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[52])))
	jH = m.Env.PyDict_SetItem(m, jF, jG, H)
	a = m.M
	if !(ex <= jH) {
		c = ex
		d = 304
		e = 1
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ez {
		goto O
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	if eA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	aC = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[54])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	jK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	jL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[97])))
	S = Fn3902(m, aC+708320, jI, jJ, jK, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S == 0 {
		k = 315
		l = 1
		goto c
	}
	jM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eB = 0
	eC = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[32])))
	jO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[54])))
	jP = m.Env.PyDict_SetItem(m, jN, jO, S)
	a = m.M
	if !(eB <= jP) {
		c = eB
		d = 315
		e = 1
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto P
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	aD = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[53])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[51])))
	jS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[32])))
	jT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	T = Fn3902(m, aD+708336, jQ, jR, jS, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	if T == 0 {
		k = 320
		l = 1
		goto c
	}
	jU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eF = 0
	eG = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[32])))
	jW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[53])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, T)
	a = m.M
	if !(eF <= jX) {
		c = eF
		d = 320
		e = 1
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eH {
		goto Q
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eI
	if eI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	aE = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[51])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[100])))
	U = Fn3902(m, aE+708352, jY, jZ, j0, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	if U == 0 {
		k = 341
		l = 1
		goto c
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	eJ = 0
	eK = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[32])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[99])))
	j5 = m.Env.PyDict_SetItem(m, j3, j4, U)
	a = m.M
	if !(eJ <= j5) {
		c = eJ
		d = 341
		e = 1
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[46])))
	ab = Fn3905(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		k = 345
		l = 1
		goto c
	}
	eN = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[47])))
	eO = Fn3906(m, ab, j9)
	a = m.M
	if !(eN <= eO) {
		c = eN
		d = 345
		e = 1
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	if eO == eR {
		goto g
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[48])))
	I = Fn3905(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if I == 0 {
		k = 346
		l = 1
		goto c
	}
	kc = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[101])))
	kd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if eT == 0 {
		goto bw
	}
	ke = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, I, eS)
	a = m.M
	V = ke
bx:
	if V != 0 {
		goto by
	}
	h = 346
	i = 1
	goto b
bw:
	kf = m.Env.PyObject_GetAttr(m, I, eS)
	a = m.M
	V = kf
	goto bx
by:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto T
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eV
	if eV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eW = m.Env.PyObject_Size(m, V)
	a = m.M
	if eW == -1 {
		ba = V
		bb = 346
		bc = 1
		goto ax
	}
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	bJ = 1
	if eW != bJ {
		goto bz
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[99])))
	ac = Fn3905(m, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	if ac != 0 {
		goto bA
	}
	k = 347
	l = 1
	goto c
bz:
	a3 = 349
	bP = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[48])))
	J = Fn3905(m, kl)
	a = m.M
	if J == bP {
		c = bP
		d = a3
		e = bJ
		goto a
	}
	km = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[101])))
	kn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if e8 == 0 {
		goto bB
	}
	ko = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	W = ko
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	if W != 0 {
		goto bD
	}
	c = J
	d = a3
	e = bJ
	goto a
bA:
	bL = 1
	bM = 347
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[51])))
	aF = Fn3905(m, kj)
	a = m.M
	if aF == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = Fn3903(m, aF, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
V:
	if ad == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	a2 = Fn3903(m, ac, b+68, -2147483647)
	a = m.M
	Fn3890(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e1 {
		goto W
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e2
	if e2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	if a2 == bO {
		c = bO
		d = bM
		e = bL
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e5 {
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e6
	if e6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
bB:
	kp = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	W = kp
	goto bC
bD:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto Y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	o = 1
	ae = Fn3907(m, W, o)
	a = m.M
	if ae == 0 {
		c = bP
		d = a3
		e = o
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	fd = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[32])))
	kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[102])))
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	ks = m.Env.PyDict_SetItem(m, kq, kr, ae)
	a = m.M
	if !(fe <= ks) {
		c = ae
		d = a3
		e = o
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto aa
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fg
	if fg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[102])))
	af = Fn3905(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = 350
	if af == bQ {
		c = bQ
		d = ag
		e = o
		goto a
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	p = Fn3903(m, kw, b+68, -2147483647)
	a = m.M
	Fn3890(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	fh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fj
	if p == fj {
		h = ag
		i = o
		goto b
	}
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[104])))
	n = Fn3908(m, p, ky)
	a = m.M
	if n == 0 {
		c = p
		d = ag
		e = o
		goto a
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[105])))
	ah = Fn3908(m, p, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	if ah == fk {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = Fn3903(m, ah, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	fl = 0
	Fn3890(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fo
	if K == fo {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	fp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fp {
		goto ae
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fq
	if fq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3909(m, a4, b+48, b+44, b+40)
	a = m.M
	fr = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[32])))
	kC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[106])))
	kD = m.Env.PyDict_SetItem(m, kB, kC, K)
	a = m.M
	if 0 <= kD {
		goto bE
	}
	a7 = K
	a8 = 350
	a9 = 0
k:
	fM = 0
	fN = a7
	fO = a8
	fP = a9
bF:
	bS = fM
	bT = 0
	bU = fN
	bV = fO
	bW = fP
af:
	Fn3890(m, bT)
	a = m.M
	bX = 0
	Fn3890(m, bX)
	a = m.M
	Fn3890(m, bU)
	a = m.M
	Fn3890(m, bW)
	a = m.M
	Fn3890(m, bX)
	a = m.M
	Fn3890(m, bS)
	a = m.M
	fQ = m.G1
	Fn3911(m, fQ+3494, bV, fQ+720)
	a = m.M
	Fn3912(m, a4, b+60, b+56, b+52)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	aJ = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aJ == bX {
		goto l
	}
	v = Fn3910(m, n, aJ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		goto ag
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fT {
		goto ah
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fU
	if fU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	if v == 0 {
		goto l
	}
	kR = m.G9
	if v == kR {
		goto ai
	}
	kS = m.G10
	if v == kS {
		goto ai
	}
	kT = m.G5
	if v != kT {
		goto bG
	}
ai:
	kU = m.G9
	b1 = base.B2i32(v == kU)
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fV {
		goto aj
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fW
	if fW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if b1 < 0 {
		goto l
	}
	if b1 != 0 {
		goto bu
	}
	kW = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3913(m, kW, bY, bZ, b0)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
l:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3914(m, a4, kX, kY, kZ)
	a = m.M
	h = 350
	i = o
	goto b
ac:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		c = p
		d = ag
		e = o
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL != 0 {
		c = p
		d = ag
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = p
	d = ag
	e = o
	goto a
bE:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto ak
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	ai = 351
	a5 = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[99])))
	u = Fn3905(m, kF)
	a = m.M
	if u == 0 {
		a7 = a5
		a8 = ai
		a9 = 0
		goto k
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[51])))
	X = Fn3905(m, kH)
	a = m.M
	if X == 0 {
		a7 = a5
		a8 = ai
		a9 = u
		goto k
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[106])))
	aj = Fn3905(m, kJ)
	a = m.M
	if aj == 0 {
		fM = X
		fN = a5
		fO = ai
		fP = u
		goto bF
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[102])))
	aG = Fn3905(m, kL)
	a = m.M
	if aG == 0 {
		bS = X
		bT = aj
		bU = a5
		bV = ai
		bW = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = Fn3903(m, X, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	fu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fu {
		goto al
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv
	if fv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	fw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	fy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fy {
		goto an
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	if ak == 0 {
		a7 = 0
		a8 = ai
		a9 = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	aH = Fn3903(m, u, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto ao
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ap:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	if aH == al {
		bS = al
		bT = al
		bU = al
		bV = ai
		bW = al
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto aq
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3890(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3890(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3890(m, kO)
	a = m.M
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[107])))
	aI = Fn3910(m, n, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		goto ar
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fH
	if fH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	if aI == 0 {
		c = a6
		d = 350
		e = o
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fI {
		goto as
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fJ
	if fJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto g
bG:
	kV = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	b1 = kV
	goto bH
aO:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f5
	f6 = 0
	if f5 == f6 {
		f7 = b3
		goto s
	}
	c = f6
	d = b3
	e = 0
	goto a
ay:
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		x = b
		goto f
	}
	le = m.G1
	lf = m.G3
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	m.Env.PyErr_SetString(m, lg, le+3489)
	a = m.M
	x = b
	goto f
aA:
	gn = 0
	goto aB
}
func Fn4342(m *base.Module, l0 int32) int32 {
	a := m.M
	var gN, b, gO, b6, gP, gQ, gR, b7, b8, bm, bD, b9, ca, cb, cc, cd int32
	var ce, bE, gS, gT, gU, gV, bF, cf, bG, cg, gW, ch, bH, gX, ci, gY int32
	var cj, ck, cl, cm, bI, cn, co, bJ, bK, bn, bL, cp, gZ, cq, cr, bo int32
	var g0, bp, g1, cs, ct, bM, bq, bN, g2, cu, cv, cw, bO, cx, bP, g3 int32
	var g4, g5, cy, g6, cz, aO, cA, cB, cC, cD, g7, g8, cE, g9, ha, bQ int32
	var hb, cF, hc, hd, he, bR, hf, hg, hh, hi, bS, hj, hk, cG, hl, hm int32
	var i, bT, hn, ho, hp, hq, br, hr, hs, S, cH, ht, hu, hv, cI, cJ int32
	var cK, hw, cL, hx, T, bU, hy, cM, cN, cO, hz, G, hA, H, cP, hB int32
	var hC, U, cQ, hD, hE, hF, cR, cS, cT, cU, hG, j, cV, hH, hI, cW int32
	var cX, hJ, hK, hL, cY, cZ, hM, hN, k, hO, c0, hP, c1, hQ, hR, l int32
	var c2, c3, hS, hT, V, c4, aP, hU, hV, hW, hX, W, hY, hZ, h0, bs int32
	var c5, c6, c7, c8, c9, da, db, dc, h1, h2, n, h3, dd, h4, de, h5 int32
	var h6, o, df, dg, dh, h7, h8, X, di, aQ, h9, ia, ib, ic, Y, id int32
	var ie, ig, bt, dj, dk, dl, dm, dn, do, dp, dq, ih, ii, Z, dr, ij int32
	var ik, ds, dt, du, h, il, im, p, in, dv, io, dw, ip, iq, q, dx int32
	var dy, dz, ir, is, aa, dA, dB, aR, it, iu, iv, iw, ab, ix, iy, iz int32
	var bu, dC, dD, dE, dF, dG, dH, dI, dJ, dK, aS, iA, iB, iC, iD, I int32
	var iE, dL, iF, iG, iH, dM, dN, dO, aT, iI, iJ, iK, iL, J, iM, dP int32
	var iN, iO, iP, dQ, dR, dS, aU, iQ, iR, iS, iT, K, iU, dT, iV, iW int32
	var iX, dU, dV, iY, iZ, L, dW, dX, i0, i1, r, dY, i2, dZ, i3, d0 int32
	var i4, i5, ac, d1, d2, ad, d3, d4, d5, d6, d7, bv, d8, i6, i7, ae int32
	var i8, af, d9, ea, eb, ec, ed, ee, i9, ja, jb, ef, eg, jc, jd, N int32
	var je, jf, s, jg, eh, jh, ei, ji, jj, ag, ej, ek, el, ah, em, en int32
	var eo, ep, eq, aV, jk, jl, jm, jn, ai, bV, bW, bX, er, jo, aj, es int32
	var et, eu, ev, ew, ex, jp, jq, jr, ey, ez, js, jt, ak, eA, ju, jv int32
	var eB, eC, eD, aW, jw, jx, O, jy, jz, t, jA, eE, jB, eF, jC, jD int32
	var al, eG, eH, am, eI, eJ, eK, eL, aX, jE, jF, jG, jH, an, jI, ao int32
	var eM, eN, eO, eP, eQ, eR, jJ, jK, jL, eS, eT, jM, jN, ap, eU, jO int32
	var jP, eV, eW, eX, aY, jQ, jR, P, eY, eZ, jS, jT, u, jU, e0, jV int32
	var e1, jW, jX, aq, e2, e3, ar, e4, e5, e6, e7, e8, aZ, jY, jZ, j0 int32
	var j1, as, j2, at, e9, fa, fb, fc, fd, fe, j3, j4, j5, ff, fg, j6 int32
	var j7, au, fh, j8, j9, fi, fj, fk, a0, ka, kb, Q, kc, kd, v, fl int32
	var ke, fm, kf, fn, kg, kh, av, fo, fp, fq, aw, fr, fs, ft, fu, fv int32
	var a1, ki, kj, kk, kl, ax, km, ay, fw, fx, fy, fz, fA, fB, kn, ko int32
	var kp, fC, fD, kq, kr, az, fE, ks, kt, fF, fG, fH, bw, ku, kv, R int32
	var fI, fJ, kw, kx, w, bY, bZ, b0, fK, ky, fL, kz, fM, kA, kB, aA int32
	var fN, fO, aB, fP, fQ, fR, fS, fT, a2, kC, kD, kE, kF, aC, kG, aD int32
	var fU, fV, fW, fX, fY, fZ, kH, kI, kJ, f0, f1, f2, f3, b1, kK, f4 int32
	var kL, kM, f5, f6, f7, f8, f9, b2, kN, ga, kO, kP, gb, aE, gc, gd int32
	var kQ, kR, kS, ge, gf, x, y, z, A, B, gg, gh, gi, gj, gk, e int32
	var f, g, gl, gm, gn, aF, aG, aH, aI, bx, by, bz, bA, bB, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aJ, aK, aL, aM, aN, a3, a4, a5, a6 int32
	var a7, gy, gz, a8, a9, ba, bb, C, D, E, F, gA, gB, bc, bd, be int32
	var bf, bg, bh, gC, gD, bi, bj, gE, bk, bl, b3, gF, gG, gH, c, d int32
	var kT, gI, kU, kV, b4, gJ, bC, kW, gK, gL, kX, kY, kZ, k0, k1, k2 int32
	var gM, b5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gW, hY, id, ix, iE, iM, iU, i8, jo, jI, j2, km, kG
	gN = m.G0
	b = gN - 256
	m.G0 = b
	gO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[108])))
	if b6 == 0 {
		goto aK
	}
	if b6 != l0 {
		goto aL
	}
	b5 = 0
u:
	m.G0 = b + 256
	return b5
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b7 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b7 + 1
aM:
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[108]))) = l0
	bm = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109]))) = bm
	bD = 0
	if bm != 0 {
		goto aN
	}
	c = bD
	d = 1
a:
	kT = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[108])))
	if gI == 0 {
		goto aO
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[109])))
	if c^1|base.B2i32(kV == 0) != 0 {
		bC = gI
		goto aP
	}
	b4 = m.G1
	Fn4354(m, b4+41679, d, b4+2151)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[108])))
	if gJ == 0 {
		goto d
	}
	bC = gJ
aP:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[108]))) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
d:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[108])))
	if k2 != 0 {
		goto aQ
	}
	gM = -1
aR:
	b5 = gM
	goto u
aL:
	gP = m.G1
	gQ = m.G6
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	m.Env.PyErr_SetString(m, gR, gP+97645)
	a = m.M
	b5 = -1
	goto u
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b9 + 1
aS:
	ca = m.G1
	cb = m.Env.PyImport_AddModuleRef(m, ca+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[110]))) = cb
	if cb == 0 {
		c = bD
		d = 1
		goto a
	}
	cc = m.G1
	cd = m.Env.PyImport_AddModuleRef(m, cc+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[111]))) = cd
	if cd == 0 {
		c = bD
		d = 1
		goto a
	}
	ce = 0
	bE = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[108])))
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[110])))
	gU = m.Env.PyObject_SetAttrString(m, gS, bE+80526, gT)
	a = m.M
	if !(ce <= gU) {
		c = ce
		d = 1
		goto a
	}
	gV = m.G7
	bF = *(*int32)(unsafe.Add(a, uint32(gV)))
	if bF&-65536 == 51314688 {
		goto aT
	}
	cf = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bF) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bF)>>(uint(cf)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bG + 41684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + 43845
	cg = b + 48
	gW = m.Env.PyOS_snprintf(m, cg, int32(200), bG+65154, b+cf)
	a = m.M
	ch = 1
	bH = 0
	gX = m.Env.PyErr_WarnEx(m, bH, cg, ch)
	a = m.M
	if gX < bH {
		c = bH
		d = ch
		goto a
	}
aT:
	ci = 0
	gY = m.G1
	cj = m.Env.PyTuple_New(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[112]))) = cj
	if cj == 0 {
		c = ci
		d = 1
		goto a
	}
	ck = 0
	cl = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+100125, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[113]))) = cm
	if cm == 0 {
		c = ck
		d = 1
		goto a
	}
	bI = 0
	cn = m.G1
	co = m.Env.PyUnicode_FromStringAndSize(m, cn+100125, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[114]))) = co
	if co == bI {
		c = bI
		d = 1
		goto a
	}
	bJ = 0
	bK = bJ
	bn = bJ
	bL = bJ
aU:
	cp = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cp+375328+bn))))
	cq = gZ & 63
	cr = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, cp+375696+bK, cq, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	if bo == cr {
		bp = bo
		goto v
	}
	if uint32(bL) < 7 {
		bp = bo
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bp = g0
v:
	if bp != 0 {
		goto aV
	}
	c = 0
	d = 1
	goto a
aW:
	bM = cs
	bq = -56
aX:
	bN = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+375632+bq+56))))
	cu = g2 & 63
	cv = m.Env.PyBytes_FromStringAndSize(m, bN+375696+bM, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN+875108+bq+508))) = cv
	cw = 1
	bO = 0
	if cv == bO {
		c = bO
		d = cw
		goto a
	}
	cx = bq + 4
	if cx != 0 {
		bM = bM + cu
		bq = cx
		goto aX
	}
	bP = 156
aY:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+875108+bP)))
	g5 = m.Env.PyObject_Hash(m, g4)
	a = m.M
	if g5 == -1 {
		c = bO
		d = cw
		goto a
	}
	cy = bP + 4
	if cy != 508 {
		bP = cy
		goto aY
	}
	g6 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	cz = 1
	aO = m.Env.PyTuple_Pack(m, cz, b)
	a = m.M
	if aO == 0 {
		goto aZ
	}
	cA = m.G1
	cB = Fn4343(m, 0, cA+714928, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		cE = cB
		goto a0
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cD
	if cD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a1:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[115])))
	cE = g8
a0:
	if cE != 0 {
		goto w
	}
aZ:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto w
	}
	c = cz
	d = 1
	goto a
aV:
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g1+875108+bn+156))) = bp
	cs = bK + cq
	ct = bL + 1
	if ct != 74 {
		bK = cs
		bn = bn + 4
		bL = ct
		goto aU
	}
	goto aW
w:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha != 0 {
		goto c
	}
	bQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[115])))
	cF = Fn4343(m, hb, bQ+715016, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[116]))) = cF
	if cF != 0 {
		goto a2
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		goto c
	}
a2:
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[117])))
	if he == 0 {
		goto a3
	}
	bR = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[108])))
	hg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	hh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	hi = m.Env.PyObject_SetAttr(m, hf, hg, hh)
	a = m.M
	if hi < 0 {
		goto c
	}
a3:
	bS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bS == 0 {
		goto c
	}
	hj = m.G1
	hk = m.Env.PyDict_GetItemString(m, bS, hj+41684)
	a = m.M
	if hk != 0 {
		goto a4
	}
	cG = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[108])))
	hm = m.Env.PyDict_SetItemString(m, bS, cG+41684, hl)
	a = m.M
	if hm < 0 {
		goto c
	}
a4:
	i = m.G1
	bT = m.G11
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = bT
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))) = i + 875544
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124]))) = i + 875480
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125]))) = i + 875464
	hn = Fn4344(m)
	a = m.M
	if hn < 0 {
		goto c
	}
	ho = Fn4345(m)
	a = m.M
	if ho < 0 {
		goto c
	}
	hp = Fn4346(m)
	a = m.M
	if hp < 0 {
		goto c
	}
	hq = Fn4347(m)
	a = m.M
	if hq < 0 {
		goto c
	}
	br = 0
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[126])))
	S = Fn4348(m, hs, br, br)
	a = m.M
	if S == br {
		goto c
	}
	cH = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[109])))
	hu = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[126])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, S)
	a = m.M
	if hv < 0 {
		gj = S
		gk = br
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto y
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	cK = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	cL = 1
	hx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[126])))
	T = Fn4348(m, hx, b+48, cL)
	a = m.M
	if T != 0 {
		goto a5
	}
	c = cL
	d = 2
	goto a
c:
	gH = 1
	c = gH
	d = gH
	goto a
q:
	b3 = 1
	gF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gF {
		c = b3
		d = bk
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gG
	if gG != 0 {
		c = b3
		d = bk
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	c = b3
	d = bk
	goto a
z:
	c = 1
	d = gE
	goto a
i:
	if bj != 0 {
		bk = bi
		bl = bj
		goto q
	}
	gE = bi
	goto z
r:
	gC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gC {
		bi = bf
		bj = bh
		goto i
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gD
	if gD != 0 {
		bi = bf
		bj = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = bf
	bj = bh
	goto i
j:
	if bd == 0 {
		bi = bc
		bj = be
		goto i
	}
	bf = bc
	bg = bd
	bh = be
	goto r
e:
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gA {
		bc = C
		bd = E
		be = F
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gB
	if gB != 0 {
		bc = C
		bd = E
		be = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bc = C
	bd = E
	be = F
	goto j
k:
	if a9 == 0 {
		bc = a8
		bd = ba
		be = bb
		goto j
	}
	C = a8
	D = a9
	E = ba
	F = bb
	goto e
s:
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gy {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gz
	if gz != 0 {
		a8 = a3
		a9 = a4
		ba = a5
		bb = a7
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	a8 = a3
	a9 = a4
	ba = a5
	bb = a7
	goto k
g:
	if aM == 0 {
		a8 = aJ
		a9 = aK
		ba = aL
		bb = aN
		goto k
	}
	a3 = aJ
	a4 = aK
	a5 = aL
	a6 = aM
	a7 = aN
	goto s
A:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	aJ = gt
	aK = gu
	aL = gv
	aM = gw
	aN = gx
	goto g
B:
	gp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gp {
		aJ = by
		aK = bz
		aL = 0
		aM = bA
		aN = bB
		goto g
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gq
	gr = 0
	if gq != 0 {
		aJ = by
		aK = bz
		aL = gr
		aM = bA
		aN = bB
		goto g
	}
	gs = bx
	gt = by
	gu = bz
	gv = gr
	gw = bA
	gx = bB
	goto A
f:
	bx = aF
	by = aG
	bz = aH
	bA = aI
	bB = 0
	goto B
b:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto C
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		gE = g
		goto z
	}
	gn = 0
	aF = f
	aG = g
	aH = gn
	aI = gn
	goto f
x:
	e = gj
	f = gk
	g = 1
	goto b
a5:
	bU = 0
	hy = Fn4349(m, T)
	a = m.M
	if !(bU <= hy) {
		e = T
		f = bU
		g = 2
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	cO = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	G = 1
	hA = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[129])))
	H = Fn4348(m, hA, b+48, G)
	a = m.M
	if H == 0 {
		c = G
		d = 3
		goto a
	}
	cP = 3
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[128])))
	U = Fn4350(m, H, hC)
	a = m.M
	if U == 0 {
		e = H
		f = bU
		g = cP
		goto b
	}
	cQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[109])))
	hE = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[130])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, U)
	a = m.M
	if !(0 <= hF) {
		e = H
		f = U
		g = cP
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	hG = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[109])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		cW = j
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cV + 1
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[109])))
	cW = hI
a6:
	cX = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[131])))
	hL = m.Env.PyDict_SetItem(m, cW, hK, j)
	a = m.M
	if !(cX <= hL) {
		e = j
		f = cX
		g = 5
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[130])))
	k = Fn4351(m, hN)
	a = m.M
	if k == 0 {
		c = G
		d = 7
		goto a
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[132])))
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto a7
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, k, c0)
	a = m.M
	l = hQ
a8:
	if l != 0 {
		goto a9
	}
	bV = k
	bW = 7
	bX = 0
H:
	er = 0
	x = bV
	y = bW
	z = er
	A = bX
	B = er
h:
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto ba
	}
	aJ = y
	aK = z
	aL = A
	aM = B
	aN = 0
	goto g
a7:
	hR = m.Env.PyObject_GetAttr(m, k, c0)
	a = m.M
	l = hR
	goto a8
l:
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[131])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[108])))
	kK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kK)+76))
	if f4 == 0 {
		goto bb
	}
	kL = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, b1, f3, 0)
	a = m.M
	f5 = kL
bc:
	f6 = 94
	f7 = 1
	if f5 < 0 {
		c = f7
		d = f6
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[133])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[108])))
	kN = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kN)+76))
	if ga == 0 {
		goto bd
	}
	kO = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, b2, f9, 0)
	a = m.M
	gb = kO
be:
	if gb < 0 {
		c = f7
		d = f6
		goto a
	}
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto c
	}
	gc = 0
	gd = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[109])))
	kR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[134])))
	kS = m.Env.PyDict_SetItem(m, kQ, kR, aE)
	a = m.M
	if kS < gc {
		gj = aE
		gk = gc
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ge {
		goto d
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gf
	if gf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto d
bf:
	ky = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[135])))
	kz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fM == 0 {
		goto bg
	}
	kA = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, w, fL)
	a = m.M
	aA = kA
bh:
	if aA != 0 {
		goto bi
	}
	a3 = fI
	a4 = fJ
	a5 = 0
	a6 = R
	a7 = w
	goto s
t:
	fK = 0
	a3 = bY
	a4 = bZ
	a5 = fK
	a6 = b0
	a7 = fK
	goto s
bj:
	jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aj = Fn4353(m, ah, b+52, -2147483647)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	eu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if aj != 0 {
		goto bk
	}
	c = h
	d = 62
	goto a
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	V = Fn4351(m, hT)
	a = m.M
	if V == 0 {
		bY = 8
		bZ = 0
		b0 = l
		goto t
	}
	c4 = 0
	aP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[136])))
	hV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[137])))
	hW = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[109])))
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[138])))
	W = Fn4352(m, aP+714736, hU, c4, hV, hW, hX)
	a = m.M
	if W == 0 {
		x = V
		y = 9
		z = 0
		A = c4
		B = l
		goto h
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	bs = Fn4353(m, l, b+48|4, -2147483645)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if bs == 0 {
		c = G
		d = 7
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
O:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[130])))
	n = Fn4351(m, h2)
	a = m.M
	if n == 0 {
		c = G
		d = 14
		goto a
	}
	h3 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[132])))
	h4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if de == 0 {
		goto bl
	}
	h5 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	o = h5
bm:
	if o != 0 {
		goto bn
	}
	df = 0
	C = 14
	D = n
	E = df
	F = df
	goto e
bl:
	h6 = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	o = h6
	goto bm
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[118])))
	X = Fn4351(m, h8)
	a = m.M
	if X == 0 {
		bV = o
		bW = 15
		bX = 0
		goto H
	}
	di = 0
	aQ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	ia = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[140])))
	Y = Fn4352(m, aQ+714752, h9, di, ia, ib, ic)
	a = m.M
	if Y == 0 {
		x = o
		y = 16
		z = X
		A = di
		B = 0
		goto h
	}
	id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	bt = Fn4353(m, o, b+48|4, -2147483645)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto S
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	if bt == 0 {
		c = G
		d = 14
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
T:
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[131])))
	Z = Fn4351(m, ii)
	a = m.M
	if Z == 0 {
		c = G
		d = 18
		goto a
	}
	dr = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[142])))
	ds = m.Env.PySequence_Contains(m, Z, ik)
	a = m.M
	if !(dr <= ds) {
		e = Z
		f = dr
		g = 18
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto U
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	h = 1
	if ds != h {
		goto m
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[130])))
	p = Fn4351(m, im)
	a = m.M
	if p != 0 {
		goto bo
	}
	c = h
	d = 19
	goto a
m:
	dK = 0
	aS = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[143])))
	iB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
	iC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[109])))
	iD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[144])))
	I = Fn4352(m, aS+714784, iA, dK, iB, iC, iD)
	a = m.M
	if I != 0 {
		goto bp
	}
	c = h
	d = 24
	goto a
bo:
	in = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[132])))
	io = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dw == 0 {
		goto bq
	}
	ip = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, p, dv)
	a = m.M
	q = ip
br:
	if q != 0 {
		goto bs
	}
	dx = 0
	aF = p
	aG = 19
	aH = dx
	aI = dx
	goto f
bq:
	iq = m.Env.PyObject_GetAttr(m, p, dv)
	a = m.M
	q = iq
	goto br
bs:
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[118])))
	aa = Fn4351(m, is)
	a = m.M
	if aa == 0 {
		dA = 0
		C = 20
		D = q
		E = dA
		F = dA
		goto e
	}
	dB = 0
	aR = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[136])))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[137])))
	iv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[109])))
	iw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[145])))
	ab = Fn4352(m, aR+714768, it, dB, iu, iv, iw)
	a = m.M
	if ab == 0 {
		aF = aa
		aG = 21
		aH = q
		aI = dB
		goto f
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	bu = Fn4353(m, q, b+48|4, -2147483645)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto X
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if bu == 0 {
		c = h
		d = 19
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto m
bp:
	iE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dL = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[109])))
	iG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[143])))
	iH = m.Env.PyDict_SetItem(m, iF, iG, I)
	a = m.M
	if !(0 <= iH) {
		e = I
		f = dK
		g = 24
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto Z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	dO = 0
	aT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[147])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[137])))
	iK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[109])))
	iL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[148])))
	J = Fn4352(m, aT+714800, iI, dO, iJ, iK, iL)
	a = m.M
	if J == 0 {
		c = h
		d = 36
		goto a
	}
	iM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dP = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[109])))
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[147])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, J)
	a = m.M
	if !(0 <= iP) {
		e = J
		f = dO
		g = 36
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		goto aa
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	dS = 0
	aU = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	iR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[137])))
	iS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[109])))
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[149])))
	K = Fn4352(m, aU+714816, iQ, dS, iR, iS, iT)
	a = m.M
	if K == 0 {
		c = h
		d = 50
		goto a
	}
	iU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dT = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[109])))
	iW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[133])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, K)
	a = m.M
	if !(0 <= iX) {
		e = K
		f = dS
		g = 50
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dU {
		goto ab
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dV
	if dV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[133])))
	L = Fn4351(m, iZ)
	a = m.M
	if L == 0 {
		c = h
		d = 56
		goto a
	}
	dW = 0
	dX = 56
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[126])))
	r = Fn4351(m, i1)
	a = m.M
	if r == 0 {
		dY = 0
		x = L
		y = dX
		z = dW
		A = dY
		B = dY
		goto h
	}
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[137])))
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if d0 == 0 {
		goto bt
	}
	i4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, r, dZ)
	a = m.M
	ac = i4
bu:
	if ac != 0 {
		goto bv
	}
	x = L
	y = dX
	z = dW
	A = r
	B = 0
	goto h
bt:
	i5 = m.Env.PyObject_GetAttr(m, r, dZ)
	a = m.M
	ac = i5
	goto bu
bv:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = Fn4353(m, L, b+52, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto ae
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if ad == 0 {
		c = h
		d = 56
		goto a
	}
	d7 = 0
	bv = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[137])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[109])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[150])))
	ae = Fn4352(m, bv+714832, d8, d7, d8, i6, i7)
	a = m.M
	if ae == 0 {
		bY = 56
		bZ = d7
		b0 = ad
		goto t
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	af = Fn4353(m, ad, b+52, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d9 {
		goto af
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ea
	if ea != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	eb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eb {
		goto ag
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ec
	if ec != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	if af == 0 {
		c = h
		d = 56
		goto a
	}
	ed = 0
	ee = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[109])))
	ja = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[137])))
	jb = m.Env.PyDict_SetItem(m, i9, ja, af)
	a = m.M
	if !(ed <= jb) {
		e = af
		f = ed
		g = 56
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[133])))
	N = Fn4351(m, jd)
	a = m.M
	if N == 0 {
		c = h
		d = 62
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[126])))
	s = Fn4351(m, jf)
	a = m.M
	if s == 0 {
		bk = 62
		bl = N
		goto q
	}
	jg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[151])))
	jh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if ei == 0 {
		goto bw
	}
	ji = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	ag = ji
bx:
	if ag != 0 {
		goto by
	}
	ej = 0
	bx = s
	by = 62
	bz = ej
	bA = ej
	bB = N
	goto B
bw:
	jj = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	ag = jj
	goto bx
by:
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto ai
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = Fn4353(m, N, b+52, -2147483647)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	if ah == 0 {
		c = h
		d = 62
		goto a
	}
	eq = 0
	aV = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[151])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[137])))
	jm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[109])))
	jn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[152])))
	ai = Fn4352(m, aV+714848, jk, eq, jl, jm, jn)
	a = m.M
	if ai != 0 {
		goto bj
	}
	bV = ah
	bW = 62
	bX = eq
	goto H
bk:
	ew = 0
	ex = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[109])))
	jq = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[151])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, aj)
	a = m.M
	if !(ew <= jr) {
		e = aj
		f = ew
		g = 62
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[131])))
	ak = Fn4351(m, jt)
	a = m.M
	if ak == 0 {
		c = h
		d = 68
		goto a
	}
	eA = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[142])))
	eB = m.Env.PySequence_Contains(m, ak, jv)
	a = m.M
	if !(eA <= eB) {
		e = ak
		f = eA
		g = 68
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto am
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
am:
	aW = 1
	if eB != aW {
		goto n
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[133])))
	O = Fn4351(m, jx)
	a = m.M
	if O != 0 {
		goto bz
	}
	c = aW
	d = 69
	goto a
n:
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[131])))
	ap = Fn4351(m, jN)
	a = m.M
	if ap != 0 {
		goto bA
	}
	c = aW
	d = 75
	goto a
bz:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[126])))
	t = Fn4351(m, jz)
	a = m.M
	if t == 0 {
		bf = 69
		bg = O
		bh = 0
		goto r
	}
	jA = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[142])))
	jB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eF == 0 {
		goto bB
	}
	jC = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, t, eE)
	a = m.M
	al = jC
bC:
	if al != 0 {
		goto bD
	}
	C = 69
	D = t
	E = O
	F = 0
	goto e
bB:
	jD = m.Env.PyObject_GetAttr(m, t, eE)
	a = m.M
	al = jD
	goto bC
bD:
	eG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = Fn4353(m, O, b+52, -2147483647)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if am == 0 {
		c = aW
		d = 69
		goto a
	}
	aX = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[142])))
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[137])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153])))
	an = Fn4352(m, aX+714864, jE, 0, jF, jG, jH)
	a = m.M
	if an == 0 {
		bk = 69
		bl = am
		goto q
	}
	jI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ao = Fn4353(m, am, b+52, -2147483647)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eM {
		goto aq
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eN
	if eN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	eO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ar:
	if ao == 0 {
		c = aW
		d = 69
		goto a
	}
	eQ = 0
	eR = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[109])))
	jK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[142])))
	jL = m.Env.PyDict_SetItem(m, jJ, jK, ao)
	a = m.M
	if !(eQ <= jL) {
		e = ao
		f = eQ
		g = 69
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto n
bA:
	eU = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[154])))
	eV = m.Env.PySequence_Contains(m, ap, jP)
	a = m.M
	if !(eU <= eV) {
		e = ap
		f = eU
		g = 75
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	aY = 1
	if eV != aY {
		goto o
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[133])))
	P = Fn4351(m, jR)
	a = m.M
	if P != 0 {
		goto bE
	}
	c = aY
	d = 76
	goto a
o:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[131])))
	au = Fn4351(m, j7)
	a = m.M
	if au != 0 {
		goto bF
	}
	c = aY
	d = 81
	goto a
bE:
	eY = 76
	eZ = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[126])))
	u = Fn4351(m, jT)
	a = m.M
	if u == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = 0
		goto f
	}
	jU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[154])))
	jV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if e1 == 0 {
		goto bG
	}
	jW = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, u, e0)
	a = m.M
	aq = jW
bH:
	if aq == 0 {
		aF = P
		aG = eY
		aH = eZ
		aI = u
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e2 {
		goto at
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e3
	if e3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = Fn4353(m, P, b+52, -2147483647)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto au
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5
	if e5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
au:
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		goto av
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if ar != 0 {
		goto bI
	}
	c = aY
	d = 76
	goto a
bG:
	jX = m.Env.PyObject_GetAttr(m, u, e0)
	a = m.M
	aq = jX
	goto bH
bI:
	e8 = 0
	aZ = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[155])))
	as = Fn4352(m, aZ+714880, jY, e8, jZ, j0, j1)
	a = m.M
	if as == 0 {
		bf = 76
		bg = ar
		bh = e8
		goto r
	}
	j2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	at = Fn4353(m, ar, b+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto aw
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	if fa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fb {
		goto ax
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fc
	if fc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	if at == 0 {
		c = aY
		d = 76
		goto a
	}
	fd = 0
	fe = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[109])))
	j4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[154])))
	j5 = m.Env.PyDict_SetItem(m, j3, j4, at)
	a = m.M
	if !(fd <= j5) {
		e = at
		f = fd
		g = 76
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto o
bF:
	fh = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[156])))
	fi = m.Env.PySequence_Contains(m, au, j9)
	a = m.M
	if !(fh <= fi) {
		e = au
		f = fh
		g = 81
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	a0 = 1
	if fi != a0 {
		goto p
	}
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[133])))
	Q = Fn4351(m, kb)
	a = m.M
	if Q != 0 {
		goto bJ
	}
	c = a0
	d = 82
	goto a
p:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[131])))
	az = Fn4351(m, kr)
	a = m.M
	if az != 0 {
		goto bK
	}
	c = a0
	d = 88
	goto a
bJ:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[126])))
	v = Fn4351(m, kd)
	a = m.M
	if v == 0 {
		fl = 0
		C = 82
		D = Q
		E = fl
		F = fl
		goto e
	}
	ke = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[156])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fn == 0 {
		goto bL
	}
	kg = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, v, fm)
	a = m.M
	av = kg
bM:
	if av != 0 {
		goto bN
	}
	fo = 0
	x = v
	y = 82
	z = Q
	A = fo
	B = fo
	goto h
bL:
	kh = m.Env.PyObject_GetAttr(m, v, fm)
	a = m.M
	av = kh
	goto bM
bN:
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto az
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = Fn4353(m, Q, b+52, -2147483647)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aA
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	if aw == 0 {
		c = a0
		d = 82
		goto a
	}
	fv = 0
	a1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[156])))
	kj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	kk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[109])))
	kl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[157])))
	ax = Fn4352(m, a1+714896, ki, fv, kj, kk, kl)
	a = m.M
	if ax == 0 {
		aF = aw
		aG = 82
		aH = 0
		aI = fv
		goto f
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ay = Fn4353(m, aw, b+52, -2147483647)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fy {
		goto aD
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	if ay == 0 {
		c = a0
		d = 82
		goto a
	}
	fA = 0
	fB = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[109])))
	ko = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[156])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, ay)
	a = m.M
	if !(fA <= kp) {
		e = ay
		f = fA
		g = 82
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bK:
	fE = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[135])))
	fF = m.Env.PySequence_Contains(m, az, kt)
	a = m.M
	if !(fE <= fF) {
		e = az
		f = fE
		g = 88
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	bw = 1
	if fF != bw {
		goto l
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[133])))
	R = Fn4351(m, kv)
	a = m.M
	if R == 0 {
		c = bw
		d = 89
		goto a
	}
	fI = 89
	fJ = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[126])))
	w = Fn4351(m, kx)
	a = m.M
	if w != 0 {
		goto bf
	}
	bY = fI
	bZ = fJ
	b0 = R
	goto t
bg:
	kB = m.Env.PyObject_GetAttr(m, w, fL)
	a = m.M
	aA = kB
	goto bh
bi:
	fN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fN {
		goto aF
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fO
	if fO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = Fn4353(m, R, b+52, -2147483647)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	if aB == 0 {
		c = bw
		d = 89
		goto a
	}
	fT = 0
	a2 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[135])))
	kD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[137])))
	kE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	kF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	aC = Fn4352(m, a2+714912, kC, fT, kD, kE, kF)
	a = m.M
	if aC == 0 {
		C = 89
		D = aB
		E = 0
		F = fT
		goto e
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aD = Fn4353(m, aB, b+52, -2147483647)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fU {
		goto aI
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	if fV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	fW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	if aD == 0 {
		c = bw
		d = 89
		goto a
	}
	fY = 0
	fZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[109])))
	kI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[135])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aD)
	a = m.M
	if !(fY <= kJ) {
		e = aD
		f = fY
		g = 89
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto l
bb:
	kM = m.Env.PyObject_SetAttr(m, b1, f3, int32(0))
	a = m.M
	f5 = kM
	goto bc
bd:
	kP = m.Env.PyObject_SetAttr(m, b2, f9, int32(0))
	a = m.M
	gb = kP
	goto be
ba:
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	gi = 0
	if gh != 0 {
		aJ = y
		aK = z
		aL = A
		aM = B
		aN = gi
		goto g
	}
	gs = x
	gt = y
	gu = z
	gv = A
	gw = B
	gx = gi
	goto A
aO:
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX != 0 {
		goto d
	}
	kY = m.G1
	kZ = m.G3
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	m.Env.PyErr_SetString(m, k0, kY+41679)
	a = m.M
	goto d
aQ:
	gM = 0
	goto aR
}
func Fn7994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, d, bb, aD, aE, bc, aF, bd, be, d2, d3, P, d4, ai, bf int32
	var aj, bg, e, aG, d5, D, ak, d6, d7, d8, bh, bi, al, bj, bk, bl int32
	var d9, aH, ea, bm, eb, aI, ec, ed, ee, ef, eg, eh, ei, bn, bo, ej int32
	var Q, ek, bp, bq, el, em, en, eo, br, bs, ep, bt, f, R, am, bu int32
	var eq, bv, er, bw, es, et, i, bx, aJ, by, aK, eu, ev, E, bz, aL int32
	var bA, bB, bC, aM, k, bD, bE, ew, bF, ex, bG, ey, ez, v, bH, bI int32
	var bJ, bK, bL, l, eA, eB, eC, eD, eE, aN, bM, bN, an, bO, eF, aO int32
	var eG, S, bP, bQ, eH, eI, eJ, bR, n, eK, eL, aP, aQ, bS, bT, bU int32
	var bV, bW, F, T, bX, bY, U, bZ, b0, b1, b2, ao, V, b3, b4, ap int32
	var aq, b5, eM, aR, eN, W, b6, b7, eO, eP, eQ, b8, j, eR, b9, eS int32
	var ca, eT, eU, w, cb, cc, cd, ce, cf, aS, eV, cg, eW, ch, eX, eY int32
	var G, ci, eZ, e0, aT, aU, cj, ck, cl, cm, X, cn, H, co, cp, c int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, e1, e2, cz, cA, ar, cB, e3 int32
	var cC, aV, cD, cE, Y, e4, e5, e6, e7, cF, cG, cH, e8, e9, fa, as int32
	var cI, aW, cJ, cK, cL, aX, Z, aa, cM, cN, g, cO, cP, fb, aY, x int32
	var ab, cQ, fc, fd, cR, cS, cT, cU, cV, p, h, fe, ff, fg, fh, fi int32
	var fj, cW, cX, cY, cZ, c0, fk, fl, c1, c2, fm, aZ, fn, ac, c3, c4 int32
	var fo, fp, fq, c5, o, fr, fs, a0, a1, c6, c7, c8, c9, I, y, da int32
	var db, dc, ft, z, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, fu, ds, dt, fv, fw, fx, du, a2, a3, a4, a5, a6, J int32
	var at, au, A, av, aw, dv, dw, dx, dy, ad, ae, af, ag, dz, dA, B int32
	var C, dB, dC, dD, ax, dE, dF, dG, dH, a7, a8, a9, ay, az, aA, dI int32
	var ba, dJ, dK, dL, q, r, s, t, dM, K, L, N, O, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, u, aB, dV, dW, aC, dX, dY, dZ, d0, ah int32
	_, _, _, _ = d8, e7, fa, fx
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto an
	}
	ah = 0
f:
	m.G0 = b + 96
	return ah
an:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	if l3 == bb {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD <= -1 {
		goto b
	}
	if aD == 0 {
		goto x
	}
	if l2 != 2 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bc {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bc + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bd {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bd + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	be = 0
	d2 = m.G1
	d3 = Fn7943(m, l3, l1+l2<<2, b+80, d, b+72, be, aD, d2+29401, 1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d3 < be {
		goto aq
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = P
	aG = d4
ar:
	d5 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[159])))
	if D != 0 {
		goto as
	}
z:
	ej = m.G0
	Q = ej - 16
	m.G0 = Q
	ek = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[161])))
	if bp != 0 {
		br = bp
		goto at
	}
	bq = 0
	el = m.G1
	em = Fn8001(m, el+901388)
	a = m.M
	if em < bq {
		bt = bq
		goto au
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[161])))
	br = eo
at:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = d
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bs
	ep = Fn7744(m, br, Q+12, -2147483647, bs)
	a = m.M
	bt = ep
au:
	m.G0 = Q + 16
	f = bt
c:
	if f == 0 {
		goto av
	}
	R = m.Env.PySet_New(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == 0 {
		goto aw
	}
	if 1073741823 < am {
		goto A
	}
	bu = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	eq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[162])))
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bw == 0 {
		goto ax
	}
	es = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, e, bv)
	a = m.M
	i = es
ay:
	bx = 285
	if i != 0 {
		goto az
	}
	aJ = 0
	q = aJ
	r = aJ
	s = bx
	t = aJ
a:
	dM = m.G1
	Fn7746(m, dM+29331, s, dM+2212)
	a = m.M
	K = 0
	L = q
	N = r
	O = t
B:
	dN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	if N == 0 {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto j
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if O == 0 {
		goto k
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	if L == 0 {
		u = K
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		u = K
		goto d
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		u = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	u = K
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dV {
		goto l
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= dZ {
		ah = u
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		ah = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = u
	goto f
n:
	bo = m.G1
	Fn7746(m, bo+29331, 283, bo+2212)
	a = m.M
	ah = 0
	goto f
aA:
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto n
as:
	d9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[160])))
	if aH == 4 {
		goto aB
	}
	switch aH + -128 {
	case 0:
		goto aC
	case 1:
		goto z
	case 2:
		goto aD
	default:
	}
	switch aH + -1 {
	case 0:
		goto aE
	default:
		goto z
	case 2:
		goto aF
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl < 1073741824 {
		goto aA
	}
	goto n
aq:
	if P == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 29401
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 20997
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+99579, b+48)
	a = m.M
	goto b
x:
	if l2 != 2 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	e = ai
	aG = aj
	goto ar
aE:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[163])))
	ei = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	f = ei
	goto c
aF:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[163])))
	ef = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, ee, 0)
	a = m.M
	f = ef
	goto c
aD:
	aI = 0
	ec = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, aI, aI, aI)
	a = m.M
	f = ec
	goto c
aC:
	bm = 0
	eb = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, bm)
	a = m.M
	f = eb
	goto c
aB:
	ea = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	f = ea
	goto c
D:
	dL = 0
	q = dL
	r = k
	s = dK
	t = dL
	goto a
E:
	dJ = 0
	q = dJ
	r = k
	s = 288
	t = dJ
	goto a
p:
	q = ba
	r = k
	s = 290
	t = 0
	goto a
g:
	dI = m.G1
	Fn7746(m, dI+29331, az, dI+2212)
	a = m.M
	K = 0
	L = ay
	N = k
	O = aA
	goto B
q:
	ay = a7
	az = a8
	aA = a9
	goto g
F:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	a7 = dF
	a8 = dG
	a9 = dH
	goto q
e:
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if dB <= 1073741823 {
		goto aI
	}
	dC = 0
	ay = dC
	az = C
	aA = dC
	goto g
G:
	if ad == 0 {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		a7 = ae
		a8 = af
		a9 = ag
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		ay = ae
		az = af
		aA = ag
		goto g
	}
	dE = ad
	dF = ae
	dG = af
	dH = ag
	goto F
h:
	dv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if A == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	ad = au
	ae = at
	af = av
	ag = aw
	goto G
I:
	if a3 != 0 {
		goto aJ
	}
	ad = a4
	ae = a5
	af = a6
	ag = a2
	goto G
J:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	fu = Fn7977(m)
	a = m.M
	if fu != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dp
	ds = m.G1
	if x != 0 {
		goto aL
	}
	dt = 20997
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds + dt
	fv = m.G26
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, ds+42843, b+32)
	a = m.M
aK:
	du = 0
	a2 = du
	a3 = x
	a4 = 0
	a5 = du
	a6 = 290
	goto I
L:
	q = h
	r = k
	s = do
	t = p
	goto a
M:
	c2 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[164])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[165])))
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fm, aZ, fn)
	a = m.M
	if ac == 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		o = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3 + 1
	o = ac
N:
	fr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fs = m.G23
	if fr == fs {
		goto aO
	}
	I = o
	y = 0
	da = -2147483648
	db = b + 84
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	dc = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	z = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[167])))
	if z == 0 {
		dm = I
		dn = y
		goto aQ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dd + 1
aR:
	de = m.Env.PyObject_Vectorcall(m, I, db, da, z)
	a = m.M
	if y == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	if de != 0 {
		goto aS
	}
	dl = 0
	dm = dl
	dn = dl
aQ:
	a2 = p
	a3 = dm
	a4 = dn
	a5 = h
	a6 = 292
	goto I
Q:
	do = 291
	goto L
R:
	if c0 == 0 {
		goto M
	}
	fk = m.G37
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	c1 = 0
	Fn7781(m, fl, c1, c1)
	a = m.M
	goto Q
av:
	cZ = m.G1
	Fn7746(m, cZ+29331, 284, cZ+2212)
	a = m.M
	u = 0
	goto d
aw:
	if 1073741823 < am {
		goto S
	}
	cX = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	cY = m.G1
	Fn7746(m, cY+29331, 284, cY+2212)
	a = m.M
	u = 0
	goto d
ax:
	et = m.Env.PyObject_GetAttr(m, e, bv)
	a = m.M
	i = et
	goto ay
az:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = by + 1
aT:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	E = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), aK)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto t
	}
	aL = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		bB = aL
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA
aU:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aM = 0
	if E == aM {
		q = aK
		r = aM
		s = bx
		t = aM
		goto a
	}
	k = m.Env.PySet_New(m, E)
	a = m.M
	if k != 0 {
		goto aV
	}
	cd = E
	ce = 285
	cf = 0
aW:
	aS = 0
	J = cd
	at = aS
	au = aS
	A = aS
	av = ce
	aw = cf
	goto h
aX:
	eV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[162])))
	eW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if ch == 0 {
		goto aY
	}
	eX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, e, cg)
	a = m.M
	G = eX
aZ:
	if G != 0 {
		goto a0
	}
	ci = 0
	J = j
	at = ci
	au = ci
	A = w
	av = cb
	aw = cc
	goto h
aV:
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto T
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bE
	if bE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ew = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if bG == 0 {
		goto a1
	}
	ey = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, e, bF)
	a = m.M
	v = ey
a2:
	if v != 0 {
		goto a3
	}
	bH = 0
	q = bH
	r = k
	s = 287
	t = bH
	goto a
a1:
	ez = m.Env.PyObject_GetAttr(m, e, bF)
	a = m.M
	v = ez
	goto a2
a3:
	bI = Fn7996(m, aG, v)
	a = m.M
	if !(0 <= bI) {
		B = v
		C = 287
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	if bI != 0 {
		goto a4
	}
	bL = 287
	l = m.Env.PyObject_RichCompare(m, R, k, int32(3))
	a = m.M
	if l == 0 {
		dK = bL
		goto D
	}
	eA = m.G9
	if l == eA {
		goto V
	}
	eB = m.G10
	if l == eB {
		goto V
	}
	eC = m.G5
	if l != eC {
		goto a5
	}
V:
	eD = m.G9
	aN = base.B2i32(l == eD)
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto W
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	an = 0
	if aN < an {
		ap = an
		aq = bL
		goto u
	}
	if aN == 0 {
		goto a7
	}
a4:
	bO = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[164])))
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[170])))
	eG = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aO, eG)
	a = m.M
	if S == 0 {
		goto a8
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		n = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bP + 1
	n = S
X:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = m.G23
	if eK == eL {
		goto a9
	}
	bW = b + 84
	F = 0
	T = n
	bX = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	bY = 0
	U = Fn7744(m, T, bW, bX, bY)
	a = m.M
	if F == bY {
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto v
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b1 {
		goto Y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	ao = 288
	if U == 0 {
		dK = ao
		goto D
	}
	V = 0
	Fn7781(m, U, V, V)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		ap = V
		aq = ao
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		ap = V
		aq = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ap = V
	aq = ao
u:
	q = ap
	r = k
	s = aq
	t = 0
	goto a
a7:
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[164])))
	aR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[171])))
	eN = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aR, eN)
	a = m.M
	if W == 0 {
		goto bb
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		j = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	j = W
Z:
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[172])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if ca == 0 {
		goto bc
	}
	eT = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, e, b9)
	a = m.M
	w = eT
bd:
	cb = 290
	cc = 0
	if w != 0 {
		goto aX
	}
	cd = j
	ce = cb
	cf = cc
	goto aW
a5:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aN = eE
	goto a6
a8:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto be
	}
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bQ, eI)
	a = m.M
	if eJ == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bR = Fn7753(m, aO)
	a = m.M
	if bR == 0 {
		goto E
	}
	n = bR
	goto X
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bS + 1
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bT + 1
bg:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto aa
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	bW = b + 80
	F = aQ
	T = aP
	bX = 3
	goto ba
bb:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bh
	}
	eO = m.G18
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		ba = an
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	b8 = Fn7753(m, aR)
	a = m.M
	if b8 == 0 {
		ba = an
		goto p
	}
	j = b8
	goto Z
bc:
	eU = m.Env.PyObject_GetAttr(m, e, b9)
	a = m.M
	w = eU
	goto bd
aY:
	eY = m.Env.PyObject_GetAttr(m, e, cg)
	a = m.M
	G = eY
	goto aZ
a0:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e0 = m.G23
	if eZ == e0 {
		goto bi
	}
	X = j
	cn = b + 80 | 4
	H = 0
	co = -2147483645
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	cp = 0
	c = Fn7744(m, X, cn, co, cp)
	a = m.M
	if H == cp {
		goto w
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto w
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if c != 0 {
		goto bk
	}
	ba = 0
	goto p
bi:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	X = aT
	cn = b + 80
	H = aU
	co = 4
	goto bj
bk:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G32
	if cy == e1 {
		goto bn
	}
	e2 = m.G31
	if cy != e2 {
		goto bo
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != 2 {
		Y = cz
		goto af
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cB {
		cC = cA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cB + 1
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cC = e3
bp:
	aV = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cD <= 1073741823 {
		cK = ar
		cL = cD
		aX = aV
		goto ag
	}
	Z = ar
	aa = aV
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		p = Z
		h = aa
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN == 0 {
		cT = Z
		cU = c
		cV = aa
		goto ai
	}
	p = Z
	h = aa
i:
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[173])))
	if ff == 0 {
		goto M
	}
	fg = m.G9
	if h == fg {
		goto aj
	}
	fh = m.G10
	if h == fh {
		goto aj
	}
	fi = m.G5
	if h != fi {
		goto bq
	}
aj:
	fj = m.G9
	c0 = base.B2i32(h == fj)
	goto R
ai:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	p = cT
	h = cV
	goto i
bo:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g != 0 {
		goto br
	}
	B = c
	C = 290
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cL + 1
	Z = cK
	aa = aX
	goto ah
bs:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cI + 1
bt:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cJ {
		Z = as
		aa = aW
		goto ah
	}
	cK = as
	cL = cJ
	aX = aW
	goto ag
af:
	if Y < 3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	e4 = m.G1
	e5 = m.G26
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, e4+99663, b)
	a = m.M
	B = c
	C = 290
	goto e
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE == 2 {
		goto bs
	}
	Y = cE
	goto af
bu:
	cF = 290
	if Y < 0 {
		B = c
		C = cF
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	cG = m.G1
	if Y == 1 {
		goto bv
	}
	cH = 20997
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG + cH
	e8 = m.G26
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, cG+42843, b+16)
	a = m.M
	B = c
	C = cF
	goto e
bv:
	cH = 100125
	goto bw
br:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	x = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		dp = 0
		goto J
	}
	ab = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ab == 0 {
		dp = 1
		goto J
	}
	cQ = 0
	fc = m.T0[aY].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fd = Fn7976(m, fc, 2)
	a = m.M
	if !(cQ <= fd) {
		J = x
		at = 0
		au = ab
		A = g
		av = 290
		aw = cQ
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		p = x
		h = ab
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		p = x
		h = ab
		goto i
	}
	cT = x
	cU = g
	cV = ab
	goto ai
bq:
	cW = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cW {
		c0 = cW
		goto R
	}
	goto Q
al:
	do = 292
	goto L
aN:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bx
	}
	fo = m.G18
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c4, fp)
	a = m.M
	if fq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	c5 = Fn7753(m, aZ)
	a = m.M
	if c5 == 0 {
		goto al
	}
	o = c5
	goto N
aO:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c6 + 1
by:
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c7 + 1
bz:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto am
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	I = a0
	y = a1
	da = 1
	db = b + 80
	goto aP
aS:
	K = de
	L = h
	N = k
	O = p
	goto B
aL:
	dt = 100125
	goto aM
aJ:
	J = a3
	at = a5
	au = a4
	A = 0
	av = a6
	aw = a2
	goto h
aI:
	dD = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	ax = 0
	if dD != 0 {
		ay = ax
		az = C
		aA = ax
		goto g
	}
	dE = B
	dF = ax
	dG = C
	dH = ax
	goto F
}
func Fn8020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, jr, b, bK, cL, cM, dP, cN, dQ, cO, dR, cP, dS, cQ, dT, cR int32
	var js, jt, dU, ju, dV, jv, dW, bL, dX, jw, dY, jx, dZ, bM, d0, jy int32
	var d1, jz, d2, bN, d3, jA, d4, jB, d5, bO, d6, jC, d7, jD, d8, bP int32
	var jE, cS, jF, cT, bQ, d9, ea, bR, eb, ec, ed, bS, ee, cU, cV, cW int32
	var cX, ef, cY, eg, jG, eh, jH, ei, ej, jI, ek, jJ, el, em, jK, en int32
	var jL, eo, ep, jM, bT, jN, eq, jO, cZ, a8, jP, er, es, jQ, jR, jS int32
	var a9, X, ba, bb, bc, jT, q, c, jU, et, c0, jV, jW, eu, ev, ew int32
	var jX, jY, ex, x, ey, ez, jZ, j0, j1, j2, eA, eB, bU, eC, eD, eE int32
	var j3, j4, eF, j5, j6, j7, j8, j9, ka, kb, kc, eG, kd, ke, eH, eI int32
	var kf, kg, eJ, Y, eK, eL, kh, eM, ki, eN, kj, kk, eO, eP, eQ, eR int32
	var kl, km, eS, kn, eT, ko, kp, eU, eV, eW, kq, c1, kr, bd, eX, eY int32
	var ks, kt, ku, eZ, H, kv, kw, c2, c3, e0, e1, e2, e3, e4, e5, Z int32
	var ay, kx, aa, e6, ab, e7, e8, e9, fa, fb, fc, fd, fe, ff, be, ky int32
	var fg, kz, fh, kA, kB, fi, fj, fk, fl, kC, fm, kD, fn, kE, kF, L int32
	var kG, fo, kH, fp, kI, kJ, fq, fr, fs, ft, kK, c4, c5, kL, kM, u int32
	var fu, kN, kO, fv, fw, fx, fy, fz, bV, bW, bX, bY, bZ, kP, fA, c6 int32
	var kQ, c7, b0, b1, b2, fB, g, b3, bf, c8, k, l, n, I, kR, kS int32
	var fC, kT, c9, fD, da, fE, fF, db, dc, fG, fH, kU, kV, kW, fI, fJ int32
	var h, b4, fK, kX, kY, fL, fM, b5, fN, kZ, dd, b6, fO, k0, fP, de int32
	var fQ, fR, bg, k1, k2, k3, k4, df, fS, fT, fU, k5, k6, k7, b7, fV int32
	var b8, fW, dg, fX, fY, fZ, dh, f0, bh, bi, bj, f1, f2, r, f3, f4 int32
	var k8, f5, k9, b9, az, la, aA, lb, bk, lc, ld, f6, f7, f8, f9, ga int32
	var gb, j, o, p, gc, gd, ge, gf, gg, gh, le, gi, lf, gj, lg, lh int32
	var ca, gk, di, dj, N, gl, li, lj, gm, gn, ac, O, gp, gq, gr, gs int32
	var lk, ll, lm, ln, lo, dk, lp, lq, gt, dl, lr, gu, gv, gw, gx, gy int32
	var gz, gA, gB, ad, ls, gC, lt, lu, gD, lv, lw, lx, ly, gE, ae, gF int32
	var gG, gH, gI, lz, gJ, lA, gK, lB, lC, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, d, e, f, lD, gU, lE, dm, lF, bl, gV, gW, lG, lH, lI int32
	var gX, y, lJ, gY, lK, gZ, lL, lM, af, g0, lN, lO, dn, do, g1, g2 int32
	var g3, g4, ag, aB, g5, g6, lP, ah, g7, ai, g8, g9, ha, hb, hc, hd int32
	var he, hf, dp, hg, hh, hi, dq, dr, ds, dt, du, dv, dw, bm, lQ, hj int32
	var lR, hk, lS, lT, hl, hm, hn, ho, lU, hp, lV, hq, lW, lX, hr, lY int32
	var lZ, z, l4, hs, l5, ht, l6, l7, aj, hu, l8, l9, bn, dx, hv, hw int32
	var ma, mb, dy, dz, hx, hy, hz, hA, dA, hB, hC, bo, i, hD, hE, hF int32
	var hG, hH, mc, md, hI, hJ, cb, hK, me, dB, cc, hL, mf, hM, dC, hN int32
	var hO, bp, mg, mh, mi, mj, dD, hP, hQ, hR, mk, ml, mm, cd, hS, ce int32
	var hT, dE, hU, hV, dF, hW, hX, bq, br, bs, hY, hZ, s, h0, h1, mn int32
	var mo, cf, aC, h2, mp, aD, mq, bt, h3, mr, ms, h4, h5, h6, h7, h8 int32
	var h9, w, v, A, mt, ia, mu, ib, mv, mw, ic, id, dG, ie, ig, mx int32
	var ih, my, ii, mz, mA, ij, ik, il, im, in, mB, io, mC, ip, mD, mE int32
	var iq, ir, is, it, iu, iv, iw, dH, dI, dJ, ix, iy, mF, mG, mH, mI int32
	var mJ, bu, bv, bw, bx, by, bz, iz, dK, dL, dM, iA, iB, mK, mL, mM int32
	var mN, mO, ak, al, am, an, ao, ap, aq, iC, P, Q, B, R, S, T int32
	var U, V, W, iD, iE, bA, bB, bC, bD, bE, bF, bG, bH, dN, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, iF, iG, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, cg, ch, ci, cj, ck, cl, cm, cn, iH, iI, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, co, cp, cq, cr, cs, ct, cu, cv, iJ, iK, ar, as, at int32
	var au, av, aw, ax, iL, iM, iN, iO, J, K, iP, C, D, E, F, G int32
	var iQ, a3, t, a4, a5, a6, iR, iS, iT, iU, iV, iW, cw, iX, iY, cx int32
	var iZ, i0, cy, i1, i2, cz, i3, i4, cA, i5, i6, cB, i7, i8, cC, i9 int32
	var ja, jb, cD, mP, mQ, mR, cE, jc, jd, cF, je, jf, cG, jg, jh, cH int32
	var ji, jj, cI, jk, jl, cJ, jm, jn, cK, jo, jp, jq, bI, bJ int32
	var dO, mS, mT, mU, mV int64
	_, _, _, _, _, _, _, _, _ = jP, jS, k4, k7, mj, mm, mJ, mO, mR
	a7 = 0
	jr = m.G0
	b = jr - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a7
	dO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	bK = m.G1
	mS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mV
	if l3 == a7 {
		goto W
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto v
	}
	if cL == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	case 5:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 20997
	jP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	er = a8 + 4790
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	if l2 < 2 {
		goto be
	}
	es = 5
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	jQ = m.G15
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, a8+99579, b)
	a = m.M
h:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cF == 0 {
		goto w
	}
	je = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < je {
		goto w
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jf
	if jf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
w:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cG == 0 {
		goto x
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jg {
		goto x
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jh
	if jh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cH == 0 {
		goto y
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ji {
		goto y
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jj
	if jj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
y:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cI == 0 {
		goto z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jk {
		goto z
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jl
	if jl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cJ == 0 {
		goto A
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jm {
		goto A
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jn
	if jn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cK == 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jo {
		goto B
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jp
	if jp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
B:
	jq = m.G1
	Fn7746(m, jq+71554, 387, jq+2212)
	a = m.M
	bI = b
	bJ = 0
i:
	m.G0 = bI + 224
	return bJ
v:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cE == 0 {
		goto h
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jc {
		goto h
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jd
	if jd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	cD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD + 20997
	mP = m.G15
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, cD+99579, b+128)
	a = m.M
	goto v
j:
	jT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[173])))
	if jU == 0 {
		goto k
	}
	et = 0
	c0 = 397
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[178])))
	eu = Fn7979(m, q, jW)
	a = m.M
	if eu < et {
		J = et
		K = c0
		goto b
	}
	if eu != 0 {
		goto ad
	}
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ev + 1
bg:
	ew = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	ex = 0
	x = m.Env.PyObject_VectorcallMethod(m, jY, b+160, int32(-2147483646), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	if x == 0 {
		J = ex
		K = c0
		goto b
	}
	jZ = m.G9
	if x == jZ {
		goto af
	}
	j0 = m.G10
	if x == j0 {
		goto af
	}
	j1 = m.G5
	if x != j1 {
		goto bh
	}
af:
	j2 = m.G9
	eC = base.B2i32(x == j2)
bi:
	eD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eD {
		goto ag
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eE
	if eE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	if eC != 0 {
		goto ad
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[181])))
	eF = 0
	j5 = m.G37
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	Fn7781(m, j6, j4, eF)
	a = m.M
	J = eF
	K = c0
b:
	iP = 0
	C = J
	D = b
	E = iP
	F = iP
	G = K
a:
	iQ = m.G1
	Fn7746(m, iQ+71554, G, iQ+2212)
	a = m.M
	a3 = C
	t = D
	a4 = 0
	a5 = E
	a6 = F
ah:
	if a5 == 0 {
		goto C
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iR {
		goto C
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iS
	if iS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	if a6 == 0 {
		goto D
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iT {
		goto D
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU
	if iU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iV {
		goto E
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iW
	if iW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if cw == 0 {
		goto F
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iX {
		goto F
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iY
	if iY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
F:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+196))
	if cx == 0 {
		goto G
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iZ {
		goto G
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = i0
	if i0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
G:
	cy = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if cy == 0 {
		goto H
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < i1 {
		goto H
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i2
	if i2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+204))
	if cz == 0 {
		goto I
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < i3 {
		goto I
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = i4
	if i4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+208))
	if cA == 0 {
		goto J
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < i5 {
		goto J
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i6
	if i6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	cB = *(*int32)(unsafe.Add(a, uint32(t)+212))
	if cB == 0 {
		goto K
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i7 {
		goto K
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i8
	if i8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+216))
	if cC == 0 {
		bI = t
		bJ = a4
		goto i
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i9 {
		bI = t
		bJ = a4
		goto i
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ja
	if ja != 0 {
		bI = t
		bJ = a4
		goto i
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bI = t
	bJ = a4
	goto i
W:
	cT = 0
	switch l2 + -2 {
	case 0:
		cU = a7
		cV = cT
		cW = cT
		goto ai
	case 1:
		ec = a7
		ed = cT
		goto aj
	case 2:
		ea = a7
		goto ak
	case 3:
		goto bj
	default:
		goto bb
	}
X:
	cR = 0
	js = m.G1
	jt = Fn7943(m, l3, l1+l2<<2, b+160, cR, b+192, l2, cL, js+76841, cR)
	a = m.M
	if jt < cR {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dU != 0 {
		bL = dU
		goto bk
	}
	ju = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < dV {
		goto bl
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = dV + 1
bl:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dW
	bL = dW
bk:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dX != 0 {
		bM = dX
		goto bm
	}
	jw = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < dY {
		goto bn
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = dY + 1
bn:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dZ
	bM = dZ
bm:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if d0 != 0 {
		bN = d0
		goto bo
	}
	jy = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < d1 {
		goto bp
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = d1 + 1
bp:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d2
	bN = d2
bo:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d3 != 0 {
		bO = d3
		goto bq
	}
	jA = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < d4 {
		goto br
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = d4 + 1
br:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	bO = d5
bq:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if d6 != 0 {
		bP = d6
		goto bs
	}
	jC = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < d7 {
		goto bt
	}
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(jD))) = d7 + 1
bt:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d8
	bP = d8
bs:
	if 1 < uint32(l2) {
		a9 = bN
		X = bL
		ba = bM
		bb = bO
		bc = bP
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b+192+l2<<2)))
	if jE == 0 {
		jb = l2
		goto ac
	}
	cS = l2 + 1
	if cS == 2 {
		a9 = bN
		X = bL
		ba = bM
		bb = bO
		bc = bP
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b+192+cS<<2)))
	if jF == 0 {
		jb = cS
		goto ac
	}
	a9 = bN
	X = bL
	ba = bM
	bb = bO
	bc = bP
	goto j
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < dT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dT + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cQ
	goto X
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dS + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cP
	goto Y
aa:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < dR {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = dR + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	goto Z
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = dQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	goto aa
ba:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dP {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dP + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cM
	goto ab
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ef {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ef + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eg + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cY
	if cV != 0 {
		ej = cV
		goto bB
	}
	jG = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eh {
		goto bC
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = eh + 1
bC:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ei
	ej = ei
bB:
	if cW != 0 {
		em = cW
		goto bD
	}
	jI = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < ek {
		goto bE
	}
	jJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ek + 1
bE:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = el
	em = el
bD:
	if cU != 0 {
		ep = cU
		goto bF
	}
	jK = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < en {
		goto bG
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = en + 1
bG:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo
	ep = eo
bF:
	jM = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(jM)))
	if bT < 1073741824 {
		goto bH
	}
	jN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jN
al:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cZ
	a9 = ep
	X = ej
	ba = em
	bb = cZ
	bc = cZ
	goto j
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ee {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ee + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	cU = ec
	cV = bS
	cW = ed
	goto ai
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eb {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eb + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bR
	ec = ea
	ed = bR
	goto aj
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < d9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d9 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bQ
	ea = bQ
	goto ak
bH:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eq
	if bT == 1073741823 {
		goto al
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = bT + 2
	goto al
bc:
	er = a8 + 5543
	goto bd
be:
	es = 2
	goto bf
am:
	J = 0
	K = 403
	goto b
l:
	if ar == 0 {
		goto L
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iL {
		goto L
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iM
	if iM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if ax == 0 {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iN {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iO
	if iO != 0 {
		C = as
		D = at
		E = au
		F = av
		G = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	C = as
	D = at
	E = au
	F = av
	G = aw
	goto a
an:
	iJ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iJ {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cv
		goto l
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iK
	if iK != 0 {
		ar = co
		as = cp
		at = cq
		au = cr
		av = cs
		aw = ct
		ax = cv
		goto l
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	ar = co
	as = cp
	at = cq
	au = cr
	av = cs
	aw = ct
	ax = cv
	goto l
e:
	if a1 == 0 {
		ar = aV
		as = aW
		at = aX
		au = aY
		av = aZ
		aw = a0
		ax = a2
		goto l
	}
	co = aV
	cp = aW
	cq = aX
	cr = aY
	cs = aZ
	ct = a0
	cu = a1
	cv = a2
	goto an
ao:
	iH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iH {
		aV = cg
		aW = ch
		aX = b
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cm
		a2 = cn
		goto e
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iI
	if iI != 0 {
		aV = cg
		aW = ch
		aX = b
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cm
		a2 = cn
		goto e
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	aV = cg
	aW = ch
	aX = b
	aY = ci
	aZ = cj
	a0 = ck
	a1 = cm
	a2 = cn
	goto e
f:
	if aS == 0 {
		aV = aN
		aW = aO
		aX = b
		aY = aP
		aZ = aQ
		a0 = aR
		a1 = aT
		a2 = aU
		goto e
	}
	cg = aN
	ch = aO
	ci = aP
	cj = aQ
	ck = aR
	cl = aS
	cm = aT
	cn = aU
	goto ao
m:
	iF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iF {
		aN = aE
		aO = aF
		aP = aG
		aQ = aH
		aR = aI
		aS = aK
		aT = aL
		aU = aM
		goto f
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iG
	if iG != 0 {
		aN = aE
		aO = aF
		aP = aG
		aQ = aH
		aR = aI
		aS = aK
		aT = aL
		aU = aM
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aN = aE
	aO = aF
	aP = aG
	aQ = aH
	aR = aI
	aS = aK
	aT = aL
	aU = aM
	goto f
n:
	dN = 0
	if bF == dN {
		aN = bA
		aO = bB
		aP = bC
		aQ = bD
		aR = bE
		aS = bG
		aT = bH
		aU = dN
		goto f
	}
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
	aM = dN
	goto m
c:
	iD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iD {
		goto ap
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iE
	if iE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	bA = P
	bB = Q
	bC = R
	bD = S
	bE = T
	bF = U
	bG = V
	bH = W
	goto n
d:
	iC = 0
	P = iC
	Q = ak
	B = al
	R = am
	S = an
	T = ao
	U = ap
	V = aq
	W = iC
	goto c
M:
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto aq
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iB
	if iB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	mK = Fn7977(m)
	a = m.M
	if mK != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	mL = m.G1
	mM = m.G26
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, mL+42843, b+112)
	a = m.M
bL:
	bA = 0
	bB = k
	bC = l
	bD = n
	bE = 406
	bF = dM
	bG = g
	bH = az
	goto n
o:
	P = 0
	Q = o
	B = ad
	R = p
	S = j
	T = di
	U = O
	V = g
	W = dj
	goto c
g:
	iz = 0
	cg = iz
	ch = bu
	ci = bv
	cj = bw
	ck = bx
	cl = by
	cm = bz
	cn = iz
	goto ao
p:
	lU = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[169])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lV)+76))
	if hq == 0 {
		goto bM
	}
	lW = m.T0[hq].(func(*base.Module, int32, int32, int32) int32)(m, c, hp, a9)
	a = m.M
	hr = lW
bN:
	if 0 <= hr {
		goto bO
	}
	C = d
	D = b
	E = e
	F = f
	G = 410
	goto a
bP:
	lQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[182])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lR)+76))
	if hk == 0 {
		goto bQ
	}
	lS = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, ai)
	a = m.M
	hl = lS
bR:
	hm = 0
	if hm <= hl {
		goto bS
	}
	bu = d
	bv = e
	bw = f
	bx = 409
	by = ai
	bz = hm
	goto g
ar:
	bm = 0
	if ds == bm {
		bA = dq
		bB = dr
		bC = dt
		bD = du
		bE = dv
		bF = dw
		bG = bm
		bH = bm
		goto n
	}
	P = dq
	Q = dr
	B = ds
	R = dt
	S = du
	T = dv
	U = dw
	V = bm
	W = bm
	goto c
k:
	eH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eH {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eH + 1
bT:
	eI = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	eJ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, kg, b+160, int32(-2147483646), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if Y != 0 {
		goto bU
	}
	J = eJ
	K = 399
	goto b
ad:
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[173])))
	if j8 == 0 {
		goto k
	}
	j9 = m.G5
	if X != j9 {
		goto k
	}
	ka = m.G5
	if ba != ka {
		goto k
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[184])))
	eG = 0
	kd = m.G37
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	Fn7781(m, ke, kc, eG)
	a = m.M
	J = eG
	K = 398
	goto b
bh:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bi
	}
	bU = 0
	dq = eA
	dr = bU
	ds = x
	dt = bU
	du = bU
	dv = 397
	dw = bU
	goto ar
bU:
	kh = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[185])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ki)+76))
	if eN == 0 {
		goto bV
	}
	kj = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, c, eM, Y)
	a = m.M
	eO = kj
bW:
	eP = 0
	if eP <= eO {
		goto bX
	}
	bW = Y
	bX = eP
	bY = 399
N:
	bZ = 0
	ak = bZ
	al = bW
	am = bX
	an = bZ
	ao = bY
	ap = bZ
	aq = bZ
	goto d
bV:
	kk = m.Env.PyObject_SetAttr(m, c, eM, Y)
	a = m.M
	eO = kk
	goto bW
q:
	lD = m.G5
	if bc == lD {
		goto p
	}
	gU = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[164])))
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[186])))
	lF = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lE, dm, lF)
	a = m.M
	if bl == 0 {
		goto bY
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gV {
		y = bl
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV + 1
	y = bl
at:
	lJ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[182])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gZ == 0 {
		goto bZ
	}
	lL = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c, gY)
	a = m.M
	af = lL
b0:
	if af != 0 {
		goto b1
	}
	g0 = 0
	ak = d
	al = y
	am = e
	an = f
	ao = 409
	ap = g0
	aq = g0
	goto d
r:
	c8 = 0
	k = c8
	l = c8
	n = c8
	I = b3
O:
	if bf != 0 {
		goto b2
	}
	kR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kS = m.G31
	fC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kR != kS {
		goto b3
	}
	if fC <= I {
		goto s
	}
	kT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(kT+I<<2)))
	fD = *(*int32)(unsafe.Add(a, uint32(c9)))
	if fD < 1073741824 {
		fF = fD
		db = c9
		goto au
	}
	dc = c9
av:
	h = dc
	b4 = I + 1
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kX = m.G32
	if fK == kX {
		goto b5
	}
	kY = m.G31
	if fK != kY {
		goto b6
	}
	fL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fL != 3 {
		bg = fL
		goto aw
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fN {
		dd = fM
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fN + 1
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dd = kZ
b7:
	b6 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fO {
		fP = dd
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fO + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fP = k0
b8:
	de = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if fQ <= 1073741823 {
		fY = fQ
		fZ = b6
		dh = de
		f0 = b5
		goto ax
	}
	bh = b6
	bi = de
	bj = b5
ay:
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		j = bh
		o = bi
		p = bj
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 == 0 {
		f8 = h
		f9 = bh
		ga = bi
		gb = bj
		goto az
	}
	j = bh
	o = bi
	p = bj
t:
	if l == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gc {
		goto P
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gd
	if gd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto Q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if k == 0 {
		goto R
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gg {
		goto R
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gh
	if gh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	le = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[182])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if gj == 0 {
		goto b9
	}
	lg = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	ca = lg
ca:
	if ca != 0 {
		goto cb
	}
	gk = 0
	gP = gk
	gQ = 407
	gR = gk
cc:
	aN = gP
	aO = o
	aP = p
	aQ = j
	aR = gQ
	aS = g
	aT = 0
	aU = gR
	goto f
aA:
	if 1073741823 < c7 {
		g = b0
		b3 = b1
		bf = b2
		goto r
	}
	fB = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		g = b0
		b3 = b1
		bf = b2
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = b0
	b3 = b1
	bf = b2
	goto r
cd:
	kP = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kP)+112))
	if fA != 0 {
		goto ce
	}
	c6 = 0
	ak = c6
	al = u
	am = fz
	an = c6
	ao = fy
	ap = c6
	aq = bV
	goto d
bX:
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	kl = m.G5
	if X == kl {
		goto cf
	}
	km = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[187])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if eT == 0 {
		goto cg
	}
	ko = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, c, eS, X)
	a = m.M
	eU = ko
ch:
	eV = 0
	if !(eV <= eU) {
		J = eV
		K = 401
		goto b
	}
S:
	kC = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[187])))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fn == 0 {
		goto ci
	}
	kE = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	L = kE
cj:
	if L != 0 {
		goto ck
	}
	J = 0
	K = 404
	goto b
cf:
	eW = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[164])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[188])))
	kr = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, kq, c1, kr)
	a = m.M
	if bd == 0 {
		goto cl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		H = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eX + 1
	H = bd
aC:
	kv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kw = m.G23
	if kv == kw {
		goto cm
	}
	e4 = -2147483648
	e5 = b + 164
	Z = 0
	ay = H
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	kx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[189])))
	if aa == 0 {
		fe = Z
		ff = ay
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6 + 1
cp:
	ab = m.Env.PyObject_Vectorcall(m, ay, e5, e4, aa)
	a = m.M
	if Z == 0 {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e9 {
		goto aD
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fa
	if fa != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	if ab != 0 {
		goto cq
	}
	fd = 0
	fe = fd
	ff = fd
co:
	be = 0
	bA = be
	bB = be
	bC = be
	bD = be
	bE = 403
	bF = fe
	bG = ff
	bH = be
	goto n
cg:
	kp = m.Env.PyObject_SetAttr(m, c, eS, X)
	a = m.M
	eU = kp
	goto ch
cl:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cr
	}
	ks = m.G18
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eY, kt)
	a = m.M
	if ku == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eZ = Fn7753(m, c1)
	a = m.M
	if eZ == 0 {
		goto am
	}
	H = eZ
	goto aC
cm:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < e0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = e0 + 1
cs:
	e1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < e1 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = e1 + 1
ct:
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		goto aF
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	e4 = 1
	e5 = b + 160
	Z = c3
	ay = c2
	goto cn
cq:
	ky = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[187])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(kz)+76))
	if fh == 0 {
		goto cu
	}
	kA = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, ab)
	a = m.M
	fi = kA
cv:
	fj = 0
	if fj <= fi {
		goto cw
	}
	bW = ab
	bX = fj
	bY = 403
	goto N
cu:
	kB = m.Env.PyObject_SetAttr(m, c, fg, ab)
	a = m.M
	fi = kB
	goto cv
cw:
	fk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto S
ci:
	kF = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	L = kF
	goto cj
ck:
	kG = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[182])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if fp == 0 {
		goto cx
	}
	kI = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, c, fo, L)
	a = m.M
	fq = kI
cy:
	fr = 0
	if fr <= fq {
		goto cz
	}
	bW = L
	bX = fr
	bY = 404
	goto N
cx:
	kJ = m.Env.PyObject_SetAttr(m, c, fo, L)
	a = m.M
	fq = kJ
	goto cy
cz:
	fs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fs {
		goto aG
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ft
	if ft != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	kK = m.G5
	if bb == kK {
		c4 = 0
		d = c4
		e = c4
		f = c4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[190])))
	u = Fn7744(m, kM, b+164, -2147483647, c5)
	a = m.M
	if u == 0 {
		J = c5
		K = 406
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G31
	if fu == kN {
		goto cA
	}
	kO = m.G32
	if fu != kO {
		goto cB
	}
cA:
	fv = *(*int32)(unsafe.Add(a, uint32(u)))
	if fv <= 1073741823 {
		goto cC
	}
	g = u
	b3 = 0
	bf = 0
	goto r
cB:
	fy = 406
	fz = 0
	bV = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bV != 0 {
		goto cd
	}
	bW = u
	bX = fz
	bY = fy
	goto N
cC:
	fw = fv + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fw
	fx = 0
	c7 = fw
	b0 = u
	b1 = fx
	b2 = fx
	goto aA
ce:
	kQ = *(*int32)(unsafe.Add(a, uint32(u)))
	c7 = kQ
	b0 = bV
	b1 = -1
	b2 = fA
	goto aA
s:
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		d = k
		e = l
		f = n
		goto q
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fJ
	if fJ != 0 {
		d = k
		e = l
		f = n
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = k
	e = l
	f = n
	goto q
b2:
	fG = m.T0[bf].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fG != 0 {
		h = fG
		b4 = I
		goto b4
	}
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto s
	}
	kU = m.G27
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn7782(m, fH, kV)
	a = m.M
	if kW != 0 {
		goto cD
	}
	bu = k
	bv = l
	bw = n
	bx = 406
	by = g
	bz = 0
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(db))) = fF + 1
	dc = db
	goto av
b3:
	if fC <= I {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(g+16+I<<2)))
	fE = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fE {
		dc = da
		goto av
	}
	fF = fE
	db = da
	goto au
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
az:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	j = f9
	o = ga
	p = gb
	goto t
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	k8 = m.G1
	f5 = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(k9)+112))
	az = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if az != 0 {
		goto cF
	}
	dK = k8 + 20997
	dL = 0
	dM = f5
	goto M
aI:
	ak = k
	al = h
	am = l
	an = n
	ao = 406
	ap = 0
	aq = g
	goto d
b6:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cE
	}
	goto aI
ax:
	*(*int32)(unsafe.Add(a, uint32(dh))) = fY + 1
	bh = fZ
	bi = dh
	bj = f0
	goto ay
cG:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fV + 1
cH:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fW {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fW + 1
cI:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741824 <= fX {
		bh = b8
		bi = dg
		bj = b7
		goto ay
	}
	fY = fX
	fZ = b8
	dh = dg
	f0 = b7
	goto ax
aw:
	if bg < 4 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	k1 = m.G1
	k2 = m.G26
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+99663, b+80)
	a = m.M
	goto aI
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fR == 3 {
		goto cG
	}
	bg = fR
	goto aw
cJ:
	df = 0
	fS = 406
	if bg < df {
		ak = k
		al = h
		am = l
		an = n
		ao = fS
		ap = df
		aq = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	fT = m.G1
	if bg == 1 {
		goto cK
	}
	fU = 20997
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fT + fU
	k5 = m.G26
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, fT+42843, b+96)
	a = m.M
	ak = k
	al = h
	am = l
	an = n
	ao = fS
	ap = df
	aq = g
	goto d
cK:
	fU = 100125
	goto cL
cF:
	la = m.G1
	aA = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aA == 0 {
		dK = la + 100125
		dL = 1
		dM = f5
		goto M
	}
	lb = m.G1
	bk = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bk == 0 {
		dK = lb + 20997
		dL = 2
		dM = aA
		goto M
	}
	lc = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ld = Fn7976(m, lc, 3)
	a = m.M
	if !(0 <= ld) {
		aE = bk
		aF = k
		aG = l
		aH = n
		aI = 406
		aJ = aA
		aK = g
		aL = az
		aM = r
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		j = aA
		o = bk
		p = az
		goto t
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		j = aA
		o = bk
		p = az
		goto t
	}
	f8 = r
	f9 = aA
	ga = bk
	gb = az
	goto az
b9:
	lh = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	ca = lh
	goto ca
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gS {
		k = o
		l = p
		n = j
		I = b4
		goto O
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gT
	if gT != 0 {
		k = o
		l = p
		n = j
		I = b4
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = o
	l = p
	n = j
	I = b4
	goto O
cb:
	di = 407
	dj = 0
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if N == 0 {
		gl = 0
		P = gl
		Q = o
		B = ca
		R = p
		S = j
		T = di
		U = gl
		V = g
		W = dj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ca
	li = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lj = m.G32
	if li != lj {
		goto cN
	}
	gm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gm {
		ac = j
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gm + 1
	ac = j
aJ:
	O = m.Env.PyNumber_Add(m, N, ac)
	a = m.M
	if O != 0 {
		goto cO
	}
	P = N
	Q = o
	B = ac
	R = p
	S = j
	T = di
	U = 0
	V = g
	W = dj
	goto c
aK:
	gP = gN
	gQ = 407
	gR = gO
	goto cc
cN:
	gn = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if gn != 0 {
		ac = gn
		goto aJ
	}
	gN = N
	gO = 0
	goto aK
cO:
	gp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gp {
		goto aL
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gq
	if gq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto aM
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	lk = m.G5
	if o != lk {
		goto cP
	}
	ll = m.G1
	lm = m.G15
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+53884)
	a = m.M
	lo = m.G5
	dk = 0
	gx = dk
	gy = lo
	gz = 407
	gA = dk
	gB = dk
cQ:
	aE = gx
	aF = gy
	aG = p
	aH = j
	aI = gz
	aJ = O
	aK = g
	aL = gA
	aM = gB
	goto m
aN:
	ls = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(ls)+64))
	if gC == 0 {
		goto cR
	}
	lt = m.G1
	lu = m.Env.Py_EnterRecursiveCall(m, lt+10430)
	a = m.M
	if lu != 0 {
		goto o
	}
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, p, O, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gD != 0 {
		ae = gD
		goto aO
	}
	lv = m.Env.PyErr_Occurred(m)
	a = m.M
	if lv != 0 {
		goto o
	}
	lw = m.G1
	lx = m.G19
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+41256)
	a = m.M
	goto o
cP:
	lp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lq = m.G11
	if lp != lq {
		goto cS
	}
	gt = m.Env.PyDict_Copy(m, o)
	a = m.M
	if gt != 0 {
		ad = gt
		goto aN
	}
	gv = 0
cT:
	gw = 0
	gx = gw
	gy = o
	gz = 407
	gA = gw
	gB = gv
	goto cQ
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	lr = m.G11
	gu = Fn7744(m, lr, b+164, -2147483647, dl)
	a = m.M
	if gu != 0 {
		ad = gu
		goto aN
	}
	gv = dl
	goto cT
aO:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		goto aP
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	gH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gH {
		goto aQ
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gI
	if gI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	lz = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[182])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lA)+76))
	if gK == 0 {
		goto cU
	}
	lB = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, c, gJ, ae)
	a = m.M
	gL = lB
cV:
	gM = 0
	if gM <= gL {
		goto cM
	}
	gN = ae
	gO = gM
	goto aK
cR:
	gE = m.Env.PyObject_Call(m, p, O, ad)
	a = m.M
	if gE == 0 {
		goto o
	}
	ae = gE
	goto aO
cU:
	lC = m.Env.PyObject_SetAttr(m, c, gJ, ae)
	a = m.M
	gL = lC
	goto cV
bY:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto aR
	}
	lG = m.G18
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, gW, lH)
	a = m.M
	if lI != 0 {
		goto cW
	}
	C = d
	D = b
	E = e
	F = f
	G = 409
	goto a
aR:
	gX = Fn7753(m, dm)
	a = m.M
	if gX != 0 {
		y = gX
		goto at
	}
	C = d
	D = b
	E = e
	F = f
	G = 409
	goto a
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
bZ:
	lM = m.Env.PyObject_GetAttr(m, c, gY)
	a = m.M
	af = lM
	goto b0
b1:
	lN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lO = m.G23
	if lN == lO {
		goto cX
	}
	ag = 0
	aB = y
	g5 = -2147483647
	g6 = b + 164
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	lP = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[191])))
	if ah == 0 {
		hg = ag
		hh = aB
		hi = af
		goto cZ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = g7 + 1
c0:
	ai = m.Env.PyObject_Vectorcall(m, aB, g6, g5, ah)
	a = m.M
	if ag == 0 {
		goto U
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g8 {
		goto U
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g9
	if g9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
U:
	ha = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ha {
		goto aS
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hb
	if hb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	hc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hc {
		goto aT
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hd
	if hd != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < he {
		goto aU
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hf
	if hf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aU:
	if ai != 0 {
		goto bP
	}
	dp = 0
	hg = dp
	hh = dp
	hi = dp
cZ:
	dq = hg
	dr = d
	ds = hh
	dt = e
	du = f
	dv = 409
	dw = hi
	goto ar
cX:
	dn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	do = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g1 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g1 + 1
c1:
	g2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g2 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g2 + 1
c2:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g3 {
		goto aV
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g4
	if g4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aV:
	ag = do
	aB = dn
	g5 = 2
	g6 = b + 160
	goto cY
bQ:
	lT = m.Env.PyObject_SetAttr(m, c, hj, ai)
	a = m.M
	hl = lT
	goto bR
bS:
	hn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hn {
		goto p
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ho
	if ho != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto p
bM:
	lX = m.Env.PyObject_SetAttr(m, c, hp, a9)
	a = m.M
	hr = lX
	goto bN
bO:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[192])))
	z = Fn7743(m, lZ)
	a = m.M
	if z == 0 {
		C = d
		D = b
		E = e
		F = f
		G = 411
		goto a
	}
	l4 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[185])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if ht == 0 {
		goto c3
	}
	l6 = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	aj = l6
c4:
	if aj != 0 {
		goto c5
	}
	hu = 0
	co = hu
	cp = d
	cq = b
	cr = e
	cs = f
	ct = 411
	cu = z
	cv = hu
	goto an
c3:
	l7 = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	aj = l7
	goto c4
c5:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[193])))
	bn = m.Env.PyNumber_Add(m, aj, l9)
	a = m.M
	if bn == 0 {
		dx = 0
		aE = dx
		aF = d
		aG = e
		aH = f
		aI = 411
		aJ = aj
		aK = dx
		aL = z
		aM = dx
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hv {
		goto aW
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	ma = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mb = m.G23
	if ma == mb {
		goto c6
	}
	dA = 0
	hB = b + 164
	hC = -2147483647
	bo = z
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	i = Fn7744(m, bo, hB, hC, 0)
	a = m.M
	Fn7707(m, dA)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hD {
		goto aX
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hE
	if hE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aX:
	hF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hF {
		goto aY
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hG
	if hG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aY:
	if i != 0 {
		goto c8
	}
	C = d
	D = b
	E = e
	F = f
	G = 411
	goto a
c6:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hx {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hx + 1
c9:
	hy = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hy {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hy + 1
da:
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hz {
		goto aZ
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hA
	if hA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	dA = dz
	hB = b + 160
	hC = 2
	bo = dy
	goto c7
c8:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mc = m.G32
	if hH == mc {
		goto db
	}
	md = m.G31
	if hH != md {
		goto dc
	}
	hI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hI != 3 {
		bp = hI
		goto a0
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hK {
		dB = hJ
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hK + 1
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = me
dd:
	cc = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hL {
		hM = dB
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hL + 1
	mf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = mf
de:
	dC = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(dC)))
	if hN <= 1073741823 {
		hV = cc
		dF = dC
		hW = hN
		hX = cb
		goto a1
	}
	bq = cc
	br = dC
	bs = cb
a2:
	hY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hY {
		w = bq
		v = br
		A = bs
		goto u
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hZ
	if hZ == 0 {
		h6 = bq
		h7 = br
		h8 = i
		h9 = bs
		goto a3
	}
	w = bq
	v = br
	A = bs
u:
	mt = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[194])))
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(mu)+76))
	if ib == 0 {
		goto df
	}
	mv = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, c, ia, A)
	a = m.M
	ic = mv
dg:
	id = 0
	dG = 411
	if id <= ic {
		goto dh
	}
	P = w
	Q = d
	B = v
	R = e
	S = f
	T = dG
	U = id
	V = 0
	W = A
	goto c
V:
	ix = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ix {
		goto a4
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iy
	if iy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	mF = Fn7977(m)
	a = m.M
	if mF != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	mG = m.G1
	mH = m.G26
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, mG+42843, b+64)
	a = m.M
di:
	aV = dH
	aW = d
	aX = b
	aY = e
	aZ = f
	a0 = 411
	a1 = aC
	a2 = 0
	goto e
a3:
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	w = h6
	v = h7
	A = h9
	goto u
dj:
	h0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h0 {
		goto a5
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h1
	if h1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	aC = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aC != 0 {
		goto dk
	}
	h2 = 0
	dH = h2
	dI = mn + 20997
	dJ = h2
	goto V
a6:
	bu = d
	bv = e
	bw = f
	bx = 411
	by = i
	bz = 0
	goto g
dc:
	s = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if s != 0 {
		goto dj
	}
	goto a6
a1:
	*(*int32)(unsafe.Add(a, uint32(dF))) = hW + 1
	bq = hV
	br = dF
	bs = hX
	goto a2
dl:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hS {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hS + 1
dm:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hT + 1
dn:
	dE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hU = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741824 <= hU {
		bq = ce
		br = dE
		bs = cd
		goto a2
	}
	hV = ce
	dF = dE
	hW = hU
	hX = cd
	goto a1
a0:
	if bp < 4 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	mg = m.G1
	mh = m.G26
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+99663, b+32)
	a = m.M
	goto a6
db:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hO == 3 {
		goto dl
	}
	bp = hO
	goto a0
do:
	dD = 0
	hP = 411
	if bp < dD {
		bu = d
		bv = e
		bw = f
		bx = hP
		by = i
		bz = dD
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	hQ = m.G1
	if bp == 1 {
		goto dp
	}
	hR = 20997
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ + hR
	mk = m.G26
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, hQ+42843, b+48)
	a = m.M
	bu = d
	bv = e
	bw = f
	bx = hP
	by = i
	bz = dD
	goto g
dp:
	hR = 100125
	goto dq
dk:
	mp = m.G1
	aD = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aD == 0 {
		dH = 0
		dI = mp + 100125
		dJ = 1
		goto V
	}
	mq = m.G1
	bt = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bt == 0 {
		dH = aD
		dI = mq + 20997
		dJ = 2
		goto V
	}
	h3 = 0
	mr = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ms = Fn7976(m, mr, 3)
	a = m.M
	if !(h3 <= ms) {
		P = aD
		Q = d
		B = bt
		R = e
		S = f
		T = 411
		U = s
		V = h3
		W = aC
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h4 {
		w = aD
		v = bt
		A = aC
		goto u
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h5
	if h5 != 0 {
		w = aD
		v = bt
		A = aC
		goto u
	}
	h6 = aD
	h7 = bt
	h8 = s
	h9 = aC
	goto a3
df:
	mw = m.Env.PyObject_SetAttr(m, c, ia, A)
	a = m.M
	ic = mw
	goto dg
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto a7
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	mx = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[172])))
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if ii == 0 {
		goto dr
	}
	mz = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, c, ih, w)
	a = m.M
	ij = mz
ds:
	ik = 0
	if ik <= ij {
		goto dt
	}
	il = 0
	P = w
	Q = d
	B = v
	R = e
	S = f
	T = dG
	U = ik
	V = il
	W = il
	goto c
dr:
	mA = m.Env.PyObject_SetAttr(m, c, ih, w)
	a = m.M
	ij = mA
	goto ds
dt:
	im = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < im {
		goto a8
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = in
	if in != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	mB = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[162])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mC)+76))
	if ip == 0 {
		goto du
	}
	mD = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, c, io, v)
	a = m.M
	iq = mD
dv:
	ir = 0
	if ir <= iq {
		goto dw
	}
	ak = d
	al = v
	am = e
	an = f
	ao = dG
	ap = ir
	aq = 0
	goto d
du:
	mE = m.Env.PyObject_SetAttr(m, c, io, v)
	a = m.M
	iq = mE
	goto dv
dw:
	is = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < is {
		goto a9
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = it
	if it != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	iu = m.G5
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < iv {
		a3 = d
		t = b
		a4 = iu
		a5 = e
		a6 = f
		goto ah
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv + 1
	a3 = d
	t = b
	a4 = iw
	a5 = e
	a6 = f
	goto ah
}
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hG, b, hH, bR, bS, cE, hI, hJ, P, bd, hK, hL, hM, be, cF int32
	var c, aB, hN, hO, n, hP, hQ, cG, p, bf, hR, hS, hT, cH, cI, cJ int32
	var hU, bT, hV, aC, cK, cL, hW, hX, hY, cM, w, hZ, h0, bU, bV, cN int32
	var cO, cP, cQ, X, aD, cR, cS, h1, h2, Y, cT, cU, cV, cW, cX, h3 int32
	var h4, h5, cY, cZ, c0, h6, bW, h7, aE, c1, c2, h8, h9, ia, c3, x int32
	var ib, ic, bX, bY, c4, c5, c6, c7, Z, aF, c8, c9, id, ie, aa, da int32
	var db, dc, dd, de, ig, ih, ii, df, dg, dh, ij, bZ, ik, aG, di, dj int32
	var il, im, in, dk, y, io, ip, b0, b1, dl, dm, dn, do, ab, aH, dp int32
	var dq, iq, ir, ac, dr, ds, dt, du, dv, is, it, iu, dw, dx, dy, dz int32
	var b2, iv, iw, aI, dA, dB, ix, iy, bg, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, iz, iA, dK, iB, iC, iD, q, iE, iF, iG, iH, dL, dM, b3, dN int32
	var dO, dP, dQ, dR, b4, dS, dT, b5, dU, dV, dW, dX, iI, aJ, dY, iJ int32
	var iK, dZ, iL, iM, iN, r, d0, d1, d2, iO, iP, iQ, iR, d3, d4, d5 int32
	var d6, d7, d8, b6, d9, ea, b7, eb, ec, ed, ee, iS, bh, C, bi, bj int32
	var bk, z, iT, iU, ad, ef, eg, eh, ei, iV, iW, iX, ej, ek, el, iY int32
	var b8, iZ, aK, em, en, i0, i1, i2, eo, i, ep, i3, b9, i4, aL, eq int32
	var er, i5, i6, i7, es, A, i8, et, i9, eu, ja, jb, o, ca, ae, ev int32
	var ew, ex, ey, jc, cb, jd, aM, ez, eA, je, jf, jg, eB, B, jh, ji int32
	var cc, cd, eC, eD, eE, eF, af, aN, eG, eH, jj, jk, aO, eI, eJ, eK int32
	var eL, eM, jl, jm, aP, eN, eO, eP, eQ, eR, eS, jn, jo, ce, cf, eT int32
	var eU, eV, eW, ag, aQ, eX, eY, ah, eZ, e0, e1, e2, e3, e4, cg, jp int32
	var jq, jr, e5, e6, e7, js, ch, jt, aR, e8, e9, ju, jv, jw, fa, Q int32
	var jx, jy, fb, fc, fd, fe, ff, fg, fh, jz, jA, D, jB, fi, jC, fj int32
	var jD, jE, ai, ci, fk, fl, jF, jG, j, fm, fn, fo, fp, fq, jH, jI int32
	var E, jJ, fr, jK, fs, jL, jM, k, ft, fu, fv, fw, jN, jO, F, jP int32
	var jQ, cj, ck, fx, fy, fz, fA, fB, aS, cl, fC, aT, fD, fE, jR, jS int32
	var aj, fF, fG, fH, fI, fJ, fK, fL, jT, jU, jV, fM, fN, fO, jW, jX int32
	var fP, jY, jZ, j0, R, fQ, j1, j2, j3, fR, fS, d, fT, j4, j5, j6 int32
	var j7, j8, ak, fU, j9, ka, kb, fV, fW, kc, kd, G, ke, fX, kf, fY int32
	var kg, kh, e, fZ, f0, f1, bl, cm, ki, kj, u, kk, kl, H, f2, km int32
	var f3, kn, f4, ko, kp, al, f5, f6, kq, kr, cn, co, f7, f8, f9, ga int32
	var aU, cp, gb, gc, aV, gd, ge, gf, gg, ks, kt, am, gh, gi, gj, gk int32
	var gl, gm, gn, ku, kv, kw, gp, gq, kx, ky, I, kz, gr, kA, gs, kB int32
	var kC, l, gt, gu, gv, gw, kD, kE, gx, kF, kG, kH, an, cq, kI, kJ int32
	var kK, s, gy, gz, gA, gB, gC, gD, kL, kM, J, kN, gE, kO, gF, kP int32
	var kQ, t, gG, gH, gI, kR, kS, v, gJ, cr, gK, gL, gM, kT, kU, kV int32
	var kW, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, kX, gZ, kY int32
	var kZ, k0, k1, g0, g1, g2, bm, bn, bo, bp, bq, cs, ct, br, ao, cu int32
	var cv, cw, aW, g3, g4, g5, g6, bs, bt, bu, bv, bw, cx, K, L, N int32
	var cy, cz, cA, cB, cC, g7, g8, g9, ha, hb, hc, hd, he, bx, by, ap int32
	var bz, bA, bB, bC, bD, bE, hf, hg, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, hh, hi, a5, a6, a7, S, a8, a9 int32
	var ba, aq, ar, as, at, au, av, aw, ax, hj, hk, bN, T, bO, U, bP int32
	var V, W, hl, hm, hn, ho, hp, hq, hr, hs, bb, ht, f, g, h, hu int32
	var ay, az, aA, hv, hw, hx, hy, hz, hA, hB, hC, O, bQ, hD, hE, hF int32
	var bc int32
	var k2 int64
	_, _ = hM, hT
	cD = 0
	hG = m.G0
	b = hG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	hH = m.G1
	k2 = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k2
	if l3 == cD {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 3424
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 100125
	hR = m.G15
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, bf+99579, b)
	a = m.M
c:
	hF = m.G1
	Fn8768(m, hF+3414, 384, hF+2674)
	a = m.M
	bc = 0
f:
	m.G0 = b + 80
	return bc
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bc = O
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hD {
		bc = O
		goto f
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hE
	if hE != 0 {
		bc = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bc = O
	goto f
n:
	hv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hv {
		goto M
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hw
	if hw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if p == 0 {
		goto o
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ay == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	if az == 0 {
		O = aA
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hB {
		O = aA
		goto d
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hC
	if hC != 0 {
		O = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	O = aA
	goto d
a:
	hu = m.G1
	Fn8768(m, hu+3414, h, hu+2674)
	a = m.M
	ay = f
	az = g
	aA = 0
	goto n
N:
	f = aB
	g = 0
	h = 389
	goto a
e:
	ht = 0
	f = ht
	g = ht
	h = bb
	goto a
g:
	if V == 0 {
		goto q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if U == 0 {
		goto r
	}
	hn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hn {
		goto r
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ho
	if ho != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	f = bN
	g = bP
	h = bO
	goto a
h:
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		bN = aq
		T = ar
		bO = at
		U = au
		bP = av
		V = aw
		W = ax
		goto g
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		bN = aq
		T = ar
		bO = at
		U = au
		bP = av
		V = aw
		W = ax
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bN = aq
	T = ar
	bO = at
	U = au
	bP = av
	V = aw
	W = ax
	goto g
i:
	if a6 == 0 {
		bN = a5
		T = S
		bO = a7
		U = S
		bP = a8
		V = a9
		W = ba
		goto g
	}
	aq = a5
	ar = S
	as = a6
	at = a7
	au = S
	av = a8
	aw = a9
	ax = ba
	goto h
u:
	hh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hh {
		a5 = aX
		a6 = aY
		a7 = aZ
		S = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto i
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hi
	if hi != 0 {
		a5 = aX
		a6 = aY
		a7 = aZ
		S = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	a5 = aX
	a6 = aY
	a7 = aZ
	S = a1
	a8 = a2
	a9 = a3
	ba = a4
	goto i
v:
	if bI == 0 {
		a5 = bF
		a6 = bG
		a7 = bH
		S = bJ
		a8 = bK
		a9 = bL
		ba = bM
		goto i
	}
	aX = bF
	aY = bG
	aZ = bH
	a0 = bI
	a1 = bJ
	a2 = bK
	a3 = bL
	a4 = bM
	goto u
j:
	hf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hf {
		goto O
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hg
	if hg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = bx
	bG = bz
	bH = bA
	bI = bB
	bJ = bD
	bK = by
	bL = bC
	bM = bE
	goto v
P:
	he = 0
	bx = g7
	by = g8
	ap = g9
	bz = ha
	bA = hb
	bB = hc
	bC = hd
	bD = he
	bE = he
	goto j
w:
	cC = 0
	g7 = cy
	g8 = cz
	g9 = cA
	ha = cC
	hb = cB
	hc = cC
	hd = cC
	goto P
b:
	cy = K
	cz = 0
	cA = L
	cB = N
	goto w
x:
	bb = 390
	goto e
y:
	bb = 391
	goto e
k:
	cx = 0
	aq = bs
	ar = cx
	as = bt
	at = bu
	au = cx
	av = bv
	aw = bw
	ax = cx
	goto h
Q:
	bs = g3
	bt = g4
	bu = g5
	bv = g6
	bw = 0
	goto k
z:
	aW = 0
	aX = aW
	aY = aW
	aZ = cu
	a0 = cv
	a1 = cw
	a2 = aW
	a3 = aW
	a4 = aW
	goto u
A:
	bb = 407
	goto e
R:
	K = 0
	L = i
	N = 407
	goto b
B:
	ao = 0
	bx = ao
	by = ao
	ap = i
	bz = ao
	bA = ca
	bB = ao
	bC = ao
	bD = o
	bE = ao
	goto j
S:
	bb = 408
	goto e
C:
	bs = cs
	bt = br
	bu = ct
	bv = 0
	bw = br
	goto k
l:
	bq = 0
	aX = bm
	aY = bq
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
	a3 = bq
	a4 = bq
	goto u
T:
	f = d
	g = 0
	h = 414
	goto a
U:
	f = d
	g = 0
	h = 417
	goto a
V:
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		goto W
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gY
	if gY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	kX = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[202])))
	if gW == 0 {
		goto bg
	}
	kY = m.Env.PyObject_SetItem(m, c, gZ, s)
	a = m.M
	if 0 <= kY {
		goto X
	}
	f = d
	g = s
	h = 419
	goto a
Y:
	gV = 0
	bF = gP
	bG = gQ
	bH = gR
	bI = gS
	bJ = gV
	bK = gT
	bL = gU
	bM = gV
	goto v
Z:
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto aa
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dO == 0 {
		goto bh
	}
	dR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[203])))
	dS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dS {
		aJ = b4
		goto ab
	}
	dV = dR + 912036
	dW = dS
	dX = b4
bi:
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	iI = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = iI
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iJ = m.G11
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[204])))
	if dY == iJ {
		goto bj
	}
	iL = m.G33
	if dY != iL {
		goto bk
	}
bj:
	iM = Fn8758(m, c, dZ)
	a = m.M
	r = iM
bl:
	d0 = 0
	d1 = 403
	if r != 0 {
		goto bm
	}
	d2 = 0
	bi = d2
	bj = d1
	bk = d2
ac:
	z = 0
	if aJ == z {
		bF = d0
		bG = bi
		bH = bj
		bI = bk
		bJ = z
		bK = z
		bL = z
		bM = z
		goto v
	}
	bx = d0
	by = z
	ap = aJ
	bz = bi
	bA = bj
	bB = bk
	bC = z
	bD = z
	bE = z
	goto j
bn:
	dN = m.G1
	Fn8768(m, dN+3414, 387, dN+2674)
	a = m.M
	O = 0
	goto d
bo:
	cJ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[198])))
	bT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[199])))
	hV = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bT, hV)
	a = m.M
	if aC == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cK {
		w = aC
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
	w = aC
ad:
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h0 = m.G23
	if hZ == h0 {
		goto bq
	}
	X = 0
	aD = w
	cR = b + 68
	cS = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	Y = Fn8760(m, aD, cR, cS)
	a = m.M
	if X == 0 {
		goto D
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto D
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	cV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	if Y != 0 {
		goto bs
	}
	bb = 389
	goto e
bt:
	if P == 0 {
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
E:
	aB = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[196])))
	n = Fn8753(m, hO, aB, aB)
	a = m.M
	if n == aB {
		goto bn
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[197])))
	cG = 0
	p = Fn8753(m, hQ, cG, cG)
	a = m.M
	if p != 0 {
		goto bo
	}
	f = aB
	g = 0
	h = 388
	goto a
K:
	if l2 != 1 {
		goto bf
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	c = be
	goto E
L:
	hI = m.G1
	hJ = Fn8824(m, l3, l1+l2<<2, b+64, b+60, l2, bR, hI+3424)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if hJ < 0 {
		goto bt
	}
	if l2 != 0 {
		c = P
		goto E
	}
	if P != 0 {
		c = P
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 3424
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 100125
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bd+99579, b+32)
	a = m.M
	goto c
be:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cE + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	goto L
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bw
	}
	hW = m.G18
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, cL, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cM = Fn8770(m, bT)
	a = m.M
	if cM == 0 {
		goto N
	}
	w = cM
	goto ad
bq:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cN + 1
bx:
	cO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cO {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cO + 1
by:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto af
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	X = bV
	aD = bU
	cR = b + 64
	cS = 2
	goto br
bs:
	cX = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[201])))
	h5 = m.Env.PyObject_SetItem(m, c, h4, Y)
	a = m.M
	if !(cX <= h5) {
		K = cX
		L = Y
		N = 389
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto ag
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	c0 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[198])))
	bW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[199])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bW, h7)
	a = m.M
	if aE == 0 {
		goto bz
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
ah:
	ib = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ic = m.G23
	if ib == ic {
		goto bA
	}
	Z = 0
	aF = x
	c8 = b + 68
	c9 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	aa = Fn8760(m, aF, c8, c9)
	a = m.M
	if Z == 0 {
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < da {
		goto F
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = db
	if db != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ai:
	if aa == 0 {
		goto x
	}
	de = 0
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[206])))
	ii = m.Env.PyObject_SetItem(m, c, ih, aa)
	a = m.M
	if de <= ii {
		goto bC
	}
	K = de
	L = aa
	N = 390
	goto b
bz:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bD
	}
	h8 = m.G18
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c2, h9)
	a = m.M
	if ia == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn8770(m, bW)
	a = m.M
	if c3 == 0 {
		goto x
	}
	x = c3
	goto ah
bA:
	bX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c4 + 1
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c5 + 1
bF:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	Z = bY
	aF = bX
	c8 = b + 64
	c9 = 2
	goto bB
bC:
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	dh = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[198])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[199])))
	ik = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ij, bZ, ik)
	a = m.M
	if aG == 0 {
		goto bG
	}
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		y = aG
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = di + 1
	y = aG
al:
	io = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ip = m.G23
	if io == ip {
		goto bH
	}
	ab = 0
	aH = y
	dp = b + 68
	dq = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ir
	ac = Fn8760(m, aH, dp, dq)
	a = m.M
	if ab == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	if ac == 0 {
		goto y
	}
	dv = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[208])))
	iu = m.Env.PyObject_SetItem(m, c, it, ac)
	a = m.M
	if dv <= iu {
		goto bJ
	}
	K = dv
	L = ac
	N = 391
	goto b
bG:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bK
	}
	il = m.G18
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dj, im)
	a = m.M
	if in == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dk = Fn8770(m, bZ)
	a = m.M
	if dk == 0 {
		goto y
	}
	y = dk
	goto al
bH:
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dl {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dl + 1
bL:
	dm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dm {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dm + 1
bM:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	ab = b1
	aH = b0
	dp = b + 64
	dq = 2
	goto bI
bJ:
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto ao
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
bN:
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dz + 1
bO:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aI = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483647), b2)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto ap
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if aI == 0 {
		g3 = b2
		g4 = c
		g5 = 394
		g6 = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bg = m.Env.PyObject_VectorcallMethod(m, iy, b+64, int32(-2147483646), int32(0))
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	dE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dE {
		goto ar
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dF
	if dF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	dG = 0
	if bg == 0 {
		f = dG
		g = 0
		h = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dH {
		goto as
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dI
	if dI != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iz = m.G11
	iA = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[211])))
	if dJ == iz {
		goto bP
	}
	iB = m.G33
	if dJ != iB {
		goto bQ
	}
bP:
	iC = Fn8758(m, c, dK)
	a = m.M
	q = iC
bR:
	if q != 0 {
		goto bS
	}
	f = dG
	g = 0
	h = 402
	goto a
bQ:
	iD = m.Env.PyObject_GetItem(m, c, dK)
	a = m.M
	q = iD
	goto bR
bS:
	iE = m.G9
	if q == iE {
		goto at
	}
	iF = m.G10
	if q == iF {
		goto at
	}
	iG = m.G5
	if q != iG {
		goto bT
	}
at:
	iH = m.G9
	dO = base.B2i32(q == iH)
	goto Z
bT:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dL <= dM {
		dO = dM
		goto Z
	}
	b3 = 0
	gP = dL
	gQ = b3
	gR = 402
	gS = q
	gT = b3
	gU = b3
	goto Y
bh:
	dT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[212])))
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		aJ = b5
		goto ab
	}
	dV = dT + 910740
	dW = dU
	dX = b5
	goto bi
bk:
	iN = m.Env.PyObject_GetItem(m, c, dZ)
	a = m.M
	r = iN
	goto bl
bU:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aJ
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[212])))
	ad = m.Env.PyUnicode_Join(m, iU, C)
	a = m.M
	if ad != 0 {
		goto bV
	}
	ef = 0
	g3 = ef
	g4 = C
	g5 = 400
	g6 = ef
	goto Q
bm:
	iO = m.G9
	if r == iO {
		goto au
	}
	iP = m.G10
	if r == iP {
		goto au
	}
	iQ = m.G5
	if r != iQ {
		goto bW
	}
au:
	iR = m.G9
	d5 = base.B2i32(r == iR)
bX:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	if d5 == 0 {
		goto bY
	}
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[213])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= d9 {
		bh = b6
		goto aw
	}
	ec = d9
	ed = d8 + 911244
	ee = b6
bZ:
	*(*int32)(unsafe.Add(a, uint32(ee))) = ec + 1
	iS = *(*int32)(unsafe.Add(a, uint32(ed)))
	bh = iS
aw:
	C = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if C != 0 {
		goto bU
	}
	bi = 0
	bj = 402
	bk = bh
	goto ac
bW:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d3 <= d4 {
		d5 = d4
		goto bX
	}
	bi = r
	bj = d1
	bk = d3
	goto ac
bY:
	ea = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[212])))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eb {
		bh = b7
		goto aw
	}
	ec = eb
	ed = ea + 910740
	ee = b7
	goto bZ
bV:
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto ax
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	ei = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[214])))
	iX = m.Env.PyObject_SetItem(m, c, iW, ad)
	a = m.M
	if !(ei <= iX) {
		cu = 400
		cv = ad
		cw = ei
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	el = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[198])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[215])))
	iZ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iY, b8, iZ)
	a = m.M
	if aK == 0 {
		goto b0
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		i = aK
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = em + 1
	i = aK
az:
	ep = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[198])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[216])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b9, i4)
	a = m.M
	if aL == 0 {
		goto b1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		A = aL
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eq + 1
	A = aL
aA:
	i8 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[217])))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eu == 0 {
		goto b2
	}
	ja = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, A, et)
	a = m.M
	o = ja
b3:
	ca = 407
	if o != 0 {
		goto b4
	}
	ae = 0
	bx = ae
	by = ae
	ap = i
	bz = ae
	bA = ca
	bB = ae
	bC = ae
	bD = ae
	bE = A
	goto j
b0:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b5
	}
	i0 = m.G18
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, en, i1)
	a = m.M
	if i2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eo = Fn8770(m, b8)
	a = m.M
	if eo == 0 {
		goto A
	}
	i = eo
	goto az
b1:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto b6
	}
	i5 = m.G18
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, er, i6)
	a = m.M
	if i7 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	es = Fn8770(m, b9)
	a = m.M
	if es == 0 {
		goto R
	}
	A = es
	goto aA
b2:
	jb = m.Env.PyObject_GetAttr(m, A, et)
	a = m.M
	o = jb
	goto b3
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ex + 1
b7:
	ey = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[198])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[218])))
	jd = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cb, jd)
	a = m.M
	if aM == 0 {
		goto b8
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		B = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez + 1
	B = aM
aC:
	jh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ji = m.G23
	if jh == ji {
		goto b9
	}
	af = 0
	aN = B
	eG = b + 68
	eH = -2147483647
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	aO = Fn8760(m, aN, eG, eH)
	a = m.M
	if af == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	eK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	if aO == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	eM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aP = m.Env.PyObject_VectorcallMethod(m, jm, b+64, int32(-2147483645), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	eP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aF:
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	if aP != 0 {
		goto cb
	}
	K = 0
	L = i
	N = ca
	goto b
b8:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cc
	}
	je = m.G18
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eA, jf)
	a = m.M
	if jg == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eB = Fn8770(m, cb)
	a = m.M
	if eB == 0 {
		goto B
	}
	B = eB
	goto aC
b9:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eC {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eC + 1
cd:
	eD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eD + 1
ce:
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto aH
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	af = cd
	aN = cc
	eG = b + 64
	eH = 2
	goto ca
cb:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jo = m.G23
	if jn == jo {
		goto cf
	}
	ag = 0
	aQ = i
	eX = b + 68
	eY = -2147483647
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = Fn8760(m, aQ, eX, eY)
	a = m.M
	if ag == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	e1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e1 {
		goto aI
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e2
	if e2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aI:
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e3 {
		goto aJ
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e4
	if e4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if ah == 0 {
		goto A
	}
	cg = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[222])))
	jr = m.Env.PyObject_SetItem(m, c, jq, ah)
	a = m.M
	if cg <= jr {
		goto ch
	}
	cu = 407
	cv = ah
	cw = cg
	goto z
cf:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eT + 1
ci:
	eU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eU + 1
cj:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto aK
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	ag = cf
	aQ = ce
	eX = b + 64
	eY = 2
	goto cg
ch:
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e5 {
		goto aL
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e6
	if e6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aL:
	e7 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[198])))
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[223])))
	jt = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, js, ch, jt)
	a = m.M
	if aR == 0 {
		goto ck
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		Q = aR
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = e8 + 1
	Q = aR
aM:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[224])))
	fb = m.Env.PyObject_HasAttrWithError(m, Q, jy)
	a = m.M
	if fb != -1 {
		goto cl
	}
	cu = 408
	cv = Q
	cw = cg
	goto z
ck:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cm
	}
	ju = m.G18
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e9, jv)
	a = m.M
	if jw == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fa = Fn8770(m, ch)
	a = m.M
	if fa == 0 {
		goto S
	}
	Q = fa
	goto aM
cl:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto aN
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	fe = 0
	if fb == fe {
		d = fe
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ff + 1
cn:
	fg = 409
	fh = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[223])))
	D = Fn8756(m, jA)
	a = m.M
	if D != 0 {
		goto co
	}
	cy = fh
	cz = 0
	cA = n
	cB = fg
	goto w
m:
	fT = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[225])))
	j5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[226])))
	j6 = m.Env.PyObject_SetItem(m, c, j4, j5)
	a = m.M
	if 0 <= j6 {
		goto cp
	}
	f = d
	g = 0
	h = 412
	goto a
co:
	jB = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[224])))
	jC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fj == 0 {
		goto cq
	}
	jD = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, D, fi)
	a = m.M
	ai = jD
cr:
	if ai != 0 {
		goto cs
	}
	ci = 0
	g7 = fh
	g8 = ci
	g9 = n
	ha = ci
	hb = fg
	hc = ci
	hd = D
	goto P
cq:
	jE = m.Env.PyObject_GetAttr(m, D, fi)
	a = m.M
	ai = jE
	goto cr
cs:
	fk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fk {
		goto aO
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fl
	if fl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	j = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483646), int32(0))
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aP
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fo {
		goto aQ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fp
	if fp != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	fq = 0
	if j == 0 {
		f = 0
		g = fq
		h = 409
		goto a
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[216])))
	E = Fn8756(m, jI)
	a = m.M
	if E == 0 {
		f = j
		g = fq
		h = 410
		goto a
	}
	jJ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[217])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if fs == 0 {
		goto ct
	}
	jL = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, E, fr)
	a = m.M
	k = jL
cu:
	if k != 0 {
		goto cv
	}
	K = j
	L = E
	N = 410
	goto b
ct:
	jM = m.Env.PyObject_GetAttr(m, E, fr)
	a = m.M
	k = jM
	goto cu
cv:
	ft = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ft {
		goto aR
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fu
	if fu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
cw:
	fw = 410
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[215])))
	F = Fn8756(m, jO)
	a = m.M
	if F == 0 {
		cs = j
		ct = fw
		br = k
		goto C
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G23
	if jP == jQ {
		goto cx
	}
	fB = b + 68
	aS = F
	cl = 0
	fC = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cl
	aT = Fn8760(m, aS, fB, fC)
	a = m.M
	Fn8745(m, cl)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fD {
		goto aS
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fE
	if fE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	if aT == 0 {
		cs = j
		ct = fw
		br = k
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aj = m.Env.PyObject_VectorcallMethod(m, jS, b+64, int32(-2147483646), int32(0))
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		goto aT
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fG
	if fG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aT:
	fH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fH {
		goto aU
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fI
	if fI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aU:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		goto aV
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	if aj != 0 {
		goto cz
	}
	f = j
	g = 0
	h = 410
	goto a
cx:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fx {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fx + 1
cA:
	fy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fy {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fy + 1
cB:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto aW
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	fB = b + 64
	aS = cj
	cl = ck
	fC = 2
	goto cy
cz:
	fL = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[229])))
	jV = m.Env.PyObject_SetItem(m, c, jU, aj)
	a = m.M
	if !(fL <= jV) {
		bm = j
		bn = 410
		bo = aj
		bp = fL
		goto l
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fM {
		goto aX
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fN
	if fN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aX:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jW = m.G11
	jX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[229])))
	if fO == jW {
		goto cC
	}
	jY = m.G33
	if fO != jY {
		goto cD
	}
cC:
	jZ = Fn8758(m, c, fP)
	a = m.M
	R = jZ
cE:
	if R != 0 {
		goto cF
	}
	f = j
	g = 0
	h = 411
	goto a
cD:
	j0 = m.Env.PyObject_GetItem(m, c, fP)
	a = m.M
	R = j0
	goto cE
cF:
	fQ = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[230])))
	j3 = m.Env.PyObject_SetItem(m, c, j2, R)
	a = m.M
	if !(fQ <= j3) {
		bm = j
		bn = 411
		bo = R
		bp = fQ
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		d = j
		goto m
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS != 0 {
		d = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = j
	goto m
cp:
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[231])))
	ak = Fn8756(m, j8)
	a = m.M
	if ak == 0 {
		f = d
		g = 0
		h = 413
		goto a
	}
	fU = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[232])))
	kb = m.Env.PyObject_SetItem(m, c, ka, ak)
	a = m.M
	if !(fU <= kb) {
		bm = d
		bn = 413
		bo = ak
		bp = fU
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fV {
		goto aY
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fW
	if fW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aY:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[216])))
	G = Fn8756(m, kd)
	a = m.M
	if G == 0 {
		goto T
	}
	ke = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[217])))
	kf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fY == 0 {
		goto cG
	}
	kg = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, G, fX)
	a = m.M
	e = kg
cH:
	if e != 0 {
		goto cI
	}
	K = d
	L = G
	N = 414
	goto b
cG:
	kh = m.Env.PyObject_GetAttr(m, G, fX)
	a = m.M
	e = kh
	goto cH
cI:
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f1 + 1
cJ:
	bl = 414
	cm = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[215])))
	u = Fn8756(m, kj)
	a = m.M
	if u == 0 {
		bs = d
		bt = e
		bu = bl
		bv = cm
		bw = e
		goto k
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[223])))
	H = Fn8756(m, kl)
	a = m.M
	if H == 0 {
		f2 = 0
		aq = d
		ar = u
		as = e
		at = bl
		au = f2
		av = cm
		aw = e
		ax = f2
		goto h
	}
	km = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[233])))
	kn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f4 == 0 {
		goto cK
	}
	ko = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, H, f3)
	a = m.M
	al = ko
cL:
	if al != 0 {
		goto cM
	}
	aq = d
	ar = u
	as = e
	at = bl
	au = H
	av = cm
	aw = e
	ax = 0
	goto h
cK:
	kp = m.Env.PyObject_GetAttr(m, H, f3)
	a = m.M
	al = kp
	goto cL
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		goto a0
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	kq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kr = m.G23
	if kq == kr {
		goto cN
	}
	aU = u
	cp = 0
	gb = b + 68
	gc = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	aV = Fn8760(m, aU, gb, gc)
	a = m.M
	Fn8745(m, cp)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto a1
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ge
	if ge != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	gf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gf {
		goto a2
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg
	if gg != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a2:
	if aV == 0 {
		cs = d
		ct = bl
		br = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	am = m.Env.PyObject_VectorcallMethod(m, kt, b+64, int32(-2147483646), int32(0))
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a3:
	gj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gj {
		goto a4
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gk
	if gk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	gl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gl {
		goto a5
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gm
	if gm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a5:
	if am == 0 {
		goto T
	}
	gn = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[235])))
	kw = m.Env.PyObject_SetItem(m, c, kv, am)
	a = m.M
	if gn <= kw {
		goto cP
	}
	bm = d
	bn = 414
	bo = am
	bp = gn
	goto l
cN:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	co = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = f7 + 1
cQ:
	f8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f8 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f8 + 1
cR:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f9 {
		goto a6
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ga
	if ga != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a6:
	aU = cn
	cp = co
	gb = b + 64
	gc = 2
	goto cO
cP:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gp {
		goto a7
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gq
	if gq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a7:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[216])))
	I = Fn8756(m, ky)
	a = m.M
	if I == 0 {
		goto U
	}
	kz = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[217])))
	kA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if gs == 0 {
		goto cS
	}
	kB = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, I, gr)
	a = m.M
	l = kB
cT:
	if l != 0 {
		goto cU
	}
	K = d
	L = I
	N = 417
	goto b
cS:
	kC = m.Env.PyObject_GetAttr(m, I, gr)
	a = m.M
	l = kC
	goto cT
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gt {
		goto a8
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gu
	if gu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a8:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gv + 1
cV:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G11
	kE = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[236])))
	if gw == kD {
		goto cW
	}
	kF = m.G33
	if gw != kF {
		goto cX
	}
cW:
	kG = Fn8758(m, c, gx)
	a = m.M
	an = kG
cY:
	if an != 0 {
		goto cZ
	}
	bs = d
	bt = l
	bu = 417
	bv = 0
	bw = l
	goto k
cX:
	kH = m.Env.PyObject_GetItem(m, c, gx)
	a = m.M
	an = kH
	goto cY
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	cq = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	s = m.Env.PyObject_VectorcallMethod(m, kK, b+64, int32(-2147483644), int32(0))
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto a9
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a9:
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gA {
		goto ba
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gB
	if gB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ba:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bb:
	if s == 0 {
		goto U
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[216])))
	J = Fn8756(m, kM)
	a = m.M
	if J == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kN = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[217])))
	kO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gF == 0 {
		goto c0
	}
	kP = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, J, gE)
	a = m.M
	t = kP
c1:
	if t != 0 {
		goto c2
	}
	cy = d
	cz = s
	cA = J
	cB = 418
	goto w
c0:
	kQ = m.Env.PyObject_GetAttr(m, J, gE)
	a = m.M
	t = kQ
	goto c1
c2:
	gG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gI + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	v = m.Env.PyObject_VectorcallMethod(m, kS, b+64, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gJ {
		goto J
	}
	cr = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		gL = cr
		goto c4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gK {
		goto J
	}
	gL = gK
c4:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gM
	if gM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	if v == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kT = m.G9
	if v == kT {
		goto bd
	}
	kU = m.G10
	if v == kU {
		goto bd
	}
	kV = m.G5
	if v != kV {
		goto c5
	}
bd:
	kW = m.G9
	gW = base.B2i32(v == kW)
	goto V
c5:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gN <= gO {
		gW = gO
		goto V
	}
	gP = d
	gQ = 0
	gR = 418
	gS = v
	gT = s
	gU = gN
	goto Y
X:
	g0 = m.G5
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < g1 {
		ay = d
		az = s
		aA = g0
		goto n
	}
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g2))) = g1 + 1
	ay = d
	az = s
	aA = g2
	goto n
bg:
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[212])))
	k1 = m.Env.PyObject_SetItem(m, c, gZ, k0)
	a = m.M
	if 0 <= k1 {
		goto X
	}
	f = d
	g = s
	h = 421
	goto a
}
