//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p41"
	"unsafe"
)

func Fn425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn415(m, a+55, l0, l1, l2)
	return b
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 15291
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 18628
	iq = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto bp
	}
	c8 = av + 4318
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	if l2 < 4 {
		goto br
	}
	c9 = 5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	ir = m.G13
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, av+88888, b)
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
	Fn762(m, ie+15272, 559, ie+2085)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 15291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 18628
	kk = m.G13
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, by+88888, b+32)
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
	Fn762(m, hJ+15272, cT, hJ+2085)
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
	ij = Fn860(m, l3, l1+l2<<2, b+64, b+96, l2, bG, ii+15291)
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
	c8 = av + 5029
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
	iA = m.G15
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
	bY = Fn774(m, bW)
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
	iJ = m.G15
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
	b1 = Fn774(m, b0)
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
		iW = Fn779(m, s, F)
		a = m.M
		v = iW
		goto aD
	}
cb:
	iX = Fn780(m, s, F)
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
	jd = m.G18
	ef = base.B2i32(c == jd)
	d = 0
	i = ed
d:
	if b5 != 0 {
		goto ce
	}
	je = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jf = m.G20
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
	ja = m.G20
	if d5 == ja {
		goto cv
	}
	jb = m.G21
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
	jn = m.G12
	jo = m.G11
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
	jy = Fn768(m, aD, eK, eL)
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
	jS = Fn772(m, ab, c)
	a = m.M
	cy = jS
a3:
	if cy == 0 {
		goto k
	}
Y:
	fY = m.G1
	Fn762(m, fY+15272, 591, fY+2085)
	a = m.M
	Fn763(m, aG, b+124, b+116, b+120)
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
	jZ = Fn897(m)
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
	jh = m.G37
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = Fn795(m, ek, ji)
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
	jt = m.G15
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eD, ju)
	a = m.M
	if jv == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eE = Fn774(m, ch)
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
	jB = m.G15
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
	ck = Fn774(m, cj)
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
	jJ = m.G15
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
	cp = Fn774(m, co)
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
	aJ = Fn768(m, aI, fm, fl)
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
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_GivenExceptionMatches(m, gE, j6)
	a = m.M
	if j7 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	cN = Fn774(m, cM)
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
	kc = Fn772(m, ah, c)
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
func Fn2482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i0, b, q, cd, dB, i1, i2, i3, i4, dC, i5, i6, i7, i8, i9, dD int32
	var ja, jb, J, dE, dF, jc, ce, jd, a6, dG, dH, je, jf, jg, dI, F int32
	var jh, ji, cf, cg, dJ, dK, dL, dM, a7, dN, dO, ax, dP, t, dQ, dR int32
	var dS, dT, dU, jj, jk, dV, dW, bB, dX, jl, dY, ch, dZ, d0, a8, jm int32
	var jn, jo, jp, ci, d1, d2, d3, jq, jr, js, bC, d4, cj, d5, ck, d6 int32
	var d7, a9, ba, d8, d9, v, ea, eb, jt, cl, W, bb, ec, ju, jv, ay int32
	var ed, ee, ef, eg, eh, c, f, ei, ej, jw, jx, ek, d, el, em, bD int32
	var en, eo, jy, jz, u, r, ep, eq, cm, jA, jB, jC, jD, B, jE, bE int32
	var jF, er, cn, jG, jH, jI, jJ, es, K, et, jK, jL, eu, jM, jN, bc int32
	var ev, ew, jO, jP, co, cp, ex, ey, ez, eA, eB, bd, eC, cq, be, eD int32
	var eE, eF, eG, jQ, bF, bf, eH, eI, jR, eJ, jS, jT, cr, eK, jU, jV int32
	var jW, jX, eL, jY, jZ, j0, j1, j2, eM, j3, j4, e, cs, eN, ct, j5 int32
	var eO, j6, j7, eP, eQ, eR, eS, eT, eU, eV, g, j8, G, eW, j9, ka int32
	var kb, kc, eX, kd, ke, az, cu, eY, eZ, e0, kf, kg, kh, ki, kj, kk int32
	var kl, km, e1, kn, cv, ko, bg, e2, e3, kp, kq, kr, e4, e5, e6, ks int32
	var w, kt, bG, ku, e7, kv, e8, kw, kx, X, ky, kz, cw, cx, e9, fa int32
	var fb, fc, Y, aA, fd, fe, kA, Z, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, cy, fp, fq, fr, bH, fs, ft, aB, kB, cz, bI, fu, fv, fw int32
	var fx, kC, kD, kE, kF, kG, fy, kH, kI, kJ, kK, x, kL, L, fz, fA int32
	var fB, kM, kN, kO, kP, cA, kQ, fC, kR, kS, kT, kU, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, bh, k3, N, fD, k4, k5, fE, k6, k7, bi, fF, fG int32
	var fH, k8, k9, cB, cC, fI, fJ, fK, fL, cD, fM, fN, bj, bk, fO, fP int32
	var fQ, fR, la, bJ, bl, fS, fT, lb, fU, lc, fV, ld, fW, le, fX, bK int32
	var fY, fZ, f0, f1, lf, lg, lh, li, lj, f2, lk, ll, lm, ln, C, O int32
	var f3, lo, lp, lq, lr, cE, ls, f4, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, bm, lF, f5, f6, P, f7, lG, lH, f8, lI, lJ, bn int32
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, lK, lL, cF, cG, gj, gk int32
	var gl, gm, cH, gn, gp, bo, bp, gq, gr, gs, gt, lM, bL, bq, gu, gv int32
	var lN, gw, lO, gx, lP, cI, lQ, br, gy, gz, lR, lS, lT, lU, lV, gA int32
	var H, lW, lX, cJ, cK, gB, gC, gD, gE, aC, aa, gF, gG, lY, ab, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bM, gS, gT, cL, cM, cN int32
	var cO, cP, cQ, cR, bs, cS, cT, cU, cV, cW, cX, cY, cZ, gU, gV, c0 int32
	var gW, lZ, l2, l3, l4, gX, l5, l6, l7, gY, l8, l9, gZ, ma, y, bN int32
	var c1, mb, mc, s, g0, c2, g1, g2, g3, g4, md, me, g5, mf, mg, g6 int32
	var mh, mi, g7, g8, g9, mj, mk, ha, hb, hc, c3, hd, he, ml, mm, Q int32
	var mn, mo, c4, c5, hf, hg, hh, hi, hj, bt, c6, hk, mp, hl, hm, hn int32
	var mq, mr, ho, hp, ms, mt, R, mu, mv, c7, c8, hq, hr, hs, ht, hu int32
	var bu, c9, hv, mw, hw, hx, hy, bO, hz, mx, my, mz, mA, hA, mB, hB int32
	var mC, mD, z, hC, hD, hE, mE, mF, bP, hF, da, hG, hH, hI, hJ, hK int32
	var bQ, hL, mG, mH, mI, mJ, hM, mK, hN, mL, mM, I, hO, mN, mO, hP int32
	var mP, mQ, mR, A, hQ, hR, mS, mT, mU, mV, hS, hT, hU, hV, mW, mX int32
	var D, mY, hW, db, bR, mZ, m0, m1, hX, S, hY, m2, m3, m4, hZ, bv int32
	var h0, h1, m5, m6, dc, dd, h2, h3, h4, h5, h6, bw, de, h7, bx, h8 int32
	var h9, ia, ib, bS, ic, id, ie, E, df, ig, m7, by, bT, ih, ii, ij int32
	var ik, il, im, in, io, m8, T, U, V, ip, iq, bU, ir, is, it, m9 int32
	var iu, iv, na, nb, nc, ac, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, iw, ix, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, iy, iz, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, iA, iB, b5, b6, b7, b8, b9, ca, cb, cc int32
	var iC, dr, ds, a5, dt, bz, du, dv, dw, dx, dy, dz, dA, iD, iE, iF int32
	var ao, h, i, j, k, l, n, o, p, iG, ap, aq, ar, as, at, au int32
	var av, aw, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, bA int32
	var nd, ne, iY, iZ int64
	var nf float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i3, i7, jp, js, jW, j0, kb, kE, kP, lh, lq, l3, l7, mz, mI, nc
	i0 = m.G0
	b = i0 - 288
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if cd != 0 {
		goto a4
	}
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dB + 12617
	i1 = m.G19
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, dB+48262, b)
	a = m.M
O:
	iX = m.G1
	Fn2215(m, iX+57533, 2039, iX+741)
	a = m.M
	bA = 0
j:
	m.G0 = b + 288
	return bA
a4:
	i4 = m.G5
	if cd == i4 {
		dC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dC + 8899
		i5 = m.G4
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
		i7 = m.Env.PyErr_Format(m, i6, dC+89139, b+16)
		a = m.M
		goto O
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[18])))
	dD = m.Env.PyDict_GetItemWithError(m, cd, i9)
	a = m.M
	if dD != 0 {
		J = dD
		goto a5
	}
	ja = m.G5
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto O
	}
	J = ja
a5:
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dE + 1
a6:
	dF = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[20])))
	jd = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jc, ce, jd)
	a = m.M
	if a6 == 0 {
		goto a7
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dG {
		F = a6
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG + 1
	F = a6
P:
	jh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ji = m.G28
	if jh == ji {
		goto a8
	}
	a7 = F
	dN = b + 260
	dO = -2147483647
	ax = 0
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ax
	dP = 0
	t = Fn2205(m, a7, dN, dO, dP)
	a = m.M
	if ax == dP {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	dS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Q:
	if t == 0 {
		goto p
	}
	dU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jj = m.G21
	if dU == jj {
		goto ba
	}
	jk = m.G20
	if dU != jk {
		goto bb
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dV != 2 {
		a8 = dV
		goto R
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dX {
		dY = dW
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dX + 1
	jl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dY = jl
bc:
	ch = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dZ <= 1073741823 {
		ck = ch
		d6 = dZ
		d7 = bB
		goto S
	}
	a9 = ch
	ba = bB
T:
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		c = a9
		f = ba
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 == 0 {
		ef = a9
		eg = t
		eh = ba
		goto U
	}
	c = a9
	f = ba
k:
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bd:
	ej = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	ek = 0
	d = m.Env.PyObject_VectorcallMethod(m, jx, b+256, int32(-2147483646), ek)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto V
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if d != 0 {
		goto be
	}
	bD = 0
	h = c
	i = 2043
	j = bD
	k = bD
	l = bD
	n = ek
	o = f
	p = bD
a:
	iG = m.G1
	Fn2215(m, iG+57533, i, iG+741)
	a = m.M
	ap = h
	aq = 0
	ar = j
	as = k
	at = l
	au = n
	av = o
	aw = p
q:
	iH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iH {
		goto W
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iI
	if iI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if av == 0 {
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iJ {
		goto r
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iK
	if iK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if ap == 0 {
		goto s
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		goto s
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iN {
		goto t
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iO
	if iO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if ar == 0 {
		goto v
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iR {
		goto v
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iS
	if iS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
v:
	if aw == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if au == 0 {
		bA = aq
		goto j
	}
	iV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iV {
		bA = aq
		goto j
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iW
	if iW != 0 {
		bA = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bA = aq
	goto j
p:
	ao = 0
	h = ao
	i = 2040
	j = ao
	k = ao
	l = ao
	n = ao
	o = ao
	p = ao
	goto a
a7:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bf
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dH, jf)
	a = m.M
	if jg == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dI = Fn2218(m, ce)
	a = m.M
	if dI == 0 {
		goto p
	}
	F = dI
	goto P
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dJ + 1
bg:
	dK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dK + 1
bh:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto X
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	a7 = cf
	dN = b + 256
	dO = 2
	ax = cg
	goto a9
x:
	iD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iD {
		goto Y
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iE
	if iE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Y:
	iF = m.G1
	Fn2215(m, iF+57533, dz, iF+741)
	a = m.M
	ap = dt
	aq = 0
	ar = du
	as = dv
	at = dw
	au = dx
	av = dy
	aw = dA
	goto q
y:
	a5 = 0
	dt = a5
	bz = t
	du = a5
	dv = a5
	dw = a5
	dx = a5
	dy = dr
	dz = ds
	dA = a5
	goto x
l:
	iC = m.G1
	Fn2215(m, iC+57533, b6, iC+741)
	a = m.M
	ap = b5
	aq = 0
	ar = b7
	as = b8
	at = b9
	au = ca
	av = cb
	aw = cc
	goto q
m:
	iA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iA {
		b5 = aW
		b6 = aX
		b7 = aY
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a2
		cc = a4
		goto l
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iB
	if iB != 0 {
		b5 = aW
		b6 = aX
		b7 = aY
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a2
		cc = a4
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	b5 = aW
	b6 = aX
	b7 = aY
	b8 = aZ
	b9 = a0
	ca = a1
	cb = a2
	cc = a4
	goto l
d:
	if aU == 0 {
		b5 = aN
		b6 = aO
		b7 = aP
		b8 = aQ
		b9 = aR
		ca = aS
		cb = aT
		cc = aV
		goto l
	}
	aW = aN
	aX = aO
	aY = aP
	aZ = aQ
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	goto m
Z:
	iy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iy {
		aN = bV
		aO = bW
		aP = bX
		aQ = bY
		aR = bZ
		aS = b0
		aT = b1
		aU = b3
		aV = b4
		goto d
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iz
	if iz != 0 {
		aN = bV
		aO = bW
		aP = bX
		aQ = bY
		aR = bZ
		aS = b0
		aT = b1
		aU = b3
		aV = b4
		goto d
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aN = bV
	aO = bW
	aP = bX
	aQ = bY
	aR = bZ
	aS = b0
	aT = b1
	aU = b3
	aV = b4
	goto d
e:
	if aK == 0 {
		aN = aD
		aO = aE
		aP = aF
		aQ = aG
		aR = aH
		aS = aI
		aT = aJ
		aU = aL
		aV = aM
		goto d
	}
	bV = aD
	bW = aE
	bX = aF
	bY = aG
	bZ = aH
	b0 = aI
	b1 = aJ
	b2 = aK
	b3 = aL
	b4 = aM
	goto Z
f:
	iw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iw {
		aD = ad
		aE = ae
		aF = ag
		aG = ah
		aH = ai
		aI = aj
		aJ = ak
		aK = al
		aL = am
		aM = an
		goto e
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ix
	if ix != 0 {
		aD = ad
		aE = ae
		aF = ag
		aG = ah
		aH = ai
		aI = aj
		aJ = ak
		aK = al
		aL = am
		aM = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aD = ad
	aE = ae
	aF = ag
	aG = ah
	aH = ai
	aI = aj
	aJ = ak
	aK = al
	aL = am
	aM = an
	goto e
aa:
	dq = 0
	if di == dq {
		aD = dg
		aE = dh
		aF = dj
		aG = dk
		aH = dl
		aI = dq
		aJ = dm
		aK = dn
		aL = do
		aM = dp
		goto e
	}
	ad = dg
	ae = dh
	af = di
	ag = dj
	ah = dk
	ai = dl
	aj = dq
	ak = dm
	al = dn
	am = do
	an = dp
	goto f
ab:
	is = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	m9 = Fn2337(m)
	a = m.M
	if m9 != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ir
	iu = m.G1
	if W != 0 {
		goto bj
	}
	iv = 18628
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iu + iv
	na = m.G38
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, iu+37992, b+240)
	a = m.M
bi:
	ac = 0
	dg = ac
	dh = 2040
	di = W
	dj = ac
	dk = ac
	dl = ac
	dm = ac
	dn = ac
	do = 0
	dp = ac
	goto aa
ad:
	bU = 0
	ad = c
	ae = er
	af = B
	ag = cn
	ah = iq
	ai = r
	aj = bU
	ak = f
	al = bU
	am = bU
	an = bU
	goto f
c:
	ip = 0
	h = c
	i = T
	j = ip
	k = U
	l = r
	n = V
	o = f
	p = ip
	goto a
ae:
	m8 = m.G5
	h = c
	i = in
	j = e
	k = d
	l = m8
	n = io
	o = f
	p = g
	goto a
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if c0 != 0 {
		goto bl
	}
	gW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW + 12617
	lZ = m.G19
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = m.Env.PyErr_Format(m, l2, gW+48262, b+112)
	a = m.M
	h = c
	i = 2069
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
z:
	gU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gU {
		goto af
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gV
	if gV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	dg = cQ
	dh = cR
	di = cV
	dj = cS
	dk = cT
	dl = cU
	dm = cW
	dn = cX
	do = cY
	dp = cZ
	goto aa
U:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	c = ef
	f = eh
	goto k
bm:
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	jt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(jt)+112))
	W = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if W != 0 {
		goto bn
	}
	ir = 0
	goto ab
ah:
	dr = 0
	ds = 2040
	goto y
bb:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto bm
	}
	goto ah
S:
	*(*int32)(unsafe.Add(a, uint32(ck))) = d6 + 1
	a9 = ck
	ba = d7
	goto T
bo:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d4 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d4 + 1
bp:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= d5 {
		a9 = cj
		ba = bC
		goto T
	}
	ck = cj
	d6 = d5
	d7 = bC
	goto S
R:
	if a8 < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	jm = m.G1
	jn = m.G38
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+88972, b+208)
	a = m.M
	goto ah
ba:
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if d0 == 2 {
		goto bo
	}
	a8 = d0
	goto R
bq:
	ci = 0
	d1 = 2040
	if a8 < ci {
		dr = ci
		ds = d1
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a8
	d2 = m.G1
	if a8 == 1 {
		goto br
	}
	d3 = 18628
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d2 + d3
	jq = m.G38
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, d2+37992, b+224)
	a = m.M
	dr = ci
	ds = d1
	goto y
br:
	d3 = 89434
	goto bs
bn:
	bb = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bb == 0 {
		ir = 1
		goto ab
	}
	ec = 0
	ju = m.T0[cl].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	jv = Fn2335(m, ju, 2)
	a = m.M
	if !(ec <= jv) {
		ay = 0
		cQ = ay
		cR = 2040
		bs = bb
		cS = ay
		cT = ay
		cU = ay
		cV = W
		cW = ay
		cX = v
		cY = ec
		cZ = ay
		goto z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		c = bb
		f = W
		goto k
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		c = bb
		f = W
		goto k
	}
	ef = bb
	eg = v
	eh = W
	goto U
be:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bt:
	eo = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	u = 0
	r = m.Env.PyObject_VectorcallMethod(m, jz, b+256, int32(-2147483646), u)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ai
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if r == 0 {
		cm = 0
		h = c
		i = 2044
		j = cm
		k = d
		l = cm
		n = u
		o = f
		p = cm
		goto a
	}
	jA = m.G5
	if d != jA {
		goto bu
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[24])))
	jD = m.G5
	B = Fn2197(m, jC)
	a = m.M
	if B != 0 {
		goto bv
	}
	T = 2047
	U = jD
	V = u
	goto c
aj:
	cP = 0
	if cM == cP {
		aD = c
		aE = cL
		aF = e
		aG = d
		aH = r
		aI = cP
		aJ = f
		aK = cN
		aL = cO
		aM = g
		goto e
	}
	cQ = c
	cR = cL
	bs = cM
	cS = e
	cT = d
	cU = r
	cV = cP
	cW = f
	cX = cN
	cY = cO
	cZ = g
	goto z
bw:
	gx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[19])))
	cI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[25])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cI, lQ)
	a = m.M
	if br == 0 {
		goto bx
	}
	gy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gy {
		H = br
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gy + 1
	H = br
ak:
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lX = m.G28
	if lW == lX {
		goto by
	}
	aC = H
	aa = 0
	gF = b + 260
	gG = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aa
	lY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[26])))
	if ab == 0 {
		gQ = aC
		gR = aa
		goto bA
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gH + 1
bB:
	gI = m.Env.PyObject_Vectorcall(m, aC, gF, gG, ab)
	a = m.M
	if aa == 0 {
		goto A
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gJ {
		goto A
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gK
	if gK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	gL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gL {
		goto al
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gM
	if gM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	gN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gN {
		goto am
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gO
	if gO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
am:
	if gI != 0 {
		goto bC
	}
	gP = 0
	gQ = gP
	gR = gP
bA:
	cL = 2059
	cM = gQ
	cN = gR
	cO = 0
	goto aj
bD:
	gh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gh {
		goto an
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gi
	if gi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	lK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lL = m.G28
	if lK == lL {
		goto bE
	}
	cH = 0
	gn = b + 284
	gp = -2147483647
	bo = C
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bp = Fn2205(m, bo, gn, gp, 0)
	a = m.M
	Fn2183(m, cH)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gq {
		goto ao
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gr
	if gr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gs {
		goto ap
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gt
	if gt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ap:
	lM = m.G5
	bL = 2058
	bq = 0
	if bp == bq {
		h = c
		i = bL
		j = e
		k = d
		l = lM
		n = bq
		o = f
		p = g
		goto a
	}
	gu = 0
	Fn2252(m, bp, gu, gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(bp)))
	lN = m.G5
	if 1073741823 < gv {
		h = c
		i = bL
		j = e
		k = d
		l = lN
		n = bq
		o = f
		p = g
		goto a
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gw
	lO = m.G5
	if gw != 0 {
		h = c
		i = bL
		j = e
		k = d
		l = lO
		n = bq
		o = f
		p = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	in = bL
	io = bq
	goto ae
aq:
	gg = 0
	ad = c
	ae = f9
	af = ga
	ag = gb
	ah = gc
	ai = gd
	aj = gg
	ak = f
	al = ge
	am = gg
	an = gf
	goto f
bu:
	cr = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if cr != 0 {
		goto bG
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eK + 12617
	jU = m.G19
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eK+48262, b+32)
	a = m.M
	T = 2050
	U = d
	V = u
	goto c
bv:
	jE = m.G1
	bE = m.Env.PyObject_Repr(m, J)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[27])))
	er = 2047
	cn = 0
	jG = m.G5
	if bE == cn {
		iq = jG
		goto ad
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jI = m.G10
	if jH == jI {
		K = bE
		goto bH
	}
	jJ = m.G5
	es = Fn2362(m, bE, jF)
	a = m.M
	if es == 0 {
		iq = jJ
		goto ad
	}
	K = es
bH:
	et = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jL
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
	eu = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jN = m.G5
	bc = Fn2363(m, b+256, 3, jM+47, eu<<25>>31+int32(uint32(eu)>>2)&7)
	a = m.M
	if bc == 0 {
		f9 = er
		ga = B
		gb = cn
		gc = jN
		gd = r
		ge = K
		gf = 0
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jP = m.G28
	if jO == jP {
		goto bI
	}
	eB = -2147483647
	bd = B
	eC = b + 284
	cq = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bc
	be = Fn2205(m, bd, eC, eB, 0)
	a = m.M
	Fn2183(m, cq)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eD {
		goto as
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE
	if eE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
as:
	eF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eF {
		goto at
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eG
	if eG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
at:
	jQ = m.G5
	bF = 2047
	bf = 0
	if be == bf {
		T = bF
		U = jQ
		V = bf
		goto c
	}
	eH = 0
	Fn2252(m, be, eH, eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	jR = m.G5
	if 1073741823 < eI {
		T = bF
		U = jR
		V = bf
		goto c
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	jS = m.G5
	if eJ != 0 {
		T = bF
		U = jS
		V = bf
		goto c
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	jT = m.G5
	T = bF
	U = jT
	V = bf
	goto c
bI:
	co = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ex {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ex + 1
bK:
	ey = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ey + 1
bL:
	ez = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ez {
		goto au
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eA
	if eA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	eB = 2
	bd = co
	eC = b + 280
	cq = cp
	goto bJ
bG:
	jX = m.G5
	if cr == jX {
		eL = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eL + 8899
		jY = m.G4
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
		j0 = m.Env.PyErr_Format(m, jZ, eL+89139, b+48)
		a = m.M
		T = 2050
		U = d
		V = u
		goto c
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[30])))
	eM = m.Env.PyDict_GetItemWithError(m, cr, j2)
	a = m.M
	if eM != 0 {
		e = eM
		goto av
	}
	j3 = m.G5
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 == 0 {
		e = j3
		goto av
	}
	T = 2050
	U = d
	V = u
	goto c
av:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		ct = cs
		goto bM
	}
	eN = cs + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	ct = eN
bM:
	j5 = m.G5
	if e == j5 {
		goto bN
	}
	if 1073741823 < ct {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ct + 1
bO:
	eO = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	eP = m.Env.PyObject_VectorcallMethod(m, j7, b+256, int32(-2147483646), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if eP != 0 {
		g = eP
		goto B
	}
	eS = 0
	h = c
	i = 2051
	j = e
	k = d
	l = r
	n = eS
	o = f
	p = eS
	goto a
B:
	j8 = m.G5
	if r != j8 {
		goto bP
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if G != 0 {
		goto bQ
	}
	eW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eW + 6077
	j9 = m.G19
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, eW+48262, b+64)
	a = m.M
	kc = m.G5
	h = c
	i = 2053
	j = e
	k = d
	l = kc
	n = u
	o = f
	p = g
	goto a
bN:
	eT = m.G5
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < eU {
		g = eT
		goto B
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = eU + 1
	g = eV
	goto B
bR:
	fV = m.Env.PyObject_Size(m, d)
	a = m.M
	ld = m.G5
	fW = 2056
	if fV != -1 {
		goto bS
	}
	h = c
	i = fW
	j = e
	k = d
	l = ld
	n = 0
	o = f
	p = g
	goto a
bT:
	cA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kQ = m.G10
	if cA != kQ {
		goto bU
	}
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		N = L
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fC + 1
	kR = *(*int32)(unsafe.Add(a, uint32(q)+52))
	bh = kR
C:
	k3 = m.G5
	if bh != 0 {
		N = bh
		goto ax
	}
	aW = c
	aX = 2055
	aY = e
	aZ = d
	a0 = k3
	a1 = 0
	a2 = f
	a3 = x
	a4 = g
	goto m
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fA
	kM = m.G1
	kN = m.G19
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, kM+48262, b+192)
	a = m.M
	aW = c
	aX = fz
	aY = e
	aZ = d
	a0 = r
	a1 = 0
	a2 = f
	a3 = fB
	a4 = g
	goto m
D:
	bI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cz
	if bI == 0 {
		goto E
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	fw = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if fw != 0 {
		goto bV
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx + 17754
	kC = m.G19
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, fx+48262, b+80)
	a = m.M
	kF = m.G5
	h = c
	i = 2054
	j = e
	k = d
	l = kF
	n = u
	o = f
	p = g
	goto a
h:
	kB = m.G5
	if aB != 0 {
		cz = aB
		goto D
	}
	h = c
	i = 2053
	j = e
	k = d
	l = kB
	n = u
	o = f
	p = g
	goto a
F:
	kt = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bG != 0 {
		goto bW
	}
	fz = 2061
	fA = kt + 40323
	fB = w
	goto ay
bX:
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eZ != 0 {
		goto bY
	}
	e6 = e5
bZ:
	ks = m.Env.PyLong_FromLong(m, e6+1)
	a = m.M
	aB = ks
	goto h
bP:
	e1 = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	cv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[33])))
	ko = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cv, ko)
	a = m.M
	if bg == 0 {
		goto b0
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e2 {
		w = bg
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e2 + 1
	w = bg
	goto F
bQ:
	eX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kd = m.G26
	ke = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[34])))
	if eX != kd {
		goto b1
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cu&1 == 0 {
		goto b2
	}
	eY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eY {
		cz = az
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eY + 1
	cz = az
	goto D
b1:
	kk = m.G27
	if eX != kk {
		goto b3
	}
	nf = *(*float64)(unsafe.Add(a, uint32(G)+8))
	kl = m.Env.PyFloat_FromDouble(m, base.F64_add(nf, float64(1)))
	a = m.M
	aB = kl
	goto h
b2:
	eZ = cu & 2
	e0 = int32(uint32(cu) >> 3)
	if e0 == 1 {
		goto bX
	}
	if e0 != 2 {
		goto b4
	}
	nd = int64(*(*uint32)(unsafe.Add(a, uint32(G)+16)))
	ne = int64(*(*uint32)(unsafe.Add(a, uint32(G)+12)))
	iY = nd<<30 | ne
	if eZ != 0 {
		goto b5
	}
	iZ = iY
b6:
	kf = m.Env.PyLong_FromLongLong(m, iZ+1)
	a = m.M
	aB = kf
	goto h
b4:
	kg = m.G26
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+48))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, G, az)
	a = m.M
	aB = kj
	goto h
b5:
	iZ = 0 - iY
	goto b6
b3:
	km = m.Env.PyNumber_InPlaceAdd(m, G, az)
	a = m.M
	aB = km
	goto h
b0:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto az
	}
	kp = m.G15
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, e3, kq)
	a = m.M
	if kr != 0 {
		goto b7
	}
	h = c
	i = 2061
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
az:
	e4 = Fn2218(m, cv)
	a = m.M
	if e4 != 0 {
		w = e4
		goto F
	}
	h = c
	i = 2061
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bY:
	e6 = 0 - e5
	goto bZ
bW:
	ku = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[35])))
	kv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if e8 == 0 {
		goto b8
	}
	kw = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, bG, e7)
	a = m.M
	X = kw
b9:
	if X != 0 {
		goto ca
	}
	aW = c
	aX = 2061
	aY = e
	aZ = d
	a0 = r
	a1 = 0
	a2 = f
	a3 = w
	a4 = g
	goto m
b8:
	kx = m.Env.PyObject_GetAttr(m, bG, e7)
	a = m.M
	X = kx
	goto b9
ca:
	ky = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kz = m.G28
	if ky == kz {
		goto cb
	}
	Y = 0
	aA = w
	fd = b + 256 | 4
	fe = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Y
	kA = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[36])))
	if Z == 0 {
		fp = Y
		fq = X
		fr = aA
		goto cd
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff + 1
ce:
	fg = m.Env.PyObject_Vectorcall(m, aA, fd, fe, Z)
	a = m.M
	if Y == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aB
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	fn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	if fg != 0 {
		goto cf
	}
	cy = 0
	fp = cy
	fq = cy
	fr = cy
cd:
	cL = 2061
	cM = fp
	cN = fq
	cO = fr
	goto aj
cb:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e9 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e9 + 1
cg:
	fa = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fa {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fa + 1
ch:
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto aD
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	Y = cx
	aA = cw
	fd = b + 256
	fe = 3
	goto cc
cf:
	bH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = fg
	if bH == 0 {
		goto H
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fs {
		goto H
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ft
	if ft != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 1
	goto g
bV:
	kG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fy = Fn2384(m, kG, fw)
	a = m.M
	kH = m.G5
	if !(0 <= fy) {
		h = c
		i = 2054
		j = e
		k = d
		l = kH
		n = 0
		o = f
		p = g
		goto a
	}
	if fy == 0 {
		goto bR
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[24])))
	kK = m.G5
	x = Fn2197(m, kJ)
	a = m.M
	if x == 0 {
		h = c
		i = 2055
		j = e
		k = d
		l = kK
		n = 0
		o = f
		p = g
		goto a
	}
	kL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if L != 0 {
		goto bT
	}
	fz = 2055
	fA = kL + 17754
	fB = x
	goto ay
ax:
	fD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	fE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	k7 = m.G5
	bi = Fn2363(m, b+256, 3, k6+46, fE<<25>>31+int32(uint32(fE)>>2)&7)
	a = m.M
	if bi != 0 {
		goto ci
	}
	fF = 0
	cQ = c
	cR = 2055
	bs = N
	cS = e
	cT = d
	cU = k7
	cV = fF
	cW = f
	cX = fF
	cY = x
	cZ = g
	goto z
bU:
	kS = m.G26
	if cA == kS {
		kT = m.G26
		kU = *(*int32)(unsafe.Add(a, uint32(kT)+44))
		kV = m.T0[kU].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kV
		goto C
	}
	kW = m.G27
	if cA == kW {
		kX = m.G27
		kY = *(*int32)(unsafe.Add(a, uint32(kX)+44))
		kZ = m.T0[kY].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		bh = kZ
		goto C
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[27])))
	k2 = m.Env.PyObject_Format(m, L, k1)
	a = m.M
	bh = k2
	goto C
ci:
	fG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G28
	if k8 == k9 {
		goto cj
	}
	cD = 0
	fM = b + 284
	fN = -2147483647
	bj = x
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bi
	bk = Fn2205(m, bj, fM, fN, 0)
	a = m.M
	Fn2183(m, cD)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aG:
	la = m.G5
	bJ = 2055
	bl = 0
	if bk == bl {
		h = c
		i = bJ
		j = e
		k = d
		l = la
		n = bl
		o = f
		p = g
		goto a
	}
	fS = 0
	Fn2252(m, bk, fS, fS)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bk)))
	lb = m.G5
	if 1073741823 < fT {
		h = c
		i = bJ
		j = e
		k = d
		l = lb
		n = bl
		o = f
		p = g
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU
	lc = m.G5
	if fU != 0 {
		h = c
		i = bJ
		j = e
		k = d
		l = lc
		n = bl
		o = f
		p = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	in = bJ
	io = bl
	goto ae
cj:
	cB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fI {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fI + 1
cl:
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fJ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fJ + 1
cm:
	fK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fK {
		goto aH
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fL
	if fL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	cD = cC
	fM = b + 280
	fN = 2
	bj = cB
	goto ck
bS:
	le = m.G5
	fX = m.Env.PyLong_FromSsize_t(m, fV)
	a = m.M
	if fX == 0 {
		h = c
		i = fW
		j = e
		k = d
		l = le
		n = 0
		o = f
		p = g
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = fX
	if bK == 0 {
		goto I
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fY {
		goto I
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fZ
	if fZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if f0 == 0 {
		f1 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f1 + 40661
		lf = m.G19
		lg = *(*int32)(unsafe.Add(a, uint32(lf)))
		lh = m.Env.PyErr_Format(m, lg, f1+48262, b+96)
		a = m.M
		li = m.G5
		h = c
		i = 2057
		j = e
		k = d
		l = li
		n = 0
		o = f
		p = g
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	f2 = Fn2384(m, lj, f0)
	a = m.M
	lk = m.G5
	if !(0 <= f2) {
		h = c
		i = 2057
		j = e
		k = d
		l = lk
		n = 0
		o = f
		p = g
		goto a
	}
	if f2 == 0 {
		goto bw
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[24])))
	ln = m.G5
	C = Fn2197(m, lm)
	a = m.M
	if C == 0 {
		h = c
		i = 2058
		j = e
		k = d
		l = ln
		n = 0
		o = f
		p = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if O != 0 {
		goto cn
	}
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f3 + 40661
	lo = m.G19
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_Format(m, lp, f3+48262, b+176)
	a = m.M
	lr = m.G5
	f5 = lr
co:
	f6 = 0
	bV = c
	bW = 2058
	bX = e
	bY = d
	bZ = f5
	b0 = f6
	b1 = f
	b2 = C
	b3 = f6
	b4 = g
	goto Z
aI:
	f7 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = P
	f8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	lJ = m.G5
	bn = Fn2363(m, b+256, 3, lI+38, f8<<25>>31+int32(uint32(f8)>>2)&7)
	a = m.M
	if bn != 0 {
		goto bD
	}
	f9 = 2058
	ga = P
	gb = e
	gc = d
	gd = lJ
	ge = C
	gf = g
	goto aq
cn:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ls = m.G10
	if cE != ls {
		goto cp
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f4 {
		P = O
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = f4 + 1
	lt = *(*int32)(unsafe.Add(a, uint32(q)+48))
	bm = lt
J:
	lF = m.G5
	if bm != 0 {
		P = bm
		goto aI
	}
	f5 = lF
	goto co
cp:
	lu = m.G26
	if cE == lu {
		lv = m.G26
		lw = *(*int32)(unsafe.Add(a, uint32(lv)+44))
		lx = m.T0[lw].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lx
		goto J
	}
	ly = m.G27
	if cE == ly {
		lz = m.G27
		lA = *(*int32)(unsafe.Add(a, uint32(lz)+44))
		lB = m.T0[lA].(func(*base.Module, int32) int32)(m, O)
		a = m.M
		bm = lB
		goto J
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[27])))
	lE = m.Env.PyObject_Format(m, O, lD)
	a = m.M
	bm = lE
	goto J
bE:
	cF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gj {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gj + 1
cq:
	gk = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gk {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gk + 1
cr:
	gl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gl {
		goto aJ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gm
	if gm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	cH = cG
	gn = b + 280
	gp = 2
	bo = cF
	goto bF
bx:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto aK
	}
	lR = m.G15
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.G5
	lU = m.Env.PyErr_GivenExceptionMatches(m, gz, lS)
	a = m.M
	if lU != 0 {
		goto cs
	}
	h = c
	i = 2059
	j = e
	k = d
	l = lT
	n = 0
	o = f
	p = g
	goto a
aK:
	lV = m.G5
	gA = Fn2218(m, cI)
	a = m.M
	if gA != 0 {
		H = gA
		goto ak
	}
	h = c
	i = 2059
	j = e
	k = d
	l = lV
	n = 0
	o = f
	p = g
	goto a
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
by:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gB {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gB + 1
ct:
	gC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gC + 1
cu:
	gD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gD {
		goto aL
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gE
	if gE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	aC = cJ
	aa = cK
	gF = b + 256
	gG = 2
	goto bz
bC:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gI
	if bM == 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gS {
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gT
	if gT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto g
bl:
	l4 = m.G5
	if c0 == l4 {
		gX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = gX + 8899
		l5 = m.G4
		l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
		l7 = m.Env.PyErr_Format(m, l6, gX+89139, b+128)
		a = m.M
		h = c
		i = 2069
		j = e
		k = d
		l = r
		n = u
		o = f
		p = g
		goto a
	}
	gY = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[41])))
	l9 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[42])))
	gZ = m.Env.PyDict_GetItemWithError(m, c0, l9)
	a = m.M
	if gZ != 0 {
		y = gZ
		goto aM
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		y = l8
		goto aM
	}
	h = c
	i = 2069
	j = e
	k = d
	l = r
	n = u
	o = f
	p = g
	goto a
aM:
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bN {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 1
	if bN == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bN + 2
aN:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c1
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = y
	s = m.Env.PyObject_VectorcallMethod(m, mc, b+256, int32(-2147483647), c1)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto K
	}
	c2 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		g2 = c2
		goto cv
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g1 {
		goto K
	}
	g2 = g1
cv:
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g3
	if g3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if s == 0 {
		h = c
		i = 2069
		j = e
		k = d
		l = r
		n = c1
		o = f
		p = g
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g4 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g4 + 1
cw:
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[44])))
	g5 = Fn2483(m, s, me)
	a = m.M
	if g5 < 0 {
		goto L
	}
	if g5 != 0 {
		goto aO
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[45])))
	g6 = Fn2483(m, s, mg)
	a = m.M
	if g6 < 0 {
		goto L
	}
	if g6 != 0 {
		goto aO
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[41])))
	g7 = Fn2483(m, s, mi)
	a = m.M
	if g7 < 0 {
		goto L
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g8 {
		goto aP
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g9
	if g9 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aP:
	if g7 != 0 {
		goto n
	}
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[46])))
	ha = Fn2483(m, s, mk)
	a = m.M
	if 0 <= ha {
		goto cx
	}
	h = c
	i = 2074
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
L:
	dt = c
	bz = s
	du = e
	dv = d
	dw = r
	dx = s
	dy = f
	dz = 2071
	dA = g
	goto x
aQ:
	ad = c
	ae = hW
	af = D
	ag = e
	ah = d
	ai = r
	aj = s
	ak = f
	al = 0
	am = db
	an = g
	goto f
i:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+72))
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = by
	if bT == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ih {
		goto M
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ii
	if ii != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
M:
	ij = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		im = ij
		goto cy
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = ik + 1
	im = il
cy:
	ap = c
	aq = im
	ar = e
	as = d
	at = r
	au = s
	av = f
	aw = g
	goto q
aR:
	m7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	by = m7
	goto i
cx:
	if ha == 0 {
		goto cz
	}
	he = 2075
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[47])))
	Q = Fn2197(m, mm)
	a = m.M
	if Q == 0 {
		E = he
		goto b
	}
	mn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mo = m.G28
	if mn == mo {
		goto cA
	}
	hj = b + 260
	bt = Q
	c6 = 0
	hk = -2147483647
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	mp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mp
	hl = Fn2205(m, bt, hj, hk, 0)
	a = m.M
	Fn2183(m, c6)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hm {
		goto aS
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hn
	if hn != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	if hl == 0 {
		E = he
		goto b
	}
	by = hl
	goto i
n:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hd {
		by = c3
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hd + 1
	goto aR
aO:
	hb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hb {
		goto n
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hc
	if hc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto n
cC:
	df = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ig {
		by = df
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ig + 1
	goto aR
b:
	h = c
	i = E
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cz:
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[48])))
	ho = Fn2483(m, s, mr)
	a = m.M
	if 0 <= ho {
		goto cD
	}
	h = c
	i = 2077
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cA:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hf {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hf + 1
cE:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hg + 1
cF:
	hh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hh {
		goto aT
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hi
	if hi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aT:
	hj = b + 256
	bt = c4
	c6 = c5
	hk = 2
	goto cB
cD:
	if ho == 0 {
		goto cG
	}
	hp = 2078
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[49])))
	R = Fn2197(m, mt)
	a = m.M
	if R == 0 {
		E = hp
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mv = m.G28
	if mu == mv {
		goto cH
	}
	hu = b + 260
	bu = R
	c9 = 0
	hv = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c9
	mw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mw
	hw = Fn2205(m, bu, hu, hv, 0)
	a = m.M
	Fn2183(m, c9)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hx {
		goto aU
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hy
	if hy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aU:
	if hw == 0 {
		E = hp
		goto b
	}
	by = hw
	goto i
cG:
	bO = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bO != 0 {
		goto cJ
	}
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hz + 40323
	mx = m.G19
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, hz+48262, b+144)
	a = m.M
	h = c
	i = 2081
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cH:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hq {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hq + 1
cK:
	hr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hr {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hr + 1
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hs {
		goto aV
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ht
	if ht != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	hu = b + 256
	bu = c7
	c9 = c8
	hv = 2
	goto cI
cJ:
	mA = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[50])))
	mB = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if hB == 0 {
		goto cM
	}
	mC = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, bO, hA)
	a = m.M
	z = mC
cN:
	hC = 2081
	if z == 0 {
		E = hC
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hD {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hD + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	hE = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	bP = m.Env.PyObject_VectorcallMethod(m, mF, b+256, int32(-2147483645), int32(0))
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		goto N
	}
	da = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		hH = da
		goto cP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hG {
		goto N
	}
	hH = hG
cP:
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hI
	if hI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if bP == 0 {
		E = hC
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hJ {
		goto aW
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hK
	if hK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if bQ != 0 {
		goto cQ
	}
	hL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hL + 40323
	mG = m.G19
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, hL+48262, b+160)
	a = m.M
	h = c
	i = 2082
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cM:
	mD = m.Env.PyObject_GetAttr(m, bO, hA)
	a = m.M
	z = mD
	goto cN
cQ:
	mJ = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[35])))
	mK = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hN == 0 {
		goto cR
	}
	mL = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, bQ, hM)
	a = m.M
	I = mL
cS:
	if I != 0 {
		goto cT
	}
	h = c
	i = 2082
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cR:
	mM = m.Env.PyObject_GetAttr(m, bQ, hM)
	a = m.M
	I = mM
	goto cS
cT:
	hO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mN = m.G9
	mO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[53])))
	if hO == mN {
		goto cU
	}
	mP = m.G22
	if hO != mP {
		goto cV
	}
cU:
	mQ = Fn2467(m, I, hP)
	a = m.M
	A = mQ
cW:
	if A != 0 {
		goto cX
	}
	dt = c
	bz = I
	du = e
	dv = d
	dw = r
	dx = s
	dy = f
	dz = 2082
	dA = g
	goto x
cV:
	mR = m.Env.PyObject_GetItem(m, I, hP)
	a = m.M
	A = mR
	goto cW
cX:
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hQ {
		goto aX
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hR
	if hR != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	mS = m.G11
	if A == mS {
		goto aY
	}
	mT = m.G12
	if A == mT {
		goto aY
	}
	mU = m.G5
	if A != mU {
		goto cY
	}
aY:
	mV = m.G11
	hT = base.B2i32(A == mV)
cZ:
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto aZ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	if hT == 0 {
		goto cC
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[24])))
	D = Fn2197(m, mX)
	a = m.M
	if D != 0 {
		goto c0
	}
	h = c
	i = 2083
	j = e
	k = d
	l = r
	n = s
	o = f
	p = g
	goto a
cY:
	hS = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= hS {
		hT = hS
		goto cZ
	}
	aN = c
	aO = 2082
	aP = e
	aQ = d
	aR = r
	aS = s
	aT = f
	aU = A
	aV = g
	goto d
c0:
	mY = m.G1
	hW = 2083
	db = 0
	bR = m.Env.PyObject_Repr(m, s)
	a = m.M
	if bR == db {
		goto aQ
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[27])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	m1 = m.G10
	if m0 == m1 {
		S = bR
		goto c1
	}
	hX = Fn2362(m, bR, mZ)
	a = m.M
	if hX == 0 {
		goto aQ
	}
	S = hX
c1:
	hY = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = S
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bv = Fn2363(m, b+256, 3, m4+36, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
	a = m.M
	if bv == 0 {
		ad = c
		ae = hW
		af = D
		ag = e
		ah = d
		ai = r
		aj = s
		ak = f
		al = S
		am = db
		an = g
		goto f
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a0:
	m5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m6 = m.G28
	if m5 == m6 {
		goto c2
	}
	h6 = b + 284
	bw = D
	de = 0
	h7 = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bv
	bx = Fn2205(m, bw, h6, h7, 0)
	a = m.M
	Fn2183(m, de)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h8 {
		goto a1
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h9
	if h9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a1:
	ia = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ia {
		goto a2
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ib
	if ib != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a2:
	bS = 2083
	if bx == 0 {
		E = bS
		goto b
	}
	ic = 0
	Fn2252(m, bx, ic, ic)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < id {
		E = bS
		goto b
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ie
	if ie != 0 {
		E = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	E = bS
	goto b
c2:
	dc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h2 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h2 + 1
c4:
	h3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < h3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = h3 + 1
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h4 {
		goto a3
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h5
	if h5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	h6 = b + 280
	bw = dc
	de = dd
	h7 = 2
	goto c3
bj:
	iv = 89434
	goto bk
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dK, i3, b, dL, bj, dM, cq, dN, cr, dO, cs, dP, i4, i5, ct, dQ int32
	var cu, dR, cv, dS, bk, i6, i7, i8, i9, ja, dT, dU, cw, cx, jb, cy int32
	var cz, az, aA, jc, jd, je, jf, dV, q, v, aR, aS, jg, cA, ae, jh int32
	var dW, cB, dX, cC, dY, ji, af, r, s, dZ, d0, jj, cD, jk, aT, d1 int32
	var d2, jl, jm, jn, d3, P, jo, d4, jp, d5, jq, jr, G, d6, d7, js int32
	var jt, bl, bm, d8, d9, ea, eb, aB, aU, ec, ed, i, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, bn, cE, eq, aV, bo, er, es, H int32
	var et, bp, eu, ev, ew, ex, ey, bq, ez, eA, br, eB, ju, eC, ag, Y int32
	var jv, eD, jw, jx, jy, jz, jA, cF, eE, cG, eF, jB, eG, cH, eH, jC int32
	var jD, cI, bs, eI, t, cJ, eJ, cK, jE, jF, jG, jH, eK, aC, jI, eL int32
	var jJ, eM, jK, jL, ah, eN, eO, eP, eQ, eR, eS, eT, jM, eU, jN, eV int32
	var jO, jP, k, aD, bt, eW, jQ, jR, eX, cL, jS, eY, eZ, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, e0, e1, j1, c, e2, e3, j2, j3, j4, e4, cM int32
	var cN, e5, e6, e7, e8, j5, j6, j7, j8, j9, ka, e9, cO, fa, kb, aE int32
	var kc, cP, fb, fc, bu, cQ, fd, fe, cR, ff, fg, cS, aW, cT, fh, fi int32
	var fj, bv, fk, kd, cU, cV, I, fl, aX, fm, ke, fn, kf, fo, kg, kh int32
	var l, bw, fp, ki, kj, fq, cW, kk, fr, fs, kl, km, kn, ko, kp, kq int32
	var kr, ks, ft, fu, kt, C, fv, fw, J, fx, fy, bx, aF, fz, fA, fB int32
	var fC, cX, cY, fD, fE, fF, by, ku, cZ, n, fG, aY, fH, fI, c0, kv int32
	var fJ, aZ, kw, aG, fK, fL, Q, bz, kx, fM, ky, fN, kz, kA, kB, kC int32
	var kD, kE, fO, kF, ai, aH, fP, fQ, aI, fR, fS, fT, g, kG, kH, kI int32
	var fU, fV, kJ, fW, fX, kK, kL, kM, fY, kN, fZ, f0, kO, kP, kQ, kR int32
	var u, f1, f2, f3, c1, kS, f4, a0, kT, aJ, f5, f6, f7, f8, c2, f9 int32
	var ga, gb, gc, gd, ge, c3, c4, aK, gf, kU, kV, kW, kX, kY, gg, gh int32
	var bA, K, L, c5, aL, c6, Z, kZ, gi, gj, gk, c7, gl, gm, gn, gp int32
	var k0, k1, gq, c8, k2, k3, d, c9, da, bB, bC, k4, k5, f, aj, gr int32
	var k6, k7, k8, gs, k9, la, db, aM, lb, lc, D, gt, gu, gv, gw, dc int32
	var dd, ld, le, gx, gy, gz, de, lf, bD, df, gA, j, gB, lg, lh, aN int32
	var dg, gC, gD, gE, li, lj, lk, ll, lm, ln, lo, lp, gF, gG, lq, aO int32
	var dh, di, dj, dk, e, gH, gI, gJ, a1, lr, ls, h, gK, gL, a2, lt int32
	var gM, lu, gN, lv, lw, R, dl, lx, gO, ly, gP, lz, lA, o, gQ, gR int32
	var dm, lB, gS, gT, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, bE int32
	var gU, dn, lN, bF, do, gV, p, dp, lO, gW, lP, lQ, lR, lS, lT, lU int32
	var lV, lW, lX, lY, lZ, bG, w, dq, l4, gX, l5, l6, l7, l8, l9, ma int32
	var mb, mc, md, me, mf, bH, E, mg, mh, dr, aP, mi, mj, aa, gY, gZ int32
	var a3, mk, ml, mm, mn, mo, g0, mp, mq, mr, ms, g1, bI, bJ, bK, bL int32
	var g2, g3, a4, g4, g5, g6, g7, g8, g9, ha, hb, ds, hc, hd, dt, he int32
	var hf, du, hg, hh, hi, hj, hk, bM, hl, hm, hn, ho, bN, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, bO, S, x, y, T, U, V, W, z, A, B, a5, bP, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, X, dv, mt, hU, hV, dw, hW int32
	var a6, hX, dx, hY, a7, a8, hZ, h0, h1, h2, bQ, h3, h4, h5, h6, h7 int32
	var h8, aQ, bR, bS, mu, mv, bT, h9, ia, ib, ic, id, ie, dy, dz, bU int32
	var bV, bW, bX, bY, ig, bZ, ih, ii, ij, ik, dA, il, im, N, O, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, dB, dC, dD, b8, dE, in, dF, dG, b9 int32
	var io, ip, ca, iq, ir, cb, is, it, iu, mw, cc, cd, ce, cf, cg, dH int32
	var dI, ch, ci, iv, a9, ba, bb, bc, bd, be, bf, ak, al, am, an, ao int32
	var ap, aq, ar, iw, ix, as, at, au, av, aw, ax, ay, iy, iz, iA, iB int32
	var iC, iD, ab, ac, F, ad, iE, iF, iG, iH, cj, iI, iJ, ck, iK, iL int32
	var cl, iM, iN, bg, cm, mx, my, mz, cn, iO, iP, co, iQ, iR, cp, iS int32
	var iT, iU, bh, bi int32
	var mA, mB, mC, mD, iV, iW, mE, mF, iX, dJ, iY, mG, mH, iZ, i0, mI int64
	var mJ, i1, i2 int64
	var mK, mL, mM float64
	_, _, _, _, _ = i8, kE, kY, mv, mz
	dK = 0
	i3 = m.G0
	b = i3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	dL = m.G1
	mA = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(dL)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mB
	if l3 == dK {
		goto ap
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto k
	}
	if bj == 0 {
		goto ap
	}
	dM = l1 + l2<<2
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 6183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 18628
	i6 = m.G13
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bk+88888, b+32)
	a = m.M
l:
	co = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if co == 0 {
		goto t
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iQ {
		goto t
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iR
	if iR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto u
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iS {
		goto u
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iT
	if iT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
u:
	iU = m.G1
	Fn2990(m, iU+6170, 183, iU+2285)
	a = m.M
	bh = b
	bi = 0
m:
	m.G0 = bh + 176
	return bi
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cn == 0 {
		goto l
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iO {
		goto l
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iP
	if iP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 6183
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 18628
	mx = m.G13
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, cm+88888, b+64)
	a = m.M
	goto k
bx:
	bg = aA + 2
	goto g
by:
	bg = aA + 3
	goto g
bz:
	bg = l2 + cx
	goto g
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	cA = jg
bA:
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	if ae == 0 {
		goto bB
	}
	jh = m.G5
	if ae != jh {
		goto bC
	}
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if dW != 0 {
		cA = dW
		goto bA
	}
	cB = 0
	af = cB
	r = cB
	s = cB
bD:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[57])))
	cD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[58])))
	jk = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jj, cD, jk)
	a = m.M
	if aT == dZ {
		goto bE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		P = aT
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1 + 1
	P = aT
as:
	jo = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[59])))
	jp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d5 == 0 {
		goto bF
	}
	jq = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, P, d4)
	a = m.M
	G = jq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	if G == 0 {
		H = P
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	js = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jt = m.G28
	if js == jt {
		goto bH
	}
	aB = 0
	aU = G
	ec = b + 116
	ed = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	i = Fn2989(m, aU, ec, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	if aB == 0 {
		goto v
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ee {
		goto v
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef
	if ef != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
au:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ei
	if i == ei {
		goto bJ
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ej
	if r == ej {
		goto w
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto w
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bn = 200
	cE = 0
	eq = m.Env.PyObject_Size(m, i)
	a = m.M
	if eq != -1 {
		goto bK
	}
	N = cE
	O = bn
b:
	b0 = 0
	b1 = N
	b2 = b0
	b3 = i
	b4 = b0
	b5 = O
	b6 = b0
	b7 = b0
z:
	dB = b1
	dC = 0
	dD = b2
	b8 = b3
	dE = b4
	in = b5
	dF = b6
	dG = b7
bL:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b9 == 0 {
		goto A
	}
	io = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < io {
		goto A
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ip
	if ip != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ca == 0 {
		goto B
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iq {
		goto B
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ir
	if ir != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
B:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cb == 0 {
		goto C
	}
	is = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < is {
		goto C
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = it
	if it != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
C:
	iu = m.G1
	Fn2990(m, iu+6170, in, iu+2285)
	a = m.M
	if b8 != 0 {
		goto bM
	}
	a9 = dB
	ba = dC
	bb = dD
	bc = dE
	bd = 0
	be = dF
	bf = dG
D:
	if a9 == 0 {
		as = ba
		at = bb
		au = b
		av = bc
		aw = bd
		ax = be
		ay = bf
		goto E
	}
	ak = a9
	al = ba
	am = bb
	an = b
	ao = bc
	ap = bd
	aq = be
	ar = bf
o:
	iw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iw {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ix
	if ix != 0 {
		as = al
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		goto E
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	as = al
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
E:
	if av == 0 {
		goto F
	}
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto F
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iz
	if iz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto G
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iB
	if iB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if ax == 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		ab = as
		ac = at
		F = au
		ad = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = as
	ac = at
	F = au
	ad = aw
p:
	if ac == 0 {
		goto H
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iE {
		goto H
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iF
	if iF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	if ab == 0 {
		goto I
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto I
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+88))
	if cj == 0 {
		goto J
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iI {
		goto J
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iJ
	if iJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
J:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+92))
	if ck == 0 {
		goto K
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iK {
		goto K
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iL
	if iL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
K:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+96))
	if cl == 0 {
		bh = F
		bi = ad
		goto m
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iM {
		bh = F
		bi = ad
		goto m
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iN
	if iN != 0 {
		bh = F
		bi = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bh = F
	bi = ad
	goto m
av:
	dT = 3
	dU = l2 & dT
	if dU == dT {
		cz = l2
		goto bN
	}
	cw = b + 88 + l2<<2
	cx = 0
bO:
	jb = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jb == 0 {
		goto bz
	}
	cy = cx + 1
	if dU^cy != 3 {
		cw = cw + 4
		cx = cy
		goto bO
	}
	cz = l2 + cy
bN:
	if uint32(l2) < 3 {
		goto n
	}
	az = b + 88 + cz<<2
	aA = cz
bP:
	jc = *(*int32)(unsafe.Add(a, uint32(az)))
	if jc == 0 {
		bg = aA
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if jd != 0 {
		goto bQ
	}
	bg = aA + 1
	goto g
bu:
	i9 = m.G1
	ja = Fn3045(m, l3, dM, b+112, b+88, l2, bj, i9+6183)
	a = m.M
	if ja < 0 {
		goto k
	}
	goto av
ap:
	if l2 != 3 {
		goto bw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dQ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dQ + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dR {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dR + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dS + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto n
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dP + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	i4 = m.G1
	i5 = Fn3045(m, l3, dM, b+112, b+88, l2, bj, i4+6183)
	a = m.M
	if i5 < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto n
	}
	goto av
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dO + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	goto aq
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dN {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dN + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	goto ar
bQ:
	je = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if je == 0 {
		goto bx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if jf == 0 {
		goto by
	}
	dV = aA + 4
	if dV != 3 {
		az = az + 16
		aA = dV
		goto bP
	}
	goto n
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX + 1
bX:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bY:
	ji = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	r = cC
	s = ji
	goto bD
aw:
	if 1073741823 < dI {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	iv = dI + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iv
	if iv != 0 {
		a9 = cc
		ba = cd
		bb = ce
		bc = cf
		bd = cg
		be = ch
		bf = ci
		goto D
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	a9 = cc
	ba = cd
	bb = ce
	bc = cf
	bd = cg
	be = ch
	bf = ci
	goto D
L:
	ig = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = af
	if bZ == 0 {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ih {
		goto M
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ii
	if ii != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ij {
		goto N
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ik
	if ik != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	dA = 0
	if s == dA {
		goto O
	}
	il = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < il {
		goto O
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = im
	if im != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
P:
	dz = 0
	bU = dz
	bV = dz
	bW = eC
	bX = br
	bY = dz
	goto L
c:
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	if z == bP {
		goto Q
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hJ {
		goto Q
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hK
	if hK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if x == 0 {
		goto R
	}
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hL {
		goto R
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hM
	if hM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if A == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto S
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if B == 0 {
		goto T
	}
	hP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hP {
		goto T
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hQ
	if hQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if y == 0 {
		goto U
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto U
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	hT = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	X = *(*int32)(unsafe.Add(a, uint32(hT)))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(hT))) = dv
	if X == dv {
		goto bZ
	}
	mt = m.G5
	if X != mt {
		goto b0
	}
bZ:
	if X == 0 {
		goto V
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto V
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	hY = 0
	a7 = hY
	a8 = hY
	hZ = dv
b1:
	Fn3054(m, a5, b+160, b+108, b+104)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h0 {
		goto ax
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h1
	if h1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = hZ
	if bQ == 0 {
		goto W
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h3 {
		goto W
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h4
	if h4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
W:
	if a8 == 0 {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	if a7 == 0 {
		goto Y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h7 {
		goto Y
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h8
	if h8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == 0 {
		goto ay
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mu == aQ {
		goto ay
	}
	mv = m.Env.PyException_SetTraceback(m, bS, aQ)
	a = m.M
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	*(*int32)(unsafe.Add(a, uint32(a5)+88)) = bS
	if bT == 0 {
		goto Z
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h9 {
		goto Z
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ia
	if ia != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Z:
	if bR == 0 {
		goto aa
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ib {
		goto aa
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ic
	if ic != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	if aQ == 0 {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < id {
		goto ab
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ie
	if ie != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	bU = S
	bV = T
	bW = U
	bX = V
	bY = W
	goto L
az:
	bO = 0
	S = bO
	x = hD
	y = hE
	T = bO
	U = hF
	V = bO
	W = bO
	z = hG
	A = hH
	B = hI
	goto c
b2:
	bC = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[60])))
	f = Fn2983(m, k5, bC, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f
	if f != 0 {
		goto b3
	}
	aj = 0
	S = d
	x = bC
	y = aj
	T = aj
	U = gq
	V = aj
	W = aj
	z = aj
	A = aj
	B = aj
	goto c
ac:
	bB = 0
	hD = bB
	hE = bB
	hF = c9
	hG = da
	hH = bB
	hI = bB
	goto az
aA:
	gq = 190
	c8 = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[61])))
	d = Fn2983(m, k3, c8, c8)
	a = m.M
	if d != 0 {
		goto b2
	}
	c9 = gq
	da = c8
	goto ac
ad:
	kZ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[62])))
	if gi != Z {
		goto b4
	}
	gl = 0
b5:
	gm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	if gl == 0 {
		goto aA
	}
	gp = 0
	k0 = m.G50
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	Fn3074(m, k1, gp)
	a = m.M
	c9 = 187
	da = gp
	goto ac
bK:
	aC = m.Env.PyLong_FromSsize_t(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	if aC == 0 {
		N = cE
		O = bn
		goto b
	}
	jI = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[63])))
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eM == 0 {
		goto b6
	}
	jK = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	ah = jK
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if ah == 0 {
		N = cE
		O = bn
		goto b
	}
	eN = 0
	eO = Fn3085(m, aC, ah)
	a = m.M
	if eO < eN {
		N = eN
		O = bn
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aC:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eS {
		goto aD
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eT
	if eT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if eO != 0 {
		goto b8
	}
	c3 = 0
	c4 = eR
	aK = i
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if gf <= 1073741823 {
		goto ca
	}
	ab = c3
	ac = c4
	F = b
	ad = aK
	goto p
d:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = et
	bp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bp == et {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ew
	if H == ew {
		goto af
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bq == 0 {
		goto ag
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ag:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	eB = *(*int32)(unsafe.Add(a, uint32(aS)+88))
	ju = m.G38
	eC = 185
	if eB == br {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(ju)))
	if ag == Y {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if eD&67108864 == 0 {
		goto cb
	}
	jw = Fn3079(m, ag, Y)
	a = m.M
	cI = jw
aE:
	bs = 0
	if cI == bs {
		bU = bs
		bV = bs
		bW = eC
		bX = br
		bY = bs
		goto L
	}
ah:
	eI = m.G1
	Fn2990(m, eI+6170, 185, eI+2285)
	a = m.M
	Fn3054(m, aS, b+172, b+164, b+168)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		cK = cJ
		goto cc
	}
	eJ = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eJ
	cK = eJ
cc:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[64])))
	if jF == 0 {
		goto aA
	}
	jG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jH = m.G10
	if jG != jH {
		goto cd
	}
	if 1073741823 < cK {
		Z = t
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cK + 1
	Z = t
	goto ad
bE:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aF
	}
	jl = m.G15
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, d2, jm)
	a = m.M
	if jn != 0 {
		goto ce
	}
	H = 0
	goto d
aF:
	d3 = Fn2997(m, cD)
	a = m.M
	if d3 != 0 {
		P = d3
		goto as
	}
	H = 0
	goto d
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bF:
	jr = m.Env.PyObject_GetAttr(m, P, d4)
	a = m.M
	G = jr
	goto bG
bH:
	bl = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d8 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d8 + 1
cf:
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d9 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	aB = bl
	aU = bm
	ec = b + 112
	ed = 2
	goto bI
bJ:
	aV = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bo == aV {
		H = aV
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < er {
		H = aV
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = es
	if es != 0 {
		H = aV
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	H = aV
	goto d
cb:
	jx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	if -1 < jy {
		goto q
	}
	if -1 < eD {
		goto q
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if jz&1073741824 == 0 {
		goto q
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if jA&64 == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cF == 0 {
		goto ch
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if eE < 1 {
		goto P
	}
	cG = cF + 16
	eF = eE
ci:
	jB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jB == Y {
		goto ah
	}
	eG = eF + -1
	if eG == 0 {
		goto P
	}
	cG = cG + 4
	eF = eG
	goto ci
q:
	jD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cI = jD
	goto aE
ch:
	cH = ag
cj:
	if cH == 0 {
		goto ck
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if eH != Y {
		cH = eH
		goto cj
	}
	goto ah
ck:
	jC = m.G18
	cI = base.B2i32(Y == jC)
	goto aE
cd:
	eK = m.Env.PyObject_Str(m, t)
	a = m.M
	if eK != 0 {
		Z = eK
		goto ad
	}
	c9 = 187
	da = 0
	goto ac
b6:
	jL = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	ah = jL
	goto b7
f:
	c6 = 0
	b1 = aL
	b2 = I
	b3 = i
	b4 = c6
	b5 = 202
	b6 = c6
	b7 = c6
	goto z
a:
	c5 = 0
	dB = K
	dC = n
	dD = I
	b8 = i
	dE = c5
	in = L
	dF = c5
	dG = c5
	goto bL
ca:
	gh = gf + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh
	bA = 0
	cc = bA
	cd = c3
	ce = c4
	cf = bA
	cg = aK
	dH = aK
	dI = gh
	ch = bA
	ci = bA
	goto aw
aH:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gg
	K = gg
	L = Q
	goto a
aI:
	kU = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kU
	kV = m.G1
	kW = m.G13
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+52105, b+16)
	a = m.M
	goto aH
b8:
	jM = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[63])))
	jN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eV == 0 {
		goto cl
	}
	jO = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, v, eU)
	a = m.M
	k = jO
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	aD = 201
	bt = 0
	if k == bt {
		N = bt
		O = aD
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jQ = m.G26
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[65])))
	if eW != jQ {
		goto cn
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cL&1 == 0 {
		goto co
	}
	jS = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	c = jS
h:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c == 0 {
		N = bt
		O = aD
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = m.G26
	j4 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[66])))
	if j2 != j3 {
		goto cp
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cM&1 == 0 {
		goto cq
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		e6 = cN
		goto cr
	}
	e5 = cN + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	e6 = e5
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	cP = e6
	fb = c
cs:
	if 1073741823 < cP {
		goto aK
	}
	fc = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	cQ = m.Env.PyLong_FromLong(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cQ
	if cQ == bu {
		N = bu
		O = aD
		goto b
	}
	fd = 0
	fe = Fn3097(m, fb, cQ)
	a = m.M
	if fe < fd {
		N = fd
		O = aD
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ff = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aL:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	if fe == cS {
		goto ct
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cT {
		fi = cT
		goto cu
	}
	fh = cT + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh
	fi = fh
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	cU = fi
	cV = aW
	I = aW
cv:
	if 1073741823 < cU {
		goto aM
	}
	fl = cU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	if aX == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	ke = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[63])))
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if fo == fm {
		goto cw
	}
	kg = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, v, fn)
	a = m.M
	l = kg
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	bw = 0
	if l == bw {
		aL = bw
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ki = m.G26
	kj = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[65])))
	if fp != ki {
		goto cy
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cW&1 == 0 {
		goto cz
	}
	kk = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	C = kk
i:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = C
	if C == 0 {
		aL = bw
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aN:
	J = Fn3075(m, C, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	if J == 0 {
		aL = bw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	aF = m.Env.PyLong_FromLong(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	if aF == bx {
		aL = bx
		goto f
	}
	fz = 0
	fA = Fn3097(m, J, aF)
	a = m.M
	if fA < fz {
		aL = fz
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	if fA == cX {
		goto cA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cY {
		fE = cY
		goto cB
	}
	fD = cY + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	fE = fD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	cZ = fE
	n = J
cC:
	if 1073741823 < cZ {
		goto aQ
	}
	fG = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	if aY == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fI)+56))
	if c0 == fH {
		goto aR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if kv == 0 {
		goto aR
	}
	fJ = m.G5
	aZ = m.Env.PySlice_New(m, fJ, I, fJ)
	a = m.M
	if aZ == 0 {
		goto aS
	}
	kw = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	aG = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, i, aZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	Q = 203
	bz = 0
	if aG == bz {
		K = bz
		L = Q
		goto a
	}
	kx = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[67])))
	ky = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if fN == 0 {
		goto cD
	}
	kz = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, v, fM)
	a = m.M
	ai = kz
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	if ai == 0 {
		K = bz
		L = Q
		goto a
	}
	aH = Fn3086(m, aG, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	if aH == 0 {
		K = bz
		L = Q
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aI
	fR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fR {
		goto aV
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fS
	if fS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = m.Env.PyObject_Size(m, i)
	a = m.M
	if fT == -1 {
		K = aI
		L = Q
		goto a
	}
	g = m.Env.PyLong_FromSsize_t(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	if g == 0 {
		K = aI
		L = Q
		goto a
	}
	kG = m.G5
	if g == kG {
		goto cF
	}
	kH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kI = m.G26
	if kH != kI {
		goto ak
	}
	fU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fU) {
		goto cG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 15 < uint32(fV) {
		goto aW
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fW = kJ * (1 - fV&3)
	if fW != 0 {
		goto cH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fX {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fX + 1
	u = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = u
	if u == 0 {
		K = aI
		L = Q
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f3)+56))
	if c1 == 0 {
		goto aI
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if kS == 0 {
		goto aI
	}
	f4 = m.G5
	a0 = m.Env.PySlice_New(m, u, f4, f4)
	a = m.M
	if a0 == 0 {
		goto aH
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, i, a0)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f5 {
		goto aY
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f6
	if f6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	if aJ == 0 {
		K = aI
		L = Q
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto aZ
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	c2 = Fn3086(m, aH, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c2
	if c2 == 0 {
		K = aI
		L = Q
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f9 {
		goto a0
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ga
	if ga != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gb {
		goto a1
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gc
	if gc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gd {
		goto a2
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ge
	if ge != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	c3 = n
	c4 = I
	aK = c2
	goto b9
cl:
	jP = m.Env.PyObject_GetAttr(m, v, eU)
	a = m.M
	k = jP
	goto cm
cI:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eY != 0 {
		goto cJ
	}
	e1 = e0
cK:
	j1 = m.Env.PyLong_FromLong(m, e1+-3)
	a = m.M
	c = j1
	goto h
cn:
	jY = m.G27
	if eW != jY {
		goto cL
	}
	mK = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mK, float64(-3)))
	a = m.M
	c = jZ
	goto h
co:
	eY = cL & 2
	eZ = int32(uint32(cL) >> 3)
	if eZ == 1 {
		goto cI
	}
	if eZ != 2 {
		goto cM
	}
	mC = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	mD = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	iV = mC<<30 | mD
	if eY != 0 {
		goto cN
	}
	iW = iV
cO:
	jT = m.Env.PyLong_FromLongLong(m, iW+-3)
	a = m.M
	c = jT
	goto h
cM:
	jU = m.G26
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+48))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jX = m.T0[jW].(func(*base.Module, int32, int32) int32)(m, k, eX)
	a = m.M
	c = jX
	goto h
cN:
	iW = 0 - iV
	goto cO
cL:
	j0 = m.Env.PyNumber_Subtract(m, k, eX)
	a = m.M
	c = j0
	goto h
cJ:
	e1 = 0 - e0
	goto cK
r:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		N = bt
		O = aD
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = kc
	fb = aE
	goto cs
cP:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e7 != 0 {
		goto cQ
	}
	cO = e9
cR:
	fa = base.I32_div_s(cO, int32(2))
	kb = m.Env.PyLong_FromLong(m, fa-base.B2i32(cO < fa<<1))
	a = m.M
	aE = kb
	goto r
cp:
	ka = m.Env.PyNumber_FloorDivide(m, c, e4)
	a = m.M
	aE = ka
	goto r
cq:
	e7 = cM & 2
	e8 = int32(uint32(cM) >> 3)
	if e8 == 1 {
		goto cP
	}
	if e8 != 2 {
		goto cS
	}
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	iX = mE<<30 | mF
	if e7 != 0 {
		goto cT
	}
	dJ = iX
cU:
	iY = base.I64_div_s(dJ, int64(2))
	j5 = m.Env.PyLong_FromLongLong(m, iY-base.I64_extend_i32_u(base.B2i32(dJ < iY<<1)))
	a = m.M
	aE = j5
	goto r
cS:
	j6 = m.G26
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+48))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+116))
	j9 = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	aE = j9
	goto r
cT:
	dJ = 0 - iX
	goto cU
cQ:
	cO = 0 - e9
	goto cR
ct:
	fj = 0
	bv = m.Env.PyLong_FromLong(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if bv == fj {
		N = cS
		O = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	fk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kd = *(*int32)(unsafe.Add(a, uint32(fk)))
	cU = kd
	cV = fk
	I = bv
	goto cv
cw:
	kh = m.Env.PyObject_GetAttr(m, v, fn)
	a = m.M
	l = kh
	goto cx
cV:
	ft = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if fr != 0 {
		goto cW
	}
	fu = ft
cX:
	kt = m.Env.PyLong_FromLong(m, fu+-3)
	a = m.M
	C = kt
	goto i
cy:
	kq = m.G27
	if fp != kq {
		goto cY
	}
	mL = *(*float64)(unsafe.Add(a, uint32(l)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_add(mL, float64(-3)))
	a = m.M
	C = kr
	goto i
cz:
	fr = cW & 2
	fs = int32(uint32(cW) >> 3)
	if fs == 1 {
		goto cV
	}
	if fs != 2 {
		goto cZ
	}
	mG = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iZ = mG<<30 | mH
	if fr != 0 {
		goto c0
	}
	i0 = iZ
c1:
	kl = m.Env.PyLong_FromLongLong(m, i0+-3)
	a = m.M
	C = kl
	goto i
cZ:
	km = m.G26
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, l, fq)
	a = m.M
	C = kp
	goto i
c0:
	i0 = 0 - iZ
	goto c1
cY:
	ks = m.Env.PyNumber_Subtract(m, l, fq)
	a = m.M
	C = ks
	goto i
cW:
	fu = 0 - ft
	goto cX
cA:
	fF = 0
	by = m.Env.PyLong_FromLong(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = by
	if by == fF {
		aL = cX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	cZ = ku
	n = by
	goto cC
cD:
	kF = m.Env.PyObject_GetAttr(m, v, fM)
	a = m.M
	ai = kF
	goto cE
aS:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	K = fO
	L = 203
	goto a
aR:
	kA = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kA
	kB = m.G1
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+52105, b)
	a = m.M
	goto aS
cF:
	kQ = m.G5
	kR = m.Env.PyNumber_Subtract(m, kQ, n)
	a = m.M
	u = kR
	goto e
ak:
	kP = Fn3078(m, g, n)
	a = m.M
	u = kP
	goto e
aW:
	kN = m.G26
	fZ = *(*int32)(unsafe.Add(a, uint32(kN)+48))
	if fZ == 0 {
		goto ak
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	if f0 == 0 {
		goto ak
	}
	kO = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	u = kO
	goto e
cG:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if kM&1 == 0 {
		goto aW
	}
	fY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fY {
		u = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fY + 1
	u = g
	goto e
cH:
	kK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kL = m.Env.PyLong_FromSsize_t(m, kK*(1-fU&3)-fW)
	a = m.M
	u = kL
	goto e
b4:
	gj = 0
	gk = m.Env.PyUnicode_Contains(m, Z, gi)
	a = m.M
	if !(gk < gj) {
		gl = base.B2i32(gk != 1)
		goto b5
	}
	c7 = 0
	hD = c7
	hE = Z
	hF = 187
	hG = gj
	hH = c7
	hI = c7
	goto az
b3:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gr + 1
c2:
	k6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k7 = m.G26
	if k6 != k7 {
		goto c3
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if k8&2 != 0 {
		goto c4
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		aM = q
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gs + 1
	aM = q
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	D = m.Env.PyObject_VectorcallMethod(m, lc, b+112, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gv {
		goto a5
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gw
	if gw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	dc = 194
	dd = 0
	if D != 0 {
		goto c5
	}
	dh = 0
	di = dc
	dj = dd
a6:
	dk = 0
	hw = dh
	hx = dk
	hy = di
	hz = dj
	hA = dk
	hB = dk
c6:
	hC = 0
	S = d
	x = hw
	y = hx
	T = f
	U = hy
	V = hC
	W = hC
	z = hz
	A = hA
	B = hB
	goto c
al:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a7:
	gJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ + 1
c7:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	h = m.Env.PyObject_VectorcallMethod(m, ls, b+112, int32(-2147483647), a1)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gK {
		goto a8
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gL
	if gL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if h != 0 {
		goto c8
	}
	a2 = 0
	S = d
	x = a2
	y = a2
	T = f
	U = 197
	V = a2
	W = e
	z = a1
	A = a2
	B = a2
	goto c
a9:
	if db != 0 {
		aM = db
		goto a3
	}
	dh = bC
	di = 194
	dj = d
	goto a6
c3:
	la = m.Env.PyNumber_Absolute(m, q)
	a = m.M
	db = la
	goto a9
c4:
	k9 = Fn3099(m, q)
	a = m.M
	db = k9
	goto a9
c5:
	ld = *(*int32)(unsafe.Add(a, uint32(D)+4))
	le = m.G26
	if ld != le {
		goto c9
	}
	gx = *(*int32)(unsafe.Add(a, uint32(D)))
	if gx <= 1073741823 {
		goto da
	}
	j = D
am:
	gB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lg = m.G26
	lh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[70])))
	if gB != lg {
		goto db
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dg&1 == 0 {
		goto dc
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gC {
		e = aN
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gC + 1
	e = aN
	goto al
ba:
	if 1073741823 < df {
		j = bD
		goto am
	}
	gA = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		j = bD
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = bD
	goto am
c9:
	gz = m.Env.PyNumber_Long(m, D)
	a = m.M
	if gz != 0 {
		goto dd
	}
	de = 0
	hw = de
	hx = D
	hy = dc
	hz = dd
	hA = de
	hB = de
	goto c6
da:
	gy = gx + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gy
	bD = D
	df = gy
	goto ba
dd:
	lf = *(*int32)(unsafe.Add(a, uint32(D)))
	bD = gz
	df = lf
	goto ba
j:
	if aO != 0 {
		e = aO
		goto al
	}
	dh = j
	di = dc
	dj = dd
	goto a6
de:
	gF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gD != 0 {
		goto df
	}
	gG = gF
dg:
	lq = m.Env.PyLong_FromLong(m, gG+1)
	a = m.M
	aO = lq
	goto j
db:
	ln = m.G27
	if gB != ln {
		goto dh
	}
	mM = *(*float64)(unsafe.Add(a, uint32(j)+8))
	lo = m.Env.PyFloat_FromDouble(m, base.F64_add(mM, float64(1)))
	a = m.M
	aO = lo
	goto j
dc:
	gD = dg & 2
	gE = int32(uint32(dg) >> 3)
	if gE == 1 {
		goto de
	}
	if gE != 2 {
		goto di
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	i1 = mI<<30 | mJ
	if gD != 0 {
		goto dj
	}
	i2 = i1
dk:
	li = m.Env.PyLong_FromLongLong(m, i2+1)
	a = m.M
	aO = li
	goto j
di:
	lj = m.G26
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+48))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, aN, j)
	a = m.M
	aO = lm
	goto j
dj:
	i2 = 0 - i1
	goto dk
dh:
	lp = m.Env.PyNumber_Add(m, aN, j)
	a = m.M
	aO = lp
	goto j
df:
	gG = 0 - gF
	goto dg
c8:
	lt = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[71])))
	lu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gN == 0 {
		goto dl
	}
	lv = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, q, gM)
	a = m.M
	R = lv
dm:
	dl = 198
	if R != 0 {
		goto dn
	}
	gU = 0
do:
	dn = 0
	S = d
	x = gU
	y = dn
	T = f
	U = dl
	V = h
	W = e
	z = a1
	A = dn
	B = dn
	goto c
dl:
	lw = m.Env.PyObject_GetAttr(m, q, gM)
	a = m.M
	R = lw
	goto dm
bb:
	hv = 0
	S = d
	x = hs
	y = ht
	T = f
	U = hu
	V = h
	W = e
	z = a1
	A = hv
	B = hv
	goto c
bc:
	hs = 0
	ht = hr
	hu = dl
	goto bb
s:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lO = m.G10
	if dp != lO {
		goto dp
	}
	gW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gW {
		w = e
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gW + 1
	w = e
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l4 = m.G10
	if dq != l4 {
		goto dq
	}
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		E = h
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gX + 1
	E = h
be:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dr
	aP = Fn2989(m, mh, b+116, -2147483647)
	a = m.M
	if aP != 0 {
		goto dr
	}
	S = d
	x = w
	y = p
	T = f
	U = 199
	V = h
	W = e
	z = E
	A = 0
	B = dr
	goto c
bf:
	if 1073741823 < do {
		p = bF
		goto s
	}
	gV = do + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		p = bF
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = bF
	goto s
ds:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = bE
	do = lN
	goto bf
dn:
	lx = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[73])))
	ly = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if gP == 0 {
		goto dt
	}
	lz = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, R, gO)
	a = m.M
	o = lz
du:
	if o == 0 {
		hr = R
		goto bc
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G10
	if dm != lB {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(o)))
	if gS <= 1073741823 {
		goto dw
	}
	p = o
	goto s
dt:
	lA = m.Env.PyObject_GetAttr(m, R, gO)
	a = m.M
	o = lA
	goto du
dv:
	lC = m.G26
	if dm != lC {
		goto dx
	}
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bE = lF
bh:
	if bE != 0 {
		goto ds
	}
	gU = o
	goto do
dw:
	gT = gS + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = gT
	bF = o
	do = gT
	goto bf
dx:
	lG = m.G27
	if dm == lG {
		lH = m.G27
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bE = lJ
		goto bh
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[74])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	bE = lM
	goto bh
dp:
	lP = m.G26
	if dp != lP {
		goto dy
	}
	lQ = m.G26
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+44))
	lS = m.T0[lR].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bG = lS
bi:
	if bG == 0 {
		hr = p
		goto bc
	}
	w = bG
	goto bd
dy:
	lT = m.G27
	if dp == lT {
		lU = m.G27
		lV = *(*int32)(unsafe.Add(a, uint32(lU)+44))
		lW = m.T0[lV].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bG = lW
		goto bi
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[74])))
	lZ = m.Env.PyObject_Format(m, e, lY)
	a = m.M
	bG = lZ
	goto bi
dq:
	l5 = m.G26
	if dq != l5 {
		goto dz
	}
	l6 = m.G26
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	l8 = m.T0[l7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bH = l8
bj:
	if bH != 0 {
		E = bH
		goto be
	}
	hs = w
	ht = p
	hu = 199
	goto bb
dz:
	l9 = m.G27
	if dq == l9 {
		ma = m.G27
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+44))
		mc = m.T0[mb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bH = mc
		goto bj
	}
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[74])))
	mf = m.Env.PyObject_Format(m, h, me)
	a = m.M
	bH = mf
	goto bj
dr:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[75])))
	aa = m.Env.PyObject_Format(m, aP, mj)
	a = m.M
	if aa == 0 {
		S = d
		x = w
		y = p
		T = f
		U = 199
		V = h
		W = e
		z = E
		A = aP
		B = dr
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto bk
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	a3 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mo
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	mp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bI = 25
	bJ = 31
	bK = 2
	bL = 7
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a4 = Fn3073(m, b+112, 9, mp+mq+mr+ms+50, g1<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g1)>>(uint(bK)%32))&bL|(g0<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g0)>>(uint(bK)%32))&bL)|(g2<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g2)>>(uint(bK)%32))&bL)|(g3<<(uint(bI)%32)>>(uint(bJ)%32)+int32(uint32(g3)>>(uint(bK)%32))&bL))
	a = m.M
	if a4 == 0 {
		S = d
		x = w
		y = p
		T = f
		U = dl
		V = h
		W = e
		z = E
		A = 0
		B = aa
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bl:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		goto bm
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bm:
	g8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g8 {
		goto bn
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g9
	if g9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bn:
	ha = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ha {
		goto bo
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb
	if hb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hc {
		goto bp
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hd
	if hd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	he = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < he {
		goto bq
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = hf
	if hf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hg {
		goto br
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hh
	if hh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		goto bs
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bs:
	hk = *(*int32)(unsafe.Add(a, uint32(aS)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = af
	if bM == 0 {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
an:
	if r == 0 {
		goto ao
	}
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ho
	if ho != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bN = 0
	if s == 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(hp <= 1073741823) {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		ak = d
		al = 0
		am = bN
		an = b
		ao = f
		ap = a4
		aq = h
		ar = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ak = d
	al = 0
	am = bN
	an = b
	ao = f
	ap = a4
	aq = h
	ar = e
	goto o
b0:
	dw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hW + 1
dA:
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if a6 != 0 {
		goto dB
	}
	dx = 0
bt:
	a7 = dx
	a8 = dw
	hZ = X
	goto b1
dB:
	hX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hX {
		dx = a6
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hX + 1
	dx = a6
	goto bt
O:
	b1 = bU
	b2 = 0
	b3 = dA
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	goto z
bM:
	mw = *(*int32)(unsafe.Add(a, uint32(b8)))
	cc = dB
	cd = dC
	ce = dD
	cf = dE
	cg = 0
	dH = b8
	dI = mw
	ch = dF
	ci = dG
	goto aw
}
func Fn8190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, jl, b, dB, jm, cy, jn, a3, dC, dD, jo, jp, jq, dE, cz, H int32
	var jr, js, bC, bD, dF, dG, dH, dI, a4, ay, dJ, dK, dL, az, dM, dN int32
	var dO, dP, dQ, dR, cA, cB, bE, aA, dS, jt, ju, jv, dT, dU, e, dV int32
	var I, a5, jw, cC, ac, jx, dW, cD, dX, cE, dY, jy, ad, h, i, dZ int32
	var jz, cF, jA, a6, d0, d1, jB, jC, jD, cG, r, d2, d3, jE, cH, jF int32
	var a7, d4, d5, jG, jH, jI, cI, J, jJ, jK, aB, aC, d6, d7, cJ, cK int32
	var d8, d9, K, ae, bF, bG, ea, L, eb, ec, ed, ee, ef, eg, eh, ei int32
	var ej, jL, jM, jN, jO, N, ek, el, em, en, cL, eo, ep, eq, er, es int32
	var et, eu, ev, ew, bH, ex, ey, ez, bI, eA, eB, eC, bJ, eD, eE, eF int32
	var eG, jP, bK, af, O, jQ, eH, jR, jS, jT, jU, jV, cM, eI, cN, eJ int32
	var jW, eK, cO, eL, jX, jY, cP, bL, jZ, cQ, j0, a8, eM, eN, j1, j2 int32
	var j3, eO, A, j4, j5, a9, ba, eP, eQ, cR, cS, eR, eS, ag, P, bM int32
	var bN, eT, j6, eU, eV, eW, eX, bb, eY, bO, eZ, e0, e1, bP, e2, e3 int32
	var e4, bQ, e5, e6, e7, bR, e8, e9, fa, fb, fc, fd, fe, bc, ff, bS int32
	var fg, fh, fi, fj, fk, fl, fm, cT, fn, d, bT, fo, j7, j8, j9, fp int32
	var ka, cU, kb, bd, fq, fr, kc, kd, ke, fs, cV, ft, fu, fv, fw, fx int32
	var fy, fz, fA, Q, kf, fB, fC, ah, kg, fD, fE, kh, ki, fF, g, fG int32
	var kj, fH, fI, ai, fJ, fK, fL, bU, kk, aj, fM, kl, bV, bW, fN, fO int32
	var fP, fQ, be, aD, fR, fS, fT, bf, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, bX, km, cW, ak, kn, f3, cX, f4, cY, f5, ko, bY, u, v, f6 int32
	var f7, kp, cZ, kq, bg, f8, f9, kr, ks, kt, ga, c0, ku, kv, c1, c2 int32
	var gb, gc, aE, aF, gd, R, kw, kx, aG, aH, ge, gf, c3, c4, gg, gh int32
	var S, bZ, al, b0, gi, aI, gj, gk, c5, gl, gm, gn, c6, c7, gp, f int32
	var c8, gq, gr, gs, gt, ky, c9, kz, bh, gu, gv, kA, kB, kC, gw, da int32
	var gx, w, kD, b1, kE, b2, kF, kG, kH, kI, kJ, kK, kL, kM, kN, db int32
	var am, gy, gz, gA, kO, kP, kQ, b3, gB, gC, gD, b4, gE, dc, kR, kS int32
	var kT, gF, gG, kU, kV, kW, j, gH, gI, gJ, gK, gL, bi, dd, de, gM int32
	var gN, bj, df, s, dg, c, dh, gO, gP, gQ, gR, kX, di, kY, bk, gS int32
	var gT, kZ, k0, k1, dj, gU, gV, k2, k3, bl, gW, gX, gY, gZ, T, k4 int32
	var k5, b5, b6, g0, g1, g2, g3, g4, bm, aJ, g5, g6, an, g7, g8, g9 int32
	var ha, hb, hc, hd, he, k6, U, hf, k7, k8, bn, hg, hh, hi, hj, hk int32
	var hl, hm, k9, bo, hn, dk, B, C, b7, la, ho, hp, dl, lb, lc, V int32
	var dm, ld, hq, le, hr, lf, lg, x, hs, ht, lh, li, aK, aL, hu, hv int32
	var dn, do, hw, hx, ao, b8, b9, bp, hy, bq, hz, hA, hB, hC, hD, dp int32
	var lj, lk, W, dq, ll, hE, lm, hF, ln, lo, y, hG, hH, lp, lq, aM int32
	var aN, hI, hJ, dr, ds, hK, hL, ap, ca, cb, br, hM, bs, hN, hO, hP int32
	var hQ, hR, dt, lr, ls, X, du, lt, hS, lu, hT, lv, lw, z, hU, hV int32
	var lx, ly, aO, aP, hW, hX, dv, dw, hY, hZ, aq, cc, cd, bt, bu, h0 int32
	var h1, h2, h3, h4, h5, lz, lA, lB, lC, aQ, h6, h7, h8, lD, lE, lF int32
	var lG, ce, h9, ia, ib, ic, D, Y, Z, aa, cf, cg, ch, ci, id, cj int32
	var ck, cl, cm, cn, ie, ig, aR, aS, aT, aU, co, ih, ii, E, F, ij int32
	var G, cp, ik, il, cq, im, in, io, aV, aW, aX, ar, lH, ip, lI, lJ int32
	var lK, iq, lL, lM, lN, lO, t, ir, is, it, iu, iv, lP, lQ, lR, lS int32
	var lT, dx, iw, ix, lU, dy, iy, cr, iz, iA, iB, iC, cs, iD, iE, k int32
	var l, n, o, p, q, ct, iF, iG, ab, bv, bw, bx, by, bz, bA, cu int32
	var iH, iI, cv, iJ, iK, cw, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var iV, iW, cx, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, as, at int32
	var au, av, aw, ax, i8, i9, ja, dz, aY, aZ, dA, a0, a1, a2, jb, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk int32
	bB = 0
	jl = m.G0
	b = jl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	dB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[81])))
	cy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[82])))
	jn = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cy, jn)
	a = m.M
	if a3 == bB {
		goto bp
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dC {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dC + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	H = a3
br:
	jr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	js = m.G28
	if jr == js {
		goto bs
	}
	a4 = H
	ay = 0
	dJ = -2147483648
	dK = b + 24
bt:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = Fn7937(m, a4, dK, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	if ay == dL {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto o
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	dR = 1741
	if az != 0 {
		goto bu
	}
	cA = dO
	cB = dR
aq:
	bE = 0
	k = bE
	l = cA
	n = cB
	o = bE
	p = bE
	q = bE
b:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ct == 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iF {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iG
	if iG != 0 {
		ab = b
		bv = k
		bw = l
		bx = n
		by = o
		bz = p
		bA = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	ab = b
	bv = k
	bw = l
	bx = n
	by = o
	bz = p
	bA = q
k:
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if cu == 0 {
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iH {
		goto p
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iI
	if iI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
p:
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if cv == 0 {
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iJ {
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iK
	if iK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cw == 0 {
		goto r
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iL {
		goto r
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iM
	if iM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
r:
	iN = m.G1
	Fn7925(m, iN+37100, bx, iN+2114)
	a = m.M
	dz = ab
	aY = bv
	aZ = bw
	dA = 0
	a0 = by
	a1 = bz
	a2 = bA
ar:
	if a1 == 0 {
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto s
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	if a0 == 0 {
		goto t
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jd {
		goto t
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = je
	if je != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jf {
		goto u
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jg
	if jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if aY == 0 {
		goto v
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jh {
		goto v
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ji
	if ji != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	if aZ == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		goto w
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jk
	if jk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	m.G0 = dz + 32
	return dA
e:
	i8 = m.G5
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < i9 {
		dz = as
		aY = at
		aZ = au
		dA = i8
		a0 = av
		a1 = aw
		a2 = ax
		goto ar
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = i9 + 1
	dz = as
	aY = at
	aZ = au
	dA = ja
	a0 = av
	a1 = aw
	a2 = ax
	goto ar
as:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	as = b
	at = i4
	au = i5
	av = d
	aw = e
	ax = i6
	goto e
bv:
	if aV == 0 {
		goto x
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iO {
		goto x
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iP
	if iP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iQ
	if aW == iQ {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iT
	if aX == iT {
		goto z
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = bY
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iX
	if cx == iX {
		goto A
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iY {
		goto A
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iZ
	if iZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	if v == 0 {
		goto B
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i0 {
		goto B
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i1
	if i1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	if u == 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i2 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i3
	if i3 != 0 {
		as = b
		at = E
		au = F
		av = d
		aw = e
		ax = G
		goto e
	}
	i4 = E
	i5 = F
	i6 = G
	i7 = u
	goto as
bu:
	aA = 0
	dS = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[81])))
	ju = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[83])))
	jv = m.Env.PyDict_SetItem(m, jt, ju, az)
	a = m.M
	if jv < aA {
		k = aA
		l = aA
		n = dR
		o = aA
		p = aA
		q = aA
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e != 0 {
		goto bw
	}
	dV = 0
	ft = 1744
	fu = dV
	fv = dV
bx:
	fw = ft
	fx = fu
	fy = fv
	fz = 0
by:
	fA = 0
	ab = b
	bv = fA
	bw = fA
	bx = fw
	by = fx
	bz = fy
	bA = fz
	goto k
bp:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto au
	}
	jo = m.G15
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, dD, jp)
	a = m.M
	if jq != 0 {
		goto bz
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	cA = dE
	cB = 1741
	goto aq
au:
	cz = Fn7944(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if cz != 0 {
		H = cz
		goto br
	}
	cA = 0
	cB = 1741
	goto aq
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bs:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dF {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dF + 1
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dG + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	a4 = bD
	ay = bC
	dJ = 1
	dK = b + 20
	goto bt
aw:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cp == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ik {
		goto C
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = il
	if il != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	if cq == 0 {
		goto D
	}
	im = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < im {
		goto D
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = in
	if in != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
D:
	io = m.G1
	Fn7925(m, io+37100, ij, io+2114)
	a = m.M
	Fn7926(m, bX, b+12, b+8, b+4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	ar = m.Env.PyTuple_FromArray(m, b+20, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(lH)+64))
	if ip != 0 {
		goto bC
	}
	lI = m.Env.PyObject_Call(m, g, ar, int32(0))
	a = m.M
	t = lI
ax:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		goto ay
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	it = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < it {
		goto az
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iu
	if iu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	if t == iv {
		goto E
	}
	lP = m.G11
	if t == lP {
		goto aA
	}
	lQ = m.G12
	if t == lQ {
		goto aA
	}
	lR = m.G5
	if t != lR {
		goto bD
	}
aA:
	lS = m.G11
	dx = base.B2i32(t == lS)
bE:
	iw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iw {
		goto aB
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ix
	if ix != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	if dx < 0 {
		goto E
	}
	if dx != 0 {
		goto bv
	}
	lU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, lU, aV, aW, aX)
	a = m.M
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
E:
	iy = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bY
	if cr == 0 {
		goto F
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iz {
		goto F
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iA
	if iA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	if v == 0 {
		goto G
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iB {
		goto G
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iC
	if iC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	cs = 1756
	if u == 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iD {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iE
	if iE != 0 {
		k = E
		l = F
		n = cs
		o = d
		p = e
		q = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = E
	l = F
	n = cs
	o = d
	p = e
	q = G
	goto b
f:
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if co == 0 {
		goto H
	}
	ih = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ih {
		goto H
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ii
	if ii != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	E = aR
	F = aS
	ij = aT
	G = aU
	goto aw
aC:
	ie = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ie {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ig
	if ig != 0 {
		aR = cj
		aS = ck
		aT = cl
		aU = cn
		goto f
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	aR = cj
	aS = ck
	aT = cl
	aU = cn
	goto f
I:
	id = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if id == 0 {
		aR = cf
		aS = cg
		aT = ch
		aU = ci
		goto f
	}
	cj = cf
	ck = cg
	cl = ch
	cm = id
	cn = ci
	goto aC
bF:
	f = m.Env.PySet_New(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	c8 = 0
	if f == c8 {
		cf = c8
		cg = c5
		ch = gn
		ci = c8
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gq {
		goto aD
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gr
	if gr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aD:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gs
	gt = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[81])))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[84])))
	kz = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, ky, c9, kz)
	a = m.M
	if bh == gs {
		goto bG
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	w = bh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	kD = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[85])))
	if b1 == 0 {
		goto bJ
	}
	kE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[86])))
	switch b2 + -128 {
	case 0:
		goto bK
	case 1:
		db = b2
		goto J
	case 2:
		goto bL
	default:
	}
	if b2 != 8 {
		db = b2
		goto J
	}
	kF = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, f, w)
	a = m.M
	j = kF
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if j != 0 {
		goto bM
	}
aE:
	gH = 0
	aR = gH
	aS = gH
	aT = 1760
	aU = f
	goto f
K:
	gp = 0
	cf = gp
	cg = c6
	ch = c7
	ci = gp
	goto I
aF:
	kw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kx = m.G28
	if kw == kx {
		goto bN
	}
	S = 0
	bZ = -2147483648
	al = R
	b0 = I
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	aI = Fn7937(m, al, b0, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	if S == gi {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	gl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gl {
		goto aG
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gm
	if gm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gn = 1759
	if aI != 0 {
		goto bF
	}
	c6 = c5
	c7 = gn
	goto K
g:
	gd = 0
	k = gd
	l = aE
	n = aF
	o = d
	p = e
	q = gd
	goto b
aH:
	kf = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[87])))
	ah = m.Env.X_PyType_Lookup(m, fB, fC)
	a = m.M
	if ah == 0 {
		goto bO
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(kg)+136))
	if fD != 0 {
		goto bP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fE {
		g = ah
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fE + 1
	g = ah
aI:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	kj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[88])))
	ai = m.Env.X_PyType_Lookup(m, fH, fI)
	a = m.M
	if ai == fG {
		goto bQ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+136))
	if fK != 0 {
		goto bR
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fL {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fL + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = ai
	fM = fJ
bT:
	kl = m.G28
	if fM == kl {
		goto bU
	}
	be = aj
	aD = 0
	fR = -2147483648
	fS = I
bV:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	bf = Fn7937(m, be, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	if aD == fT {
		goto N
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fU {
		goto N
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fV
	if fV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aJ:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	if bf == fY {
		goto O
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fZ {
		goto aK
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f0
	if f0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aK:
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f1 {
		goto aL
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f2
	if f2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	cW = km
bW:
	ak = *(*int32)(unsafe.Add(a, uint32(cW)))
	if ak == 0 {
		goto bX
	}
	kn = m.G5
	if ak != kn {
		goto bY
	}
bX:
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if f3 != 0 {
		cW = f3
		goto bW
	}
	cX = 0
	bY = cX
	u = cX
	v = cX
bZ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	f7 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[81])))
	cZ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[89])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cZ, kq)
	a = m.M
	if bg == f6 {
		goto b0
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	R = bg
	goto aF
bw:
	I = b + 24
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cC = jw
b2:
	ac = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ac == 0 {
		goto b3
	}
	jx = m.G5
	if ac != jx {
		goto b4
	}
b3:
	dW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if dW != 0 {
		cC = dW
		goto b2
	}
	cD = 0
	ad = cD
	h = cD
	i = cD
b5:
	dZ = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[81])))
	cF = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[90])))
	jA = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jz, cF, jA)
	a = m.M
	if a6 == 0 {
		goto b6
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = d0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	r = a6
b8:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d2
	d3 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[81])))
	cH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[91])))
	jF = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cH, jF)
	a = m.M
	if a7 == d2 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d4 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	J = a7
cb:
	jJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jK = m.G28
	if jJ == jK {
		goto cc
	}
	K = 0
	ae = J
	bF = I
	bG = -2147483648
P:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = Fn7937(m, ae, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if K == ea {
		goto Q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ef
	if L == ef {
		goto l
	}
	eg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+52))
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+56))
	if ei == 0 {
		goto aN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ej == 0 {
		goto aN
	}
	jL = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, r, L)
	a = m.M
	N = jL
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N == 0 {
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ek {
		goto aP
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = el
	if el != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aQ:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	if h == cL {
		goto R
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto R
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if ad == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eq {
		goto S
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = er
	if er != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	if i == 0 {
		d = N
		goto h
	}
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		d = N
		goto h
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		d = N
		goto h
	}
	fn = N
cd:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = fn
h:
	bT = 0
	fo = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[81])))
	j8 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[92])))
	j9 = m.Env.PyDict_SetItem(m, j7, j8, d)
	a = m.M
	if bT <= j9 {
		goto ce
	}
	aE = bT
	aF = 1754
	goto g
b4:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX + 1
cf:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dY {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dY + 1
cg:
	jy = m.Env.PyException_GetTraceback(m, ac)
	a = m.M
	ad = ac
	h = cE
	i = jy
	goto b5
i:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH == ew {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
T:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bI == ez {
		goto U
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eA {
		goto U
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eB
	if eB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
U:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eC
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ == eC {
		goto V
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eD {
		goto V
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE
	if eE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
V:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	jP = m.G46
	bK = 1747
	if eG == eF {
		bc = bK
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	O = *(*int32)(unsafe.Add(a, uint32(jP)))
	if af == O {
		goto W
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if eH&67108864 == 0 {
		goto ch
	}
	jR = Fn7942(m, af, O)
	a = m.M
	cP = jR
aR:
	if cP == 0 {
		bc = bK
		goto j
	}
W:
	bL = m.G1
	Fn7925(m, bL+37100, 1747, bL+2114)
	a = m.M
	Fn7926(m, a5, b, b+4, b+12)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[81])))
	cQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[93])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cQ, j0)
	a = m.M
	if a8 == 0 {
		goto ci
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		A = a8
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eM + 1
	A = a8
aS:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j5 = m.G28
	if j4 == j5 {
		goto cj
	}
	ag = A
	P = 0
	bM = -2147483648
	bN = I
X:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	j6 = Fn7937(m, ag, bN, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	if P == eT {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bb == 0 {
		goto Z
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if bO == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bP == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e4
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ == e4 {
		goto ac
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ad
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	if bR == e8 {
		goto ad
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		goto ad
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fa
	if fa != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ad:
	if h == 0 {
		goto ae
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	if i == 0 {
		d = bb
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fd {
		d = bb
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	if fe == 0 {
		fn = bb
		goto cd
	}
	d = bb
	goto h
b6:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ck
	}
	jB = m.G15
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_GivenExceptionMatches(m, d1, jC)
	a = m.M
	if jD == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	cG = Fn7944(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	if cG == 0 {
		goto i
	}
	r = cG
	goto b8
l:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto i
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
b9:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto aU
	}
	jG = m.G15
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, d5, jH)
	a = m.M
	if jI != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto l
aU:
	cI = Fn7944(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI == 0 {
		goto l
	}
	J = cI
	goto cb
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
cc:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6 + 1
cm:
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7 + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	cJ = 1
	cK = b + 20
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		K = aB
		ae = aC
		bF = cK
		bG = cJ
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = aB
	ae = aC
	bF = cK
	bG = cJ
	goto P
aN:
	if eh == 0 {
		goto co
	}
	jM = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if jM != 0 {
		jN = Fn8031(m, r, L)
		a = m.M
		N = jN
		goto aO
	}
co:
	jO = Fn8032(m, r, L)
	a = m.M
	N = jO
	goto aO
j:
	ff = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ad
	if bS == 0 {
		goto af
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
af:
	if h == 0 {
		goto ag
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fk = 0
	if i == fk {
		goto ah
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	cT = 0
	k = cT
	l = fk
	n = bc
	o = cT
	p = e
	q = cT
	goto b
ch:
	jS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+84))
	if -1 < jT {
		goto m
	}
	if -1 < eH {
		goto m
	}
	jU = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if jU&1073741824 == 0 {
		goto m
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if jV&64 == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if cM == 0 {
		goto cp
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if eI < 1 {
		bc = bK
		goto j
	}
	cN = cM + 16
	eJ = eI
cq:
	jW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if jW == O {
		goto W
	}
	eK = eJ + -1
	if eK == 0 {
		bc = bK
		goto j
	}
	cN = cN + 4
	eJ = eK
	goto cq
m:
	jY = m.Env.PyErr_GivenExceptionMatches(m, af, O)
	a = m.M
	cP = jY
	goto aR
cp:
	cO = af
cr:
	if cO == 0 {
		goto cs
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if eL != O {
		cO = eL
		goto cr
	}
	goto W
cs:
	jX = m.G18
	cP = base.B2i32(O == jX)
	goto aR
Z:
	bc = 1752
	goto j
ci:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto ct
	}
	j1 = m.G15
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, eN, j2)
	a = m.M
	if j3 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eO = Fn7944(m, cQ)
	a = m.M
	if eO == 0 {
		goto Z
	}
	A = eO
	goto aS
cj:
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eP {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = eP + 1
cu:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eQ + 1
cv:
	cR = 1
	cS = b + 20
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		ag = a9
		P = ba
		bM = cR
		bN = cS
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ag = a9
	P = ba
	bM = cR
	bN = cS
	goto X
ce:
	fp = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[81])))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[83])))
	kb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cU, kb)
	a = m.M
	if bd == 0 {
		goto cw
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fq {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fq + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd
	Q = bd
	goto aH
cw:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto aV
	}
	kc = m.G15
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fr, kd)
	a = m.M
	if ke != 0 {
		goto cy
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs
	fw = 1756
	fx = d
	fy = e
	fz = fs
	goto by
aV:
	cV = Fn7944(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	if cV != 0 {
		Q = cV
		goto aH
	}
	ft = 1756
	fu = d
	fv = e
	goto bx
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
bP:
	fF = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, ah, Q, fB)
	a = m.M
	if fF != 0 {
		g = fF
		goto aI
	}
	aE = bT
	aF = 1756
	goto g
bO:
	kh = m.G4
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	m.Env.PyErr_SetObject(m, ki, fC)
	a = m.M
	aE = bT
	aF = 1756
	goto g
O:
	c1 = 0
	c2 = 1756
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		aE = c1
		aF = c2
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		aE = c1
		aF = c2
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = c1
	aF = c2
	goto g
bQ:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto O
bR:
	bU = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, ai, Q, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	if bU == 0 {
		goto O
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aj = bU
	fM = kk
	goto bT
bU:
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fN {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fN + 1
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fO {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fO + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	fP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fP {
		goto aW
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fQ
	if fQ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	be = bW
	aD = bV
	fR = 1
	fS = b + 20
	goto bV
bY:
	f4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4 + 1
cB:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cC:
	ko = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bY = ak
	u = ko
	v = cY
	goto bZ
b0:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aX
	}
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, f9, ks)
	a = m.M
	if kt != 0 {
		goto cD
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	c6 = ga
	c7 = 1759
	goto K
aX:
	c0 = Fn7944(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	if c0 != 0 {
		R = c0
		goto aF
	}
	c6 = 0
	c7 = 1759
	goto K
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bN:
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge + 1
cE:
	gf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	c3 = 1
	c4 = b + 20
	gg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gg {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gh
	if gh != 0 {
		S = aG
		bZ = c3
		al = aH
		b0 = c4
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = aG
	bZ = c3
	al = aH
	b0 = c4
	goto L
c:
	cf = Y
	cg = Z
	ch = aa
	ci = f
	goto I
bG:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto aY
	}
	kA = m.G15
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, gv, kB)
	a = m.M
	if kC != 0 {
		goto cG
	}
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = gw
cH:
	Y = 0
	Z = gx
	aa = 1760
	goto c
aY:
	da = Fn7944(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	if da != 0 {
		w = da
		goto bI
	}
	gx = 0
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
bM:
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gI {
		goto aZ
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gJ
	if gJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gK {
		goto a0
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gL
	if gL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	bi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if bi != 0 {
		goto cI
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dd
	E = dd
	F = dd
	ij = 1761
	G = f
	goto aw
bK:
	kW = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, f, b+16, 1)
	a = m.M
	j = kW
	goto d
ai:
	gD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gE = b + 24
	dc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
	if dc != kR {
		goto cJ
	}
	gF = 24
cK:
	gG = *(*int32)(unsafe.Add(a, uint32(b4+gF)))
	if gG == 0 {
		goto a1
	}
	kU = m.T0[gG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b4, gE, -2147483646, 0)
	a = m.M
	j = kU
	goto d
J:
	if db&1 == 0 {
		goto ai
	}
	am = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if am == 0 {
		goto aE
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gy + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = w
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[85])))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[86]))))
	if kO&2 == 0 {
		goto cM
	}
	kP = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, f, am, 0)
	a = m.M
	b3 = kP
cN:
	gB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gB {
		j = b3
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gC
	if gC != 0 {
		j = b3
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	j = b3
	goto d
bJ:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[94])))
	if kI != 0 {
		goto ai
	}
	kJ = Fn8191(m)
	a = m.M
	if kJ < 0 {
		goto aE
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[85])))
	if kL == 0 {
		goto ai
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[86])))
	db = kN
	goto J
bL:
	kG = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+16, 1, 0)
	a = m.M
	j = kG
	goto d
cM:
	kQ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	b3 = kQ
	goto cN
a1:
	kV = m.Env.PyObject_VectorcallDict(m, b4, gE, int32(-2147483646), int32(0))
	a = m.M
	j = kV
	goto d
cJ:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+85)))
	if kS&8 == 0 {
		goto a1
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dc)+28))
	gF = kT
	goto cK
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	de = m.Env.PyIter_Next(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	if de != 0 {
		goto cO
	}
	gM = 0
	B = gM
	C = gM
	b7 = bi
cP:
	la = Fn8060(m)
	a = m.M
	if la == 0 {
		goto cQ
	}
	Y = B
	Z = C
	aa = 1761
	goto c
cO:
	gN = 0
	df = gN
	dg = gN
	dh = de
	bj = df
	s = dg
	c = dh
cR:
	if bj == 0 {
		goto aj
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gO {
		goto aj
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gP
	if gP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if c != d {
		goto cS
	}
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[81])))
	di = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[91])))
	kY = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kX, di, kY)
	a = m.M
	if bk == gQ {
		goto cT
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gS + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	T = bk
cV:
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k5 = m.G28
	if k4 == k5 {
		goto cW
	}
	g4 = -2147483648
	bm = T
	aJ = 0
	g5 = I
cX:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	an = Fn7937(m, bm, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if aJ == g6 {
		goto ak
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g7 {
		goto ak
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g8
	if g8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a2:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hb
	if an == hb {
		goto a3
	}
	if s == 0 {
		goto al
	}
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto al
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	k6 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if U == 0 {
		goto cZ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hf + 1
c0:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[97])))
	bn = m.Env.PyObject_VectorcallMethod(m, k8, b+20, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hg {
		goto a4
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hh
	if hh != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bn != 0 {
		goto c1
	}
cZ:
	Y = c
	Z = an
	aa = 1767
	goto c
a3:
	Y = c
	Z = s
	aa = 1766
	goto c
c2:
	Y = c
	Z = an
	aa = 1768
	goto c
n:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dk = m.Env.PyIter_Next(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if dk == 0 {
		B = c
		C = bo
		b7 = hn
		goto cP
	}
	df = c
	dg = bo
	dh = dk
	bj = df
	s = dg
	c = dh
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gU + 1
c3:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gV
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, k3, b+20, int32(-2147483647), gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bl
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto a6
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if bl != 0 {
		goto c4
	}
	Y = c
	Z = s
	aa = 1771
	goto c
cT:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto a7
	}
	kZ = m.G15
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, gT, k0)
	a = m.M
	if k1 != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Y = c
	Z = s
	aa = 1766
	goto c
a7:
	dj = Fn7944(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	if dj != 0 {
		T = dj
		goto cV
	}
	goto a3
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c4:
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		bo = s
		goto n
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		bo = s
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	bo = s
	goto n
cW:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < g0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = g0 + 1
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = g1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	g2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g2 {
		goto a8
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g3
	if g3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a8:
	g4 = 1
	bm = b6
	aJ = b5
	g5 = b + 20
	goto cX
c1:
	hk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hk {
		goto a9
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl
	if hl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a9:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	k9 = m.Env.PyDict_SetItem(m, e, an, c)
	a = m.M
	if k9 < hm {
		goto c2
	}
	bo = an
	goto n
cQ:
	ho = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ho {
		goto ba
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hp
	if hp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ba:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[98])))
	V = Fn7929(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	dm = 1773
	if V == dl {
		D = dm
		goto a
	}
	ld = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[99])))
	le = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if hr == 0 {
		goto c8
	}
	lf = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, V, hq)
	a = m.M
	x = lf
c9:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x == 0 {
		D = dm
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	li = m.G28
	if lh == li {
		goto da
	}
	ao = x
	b8 = -2147483648
	b9 = I
	bp = 0
am:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	bq = Fn7937(m, ao, b9, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	Fn7909(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hz {
		goto bc
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hA
	if hA != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bc:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = hB
	if bq == hB {
		D = dm
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hC {
		goto bd
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hD
	if hD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bd:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[90])))
	W = Fn7929(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	dq = 1774
	if W == dp {
		D = dq
		goto a
	}
	ll = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[99])))
	lm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if hF == 0 {
		goto db
	}
	ln = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, W, hE)
	a = m.M
	y = ln
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		D = dq
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto be
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lq = m.G28
	if lp == lq {
		goto dd
	}
	ap = y
	ca = -2147483648
	cb = I
	br = 0
an:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = Fn7937(m, ap, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	Fn7909(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hN {
		goto bf
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hO
	if hO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	if bs == hP {
		D = dq
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hQ {
		goto bg
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hR
	if hR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bg:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[90])))
	X = Fn7929(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	du = 1775
	if X == dt {
		D = du
		goto a
	}
	lt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[100])))
	lu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if hT == 0 {
		goto de
	}
	lv = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, X, hS)
	a = m.M
	z = lv
df:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if z == 0 {
		D = du
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hU {
		goto bh
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hV
	if hV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ly = m.G28
	if lx == ly {
		goto dg
	}
	aq = z
	cc = -2147483647
	cd = I
	bt = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bu = Fn7937(m, aq, cd, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	Fn7909(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h0 {
		goto bi
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h1
	if h1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h2
	if bu == h2 {
		D = du
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bj:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h5
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[101])))
	if lA == h5 {
		goto bk
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[90])))
	aQ = Fn7929(m, lC)
	a = m.M
	if aQ == 0 {
		goto bl
	}
	h6 = m.Env.PyObject_Size(m, aQ)
	a = m.M
	if h6 != -1 {
		goto dh
	}
	cj = B
	ck = C
	cl = 1776
	cm = aQ
	cn = f
	goto aC
a:
	Y = B
	Z = C
	aa = D
	goto c
c8:
	lg = m.Env.PyObject_GetAttr(m, V, hq)
	a = m.M
	x = lg
	goto c9
da:
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hu + 1
di:
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hv + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	dn = 1
	do = b + 20
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hw {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hx
	if hx != 0 {
		ao = aL
		b8 = dn
		b9 = do
		bp = aK
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ao = aL
	b8 = dn
	b9 = do
	bp = aK
	goto am
db:
	lo = m.Env.PyObject_GetAttr(m, W, hE)
	a = m.M
	y = lo
	goto dc
dd:
	aM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hI {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hI + 1
dk:
	hJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hJ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	dr = 1
	ds = b + 20
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		ap = aN
		ca = dr
		cb = ds
		br = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ap = aN
	ca = dr
	cb = ds
	br = aM
	goto an
de:
	lw = m.Env.PyObject_GetAttr(m, X, hS)
	a = m.M
	z = lw
	goto df
dg:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hW + 1
dm:
	hX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hX + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	dv = 2
	dw = b + 20
	hY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hY {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hZ
	if hZ != 0 {
		aq = aP
		cc = dv
		cd = dw
		bt = aO
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aq = aP
	cc = dv
	cd = dw
	bt = aO
	goto ao
bl:
	aR = B
	aS = C
	aT = 1776
	aU = f
	goto f
bk:
	Fn7909(m, v)
	a = m.M
	Fn7909(m, bY)
	a = m.M
	Fn7909(m, u)
	a = m.M
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[102])))
	ce = Fn7938(m, g, lG, 0)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h9 {
		goto bm
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ia
	if ia != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bm:
	if ce != 0 {
		goto do
	}
	k = B
	l = C
	n = 1756
	o = d
	p = e
	q = f
	goto b
dh:
	h7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h7 {
		goto bn
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h8
	if h8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if h6 == 1 {
		goto bk
	}
	lD = m.G50
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	Fn8051(m, lE, 0)
	a = m.M
	goto bl
do:
	ib = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ib {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic
	if ic != 0 {
		as = b
		at = B
		au = C
		av = d
		aw = e
		ax = f
		goto e
	}
	i4 = B
	i5 = C
	i6 = f
	i7 = ce
	goto as
bC:
	lJ = m.G1
	lK = m.Env.Py_EnterRecursiveCall(m, lJ+9520)
	a = m.M
	if lK != 0 {
		goto bo
	}
	iq = m.T0[ip].(func(*base.Module, int32, int32, int32) int32)(m, g, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iq != 0 {
		t = iq
		goto ax
	}
	lL = m.Env.PyErr_Occurred(m)
	a = m.M
	if lL != 0 {
		goto bo
	}
	lM = m.G1
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+36487)
	a = m.M
bo:
	t = 0
	goto ax
bD:
	lT = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	dx = lT
	goto bE
}
func Fn8522(m *base.Module) int32 {
	a := m.M
	var ch, b, aM, c, af, ci, cj, ck, cl, cm, aN, ag, cn, co, cp, cq int32
	var cr, aO, ah, cs, ct, cu, cv, cw, aP, t, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aQ, ai, cI, cJ, cK, cL, cM, aR, aj, cN, cO int32
	var cP, cQ, cR, aS, aT, aI, cS, cT, cU, cV, aU, ak, cW, cX, cY, cZ int32
	var c0, aV, L, c1, c2, c3, c4, c5, c6, c7, aW, E, c8, c9, da, aX int32
	var db, dc, dd, de, aY, N, df, dg, dh, di, dj, dk, dl, aZ, x, dm int32
	var dn, do, dp, a0, dq, dr, ds, dt, a1, y, du, dv, dw, dx, a2, dy int32
	var dz, dA, dB, a3, al, dC, dD, dE, dF, dG, a4, am, dH, dI, dJ, dK int32
	var dL, a5, F, dM, a6, dN, dO, dP, dQ, dR, dS, a7, an, dT, a8, dU int32
	var dV, dW, a9, n, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var ba, o, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, bb, p int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, bc, q, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, bd, O, eJ, eK, eL, eM int32
	var eN, eO, eP, be, P, eQ, eR, eS, eT, eU, eV, eW, bf, ao, eX, eY int32
	var eZ, e0, e1, bg, Z, e2, e3, e4, e5, e6, e7, bh, aa, e8, e9, fa int32
	var fb, fc, fd, bi, ap, fe, ff, fg, fh, fi, bj, aq, fj, fk, fl, fm int32
	var fn, bk, ar, fo, fp, fq, fr, fs, bl, Q, ft, fu, fv, fw, fx, fy int32
	var fz, bm, h, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, bn, u, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bo, R int32
	var fZ, f0, f1, f2, f3, f4, f5, bp, z, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, bq, A, gf, gg, gh, gi, gj, gk, gl, gm, gn, br, r, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bs, ab, gB, gC, gD int32
	var gE, gF, gG, bt, j, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, bu, k, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, bv, l, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int32
	var bw, s, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, bx, B int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, by, d, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, bz int32
	var i, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, bA int32
	var as, id, ie, ig, ih, ii, bB, v, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, bC, S, iu, iv, iw, ix, iy, iz, iA, bD, f, iB, iC int32
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bE, e, iQ int32
	var iR, iS, iT, iU, iV, iW, iX, iY, aJ, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, bF, T, i9, ja, jb, jc, jd, je, jf, bG, ac, jg, jh int32
	var ji, jj, jk, jl, bH, at, jm, jn, jo, jp, jq, bI, U, jr, js, jt int32
	var ju, jv, jw, jx, bJ, G, jy, jz, jA, jB, jC, jD, jE, jF, bK, C int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, bL, au, jP, jQ, jR, jS, jT int32
	var bM, w, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, bN, g, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, bO, av, kj int32
	var kk, kl, km, kn, bP, aw, ko, kp, kq, kr, ks, bQ, ax, kt, ku, kv int32
	var kw, kx, bR, ay, ky, kz, kA, kB, kC, bS, H, kD, kE, kF, kG, kH int32
	var kI, kJ, kK, bT, az, kL, kM, kN, kO, kP, bU, I, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, bV, aA, kY, kZ, k0, k1, k2, bW, V, k3, k4, k5 int32
	var k6, k7, k8, k9, bX, aB, la, lb, lc, ld, le, bY, W, lf, lg, lh int32
	var li, lj, lk, ll, bZ, aC, lm, ln, lo, lp, lq, b0, X, lr, ls, lt int32
	var lu, lv, lw, lx, b1, ad, ly, lz, lA, lB, lC, lD, b2, D, lE, lF int32
	var lG, lH, lI, lJ, lK, lL, lM, b3, aD, lN, lO, lP, lQ, lR, b4, J int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, b5, aE, l0, l1, l2, l3, l4, b6 int32
	var K, l5, l6, l7, l8, l9, ma, mb, mc, b7, aF, md, me, mf, mg, mh int32
	var b8, ae, mi, mj, mk, ml, mm, mn, b9, aG, mo, mp, mq, mr, ms, ca int32
	var Y, mt, mu, mv, mw, mx, my, mz, cb, cc, cd, aK, ce, aL, cf, cg int32
	var aH int32
	var mA, mB int64
	ch = m.G0
	b = ch - 416
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aH = aM
		goto b
	}
	af = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[106])))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	aN = Fn8556(m, b+332, b+336, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[108]))) = aN
	if aN == 0 {
		goto a
	}
	ag = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	cr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	aO = Fn8556(m, b+328, b+336, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111]))) = aO
	if aO == 0 {
		goto a
	}
	ah = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[105])))
	cv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[106])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[110])))
	aP = Fn8556(m, b+324, b+336, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[113]))) = aP
	if aP == 0 {
		goto a
	}
	t = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[121])))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cH
	aQ = Fn8556(m, b+320, b+336, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124]))) = aQ
	if aQ == 0 {
		goto a
	}
	ai = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	cL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[127])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[128])))
	aR = Fn8556(m, b+316, b+336, cK, cL, cM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[129]))) = aR
	if aR == 0 {
		goto a
	}
	aj = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[131])))
	aS = Fn8556(m, b+312, b+336, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[132]))) = aS
	if aS == 0 {
		goto a
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aT
	aI = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[134])))
	cV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[135])))
	aU = Fn8556(m, b+308, b+336, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[136]))) = aU
	if aU == aT {
		goto a
	}
	ak = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	aV = Fn8556(m, b+304, b+336, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[141]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105])))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	aW = Fn8556(m, b+300, b+336, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145]))) = aW
	if aW == 0 {
		goto a
	}
	E = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = da
	aX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aX
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	aY = Fn8556(m, b+296, b+336, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150]))) = aY
	if aY == 0 {
		goto a
	}
	N = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[105])))
	dk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	dl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	aZ = Fn8556(m, b+292, b+336, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156]))) = aZ
	if aZ == 0 {
		goto a
	}
	x = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dp
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	a1 = Fn8556(m, b+288, b+336, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162]))) = a1
	if a1 == 0 {
		goto a
	}
	y = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dx
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a2
	dy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	a3 = Fn8556(m, b+284, b+336, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[105])))
	dF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[167])))
	dG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[168])))
	a4 = Fn8556(m, b+280, b+336, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[169]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[171])))
	dL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[168])))
	a5 = Fn8556(m, b+276, b+336, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172]))) = a5
	if a5 == 0 {
		goto a
	}
	F = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dM
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a6
	dN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178])))
	a7 = Fn8556(m, b+272, b+336, dR, a6, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179]))) = a7
	if a7 == 0 {
		goto a
	}
	an = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dT
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = a8
	dU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[105])))
	dW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[182])))
	a9 = Fn8556(m, b+268, b+336, dV, a8, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[183]))) = a9
	if a9 == 0 {
		goto a
	}
	n = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d8
	ba = Fn8556(m, b+264, b+336, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192]))) = ba
	if ba == 0 {
		goto a
	}
	o = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	ei = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	bb = Fn8556(m, b+260, b+336, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199]))) = bb
	if bb == 0 {
		goto a
	}
	p = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = el
	em = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = em
	en = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	ev = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	ew = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ew
	bc = Fn8556(m, b+256, b+336, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201]))) = bc
	if bc == 0 {
		goto a
	}
	q = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eI
	bd = Fn8556(m, b+252, b+336, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203]))) = bd
	if bd == 0 {
		goto a
	}
	O = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[206])))
	eP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	be = Fn8556(m, b+248, b+336, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[208]))) = be
	if be == 0 {
		goto a
	}
	P = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[105])))
	eV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[210])))
	eW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[211])))
	bf = Fn8556(m, b+244, b+336, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[212]))) = bf
	if bf == 0 {
		goto a
	}
	ao = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[214])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[215])))
	bg = Fn8556(m, b+240, b+336, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[216]))) = bg
	if bg == 0 {
		goto a
	}
	Z = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[105])))
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[219])))
	e7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
	bh = Fn8556(m, b+236, b+336, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[220]))) = bh
	if bh == 0 {
		goto a
	}
	aa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[223])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[224])))
	bi = Fn8556(m, b+232, b+336, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[225]))) = bi
	if bi == 0 {
		goto a
	}
	ap = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[227])))
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[228])))
	bj = Fn8556(m, b+228, b+336, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[229]))) = bj
	if bj == 0 {
		goto a
	}
	aq = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[105])))
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[227])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[231])))
	bk = Fn8556(m, b+224, b+336, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[232]))) = bk
	if bk == 0 {
		goto a
	}
	ar = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[105])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[227])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	bl = Fn8556(m, b+220, b+336, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[234]))) = bl
	if bl == 0 {
		goto a
	}
	Q = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[239])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[240])))
	bm = Fn8556(m, b+216, b+336, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[241]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	bn = Fn8556(m, b+212, b+336, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253]))) = bn
	if bn == 0 {
		goto a
	}
	u = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	fW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fY
	bo = Fn8556(m, b+208, b+336, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257]))) = bo
	if bo == 0 {
		goto a
	}
	R = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[260])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[261])))
	bp = Fn8556(m, b+204, b+336, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[262]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	gd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	ge = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	bq = Fn8556(m, b+200, b+336, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269]))) = bq
	if bq == 0 {
		goto a
	}
	A = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	gm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[274])))
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[275])))
	br = Fn8556(m, b+196, b+336, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[276]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[280])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gA
	bs = Fn8556(m, b+192, b+336, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282]))) = bs
	if bs == 0 {
		goto a
	}
	ab = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[105])))
	gF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[285])))
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[286])))
	bt = Fn8556(m, b+188, b+336, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[287]))) = bt
	if bt == 0 {
		goto a
	}
	j = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289])))
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[290])))
	bu = Fn8556(m, b+184, b+336, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291]))) = bu
	if bu == 0 {
		goto a
	}
	k = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	bv = Fn8556(m, b+180, b+336, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296]))) = bv
	if bv == 0 {
		goto a
	}
	l = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	hi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300])))
	hj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	bw = Fn8556(m, b+176, b+336, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302]))) = bw
	if bw == 0 {
		goto a
	}
	s = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	ht = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	hu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	hv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hv
	bx = Fn8556(m, b+172, b+336, hs, ht, hu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306]))) = bx
	if bx == 0 {
		goto a
	}
	B = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	hD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[308])))
	hE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[309])))
	by = Fn8556(m, b+168, b+336, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[310]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hK
	mA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mA
	hL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	hX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY
	bz = Fn8556(m, b+164, b+336, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324]))) = bz
	if bz == 0 {
		goto a
	}
	i = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	ib = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330])))
	ic = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	bA = Fn8556(m, b+160, b+336, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332]))) = bA
	if bA == 0 {
		goto a
	}
	as = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105])))
	ih = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[334])))
	ii = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[335])))
	bB = Fn8556(m, b+156, b+336, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[336]))) = bB
	if bB == 0 {
		goto a
	}
	v = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = il
	im = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = im
	in = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = in
	io = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[342])))
	is = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[343])))
	it = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = it
	bC = Fn8556(m, b+152, b+336, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[345]))) = bC
	if bC == 0 {
		goto a
	}
	S = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	iz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[347])))
	iA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[348])))
	bD = Fn8556(m, b+148, b+336, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[349]))) = bD
	if bD == 0 {
		goto a
	}
	f = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	iO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[359])))
	iP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360])))
	bE = Fn8556(m, b+144, b+336, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361]))) = bE
	if bE == 0 {
		goto a
	}
	e = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = iY
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aJ
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i8
	bF = Fn8556(m, b+140, b+336, i5, i6, i7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371]))) = bF
	if bF == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[373])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[374])))
	bG = Fn8556(m, b+136, b+336, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[375]))) = bG
	if bG == 0 {
		goto a
	}
	ac = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	jk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[378])))
	jl = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[379])))
	bH = Fn8556(m, b+132, b+336, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[380]))) = bH
	if bH == 0 {
		goto a
	}
	at = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[105])))
	jp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[382])))
	jq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[383])))
	bI = Fn8556(m, b+128, b+336, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[384]))) = bI
	if bI == 0 {
		goto a
	}
	U = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	jw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[386])))
	jx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[387])))
	bJ = Fn8556(m, b+124, b+336, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[388]))) = bJ
	if bJ == 0 {
		goto a
	}
	G = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	jE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[390])))
	jF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[391])))
	bK = Fn8556(m, b+120, b+336, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[392]))) = bK
	if bK == 0 {
		goto a
	}
	C = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[395])))
	jO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[396])))
	bL = Fn8556(m, b+116, b+336, jM, jN, jO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[397]))) = bL
	if bL == 0 {
		goto a
	}
	au = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[105])))
	jS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[399])))
	jT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[400])))
	bM = Fn8556(m, b+112, b+336, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[401]))) = bM
	if bM == 0 {
		goto a
	}
	w = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = jW
	mB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = mB
	jX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[406])))
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[407])))
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j3
	bN = Fn8556(m, b+108, b+336, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[409]))) = bN
	if bN == 0 {
		goto a
	}
	g = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[418])))
	ki = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[419])))
	bO = Fn8556(m, b+104, b+336, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[420]))) = bO
	if bO == 0 {
		goto a
	}
	av = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[105])))
	km = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[422])))
	kn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[423])))
	bP = Fn8556(m, b+100, b+336, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[424]))) = bP
	if bP == 0 {
		goto a
	}
	aw = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[105])))
	kr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[426])))
	ks = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[427])))
	bQ = Fn8556(m, b+96, b+336, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[428]))) = bQ
	if bQ == 0 {
		goto a
	}
	ax = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	kw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[430])))
	kx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[431])))
	bR = Fn8556(m, b+92, b+336, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[432]))) = bR
	if bR == 0 {
		goto a
	}
	ay = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	kB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[434])))
	kC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[435])))
	bS = Fn8556(m, b+88, b+336, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[436]))) = bS
	if bS == 0 {
		goto a
	}
	H = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	kJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[440])))
	kK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[441])))
	bT = Fn8556(m, b+84, b+336, kI, kJ, kK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[442]))) = bT
	if bT == 0 {
		goto a
	}
	az = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[105])))
	kO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[444])))
	kP = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[435])))
	bU = Fn8556(m, b+80, b+336, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[445]))) = bU
	if bU == 0 {
		goto a
	}
	I = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	kW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[448])))
	kX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[449])))
	bV = Fn8556(m, b+76, b+336, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[450]))) = bV
	if bV == 0 {
		goto a
	}
	aA = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[453])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[435])))
	bW = Fn8556(m, b+72, b+336, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[454]))) = bW
	if bW == 0 {
		goto a
	}
	V = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[105])))
	k8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[457])))
	k9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[458])))
	bX = Fn8556(m, b+68, b+336, k7, k8, k9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[459]))) = bX
	if bX == 0 {
		goto a
	}
	aB = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[105])))
	ld = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[461])))
	le = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[462])))
	bY = Fn8556(m, b+64, b+336, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[463]))) = bY
	if bY == 0 {
		goto a
	}
	W = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[105])))
	lk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[466])))
	ll = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[467])))
	bZ = Fn8556(m, b+60, b+336, lj, lk, ll, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[468]))) = bZ
	if bZ == 0 {
		goto a
	}
	aC = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105])))
	lp = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[470])))
	lq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[435])))
	b0 = Fn8556(m, b+56, b+336, lo, lp, lq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[471]))) = b0
	if b0 == 0 {
		goto a
	}
	X = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	lw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[473])))
	lx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[474])))
	b1 = Fn8556(m, b+52, b+336, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[475]))) = b1
	if b1 == 0 {
		goto a
	}
	ad = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[105])))
	lC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[478])))
	lD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[479])))
	b2 = Fn8556(m, b+48, b+336, lB, lC, lD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[480]))) = b2
	if b2 == 0 {
		goto a
	}
	D = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	lL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[483])))
	lM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[484])))
	b3 = Fn8556(m, b+44, b+336, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[485]))) = b3
	if b3 == 0 {
		goto a
	}
	aD = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[105])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[487])))
	lR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[488])))
	b4 = Fn8556(m, b+40, b+336, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[489]))) = b4
	if b4 == 0 {
		goto a
	}
	J = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	lY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[491])))
	lZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[492])))
	b5 = Fn8556(m, b+36, b+336, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[493]))) = b5
	if b5 == 0 {
		goto a
	}
	aE = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[105])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[495])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[496])))
	b6 = Fn8556(m, b+32, b+336, l2, l3, l4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[497]))) = b6
	if b6 == 0 {
		goto a
	}
	K = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[105])))
	mb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[500])))
	mc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[501])))
	b7 = Fn8556(m, b+28, b+336, ma, mb, mc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[502]))) = b7
	if b7 == 0 {
		goto a
	}
	aF = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = md
	me = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[105])))
	mg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[504])))
	mh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[435])))
	b8 = Fn8556(m, b+24, b+336, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[505]))) = b8
	if b8 == 0 {
		goto a
	}
	ae = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	mm = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[508])))
	mn = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[509])))
	b9 = Fn8556(m, b+20, b+336, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[510]))) = b9
	if b9 == 0 {
		goto a
	}
	aG = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	mr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[513])))
	ms = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[488])))
	ca = Fn8556(m, b+16, b+336, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[514]))) = ca
	if ca == 0 {
		goto a
	}
	Y = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	my = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[516])))
	mz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[517])))
	cb = Fn8556(m, b+12, b+336, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[518]))) = cb
	if cb == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		aH = 0
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	aK = 0
	if cd == aK {
		cg = aK
		goto c
	}
	aH = aK
b:
	m.G0 = b + 416
	return aH
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aH = cg
	goto b
a:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		aH = aM
		goto b
	}
	aL = -1
	cf = ce + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		aH = aL
		goto b
	}
	cg = aL
	goto c
}
func Fn9086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kg, b, eE, kh, cP, ki, a8, eF, eG, kj, kk, kl, eH, A, km, eI int32
	var kn, eJ, ko, kp, B, y, eK, eL, kq, kr, cQ, cR, eM, eN, eO, eP int32
	var a9, eQ, aD, eR, eS, e, eT, eU, eV, eW, ks, kt, ku, eX, cS, eY int32
	var eZ, e0, kv, kw, kx, ky, kz, kA, e1, e2, cT, e3, e4, kB, ba, d int32
	var e5, kC, cU, kD, bb, e6, kE, e7, e8, kF, kG, kH, cV, kI, bc, cW int32
	var e9, kJ, kK, fa, kL, cX, kM, bd, fb, fc, kN, kO, kP, fd, f, be int32
	var kQ, fe, kR, kS, kT, kU, ff, kV, bf, cY, fg, cZ, fh, fi, fj, fk int32
	var bg, c0, fl, c1, c2, c3, kW, kX, c4, fm, kY, c5, fn, kZ, fo, fp int32
	var C, k0, k1, k2, k3, k4, co, fq, fr, k5, k6, k7, fs, k8, k9, ft int32
	var la, lb, lc, ld, le, fu, lf, lg, lh, li, D, lj, lk, ll, lm, ln int32
	var cp, fv, fw, ak, fx, lo, lp, bh, fy, cq, s, fz, fA, fB, lq, c6 int32
	var lr, bi, fC, fD, ls, lt, lu, fE, ao, c7, fF, fG, fH, fI, lv, c8 int32
	var lw, bj, fJ, fK, lx, ly, lz, fL, t, fM, lA, lB, aE, c9, fN, fO int32
	var fP, lC, lD, lE, lF, lG, lH, lI, lJ, fQ, fR, lK, aF, bk, fS, fT int32
	var fU, fV, i, fW, lL, da, lM, bl, fX, fY, lN, lO, lP, fZ, u, f0 int32
	var lQ, lR, aG, db, f1, f2, f3, lS, lT, lU, lV, lW, lX, lY, lZ, f4 int32
	var f5, l2, aH, al, h, f6, f7, l3, ap, l4, f8, l5, l6, l7, bm, dc int32
	var f9, dd, ga, gb, gc, gd, bn, ge, de, df, dg, l8, l9, dh, gf, ma int32
	var mb, di, gg, mc, md, bo, gh, cr, gi, gj, me, mf, aI, dj, gk, gl int32
	var gm, mg, mh, mi, mj, mk, ml, mm, mn, gn, gp, mo, aJ, z, gq, gr int32
	var gs, mp, dk, mq, bp, gt, gu, mr, ms, mt, gv, E, mu, mv, dl, dm int32
	var gw, gx, gy, gz, aK, bq, gA, gB, gC, p, gD, gE, gF, gG, gH, mw int32
	var mx, gI, gJ, cs, gK, my, gL, dn, gM, gN, br, mz, mA, mB, mC, do int32
	var gO, gP, gQ, mD, mE, mF, ct, gR, dp, gS, gT, dq, gU, bs, bt, gV int32
	var gW, w, gX, gY, mG, dr, aq, bu, gZ, mH, mI, bv, g0, g1, g2, g3 int32
	var g4, ar, as, g5, g6, g7, g8, g9, ha, mJ, ds, dt, bw, mK, hb, mL int32
	var hc, mM, du, mN, bx, hd, he, mO, mP, mQ, mR, mS, hf, F, mT, hg int32
	var mU, hh, mV, mW, G, mX, hi, hj, hk, mY, mZ, dv, dw, hl, hm, hn int32
	var ho, hp, aL, hq, by, m0, m1, bz, hr, hs, ht, hu, m2, m3, m4, hv int32
	var hw, hx, m5, hy, m6, hz, hA, hB, dx, dy, dz, aM, hC, hD, m7, dA int32
	var m8, bA, hE, hF, m9, na, nb, hG, H, nc, nd, dB, dC, hH, hI, hJ int32
	var hK, hL, aN, bB, hM, hN, k, hO, hP, hQ, hR, hS, ne, nf, hT, hU int32
	var cu, hV, ng, hW, dD, hX, hY, bC, nh, ni, nj, nk, dE, hZ, h0, h1 int32
	var nl, nm, nn, cv, h2, dF, h3, h4, dG, h5, bD, bE, h6, h7, x, h8 int32
	var h9, no, dH, at, bF, ia, np, nq, aO, ib, ic, dI, dJ, dK, dL, v int32
	var g, c, au, nr, ns, j, nt, nu, nv, id, bG, ie, ig, ih, nw, nx int32
	var ny, nz, nA, ii, dM, nB, nC, I, ij, ik, nD, nE, nF, cw, am, il int32
	var im, in, nG, nH, nI, nJ, dN, dO, o, l, nK, nL, io, ip, iq, ir int32
	var nM, nN, nO, nP, dP, is, n, nQ, nR, q, it, iu, nS, nT, av, nU int32
	var nV, aP, aw, iv, iw, ix, iy, nW, nX, aQ, aR, iz, iA, iB, iC, iD int32
	var dQ, ax, iE, iF, iG, nY, dR, nZ, bH, iH, iI, n0, n1, n2, iJ, ay int32
	var an, iK, iL, iM, iN, iO, n3, dS, n4, bI, iP, iQ, n5, n6, n7, iR int32
	var J, n8, iS, n9, iT, oa, ob, K, iU, iV, oc, od, dT, dU, iW, iX int32
	var iY, iZ, bJ, i0, aS, i1, az, i2, i3, i4, i5, i6, oe, of, og, i7 int32
	var oh, oi, oj, i8, i9, ja, jb, dV, jc, jd, je, jf, dW, ok, jg, jh int32
	var ji, jj, dX, jk, jl, ol, om, on, cx, cy, cz, cA, r, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, aT, jm, jn, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, jo, jp, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, dY, dZ, aU, b7, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var jD, jE, jF, jG, d9, ea, eb, jH, ec, ed, ee, ef, eg, eh, ei, jI int32
	var cO, aA, aB, aC, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ej int32
	var jJ, jK, L, N, O, P, Q, R, S, T, U, V, W, X, b8, b9 int32
	var ek, el, em, en, eo, ep, eq, a6, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, jL, er, es, et, ca, eu, ev, ew, ex, ey, ez, eA int32
	var eB, jM, jN, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var cm, cn int32
	var oo, op, j6, eC, j7, j8, oq, or, j9, ka, os, ot, kb, kc, ou, ov int64
	var kd, ke, ow, ox, kf, eD int64
	var oy, oz, a7, oA, oB, oC float64
	_, _, _, _, _ = mC, mF, nk, nn, on
	kg = m.G0
	b = kg - 80
	m.G0 = b
	eE = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[519])))
	cP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[520])))
	ki = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cP, ki)
	a = m.M
	if a8 == 0 {
		goto bv
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		A = a8
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
	A = a8
ad:
	km = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[521])))
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if eJ == 0 {
		goto bw
	}
	ko = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, A, eI)
	a = m.M
	B = ko
bx:
	if B != 0 {
		goto by
	}
	y = 0
	cB = b
	cC = y
	cD = A
	cE = y
	cF = 866
	cG = y
	cH = y
	cI = y
	cJ = y
	cK = y
	cL = y
	cM = y
	cN = y
bz:
	jo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jo {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jp
	if jp != 0 {
		bV = cB
		bW = cC
		bX = cE
		bY = cF
		bZ = cG
		b0 = cH
		b1 = cI
		b2 = cJ
		b3 = cK
		b4 = cL
		b5 = cM
		b6 = cN
		goto w
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bV = cB
	bW = cC
	bX = cE
	bY = cF
	bZ = cG
	b0 = cH
	b1 = cI
	b2 = cJ
	b3 = cK
	b4 = cL
	b5 = cM
	b6 = cN
w:
	if bX != 0 {
		goto bA
	}
	d9 = bV
	ea = bW
	eb = b1
	jH = bY
	ec = bZ
	ed = b0
	ee = b6
	ef = b3
	eg = b5
	eh = b4
	ei = b2
bB:
	jI = m.G1
	Fn8860(m, jI+81838, jH, jI+2241)
	a = m.M
	cO = 0
	if ec != 0 {
		er = d9
		es = ea
		et = eb
		ca = ec
		eu = ed
		ev = ee
		ew = cO
		ex = cO
		ey = ef
		ez = eg
		eA = eh
		eB = ei
		goto x
	}
	cb = d9
	cc = ea
	cd = cO
	ce = eb
	cf = ed
	cg = ee
	ch = cO
	ci = ef
	cj = eg
	ck = eh
	cl = ei
bC:
	if cf == 0 {
		goto y
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jO {
		goto y
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jP
	if jP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
y:
	if cc == 0 {
		goto z
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jQ {
		goto z
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jR
	if jR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
z:
	if ce == 0 {
		goto A
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jS {
		goto A
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jT
	if jT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
A:
	if cl == 0 {
		goto B
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jU {
		goto B
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jV
	if jV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
B:
	if ci == 0 {
		goto C
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jW {
		goto C
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jX
	if jX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
C:
	if ck == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	if cj == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
E:
	if cg == 0 {
		goto F
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j2 {
		goto F
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j3
	if j3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
F:
	if ch == 0 {
		cm = cb
		cn = cd
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j4 {
		cm = cb
		cn = cd
		goto m
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j5
	if j5 != 0 {
		cm = cb
		cn = cd
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	cm = cb
	cn = cd
m:
	m.G0 = cm + 80
	return cn
x:
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto ae
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ae:
	cb = er
	cc = es
	cd = ex
	ce = et
	cf = eu
	cg = ev
	ch = ew
	ci = ey
	cj = ez
	ck = eA
	cl = eB
	goto bC
b:
	jL = m.G1
	Fn8860(m, jL+81838, ab, jL+2241)
	a = m.M
	er = Y
	es = Z
	et = aa
	ca = ac
	eu = ad
	ev = ae
	ew = af
	ex = 0
	ey = ag
	ez = ah
	eA = ai
	eB = aj
	goto x
G:
	a6 = 0
	Y = b
	Z = en
	aa = eo
	ab = ep
	ac = e
	ad = eq
	ae = a6
	af = a6
	ag = a6
	ah = a6
	ai = a6
	aj = a6
	goto b
H:
	en = ek
	eo = 0
	ep = el
	eq = em
	goto G
i:
	ek = 0
	el = b8
	em = b9
	goto H
I:
	b8 = 870
	b9 = d
	goto i
c:
	Y = L
	Z = T
	aa = Q
	ab = N
	ac = O
	ad = P
	ae = R
	af = S
	ag = U
	ah = V
	ai = W
	aj = X
	goto b
n:
	ej = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jJ {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jK
	if jK != 0 {
		L = b
		N = aX
		O = e
		P = aY
		Q = aZ
		R = a0
		S = ej
		T = a1
		U = a2
		V = a3
		W = a4
		X = a5
		goto c
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	L = b
	N = aX
	O = e
	P = aY
	Q = aZ
	R = a0
	S = ej
	T = a1
	U = a2
	V = a3
	W = a4
	X = a5
	goto c
e:
	aV = 0
	aW = aA
	aX = aB
	aY = d
	aZ = aV
	a0 = aV
	a1 = aC
	a2 = aV
	a3 = aV
	a4 = aV
	a5 = aV
	goto n
J:
	jD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jD {
		goto af
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jE
	if jE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
af:
	if aU == 0 {
		goto K
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jF {
		goto K
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jG
	if jG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
K:
	d9 = dY
	ea = dZ
	eb = d2
	jH = d0
	ec = d1
	ed = d4
	ee = d3
	ef = d5
	eg = d6
	eh = d7
	ei = d8
	goto bB
ag:
	dY = jq
	dZ = jr
	aU = js
	b7 = jt
	d0 = ju
	d1 = jv
	d2 = jx
	d3 = jy
	d4 = jw
	d5 = jz
	d6 = jA
	d7 = jB
	d8 = jC
	goto J
L:
	e5 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[519])))
	cU = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[522])))
	kD = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cU, kD)
	a = m.M
	if bb == 0 {
		goto bD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if e6 < 1073741824 {
		goto bE
	}
	kE = m.G5
	if bb != kE {
		goto M
	}
N:
	hD = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[519])))
	dA = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[523])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dA, m8)
	a = m.M
	if bA == 0 {
		goto bF
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hE {
		H = bA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE + 1
	H = bA
ah:
	nc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nd = m.G28
	if nc == nd {
		goto bG
	}
	hL = b + 76
	aN = 0
	bB = H
	hM = -2147483648
bH:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	k = Fn8850(m, bB, hL, hM)
	a = m.M
	if aN == hN {
		goto O
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hO {
		goto O
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hP
	if hP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	hQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hQ {
		goto ai
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hR
	if hR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ai:
	if k == 0 {
		goto I
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ne = m.G21
	if hS == ne {
		goto bI
	}
	nf = m.G20
	if hS != nf {
		goto bJ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hT != 2 {
		bC = hT
		goto aj
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hV {
		hW = hU
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = hV + 1
	ng = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hW = ng
bK:
	dD = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hX <= 1073741823 {
		h4 = hX
		dG = dD
		h5 = cu
		goto ak
	}
	bD = dD
	bE = cu
al:
	h6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h6 {
		v = bD
		g = d
		c = bE
		goto f
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h7
	if h7 != 0 {
		v = bD
		g = d
		c = bE
		goto f
	}
	dI = k
	dJ = bD
	dK = d
	dL = bE
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	v = dJ
	g = dK
	c = dL
f:
	au = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[524])))
	j = Fn9046(m, g, ns, au)
	a = m.M
	if j != 0 {
		goto bL
	}
	ij = 884
	ik = 0
bM:
	i9 = ij
	ja = 0
	jb = ik
bN:
	dV = 0
	Y = b
	Z = c
	aa = v
	ab = i9
	ac = e
	ad = g
	ae = dV
	af = au
	ag = ja
	ah = dV
	ai = dV
	aj = jb
	goto b
o:
	if ba != 0 {
		d = ba
		goto L
	}
	b8 = 867
	b9 = 0
	goto i
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eZ != 0 {
		goto bP
	}
	cT = e2
bQ:
	e3 = 1000000
	e4 = base.I32_div_s(cT, e3)
	kB = m.Env.PyLong_FromLong(m, e4-base.B2i32(cT < e4*e3))
	a = m.M
	ba = kB
	goto o
P:
	e1 = m.G1
	Fn8860(m, e1+81838, 866, e1+2241)
	a = m.M
	cm = b
	cn = 0
	goto m
bv:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto bR
	}
	kj = m.G15
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, eG, kk)
	a = m.M
	if kl == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	eH = Fn8866(m, cP)
	a = m.M
	if eH == 0 {
		goto P
	}
	A = eH
	goto ad
bw:
	kp = m.Env.PyObject_GetAttr(m, A, eI)
	a = m.M
	B = kp
	goto bx
by:
	eK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eK {
		goto an
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eL
	if eL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	kq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kr = m.G28
	if kq == kr {
		goto bS
	}
	a9 = B
	eQ = b + 76
	aD = 0
	eR = -2147483648
bT:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	e = Fn8850(m, a9, eQ, eR)
	a = m.M
	if aD == eS {
		goto Q
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto Q
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eV {
		goto ao
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eW
	if eW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ao:
	if e == 0 {
		goto P
	}
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G26
	ku = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[525])))
	if ks != kt {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cS&1 == 0 {
		goto bV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		d = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eY + 1
	d = e
	goto L
bS:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eN + 1
bX:
	eO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eO {
		goto ap
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eP
	if eP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	a9 = cQ
	eQ = b + 72
	aD = cR
	eR = 1
	goto bT
bU:
	kA = m.Env.PyNumber_FloorDivide(m, e, eX)
	a = m.M
	ba = kA
	goto o
bV:
	eZ = cS & 2
	e0 = int32(uint32(cS) >> 3)
	if e0 == 1 {
		goto bO
	}
	if e0 != 2 {
		goto bY
	}
	oo = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	op = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	j6 = oo<<30 | op
	if eZ != 0 {
		goto bZ
	}
	eC = j6
b0:
	j7 = 1000000
	j8 = base.I64_div_s(eC, j7)
	kv = m.Env.PyLong_FromLongLong(m, j8-base.I64_extend_i32_u(base.B2i32(eC < j8*j7)))
	a = m.M
	ba = kv
	goto o
bY:
	kw = m.G26
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+116))
	kz = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, eX)
	a = m.M
	ba = kz
	goto o
bZ:
	eC = 0 - j6
	goto b0
bP:
	cT = 0 - e2
	goto bQ
p:
	jm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jm {
		goto aq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jn
	if jn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if bL == 0 {
		bV = b
		bW = bK
		bX = bM
		bY = bN
		bZ = e
		b0 = bO
		b1 = bP
		b2 = bQ
		b3 = bR
		b4 = bS
		b5 = bT
		b6 = bU
		goto w
	}
	cB = b
	cC = bK
	cD = bL
	cE = bM
	cF = bN
	cG = e
	cH = bO
	cI = bP
	cJ = bQ
	cK = bR
	cL = bS
	cM = bT
	cN = bU
	goto bz
R:
	r = 0
	if cA == r {
		Y = b
		Z = cx
		aa = r
		ab = cy
		ac = e
		ad = cz
		ae = r
		af = r
		ag = r
		ah = r
		ai = r
		aj = r
		goto b
	}
	bK = cx
	bL = r
	bM = r
	bN = cy
	bO = cz
	bP = r
	bQ = r
	bR = r
	bS = r
	bT = r
	bU = r
	aT = cA
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jh
	jk = m.G1
	if dX == 0 {
		goto b1
	}
	jl = 89434
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jk + jl
	ol = m.G38
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, jk+37992, b+32)
	a = m.M
	cx = jg
	cy = ji
	cz = jj
	cA = dX
	goto R
as:
	jd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jd {
		goto at
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = je
	if je != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	jf = 870
	dW = 0
	ok = Fn8969(m)
	a = m.M
	if ok == dW {
		jg = dW
		jh = jc
		ji = jf
		jj = d
		dX = at
		goto ar
	}
	cx = dW
	cy = jf
	cz = d
	cA = at
	goto R
q:
	b8 = 869
	b9 = d
	goto i
M:
	fa = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[519])))
	cX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[522])))
	kM = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cX, kM)
	a = m.M
	if bd == 0 {
		goto b3
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fb {
		f = bd
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb + 1
	f = bd
au:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kQ = m.G27
	if be != kQ {
		goto b4
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kR = m.G27
	if fe != kR {
		goto b5
	}
	oy = *(*float64)(unsafe.Add(a, uint32(d)+8))
	oz = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_gt(oy, oz) == 0 {
		goto d
	}
	s = 1
a:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		goto av
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	if s != 0 {
		goto N
	}
	fB = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[519])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[522])))
	lr = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c6, lr)
	a = m.M
	if bi == 0 {
		goto b6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		ao = bi
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC + 1
	ao = bi
aw:
	c7 = 0
	fF = Fn8971(m, d, ao)
	a = m.M
	if c7 <= fF {
		goto b7
	}
	aA = ao
	aB = 872
	aC = c7
	goto e
ax:
	if 1073741823 < cW {
		goto ay
	}
	e9 = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	kJ = m.G5
	if bc == kJ {
		goto N
	}
	goto M
bD:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto b8
	}
	kF = m.G15
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, e8, kG)
	a = m.M
	if kH == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	cV = Fn8866(m, cU)
	a = m.M
	if cV == 0 {
		goto q
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cV)))
	bc = cV
	cW = kI
	goto ax
bE:
	e7 = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	bc = bb
	cW = e7
	goto ax
ay:
	kK = m.G5
	if bc == kK {
		goto N
	}
	goto M
b3:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto b9
	}
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fc, kO)
	a = m.M
	if kP == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fd = Fn8866(m, cX)
	a = m.M
	if fd == 0 {
		goto q
	}
	f = fd
	goto au
r:
	s = base.B2i32(0 < cq)
	goto a
S:
	if bh == 0 {
		s = c0
		goto a
	}
	if bf&2 != 0 {
		goto ca
	}
	fy = bh
cb:
	cq = fy
	goto r
d:
	s = 0
	goto a
T:
	aA = f
	aB = 869
	aC = 0
	goto e
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = lo - lp
	goto S
g:
	fx = 0
	if fx <= ak {
		s = ak
		goto a
	}
	aA = f
	aB = 869
	aC = fx
	goto e
h:
	D = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if D == 0 {
		goto T
	}
	lj = m.G11
	if D == lj {
		goto az
	}
	lk = m.G12
	if D == lk {
		goto az
	}
	ll = m.G5
	if D != ll {
		goto cd
	}
az:
	lm = m.G11
	cp = base.B2i32(D == lm)
ce:
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		ak = cp
		goto g
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fw
	if fw != 0 {
		ak = cp
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cp
	goto g
b4:
	kU = m.G26
	if be != kU {
		goto cf
	}
	if d == f {
		goto d
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G26
	if ff != kV {
		goto cg
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bf != cY {
		goto ch
	}
	bg = int32(uint32(bf) >> 3)
ci:
	c0 = 0
	if bg == c0 {
		s = c0
		goto a
	}
	if bg == 1 {
		goto cc
	}
	fl = bg<<2 + 8
	c1 = bg
	c2 = d + fl
	c3 = f + fl
cj:
	kW = *(*int32)(unsafe.Add(a, uint32(c2)))
	kX = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = kW - kX
	if uint32(c1) < 2 {
		bh = c4
		goto S
	}
	fm = -4
	if c4 == 0 {
		c1 = c1 + -1
		c2 = c2 + fm
		c3 = c3 + fm
		goto cj
	}
	bh = c4
	goto S
b5:
	kS = m.G26
	if fe != kS {
		goto h
	}
	kT = Fn9087(m, d, f)
	a = m.M
	ak = kT
	goto g
cf:
	k5 = m.G10
	if be != k5 {
		goto ck
	}
	if d == f {
		goto d
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k7 = m.G10
	if k6 != k7 {
		goto h
	}
	fs = m.Env.PyUnicode_Compare(m, d, f)
	a = m.M
	if fs != -1 {
		goto cl
	}
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 != 0 {
		goto T
	}
cl:
	s = base.B2i32(0 < fs)
	goto a
cg:
	kY = m.G27
	if ff != kY {
		goto h
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c5) {
		goto cm
	}
	fn = 1
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(a7, base.F64_convert_i32_s(kZ*(fn-c5&3))) != 0 {
		s = fn
		goto a
	}
	goto d
ch:
	fg = 3
	cZ = bf & fg
	fh = cY & fg
	if !(uint32(cZ) <= uint32(fh)) {
		cq = -1
		goto r
	}
	if !(uint32(fh) <= uint32(cZ)) {
		cq = 1
		goto r
	}
	fi = 3
	fj = int32(uint32(bf) >> (uint(fi) % 32))
	fk = (fj - int32(uint32(cY)>>(uint(fi)%32))) * (1 - cZ)
	if fk != 0 {
		cq = fk
		goto r
	}
	bg = fj
	goto ci
cm:
	if uint64(base.I64_reinterpret_f64(a7)<<1) < 18437736874454810624 {
		goto cn
	}
	if base.F64_lt(a7, float64(0)) == 0 {
		goto d
	}
	s = 1
	goto a
cn:
	fo = c5 & 3
	if base.F64_ge(a7, float64(0)) == 0 {
		goto co
	}
	fp = 1
	if uint32(fp) < uint32(fo) {
		goto d
	}
	if base.F64_lt(a7, float64(1.073741824e+09)) != 0 {
		s = fp
		goto a
	}
cp:
	C = m.Env.PyObject_RichCompare(m, d, f, int32(4))
	a = m.M
	if C == 0 {
		goto T
	}
	k0 = m.G11
	if C == k0 {
		goto aA
	}
	k1 = m.G12
	if C == k1 {
		goto aA
	}
	k2 = m.G5
	if C != k2 {
		goto cq
	}
aA:
	k3 = m.G11
	co = base.B2i32(C == k3)
cr:
	fq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fq {
		ak = co
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fr
	if fr != 0 {
		ak = co
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ak = co
	goto g
co:
	if fo == 0 {
		s = 1
		goto a
	}
	if base.F64_gt(a7, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto cp
cq:
	k4 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	co = k4
	goto cr
ck:
	k9 = m.G32
	if be != k9 {
		goto cs
	}
	if d == f {
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	la = m.G32
	if ft != la {
		goto ct
	}
	lb = Fn9088(m, d, f)
	a = m.M
	s = lb
	goto a
cs:
	le = m.G41
	if be != le {
		goto h
	}
	if d == f {
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lf = m.G41
	if fu != lf {
		goto cu
	}
	lg = Fn9090(m, d, f)
	a = m.M
	s = lg
	goto a
ct:
	lc = m.G41
	if ft != lc {
		goto h
	}
	ld = Fn9089(m, d, f)
	a = m.M
	s = ld
	goto a
cu:
	lh = m.G32
	if fu != lh {
		goto h
	}
	li = Fn9091(m, d, f)
	a = m.M
	s = li
	goto a
cd:
	ln = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	cp = ln
	goto ce
ca:
	fy = 0 - bh
	goto cb
aB:
	b8 = 872
	b9 = d
	goto i
b6:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cv
	}
	ls = m.G15
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fD, lt)
	a = m.M
	if lu == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fE = Fn8866(m, c6)
	a = m.M
	if fE == 0 {
		goto aB
	}
	ao = fE
	goto aw
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	if fF != 0 {
		goto cw
	}
	i = d
U:
	fW = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[519])))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[526])))
	lM = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lL, da, lM)
	a = m.M
	if bl == 0 {
		goto cx
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		u = bl
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX + 1
	u = bl
aD:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lQ = m.G26
	lR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[527])))
	if f0 != lQ {
		goto cy
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if db&1 == 0 {
		goto cz
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f1 {
		h = aG
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f1 + 1
	h = aG
aE:
	f6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f6 {
		goto aF
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f7
	if f7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	l3 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[528])))
	l4 = m.G5
	if ap == l4 {
		goto aG
	}
	if h == ap {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l5 = m.G27
	if f8 != l5 {
		goto cA
	}
	l6 = Fn9087(m, h, ap)
	a = m.M
	di = l6
cB:
	gg = 0
	if gg <= di {
		gi = di
		goto aH
	}
	en = h
	eo = gg
	ep = 876
	eq = i
	goto G
aI:
	b8 = 873
	b9 = d
	goto i
cw:
	fI = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[519])))
	c8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[522])))
	lw = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lv, c8, lw)
	a = m.M
	if bj == 0 {
		goto cC
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fJ {
		t = bj
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fJ + 1
	t = bj
aJ:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lA = m.G26
	lB = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[527])))
	if fM != lA {
		goto cD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c9&1 == 0 {
		goto cE
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fN {
		bk = aE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fN + 1
	bk = aE
aK:
	fS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		i = bk
		goto U
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		i = bk
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = bk
	goto U
cC:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cF
	}
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fK, ly)
	a = m.M
	if lz == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fL = Fn8866(m, c8)
	a = m.M
	if fL == 0 {
		goto aI
	}
	t = fL
	goto aJ
j:
	if aF != 0 {
		bk = aF
		goto aK
	}
	aA = t
	aB = 873
	aC = c7
	goto e
cG:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if fO != 0 {
		goto cH
	}
	fR = fQ
cI:
	lK = m.Env.PyLong_FromLong(m, fR+1)
	a = m.M
	aF = lK
	goto j
cD:
	lH = m.G27
	if fM != lH {
		goto cJ
	}
	oA = *(*float64)(unsafe.Add(a, uint32(t)+8))
	lI = m.Env.PyFloat_FromDouble(m, base.F64_add(oA, float64(1)))
	a = m.M
	aF = lI
	goto j
cE:
	fO = c9 & 2
	fP = int32(uint32(c9) >> 3)
	if fP == 1 {
		goto cG
	}
	if fP != 2 {
		goto cK
	}
	oq = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	or = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	j9 = oq<<30 | or
	if fO != 0 {
		goto cL
	}
	ka = j9
cM:
	lC = m.Env.PyLong_FromLongLong(m, ka+1)
	a = m.M
	aF = lC
	goto j
cK:
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+48))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, t, aE)
	a = m.M
	aF = lG
	goto j
cL:
	ka = 0 - j9
	goto cM
cJ:
	lJ = m.Env.PyNumber_Add(m, t, aE)
	a = m.M
	aF = lJ
	goto j
cH:
	fR = 0 - fQ
	goto cI
aM:
	ek = 0
	el = 875
	em = i
	goto H
cx:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cN
	}
	lN = m.G15
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fY, lO)
	a = m.M
	if lP == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fZ = Fn8866(m, da)
	a = m.M
	if fZ == 0 {
		goto aM
	}
	u = fZ
	goto aD
k:
	if aH != 0 {
		h = aH
		goto aE
	}
	al = 0
	dY = b
	dZ = al
	aU = al
	b7 = u
	d0 = 875
	d1 = e
	d2 = al
	d3 = al
	d4 = i
	d5 = al
	d6 = al
	d7 = al
	d8 = al
	goto J
cO:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if f2 != 0 {
		goto cP
	}
	f5 = f4
cQ:
	l2 = m.Env.PyLong_FromLong(m, f5+1)
	a = m.M
	aH = l2
	goto k
cy:
	lX = m.G27
	if f0 != lX {
		goto cR
	}
	oB = *(*float64)(unsafe.Add(a, uint32(u)+8))
	lY = m.Env.PyFloat_FromDouble(m, base.F64_add(oB, float64(1)))
	a = m.M
	aH = lY
	goto k
cz:
	f2 = db & 2
	f3 = int32(uint32(db) >> 3)
	if f3 == 1 {
		goto cO
	}
	if f3 != 2 {
		goto cS
	}
	os = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	ot = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	kb = os<<30 | ot
	if f2 != 0 {
		goto cT
	}
	kc = kb
cU:
	lS = m.Env.PyLong_FromLongLong(m, kc+1)
	a = m.M
	aH = lS
	goto k
cS:
	lT = m.G26
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+48))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, u, aG)
	a = m.M
	aH = lW
	goto k
cT:
	kc = 0 - kb
	goto cU
cR:
	lZ = m.Env.PyNumber_Add(m, u, aG)
	a = m.M
	aH = lZ
	goto k
cP:
	f5 = 0 - f4
	goto cQ
aN:
	en = h
	eo = 0
	ep = hC
	eq = i
	goto G
s:
	mK = m.G26
	hb = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < hb {
		goto cV
	}
	mL = m.G26
	*(*int32)(unsafe.Add(a, uint32(mL))) = hb + 1
cV:
	hc = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[519])))
	du = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[529])))
	mN = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mM, du, mN)
	a = m.M
	if bx == 0 {
		goto cW
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		F = bx
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hd + 1
	F = bx
aO:
	mT = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[530])))
	mU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if hh == 0 {
		goto cX
	}
	mV = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, F, hg)
	a = m.M
	G = mV
cY:
	mX = m.G26
	hi = 882
	if G == 0 {
		dx = F
		dy = mX
		dz = hi
		goto aP
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto aQ
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	mY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mZ = m.G28
	if mY == mZ {
		goto cZ
	}
	hp = b + 76
	aL = 0
	hq = -2147483647
	by = G
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m1
	bz = Fn8850(m, by, hp, hq)
	a = m.M
	if aL == 0 {
		goto V
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto V
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto aR
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	m2 = m.G26
	if bz != 0 {
		goto c1
	}
	dx = 0
	dy = m2
	dz = hi
aP:
	aM = 0
	dY = b
	dZ = h
	aU = dx
	b7 = dy
	d0 = dz
	d1 = e
	d2 = aM
	d3 = aM
	d4 = i
	d5 = aM
	d6 = aM
	d7 = aM
	d8 = aM
	goto J
aH:
	if gi == 0 {
		goto s
	}
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	me = m.G26
	mf = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[527])))
	if gj != me {
		goto c2
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dj&1 == 0 {
		goto c3
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gk {
		z = aI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gk + 1
	z = aI
aS:
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	gs = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[519])))
	dk = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[523])))
	mq = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dk, mq)
	a = m.M
	if bp == 0 {
		goto c4
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		E = bp
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gt + 1
	E = bp
aU:
	mu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mv = m.G28
	if mu == mv {
		goto c5
	}
	aK = 0
	bq = E
	gA = b + 76
	gB = -2147483648
c6:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	p = Fn8850(m, bq, gA, gB)
	a = m.M
	if aK == gC {
		goto W
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gD {
		goto W
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gE
	if gE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	gF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gF {
		goto aV
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gG
	if gG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aV:
	if p == 0 {
		goto X
	}
	gH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mw = m.G21
	if gH == mw {
		goto c7
	}
	mx = m.G20
	if gH != mx {
		goto c8
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gI != 2 {
		br = gI
		goto aW
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		gL = gJ
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gK + 1
	my = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gL = my
c9:
	dn = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(dn)))
	if gM <= 1073741823 {
		gT = gM
		dq = dn
		gU = cs
		goto aX
	}
	bs = dn
	bt = cs
aY:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		ar = bs
		as = bt
		goto t
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW == 0 {
		g2 = bs
		g3 = p
		g4 = bt
		goto aZ
	}
	ar = bs
	as = bt
t:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		v = ar
		g = z
		c = as
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		v = ar
		g = z
		c = as
		goto f
	}
	dI = h
	dJ = ar
	dK = z
	dL = as
	goto am
u:
	gi = base.B2i32(0 < cr)
	goto aH
Y:
	if bo == 0 {
		goto s
	}
	if bm&2 != 0 {
		goto da
	}
	gh = bo
db:
	cr = gh
	goto u
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	md = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bo = mc - md
	goto Y
aG:
	ma = m.Env.PyObject_RichCompare(m, h, ap, int32(4))
	a = m.M
	mb = Fn8958(m, ma)
	a = m.M
	di = mb
	goto cB
cA:
	l7 = m.G26
	if f8 != l7 {
		goto aG
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bm != dc {
		goto dd
	}
	bn = int32(uint32(bm) >> 3)
de:
	if bn == 0 {
		goto s
	}
	if bn == 1 {
		goto dc
	}
	ge = bn<<2 + 8
	de = h + ge
	df = bn
	dg = ap + ge
df:
	l8 = *(*int32)(unsafe.Add(a, uint32(de)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = l8 - l9
	if uint32(df) < 2 {
		bo = dh
		goto Y
	}
	gf = -4
	if dh == 0 {
		de = de + gf
		df = df + -1
		dg = dg + gf
		goto df
	}
	bo = dh
	goto Y
dd:
	f9 = 3
	dd = bm & f9
	ga = dc & f9
	if !(uint32(dd) <= uint32(ga)) {
		cr = -1
		goto u
	}
	if !(uint32(ga) <= uint32(dd)) {
		cr = 1
		goto u
	}
	gb = 3
	gc = int32(uint32(bm) >> (uint(gb) % 32))
	gd = (gc - int32(uint32(dc)>>(uint(gb)%32))) * (1 - dd)
	if gd != 0 {
		cr = gd
		goto u
	}
	bn = gc
	goto de
da:
	gh = 0 - bo
	goto db
l:
	if aJ != 0 {
		z = aJ
		goto aS
	}
	hC = 878
	goto aN
dg:
	gn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if gl != 0 {
		goto dh
	}
	gp = gn
di:
	mo = m.Env.PyLong_FromLong(m, gp+1)
	a = m.M
	aJ = mo
	goto l
c2:
	ml = m.G27
	if gj != ml {
		goto dj
	}
	oC = *(*float64)(unsafe.Add(a, uint32(i)+8))
	mm = m.Env.PyFloat_FromDouble(m, base.F64_add(oC, float64(1)))
	a = m.M
	aJ = mm
	goto l
c3:
	gl = dj & 2
	gm = int32(uint32(dj) >> 3)
	if gm == 1 {
		goto dg
	}
	if gm != 2 {
		goto dk
	}
	ou = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	ov = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	kd = ou<<30 | ov
	if gl != 0 {
		goto dl
	}
	ke = kd
dm:
	mg = m.Env.PyLong_FromLongLong(m, ke+1)
	a = m.M
	aJ = mg
	goto l
dk:
	mh = m.G26
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+48))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.T0[mj].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	aJ = mk
	goto l
dl:
	ke = 0 - kd
	goto dm
dj:
	mn = m.Env.PyNumber_InPlaceAdd(m, i, aI)
	a = m.M
	aJ = mn
	goto l
dh:
	gp = 0 - gn
	goto di
X:
	ek = h
	el = 879
	em = z
	goto H
c4:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dn
	}
	mr = m.G15
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, gu, ms)
	a = m.M
	if mt == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	gv = Fn8866(m, dk)
	a = m.M
	if gv == 0 {
		goto X
	}
	E = gv
	goto aU
c5:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gw {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gw + 1
do:
	gx = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gx {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gx + 1
dp:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	aK = dm
	bq = dl
	gA = b + 72
	gB = 1
	goto c6
Z:
	bw = 0
	aW = p
	aX = ds
	aY = z
	aZ = dt
	a0 = bw
	a1 = h
	a2 = bw
	a3 = bw
	a4 = bw
	a5 = bw
	goto n
a1:
	g8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g8 {
		goto a2
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g9
	if g9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	ha = 879
	mJ = Fn8969(m)
	a = m.M
	if mJ == 0 {
		jg = h
		jh = g7
		ji = ha
		jj = z
		dX = aq
		goto ar
	}
	cx = h
	cy = ha
	cz = z
	cA = aq
	goto R
aZ:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	ar = g2
	as = g4
	goto t
dq:
	gX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	mG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aq = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aq != 0 {
		goto dr
	}
	g7 = 0
	goto a1
a4:
	ds = 879
	dt = 0
	goto Z
c8:
	w = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if w != 0 {
		goto dq
	}
	goto a4
aX:
	*(*int32)(unsafe.Add(a, uint32(dq))) = gT + 1
	bs = dq
	bt = gU
	goto aY
ds:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gR {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gR + 1
dt:
	dp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741824 <= gS {
		bs = dp
		bt = ct
		goto aY
	}
	gT = gS
	dq = dp
	gU = ct
	goto aX
aW:
	if br < 3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mz = m.G1
	mA = m.G38
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+88972, b+48)
	a = m.M
	goto a4
c7:
	gN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gN == 2 {
		goto ds
	}
	br = gN
	goto aW
du:
	do = 0
	gO = 879
	if br < do {
		ds = gO
		dt = do
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	gP = m.G1
	if br == 1 {
		goto dv
	}
	gQ = 18628
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP + gQ
	mD = m.G38
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gP+37992, b+64)
	a = m.M
	ds = gO
	dt = do
	goto Z
dv:
	gQ = 89434
	goto dw
dr:
	bu = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bu == 0 {
		g7 = 1
		goto a1
	}
	gZ = 0
	mH = m.T0[dr].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mI = Fn8968(m, mH, 2)
	a = m.M
	if !(gZ <= mI) {
		bv = 0
		bK = h
		bL = w
		bM = bu
		bN = 879
		bO = z
		bP = bv
		bQ = bv
		bR = bv
		bS = bv
		bT = bv
		bU = gZ
		aT = aq
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g0 {
		ar = bu
		as = aq
		goto t
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g1
	if g1 != 0 {
		ar = bu
		as = aq
		goto t
	}
	g2 = bu
	g3 = w
	g4 = aq
	goto aZ
a5:
	dx = 0
	dy = hB
	dz = 882
	goto aP
cW:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto dx
	}
	mO = m.G15
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.G26
	mR = m.Env.PyErr_GivenExceptionMatches(m, he, mP)
	a = m.M
	if mR == 0 {
		hB = mQ
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	mS = m.G26
	hf = Fn8866(m, du)
	a = m.M
	if hf == 0 {
		hB = mS
		goto a5
	}
	F = hf
	goto aO
cX:
	mW = m.Env.PyObject_GetAttr(m, F, hg)
	a = m.M
	G = mW
	goto cY
cZ:
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hl {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hl + 1
dy:
	hm = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hm {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hm + 1
dz:
	hn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	hp = b + 72
	aL = dw
	hq = 2
	by = dv
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[532])))
	hv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = m.Env.PyObject_VectorcallMethod(m, m4, b+72, int32(-2147483646), int32(0))
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < hx {
		goto a7
	}
	m5 = m.G26
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(m5))) = hy
	if hy != 0 {
		goto a7
	}
	m6 = m.G26
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
a7:
	hz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hz {
		goto a8
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hA
	if hA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a8:
	if hw != 0 {
		v = hw
		g = i
		c = h
		goto f
	}
	hC = 882
	goto aN
bF:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto dA
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, hF, na)
	a = m.M
	if nb == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dA:
	hG = Fn8866(m, dA)
	a = m.M
	if hG == 0 {
		goto I
	}
	H = hG
	goto ah
bG:
	dB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hH = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hH {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hH + 1
dB:
	hI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hI {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hI + 1
dC:
	hJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	hL = b + 72
	aN = dC
	bB = dB
	hM = 1
	goto bH
dD:
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	no = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(no)+112))
	at = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if at != 0 {
		goto dE
	}
	jc = 0
	goto as
bb:
	aA = k
	aB = 870
	aC = 0
	goto e
bJ:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x != 0 {
		goto dD
	}
	goto bb
ak:
	*(*int32)(unsafe.Add(a, uint32(dG))) = h4 + 1
	bD = dG
	bE = h5
	goto al
dF:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = h2 + 1
dG:
	dF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741824 <= h3 {
		bD = dF
		bE = cv
		goto al
	}
	h4 = h3
	dG = dF
	h5 = cv
	goto ak
aj:
	if bC < 3 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nh = m.G1
	ni = m.G38
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+88972, b)
	a = m.M
	goto bb
bI:
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY == 2 {
		goto dF
	}
	bC = hY
	goto aj
dH:
	dE = 0
	hZ = 870
	if bC < dE {
		aA = k
		aB = hZ
		aC = dE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	h0 = m.G1
	if bC == 1 {
		goto dI
	}
	h1 = 18628
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h0 + h1
	nl = m.G38
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, h0+37992, b+16)
	a = m.M
	aA = k
	aB = hZ
	aC = dE
	goto e
dI:
	h1 = 89434
	goto dJ
dE:
	bF = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bF == 0 {
		jc = 1
		goto as
	}
	ia = 0
	np = m.T0[dH].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	nq = Fn8968(m, np, 2)
	a = m.M
	if !(ia <= nq) {
		aO = 0
		bK = aO
		bL = x
		bM = bF
		bN = 870
		bO = d
		bP = aO
		bQ = aO
		bR = aO
		bS = aO
		bT = aO
		bU = ia
		aT = at
		goto p
	}
	ib = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ib {
		v = bF
		g = d
		c = at
		goto f
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		v = bF
		g = d
		c = at
		goto f
	}
	dI = x
	dJ = bF
	dK = d
	dL = at
	goto am
bc:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nL = m.G26
	if nK != nL {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if io&1 == 0 {
		goto dL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		n = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
	n = c
bd:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[533])))
	q = Fn9046(m, v, nR, 1)
	a = m.M
	if q != 0 {
		goto dM
	}
	Y = b
	Z = c
	aa = v
	ab = 893
	ac = e
	ad = g
	ae = 0
	af = au
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
be:
	if dO != 0 {
		o = dN
		l = dO
		goto bc
	}
	i9 = 887
	ja = dN
	jb = j
	goto bN
dN:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[534])))
	nJ = m.Env.PyNumber_And(m, I, nI)
	a = m.M
	dN = I
	dO = nJ
	goto be
aa:
	if cw&1 == 0 {
		goto dO
	}
	il = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < il {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = il + 1
dP:
	o = am
	l = am
	goto bc
dQ:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nE = m.G26
	if nD != nE {
		goto dN
	}
	nF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = nF
	am = I
	goto aa
bL:
	nt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nu = m.G26
	nv = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[535])))
	if nt != nu {
		goto ab
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto dR
	}
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if ie <= 1073741823 {
		goto dS
	}
	cw = bG
	am = c
	goto aa
v:
	if I != 0 {
		goto dQ
	}
	ij = 885
	ik = j
	goto bM
dT:
	nC = m.Env.PyLong_FromLong(m, int32(uint32(dM)>>30))
	a = m.M
	I = nC
	goto v
ab:
	nB = m.Env.PyNumber_Rshift(m, c, id)
	a = m.M
	I = nB
	goto v
dR:
	ig = bG & 2
	ih = int32(uint32(bG) >> 3)
	if ih == 1 {
		goto dU
	}
	if ih != 2 {
		goto dV
	}
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ox = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kf = ow<<30 | ox
	if ig != 0 {
		goto dW
	}
	eD = kf
dX:
	if eD < 0 {
		goto ab
	}
	nw = m.Env.PyLong_FromLongLong(m, int64(uint64(eD)>>30))
	a = m.M
	I = nw
	goto v
dS:
	*(*int32)(unsafe.Add(a, uint32(c))) = ie + 1
	cw = bG
	am = c
	goto aa
dU:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ig != 0 {
		goto dY
	}
	dM = ii
dZ:
	if 0 <= dM {
		goto dT
	}
	goto ab
dV:
	nx = m.G26
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+48))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, c, id)
	a = m.M
	I = nA
	goto v
dW:
	eD = 0 - kf
	goto dX
dY:
	dM = 0 - ii
	goto dZ
dO:
	im = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if cw&2 == 0 {
		in = im
		goto d0
	}
	in = 1073741824 - im
d0:
	nG = m.Env.PyLong_FromLong(m, in&4095)
	a = m.M
	dN = am
	dO = nG
	goto be
bf:
	if dP != 0 {
		n = dP
		goto bd
	}
	is = 0
	Y = b
	Z = c
	aa = v
	ab = 889
	ac = e
	ad = g
	ae = is
	af = au
	ag = o
	ah = is
	ai = l
	aj = j
	goto b
dK:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[536])))
	nP = m.Env.PyNumber_And(m, c, nO)
	a = m.M
	dP = nP
	goto bf
dL:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if io&2 == 0 {
		ir = iq
		goto d1
	}
	ir = 1073741824 - iq
d1:
	nM = m.Env.PyLong_FromLong(m, ir&1073741823)
	a = m.M
	dP = nM
	goto bf
dM:
	it = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < it {
		goto bg
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iu
	if iu != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bg:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[537])))
	av = m.Env.PyNumber_Lshift(m, j, nT)
	a = m.M
	if av == 0 {
		Y = b
		Z = c
		aa = q
		ab = 895
		ac = e
		ad = g
		ae = 0
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[538])))
	aP = m.Env.PyNumber_Lshift(m, l, nV)
	a = m.M
	if aP == 0 {
		L = b
		N = 896
		O = e
		P = g
		Q = q
		R = av
		S = au
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	aw = Fn8974(m, av, aP, 1)
	a = m.M
	if aw == 0 {
		aW = aP
		aX = 896
		aY = g
		aZ = q
		a0 = av
		a1 = c
		a2 = o
		a3 = n
		a4 = l
		a5 = j
		goto n
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bh:
	ix = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bi:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[539])))
	aQ = Fn8973(m, n, nX, 32)
	a = m.M
	if aQ == 0 {
		Y = b
		Z = c
		aa = q
		ab = 897
		ac = e
		ad = g
		ae = aw
		af = au
		ag = o
		ah = n
		ai = l
		aj = j
		goto b
	}
	aR = Fn8974(m, aw, aQ, 1)
	a = m.M
	if aR == 0 {
		iz = 0
		bK = c
		bL = iz
		bM = iz
		bN = 897
		bO = g
		bP = q
		bQ = j
		bR = o
		bS = l
		bT = n
		bU = aw
		aT = aQ
		goto p
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iA {
		goto bj
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iB
	if iB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	iC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iC {
		goto bk
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iD
	if iD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bk:
	dQ = 0
	ax = Fn8974(m, aR, q, 1)
	a = m.M
	if ax == 0 {
		L = b
		N = 898
		O = e
		P = g
		Q = q
		R = aR
		S = dQ
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	iG = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[519])))
	dR = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[540])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dR, nZ)
	a = m.M
	if bH == 0 {
		goto d2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iH {
		ay = bH
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iH + 1
	ay = bH
bm:
	an = Fn8974(m, ax, ay, 1)
	a = m.M
	if an != 0 {
		goto d3
	}
	aW = ay
	aX = 900
	aY = g
	aZ = q
	a0 = ax
	a1 = c
	a2 = o
	a3 = n
	a4 = l
	a5 = j
	goto n
bn:
	Y = b
	Z = c
	aa = q
	ab = 900
	ac = e
	ad = g
	ae = ax
	af = dQ
	ag = o
	ah = n
	ai = l
	aj = j
	goto b
d2:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto d4
	}
	n0 = m.G15
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, iI, n1)
	a = m.M
	if n2 == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iJ = Fn8866(m, dR)
	a = m.M
	if iJ == 0 {
		goto bn
	}
	ay = iJ
	goto bm
d3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto bo
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bo:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto bp
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	iO = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[519])))
	dS = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[541])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dS, n4)
	a = m.M
	if bI == 0 {
		goto d5
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iP {
		J = bI
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iP + 1
	J = bI
bq:
	n8 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[542])))
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if iT == 0 {
		goto d6
	}
	oa = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, J, iS)
	a = m.M
	K = oa
d7:
	if K != 0 {
		goto d8
	}
	jq = b
	jr = c
	js = 0
	jt = J
	ju = 901
	jv = e
	jw = g
	jx = q
	jy = an
	jz = o
	jA = n
	jB = l
	jC = j
	goto ag
br:
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = dQ
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
d5:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto d9
	}
	n5 = m.G15
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, iQ, n6)
	a = m.M
	if n7 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	iR = Fn8866(m, dS)
	a = m.M
	if iR == 0 {
		goto br
	}
	J = iR
	goto bq
d6:
	ob = m.Env.PyObject_GetAttr(m, J, iS)
	a = m.M
	K = ob
	goto d7
d8:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		goto bs
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bs:
	oc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	od = m.G28
	if oc == od {
		goto ea
	}
	bJ = K
	i0 = b + 76
	aS = 0
	i1 = -2147483647
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	az = Fn8850(m, bJ, i0, i1)
	a = m.M
	if aS == 0 {
		goto ac
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i2 {
		goto ac
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i3
	if i3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ac:
	i4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i4 {
		goto bt
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i5
	if i5 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	if az != 0 {
		goto ec
	}
	L = b
	N = 901
	O = e
	P = g
	Q = q
	R = an
	S = 0
	T = c
	U = o
	V = n
	W = l
	X = j
	goto c
ea:
	dT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iW {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iW + 1
ed:
	iX = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iX {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iX + 1
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iY {
		goto bu
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iZ
	if iZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bu:
	bJ = dT
	i0 = b + 72
	aS = dU
	i1 = 2
	goto eb
ec:
	i6 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[519])))
	of = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[522])))
	og = m.Env.PyDict_SetItem(m, oe, of, g)
	a = m.M
	if !(0 <= og) {
		L = b
		N = 904
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i7 = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[519])))
	oi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[526])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, c)
	a = m.M
	if !(0 <= oj) {
		L = b
		N = 905
		O = e
		P = g
		Q = q
		R = an
		S = az
		T = c
		U = o
		V = n
		W = l
		X = j
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i8 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = i8 + 1
ef:
	er = b
	es = c
	et = q
	ca = e
	eu = g
	ev = an
	ew = az
	ex = az
	ey = o
	ez = n
	eA = l
	eB = j
	goto x
b1:
	jl = 18628
	goto b2
bA:
	jq = bV
	jr = bW
	js = 0
	jt = bX
	ju = bY
	jv = bZ
	jw = b0
	jx = b1
	jy = b6
	jz = b3
	jA = b5
	jB = b4
	jC = b2
	goto ag
}
