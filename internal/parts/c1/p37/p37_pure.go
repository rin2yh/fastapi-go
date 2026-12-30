//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p36"
	"unsafe"
)

func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, h1, b, h2, bp, bq, cz, h3, h4, ab, bh, h5, h6, h7, bi, cA int32
	var ay, h8, cB, h9, cC, ia, bj, ib, ic, id, cD, cE, ie, i, cF, ig int32
	var br, ih, az, cG, cH, ii, ij, ik, cI, I, il, cJ, im, cK, in, io int32
	var s, cL, cM, cN, ip, bs, iq, aA, cO, cP, ir, is, it, cQ, J, iu int32
	var iv, bt, bu, cR, cS, cT, cU, aB, al, cV, cW, aC, cX, cY, cZ, c0 int32
	var iw, ix, bv, bw, c1, c2, c3, c4, aD, c5, am, c6, t, c7, c8, c9 int32
	var da, db, dc, an, bx, iy, iz, iA, iB, dd, de, df, dg, dh, di, iC int32
	var by, iD, aE, dj, dk, iE, iF, iG, dl, j, dm, iH, bz, iI, aF, dn int32
	var do, iJ, iK, iL, dp, K, iM, iN, bA, bB, dq, dr, ds, dt, aG, ao int32
	var du, dv, aH, dw, dx, dy, dz, iO, iP, bC, bD, dA, dB, dC, dD, dE int32
	var aI, ap, dF, u, dG, dH, dI, dJ, dK, dL, iQ, iR, iS, iT, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, iU, bE, iV, aJ, dV, dW, iW, iX, iY int32
	var dX, L, iZ, dY, i0, dZ, i1, i2, v, d0, d1, d2, i3, bF, i4, aK int32
	var d3, d4, i5, i6, i7, d5, N, i8, i9, bG, bH, d6, d7, d8, d9, aL int32
	var aq, ea, eb, aM, ec, ed, ee, ef, ja, jb, bI, bJ, eg, eh, ei, ej int32
	var aN, ek, ar, el, w, em, en, eo, ep, eq, er, bk, jc, jd, je, jf int32
	var es, et, eu, ev, ew, jg, bK, jh, aO, ex, ey, ji, jj, jk, ez, x int32
	var eA, jl, bL, jm, aP, eB, eC, jn, jo, jp, eD, O, jq, jr, bM, bN int32
	var eE, eF, eG, eH, aQ, as, eI, eJ, aR, eK, eL, eM, eN, js, jt, bO int32
	var bP, eO, eP, eQ, eR, eS, aS, bQ, eT, y, eU, eV, eW, eX, ju, jv int32
	var jw, jx, eY, eZ, e0, e1, e2, e3, e4, e5, jy, jz, Q, jA, e6, jB int32
	var e7, jC, jD, z, e8, e9, jE, jF, R, jG, jH, bR, bS, fa, fb, fc int32
	var fd, aT, fe, bT, ff, aU, fg, fh, jI, jJ, bU, bV, fi, fj, fk, fl int32
	var aV, fm, bW, fn, A, fo, fp, fq, fr, bX, jK, jL, jM, jN, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, jO, jP, S, jQ, jR, bY, bZ, fB, fC int32
	var fD, fE, aW, fF, b0, fG, at, fH, fI, b1, jS, jT, c, fJ, fK, jU int32
	var fL, fM, fN, jV, fO, jW, jX, jY, B, fP, jZ, j0, T, j1, j2, b2 int32
	var b3, fQ, fR, fS, fT, aX, fU, b4, fV, aY, fW, fX, j3, j4, b5, b6 int32
	var fY, fZ, f0, f1, aZ, b7, f2, f3, C, f4, f5, f6, f7, f8, j5, j6 int32
	var j7, j8, f9, ga, gb, gc, j9, ka, D, gd, kb, kc, U, kd, ke, b8 int32
	var b9, ge, gf, gg, gh, a0, gi, ca, gj, a1, gk, gl, kf, kg, cb, cc int32
	var gm, gn, gp, gq, gr, cd, a2, gs, E, gt, gu, gv, gw, gx, kh, ki int32
	var kj, kk, gy, gz, gA, gB, gC, gD, gE, gF, gG, kl, km, V, kn, ko int32
	var ce, cf, gH, gI, gJ, gK, gL, cg, a3, gM, au, gN, gO, kp, kq, d int32
	var gP, gQ, kr, gR, gS, ks, gT, kt, gU, ku, kv, F, gV, kw, kx, W int32
	var ky, kz, ch, ci, gW, gX, gY, gZ, a4, g0, cj, g1, a5, g2, g3, kA int32
	var kB, ck, cl, g4, g5, g6, g7, g8, cm, a6, g9, h, ha, hb, hc, hd int32
	var kC, kD, kE, kF, he, hf, ac, hg, hh, kG, kH, k, kI, kJ, X, kK int32
	var kL, cn, co, hi, hj, hk, hl, a7, hm, cp, hn, a8, ho, hp, kM, kN int32
	var cq, cr, hq, hr, hs, ht, a9, hu, cs, hv, P, hw, hx, hy, hz, ba int32
	var hA, hB, hC, hD, av, aw, ax, hE, hF, ct, cu, bl, bm, Y, Z, hG int32
	var hH, hI, bb, cv, cw, cx, ad, ae, af, ag, hJ, hK, bn, hL, hM, hN int32
	var ah, ai, aj, ak, hO, hP, bc, bd, be, bf, l, n, o, hQ, G, H int32
	var p, q, r, hR, e, f, g, hS, hT, hU, hV, hW, hX, aa, bo, hY int32
	var hZ, h0, bg int32
	var kO int64
	_, _ = h7, id
	cy = 0
	h1 = m.G0
	b = h1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	h2 = m.G1
	kO = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	if l3 == cy {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 65447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 95378
	ib = m.G10
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bj+94797, b)
	a = m.M
e:
	h0 = m.G1
	Fn1645(m, h0+65419, 202, h0+2171)
	a = m.M
	bg = 0
j:
	m.G0 = b + 64
	return bg
F:
	if i == 0 {
		goto bh
	}
	cF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[2])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[3])))
	ih = *(*int32)(unsafe.Add(a, uint32(br)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ig, br, ih)
	a = m.M
	if az == 0 {
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		I = az
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
	I = az
G:
	il = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	im = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if cK == 0 {
		goto bj
	}
	in = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, I, cJ)
	a = m.M
	s = in
bk:
	if s == 0 {
		bn = I
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	cN = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[5])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bs, iq)
	a = m.M
	if aA == 0 {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		J = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO + 1
	J = aA
I:
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iv = m.G21
	if iu == iv {
		goto bm
	}
	aB = J
	al = 0
	cV = b + 60
	cW = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	aC = Fn1643(m, aB, cV, cW)
	a = m.M
	if al == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aC == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G21
	if iw == ix {
		goto bo
	}
	aD = s
	c5 = b + 60
	am = 0
	c6 = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	t = Fn1643(m, aD, c5, c6)
	a = m.M
	if am == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	an = 0
	bx = 206
	if t == an {
		G = an
		H = bx
		goto d
	}
	iy = m.G12
	if t == iy {
		goto M
	}
	iz = m.G11
	if t == iz {
		goto M
	}
	iA = m.G5
	if t != iA {
		goto bq
	}
M:
	iB = m.G12
	df = base.B2i32(t == iB)
br:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if df == 0 {
		goto O
	}
	di = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[6])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aE == 0 {
		goto bs
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		j = aE
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj + 1
	j = aE
P:
	dm = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[2])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[5])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if aF == 0 {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dn {
		K = aF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dn + 1
	K = aF
Q:
	iM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iN = m.G21
	if iM == iN {
		goto bu
	}
	aG = K
	ao = 0
	du = b + 60
	dv = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aH = Fn1643(m, aG, du, dv)
	a = m.M
	if ao == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto R
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if aH == 0 {
		bn = j
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = m.G21
	if iO == iP {
		goto bw
	}
	dE = b + 60
	aI = j
	ap = 0
	dF = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	u = Fn1643(m, aI, dE, dF)
	a = m.M
	if ap == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto T
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if u == 0 {
		goto r
	}
	iQ = m.G12
	if u == iQ {
		goto U
	}
	iR = m.G11
	if u == iR {
		goto U
	}
	iS = m.G5
	if u != iS {
		goto by
	}
U:
	iT = m.G12
	dN = base.B2i32(u == iT)
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto V
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if dN == 0 {
		goto O
	}
	dQ = 0
	dR = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		bl = dQ
		bm = dR
		goto s
	}
	dT = m.G12
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	bl = dQ
	bm = dT
s:
	e = bl
	f = bm
	g = 0
a:
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if e == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		aa = f
		goto l
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hW {
		aa = f
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	if hX != 0 {
		aa = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = f
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo == 0 {
		bg = aa
		goto j
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		bg = aa
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		bg = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bg = aa
	goto j
bA:
	ie = m.Env.PyObject_GetAttr(m, ay, cB)
	a = m.M
	i = ie
	goto F
bB:
	if ab == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
u:
	h8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if cC == 0 {
		goto bA
	}
	ia = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, ay, cB)
	a = m.M
	i = ia
	goto F
D:
	if l2 != 1 {
		goto bg
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ay = bi
	goto u
E:
	h3 = m.G1
	h4 = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, bp, h3+65447)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h4 < 0 {
		goto bB
	}
	if l2 != 0 {
		ay = ab
		goto u
	}
	if ab != 0 {
		ay = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 65447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 95378
	h5 = m.G10
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bh+94797, b+32)
	a = m.M
	goto e
bf:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cz + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	goto E
b:
	hR = m.G1
	Fn1645(m, hR+65419, r, hR+2171)
	a = m.M
	e = p
	f = 0
	g = q
	goto a
d:
	p = 0
	q = G
	r = H
	goto b
r:
	G = 0
	H = 206
	goto d
c:
	hQ = m.G1
	Fn1645(m, hQ+65419, o, hQ+2171)
	a = m.M
	e = l
	f = 0
	g = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	l = bc
	n = be
	o = bf
	goto c
h:
	hO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hO {
		l = ah
		n = aj
		o = ak
		goto c
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hP
	if hP != 0 {
		l = ah
		n = aj
		o = ak
		goto c
	}
	bc = ah
	bd = ai
	be = aj
	bf = ak
	goto g
X:
	hN = 0
	ah = hN
	ai = hL
	aj = hN
	ak = hM
	goto h
k:
	hL = bn
	hM = 206
	goto X
i:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		l = ad
		n = af
		o = ag
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK == 0 {
		bc = ad
		bd = ae
		be = af
		bf = ag
		goto g
	}
	l = ad
	n = af
	o = ag
	goto c
v:
	ad = 0
	ae = cv
	af = cw
	ag = cx
	goto i
n:
	cv = s
	cw = 0
	cx = 206
	goto v
f:
	hG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hG <= 1073741823 {
		goto bE
	}
	hH = 0
	l = hH
	n = hH
	o = Z
	goto c
bh:
	de = m.G1
	Fn1645(m, de+65419, 204, de+2171)
	a = m.M
	aa = 0
	goto l
bi:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bF
	}
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cH, ij)
	a = m.M
	if ik == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cI = Fn1648(m, br)
	a = m.M
	if cI == 0 {
		goto r
	}
	I = cI
	goto G
bj:
	io = m.Env.PyObject_GetAttr(m, I, cJ)
	a = m.M
	s = io
	goto bk
bl:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bG
	}
	ir = m.G15
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, cP, is)
	a = m.M
	if it == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cQ = Fn1648(m, bs)
	a = m.M
	if cQ == 0 {
		goto n
	}
	J = cQ
	goto I
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cR + 1
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cS + 1
bI:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aB = bt
	al = bu
	cV = b + 56
	cW = 2
	goto bn
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
bJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c2 + 1
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aD = bv
	c5 = b + 56
	am = bw
	c6 = 2
	goto bp
bq:
	dd = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dd {
		df = dd
		goto br
	}
	Y = t
	Z = 206
	goto f
O:
	dU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[2])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[3])))
	iV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bE, iV)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dV {
		L = aJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV + 1
	L = aJ
aa:
	iZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[4])))
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dZ == 0 {
		goto bM
	}
	i1 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	v = i1
bN:
	if v != 0 {
		goto bO
	}
	av = 0
	aw = L
	ax = 210
w:
	hE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hE <= 1073741823 {
		goto bP
	}
	l = av
	n = 0
	o = ax
	goto c
bs:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bQ
	}
	iE = m.G15
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, dk, iF)
	a = m.M
	if iG == 0 {
		G = an
		H = bx
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dl = Fn1648(m, by)
	a = m.M
	if dl == 0 {
		G = an
		H = bx
		goto d
	}
	j = dl
	goto P
bt:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bR
	}
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, do, iK)
	a = m.M
	if iL == 0 {
		bn = j
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dp = Fn1648(m, bz)
	a = m.M
	if dp == 0 {
		bn = j
		goto k
	}
	K = dp
	goto Q
bu:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq + 1
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dr + 1
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	aG = bA
	ao = bB
	du = b + 56
	dv = 2
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
bU:
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB + 1
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	dE = b + 56
	aI = bC
	ap = bD
	dF = 2
	goto bx
by:
	dM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bz
	}
	Y = u
	Z = 206
	goto f
x:
	G = cu
	H = 210
	goto d
bL:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dW, iX)
	a = m.M
	if iY == 0 {
		cu = an
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn1648(m, bE)
	a = m.M
	if dX == 0 {
		cu = an
		goto x
	}
	L = dX
	goto aa
bM:
	i2 = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	v = i2
	goto bN
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	d2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[2])))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bF, i4)
	a = m.M
	if aK == 0 {
		goto bX
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		N = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3 + 1
	N = aK
ae:
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i9 = m.G21
	if i8 == i9 {
		goto bY
	}
	aL = N
	aq = 0
	ea = b + 60
	eb = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	aM = Fn1643(m, aL, ea, eb)
	a = m.M
	if aq == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	if aM == 0 {
		goto z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jb = m.G21
	if ja == jb {
		goto b0
	}
	aN = v
	ek = b + 60
	ar = 0
	el = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	w = Fn1643(m, aN, ek, el)
	a = m.M
	if ar == 0 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto A
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto ag
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto ah
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	bk = 0
	if w == bk {
		cu = bk
		goto x
	}
	jc = m.G12
	if w == jc {
		goto ai
	}
	jd = m.G11
	if w == jd {
		goto ai
	}
	je = m.G5
	if w != je {
		goto b2
	}
ai:
	jf = m.G12
	et = base.B2i32(w == jf)
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aj
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if et == 0 {
		goto ak
	}
	ew = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[2])))
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[6])))
	jh = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bK, jh)
	a = m.M
	if aO == 0 {
		goto b4
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		x = aO
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex + 1
	x = aO
al:
	eA = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[2])))
	bL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[7])))
	jm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jl, bL, jm)
	a = m.M
	if aP == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		O = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
	O = aP
am:
	jq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jr = m.G21
	if jq == jr {
		goto b6
	}
	aQ = O
	as = 0
	eI = b + 60
	eJ = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aR = Fn1643(m, aQ, eI, eJ)
	a = m.M
	if as == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto an
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	if aR == 0 {
		goto C
	}
	js = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jt = m.G21
	if js == jt {
		goto b8
	}
	eS = b + 60
	aS = x
	bQ = 0
	eT = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	y = Fn1643(m, aS, eS, eT)
	a = m.M
	Fn1627(m, bQ)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto ao
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	if y != 0 {
		goto ca
	}
	G = 0
	H = 211
	goto d
z:
	cv = v
	cw = 0
	cx = 210
	goto v
bX:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cb
	}
	i5 = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, d4, i6)
	a = m.M
	if i7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	d5 = Fn1648(m, bF)
	a = m.M
	if d5 == 0 {
		goto z
	}
	N = d5
	goto ae
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d6 + 1
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d7 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d7 + 1
cd:
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aL = bG
	aq = bH
	ea = b + 56
	eb = 2
	goto bZ
b0:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
ce:
	eh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eh {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eh + 1
cf:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	aN = bI
	ek = b + 56
	ar = bJ
	el = 2
	goto b1
b2:
	es = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= es {
		et = es
		goto b3
	}
	Y = w
	Z = 210
	goto f
ak:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[3])))
	Q = Fn1638(m, jz)
	a = m.M
	if Q == 0 {
		hD = bk
		goto as
	}
	jA = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[8])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if e7 == 0 {
		goto cg
	}
	jC = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, Q, e6)
	a = m.M
	z = jC
ch:
	if z != 0 {
		goto ci
	}
	hL = Q
	hM = 214
	goto X
at:
	G = bk
	H = 211
	goto d
b4:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cj
	}
	ji = m.G15
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, ey, jj)
	a = m.M
	if jk == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	ez = Fn1648(m, bK)
	a = m.M
	if ez == 0 {
		goto at
	}
	x = ez
	goto al
C:
	av = 0
	aw = x
	ax = 211
	goto w
b5:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ck
	}
	jn = m.G15
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eC, jo)
	a = m.M
	if jp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eD = Fn1648(m, bL)
	a = m.M
	if eD == 0 {
		goto C
	}
	O = eD
	goto am
b6:
	bM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eE {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eE + 1
cl:
	eF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eF {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eF + 1
cm:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	aQ = bM
	as = bN
	eI = b + 56
	eJ = 2
	goto b7
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eO {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eO + 1
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eP + 1
co:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eS = b + 56
	aS = bO
	bQ = bP
	eT = 2
	goto b9
ca:
	ju = m.G12
	if y == ju {
		goto aw
	}
	jv = m.G11
	if y == jv {
		goto aw
	}
	jw = m.G5
	if y != jw {
		goto cp
	}
aw:
	jx = m.G12
	eZ = base.B2i32(y == jx)
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if eZ == 0 {
		goto ak
	}
	e2 = 0
	e3 = m.G12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		bl = e2
		bm = e3
		goto s
	}
	e5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e = e2
	f = e5
	g = 0
	goto a
cp:
	eY = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto cq
	}
	Y = y
	Z = 211
	goto f
as:
	G = hD
	H = 214
	goto d
cg:
	jD = m.Env.PyObject_GetAttr(m, Q, e6)
	a = m.M
	z = jD
	goto ch
ci:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[7])))
	R = Fn1638(m, jF)
	a = m.M
	if R == 0 {
		goto az
	}
	jG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jH = m.G21
	if jG == jH {
		goto cr
	}
	aT = R
	fe = b + 60
	bT = 0
	ff = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	aU = Fn1643(m, aT, fe, ff)
	a = m.M
	Fn1627(m, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if aU == 0 {
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jJ = m.G21
	if jI == jJ {
		goto ct
	}
	aV = z
	fm = b + 60
	bW = 0
	fn = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	A = Fn1643(m, aV, fm, fn)
	a = m.M
	Fn1627(m, bW)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	fq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fq {
		goto aC
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fr
	if fr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aC:
	bX = 0
	if A == bX {
		hD = bX
		goto as
	}
	jK = m.G12
	if A == jK {
		goto aD
	}
	jL = m.G11
	if A == jL {
		goto aD
	}
	jM = m.G5
	if A != jM {
		goto cv
	}
aD:
	jN = m.G12
	ft = base.B2i32(A == jN)
cw:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	if ft == 0 {
		goto cx
	}
	fw = 0
	fx = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < fy {
		bl = fw
		bm = fx
		goto s
	}
	fz = m.G11
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	e = fw
	f = fz
	g = 0
	goto a
az:
	cv = z
	cw = 0
	cx = 214
	goto v
cr:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fb + 1
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	aT = bR
	fe = b + 56
	bT = bS
	ff = 2
	goto cs
ct:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi + 1
cA:
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cB:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	aV = bU
	fm = b + 56
	bW = bV
	fn = 2
	goto cu
cv:
	fs = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto cw
	}
	Y = A
	Z = 214
	goto f
cx:
	fA = 216
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[5])))
	S = Fn1638(m, jP)
	a = m.M
	if S == 0 {
		G = bX
		H = fA
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jR = m.G21
	if jQ == jR {
		goto cC
	}
	aW = S
	fF = b + 60
	b0 = 0
	fG = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	at = Fn1643(m, aW, fF, fG)
	a = m.M
	Fn1627(m, b0)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	b1 = 0
	if at == b1 {
		G = b1
		H = fA
		goto d
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[9])))
	c = Fn1754(m, at, jT)
	a = m.M
	if c != 0 {
		goto cE
	}
	Y = at
	Z = 216
	goto f
cC:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fB + 1
cF:
	fC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fC + 1
cG:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	aW = bY
	fF = b + 56
	b0 = bZ
	fG = 2
	goto cD
cE:
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	jU = m.G5
	if c != jU {
		goto cH
	}
	fL = m.G11
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 0
	jV = m.G5
	if 1073741823 < fM {
		e = jV
		f = fL
		g = fN
		goto a
	}
	fO = m.G11
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM + 1
	jW = m.G5
	e = jW
	f = fO
	g = fN
	goto a
cH:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[6])))
	B = Fn1638(m, jY)
	a = m.M
	if B == 0 {
		p = c
		q = b1
		r = 220
		goto b
	}
	fP = 220
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[5])))
	T = Fn1638(m, j0)
	a = m.M
	if T == 0 {
		ad = c
		ae = B
		af = 0
		ag = fP
		goto i
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j2 = m.G21
	if j1 == j2 {
		goto cI
	}
	aX = T
	fU = b + 60
	b4 = 0
	fV = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	aY = Fn1643(m, aX, fU, fV)
	a = m.M
	Fn1627(m, b4)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if aY != 0 {
		goto cK
	}
	ad = c
	ae = B
	af = 0
	ag = fP
	goto i
cI:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fQ + 1
cL:
	fR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fR + 1
cM:
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	aX = b2
	fU = b + 56
	b4 = b3
	fV = 2
	goto cJ
cK:
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j4 = m.G21
	if j3 == j4 {
		goto cN
	}
	aZ = B
	b7 = 0
	f2 = b + 60
	f3 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	C = Fn1643(m, aZ, f2, f3)
	a = m.M
	Fn1627(m, b7)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	f8 = 0
	if C != 0 {
		goto cP
	}
	p = c
	q = f8
	r = 220
	goto b
cN:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fY {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fY + 1
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	aZ = b5
	b7 = b6
	f2 = b + 56
	f3 = 2
	goto cO
cP:
	j5 = m.G12
	if C == j5 {
		goto aP
	}
	j6 = m.G11
	if C == j6 {
		goto aP
	}
	j7 = m.G5
	if C != j7 {
		goto cS
	}
aP:
	j8 = m.G12
	ga = base.B2i32(C == j8)
cT:
	gb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	if ga != 0 {
		goto aR
	}
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[6])))
	D = Fn1638(m, ka)
	a = m.M
	if D != 0 {
		goto cU
	}
	p = c
	q = f8
	r = 221
	goto b
cS:
	f9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= f9 {
		ga = f9
		goto cT
	}
	ah = c
	ai = C
	aj = 0
	ak = 220
	goto h
cV:
	gG = 224
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[7])))
	V = Fn1638(m, km)
	a = m.M
	if V == 0 {
		p = c
		q = gx
		r = gG
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ko = m.G21
	if kn == ko {
		goto cW
	}
	gL = b + 60
	cg = 0
	a3 = V
	gM = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	au = Fn1643(m, a3, gL, gM)
	a = m.M
	Fn1627(m, cg)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aS:
	if au != 0 {
		goto cY
	}
	p = c
	q = 0
	r = gG
	goto b
aR:
	gC = 0
	gD = m.G12
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		e = c
		f = gD
		g = gC
		goto a
	}
	gF = m.G12
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE + 1
	e = c
	f = gF
	g = gC
	goto a
cU:
	gd = 221
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[7])))
	U = Fn1638(m, kc)
	a = m.M
	if U == 0 {
		av = c
		aw = D
		ax = gd
		goto w
	}
	kd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ke = m.G21
	if kd == ke {
		goto cZ
	}
	a0 = U
	gi = b + 60
	ca = 0
	gj = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	a1 = Fn1643(m, a0, gi, gj)
	a = m.M
	Fn1627(m, ca)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if a1 != 0 {
		goto c1
	}
	av = c
	aw = D
	ax = gd
	goto w
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ge {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
c2:
	gf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gf + 1
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	a0 = b8
	gi = b + 56
	ca = b9
	gj = 2
	goto c0
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kg = m.G21
	if kf == kg {
		goto c4
	}
	gr = b + 60
	cd = 0
	a2 = D
	gs = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	E = Fn1643(m, a2, gr, gs)
	a = m.M
	Fn1627(m, cd)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	gx = 0
	if E != 0 {
		goto c6
	}
	p = c
	q = gx
	r = 221
	goto b
c4:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gm + 1
c7:
	gn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gn {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gn + 1
c8:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	gr = b + 56
	cd = cc
	a2 = cb
	gs = 2
	goto c5
c6:
	kh = m.G12
	if E == kh {
		goto aY
	}
	ki = m.G11
	if E == ki {
		goto aY
	}
	kj = m.G5
	if E != kj {
		goto c9
	}
aY:
	kk = m.G12
	gz = base.B2i32(E == kk)
da:
	gA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gA {
		goto aZ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gB
	if gB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aZ:
	if gz == 0 {
		goto cV
	}
	goto aR
c9:
	gy = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto da
	}
	ah = c
	ai = E
	aj = 0
	ak = 221
	goto h
cW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gH {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gH + 1
db:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gI {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gI + 1
dc:
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	gL = b + 56
	cg = cf
	a3 = ce
	gM = 2
	goto cX
cY:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[9])))
	d = Fn1754(m, au, kq)
	a = m.M
	if d == 0 {
		ah = c
		ai = au
		aj = 0
		ak = 224
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gP {
		goto a1
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gQ
	if gQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a1:
	kr = m.G5
	if d != kr {
		goto dd
	}
	gR = m.G11
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ks = m.G5
	if 1073741823 < gS {
		e = c
		f = gR
		g = ks
		goto a
	}
	gT = m.G11
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	kt = m.G5
	e = c
	f = gT
	g = kt
	goto a
dd:
	gU = 227
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[6])))
	F = Fn1638(m, kv)
	a = m.M
	if F == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	gV = 228
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[5])))
	W = Fn1638(m, kx)
	a = m.M
	if W == 0 {
		ad = c
		ae = F
		af = d
		ag = gV
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kz = m.G21
	if ky == kz {
		goto de
	}
	a4 = W
	g0 = b + 60
	cj = 0
	g1 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	a5 = Fn1643(m, a4, g0, g1)
	a = m.M
	Fn1627(m, cj)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a2:
	if a5 != 0 {
		goto dg
	}
	ad = c
	ae = F
	af = d
	ag = gV
	goto i
de:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gW {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gW + 1
dh:
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
di:
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gY {
		goto a3
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gZ
	if gZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	a4 = ch
	g0 = b + 56
	cj = ci
	g1 = 2
	goto df
dg:
	kA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kB = m.G21
	if kA == kB {
		goto dj
	}
	g8 = b + 60
	cm = 0
	a6 = F
	g9 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	h = Fn1643(m, a6, g8, g9)
	a = m.M
	Fn1627(m, cm)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto a4
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	if h == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	kC = m.G12
	if h == kC {
		goto a6
	}
	kD = m.G11
	if h == kD {
		goto a6
	}
	kE = m.G5
	if h != kE {
		goto dl
	}
a6:
	kF = m.G12
	hf = base.B2i32(h == kF)
dm:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if hf != 0 {
		goto dn
	}
	if 1073741823 < ac {
		goto a7
	}
	hg = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a7:
	hh = 229
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[6])))
	k = Fn1638(m, kH)
	a = m.M
	if k == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[7])))
	X = Fn1638(m, kJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G21
	if kK == kL {
		goto do
	}
	a7 = X
	hm = b + 60
	cp = 0
	hn = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	a8 = Fn1643(m, a7, hm, hn)
	a = m.M
	Fn1627(m, cp)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ho {
		goto a9
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hp
	if hp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	if a8 == 0 {
		goto a8
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kN = m.G21
	if kM == kN {
		goto dq
	}
	a9 = k
	hu = b + 60
	cs = 0
	hv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	P = Fn1643(m, a9, hu, hv)
	a = m.M
	Fn1627(m, cs)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ba:
	hy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bb:
	if P == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba <= 1073741823 {
		goto ds
	}
	e = c
	f = P
	g = d
	goto a
dj:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g4 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g4 + 1
dt:
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < g5 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = g5 + 1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g8 = b + 56
	cm = cl
	a6 = ck
	g9 = 2
	goto dk
dl:
	he = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= he {
		hf = he
		goto dm
	}
	ah = c
	ai = h
	aj = d
	ak = 227
	goto h
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if hA <= 1073741823 {
		goto dv
	}
	l = c
	n = d
	o = 230
	goto c
do:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
dw:
	hj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hj {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hj + 1
dx:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bd:
	a7 = cn
	hm = b + 56
	cp = co
	hn = 2
	goto dp
dn:
	if 1073741823 < ac {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	if ac == 1073741823 {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		e = c
		f = h
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = h
	g = d
	goto a
dq:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hq + 1
dy:
	hr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hr + 1
dz:
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto be
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	a9 = cq
	hu = b + 56
	cs = cr
	hv = 2
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(P))) = ba + 1
	if ba == 1073741823 {
		e = c
		f = P
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		e = c
		f = P
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = c
	f = P
	g = d
	goto a
dv:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	hC = 230
	if hB != 0 {
		l = c
		n = d
		o = hC
		goto c
	}
	bc = c
	bd = k
	be = d
	bf = hC
	goto g
bP:
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hF
	ct = 0
	if hF == ct {
		bc = av
		bd = aw
		be = ct
		bf = ax
		goto g
	}
	l = av
	n = ct
	o = ax
	goto c
bE:
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	bb = 0
	if hI == bb {
		bc = bb
		bd = Y
		be = bb
		bf = Z
		goto g
	}
	l = bb
	n = bb
	o = Z
	goto c
}
func Fn1768(m *base.Module) int32 {
	a := m.M
	var bY, b, az, c, Z, bZ, b0, b1, b2, aA, aa, b3, b4, b5, b6, aB int32
	var ab, b7, b8, b9, ca, aC, o, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aD, aE, as, co, cp, cq, aF, aG, at, cr, cs, ct int32
	var aH, d, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aI, ac, c5, c6, c7, c8, aJ, u, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, aK, P, dj, dk, dl, dm, dn int32
	var aL, ad, do, dp, dq, dr, aM, ae, ds, dt, du, dv, aN, af, dw, dx int32
	var dy, dz, aO, ag, dA, dB, dC, dD, aP, r, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aQ, Q, dP, dQ, dR, dS, dT, aR, v, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, aS, ah, d4, d5, d6, d7, aT, s int32
	var d8, d9, ea, eb, aU, ec, ed, ee, ef, eg, eh, aV, g, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, aW, es, aX, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, aY, ai, eC, eD, eE, eF, aZ, aj, eG, eH, eI, eJ, a0 int32
	var ak, eK, eL, eM, eN, a1, al, eO, eP, eQ, eR, a2, am, eS, eT, eU int32
	var eV, a3, an, eW, eX, eY, eZ, a4, ao, e0, e1, e2, e3, a5, R, e4 int32
	var e5, e6, e7, e8, a6, G, e9, fa, fb, fc, fd, fe, a7, S, ff, fg int32
	var fh, fi, fj, a8, x, fk, fl, fm, fn, fo, fp, fq, fr, fs, a9, E int32
	var ft, fu, fv, fw, fx, fy, fz, ba, H, fA, fB, bb, fC, fD, fE, bc int32
	var T, fF, fG, fH, fI, fJ, bd, F, fK, fL, fM, fN, fO, fP, fQ, be int32
	var p, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bf, I int32
	var f4, f5, f6, f7, f8, f9, bg, y, ga, gb, gc, gd, ge, gf, gg, gh int32
	var bh, U, gi, gj, gk, gl, gm, bi, A, gn, gp, gq, gr, gs, gt, gu int32
	var gv, bj, J, gw, gx, gy, gz, gA, gB, bk, K, gC, gD, gE, gF, gG int32
	var gH, bl, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bm, h, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, bn, L, hd, he, hf, hg, hh, hi, bo, j, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bp int32
	var hA, hB, hC, bq, N, hD, hE, hF, hG, hH, br, B, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, bs, V, hQ, bt, hR, hS, hT, bu, ap, hU, hV, hW int32
	var hX, bv, C, hY, hZ, h0, h1, h2, h3, h4, h5, bw, e, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, au, is, it, iu, bx, l, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, iI, by, iJ, iK, iL, bz, O, iM, iN, iO, iP int32
	var iQ, iR, bA, t, iS, iT, iU, iV, iW, iX, iY, bB, iZ, i0, i1, bC int32
	var q, i2, i3, i4, i5, bD, av, i6, i7, i8, i9, ja, jb, bE, W, jc int32
	var jd, je, jf, jg, bF, X, jh, ji, jj, jk, jl, bG, D, jm, jn, jo int32
	var jp, bH, jq, jr, js, bI, z, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var bJ, k, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aw, jO int32
	var jP, jQ, jR, jS, jT, bK, i, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, bL, j4, j5, j6, bM, j7, j8, j9, ka, kb, kc, kd, bN, f, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, aq, kw, kx, ky, kz, kA, bO, Y, kB, kC, kD, kE, kF, bP, n int32
	var kG, kH, bQ, kI, kJ, kK, kL, kM, bR, kN, kO, kP, kQ, kR, bS, bT int32
	var bU, ax, bV, ay, bW, bX, ar int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ int64
	bY = m.G0
	b = bY - 672
	m.G0 = b
	az = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ar = az
		goto b
	}
	Z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	aA = Fn1807(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	aB = Fn1807(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[13])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	aC = Fn1807(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	aD = Fn1807(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[12])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[39])))
	aF = Fn1807(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[12])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[18])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	aH = Fn1807(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[43]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn1807(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	aJ = Fn1807(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[84]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn1807(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[98])))
	aL = Fn1807(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[13])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
	aM = Fn1807(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	aN = Fn1807(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[106]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[13])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
	aO = Fn1807(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[108]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[13])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111])))
	aP = Fn1807(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[112]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn1807(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	aR = Fn1807(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[130])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn1807(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[13])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[135])))
	aT = Fn1807(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[136]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn1807(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn1807(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[13])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	aZ = Fn1807(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[160])))
	a0 = Fn1807(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[161]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[13])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[163])))
	a1 = Fn1807(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[166])))
	a2 = Fn1807(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[167]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	a3 = Fn1807(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[170]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[12])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[172])))
	a4 = Fn1807(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[13])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[175])))
	a5 = Fn1807(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[176]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	a6 = Fn1807(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[186])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	a7 = Fn1807(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[188]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	a8 = Fn1807(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	a9 = Fn1807(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[201]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[206])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	ba = Fn1807(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[211])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[212])))
	bc = Fn1807(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[213]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[216])))
	bd = Fn1807(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[217]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	be = Fn1807(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	bf = Fn1807(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	bg = Fn1807(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[240]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	bh = Fn1807(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[250])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[251])))
	bi = Fn1807(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[252]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	bj = Fn1807(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[260])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[261])))
	bk = Fn1807(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[265])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[266])))
	bl = Fn1807(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[267]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[271])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn1807(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[273]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn1807(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[290])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[291])))
	bo = Fn1807(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[292]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn1807(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[306])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[307])))
	br = Fn1807(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[308]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[311])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[312])))
	bs = Fn1807(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[315])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[316])))
	bu = Fn1807(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[317]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[12])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[319])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[320])))
	bv = Fn1807(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[321]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324])))
	bw = Fn1807(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[325]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn1807(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[340])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	bz = Fn1807(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[344])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[345])))
	bA = Fn1807(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[346]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[350])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[351])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn1807(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[353]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[357])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[358])))
	bE = Fn1807(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[359]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[361])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[362])))
	bF = Fn1807(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[365])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	bG = Fn1807(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[367]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[370])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[371])))
	bI = Fn1807(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[372]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[374])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[375])))
	bJ = Fn1807(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[376]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[385])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[386])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn1807(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[388]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn1807(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[408])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[409])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn1807(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[411]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[414])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[415])))
	bP = Fn1807(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[416]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[419])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[420])))
	bS = Fn1807(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[421]))) = bS
	if bS == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		ar = 0
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	ax = 0
	if bU == ax {
		bX = ax
		goto c
	}
	ar = ax
b:
	m.G0 = b + 672
	return ar
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bX
	goto b
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ar = az
		goto b
	}
	ay = -1
	bW = bV + ay
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ar = ay
		goto b
	}
	bX = ay
	goto c
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k4, b, fa, k5, dR, dS, fb, k6, k7, fc, k8, fd, k9, fe, dT, la int32
	var cH, lb, lc, ld, cI, ff, fg, dU, fh, le, fi, lf, fj, I, fk, h int32
	var lg, dV, lh, bp, fl, cJ, li, lj, lk, cK, fm, fn, fo, fp, ll, lm int32
	var ln, fq, J, lo, lp, dW, dX, fr, fs, ft, fu, fv, aG, bq, fw, fx int32
	var c, fy, fz, fA, fB, dY, fC, fD, lq, lr, ls, fE, lt, fF, fG, fH int32
	var lu, fI, lv, fJ, lw, lx, aa, fK, fL, fM, fN, ly, fO, lz, fP, lA int32
	var lB, p, lC, fQ, lD, fR, dZ, lE, lF, d0, fS, lG, lH, lI, lJ, fT int32
	var fU, cL, fV, fW, fX, fY, d, lK, fZ, lL, f0, lM, lN, K, lO, f1 int32
	var lP, f2, lQ, lR, f, T, f3, f4, lS, f5, lT, f6, lU, lV, L, f7 int32
	var lW, d1, lX, br, f8, f9, lY, lZ, l4, ga, N, l5, gb, l6, gc, l7 int32
	var l8, ab, gd, cM, ge, gf, gg, d2, gh, gi, gj, gk, gl, l9, d3, ma int32
	var bs, gm, gn, mb, mc, md, gp, ac, gq, gr, gs, bt, gt, gu, d4, me int32
	var d5, bu, gv, gw, l, mf, gx, mg, d6, mh, bv, gy, gz, mi, mj, mk int32
	var gA, ad, gB, gC, gD, ml, gE, mm, gF, mn, mo, t, gG, cN, gH, mp int32
	var gI, gJ, bw, mq, mr, gK, gL, gM, gN, ae, gO, ms, bx, mt, mu, mv int32
	var mw, mx, w, gP, gQ, gR, gS, my, mz, d7, by, cO, gT, d8, gU, gV int32
	var d9, mA, mB, x, gW, gX, gY, mC, mD, mE, mF, gZ, g0, g1, g2, g3 int32
	var g4, g5, O, g6, mG, ea, mH, bz, g7, g8, mI, mJ, mK, g9, u, mL int32
	var ha, hb, hc, hd, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, U, bA int32
	var he, mW, hf, mX, hg, mY, mZ, aH, m0, m1, eb, ec, hh, hi, hj, hk int32
	var hl, bB, hm, aI, hn, q, ho, hp, hq, hr, hs, ht, hu, hv, hw, m2 int32
	var m3, hx, hy, hz, hA, cP, m4, hB, m5, ed, cQ, cR, cS, hC, bC, n int32
	var cT, af, ag, m6, m7, hD, m8, ee, hE, ef, hF, eg, hG, eh, hH, hI int32
	var m9, na, nb, hJ, hK, hL, hM, y, hN, hO, hP, P, hQ, hR, nc, ei int32
	var nd, ej, hS, hT, cU, ek, el, em, en, eo, g, ne, hU, nf, hV, ng int32
	var nh, j, hW, ni, nj, nk, nl, hX, hY, cV, hZ, ah, h0, V, bD, h1 int32
	var h2, bE, h3, ep, cW, e, h4, nm, nn, eq, bF, h5, h6, h7, h8, h9 int32
	var no, ia, np, ib, nq, ic, nr, ns, ai, cX, id, nt, nu, bG, ie, ig int32
	var ih, ii, nv, nw, z, ij, ik, il, im, nx, ny, nz, nA, in, io, ip int32
	var iq, ir, is, it, er, iu, iv, iw, nB, ix, nC, iy, nD, nE, r, nF int32
	var iz, iA, nG, iB, nH, iC, nI, nJ, aj, iD, nK, nL, iE, iF, iG, iH int32
	var iI, i, iJ, iK, nM, nN, bH, iL, iM, iN, iO, nO, nP, cY, nQ, cZ int32
	var nR, nS, c0, bI, iP, es, nT, nU, nV, Q, R, o, et, iQ, iR, nW int32
	var iS, c1, eu, W, iT, X, nX, k, iU, iV, nY, nZ, iW, iX, c2, iY int32
	var n0, iZ, ev, i0, i1, bJ, n1, n2, n3, n4, ew, i2, i3, n5, n6, n7 int32
	var c3, i4, ex, i5, i6, i7, ey, bK, bL, i8, i9, s, ja, jb, n8, ez int32
	var ak, bM, jc, n9, oa, jd, je, jf, jg, jh, v, al, ji, jj, jk, jl int32
	var ob, eA, jm, oc, od, c4, jn, oe, of, eB, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, og, jx, oh, jy, oi, oj, c5, Y, jz, ok, jA, jB, bN int32
	var jC, jD, jE, jF, jG, jH, ol, jI, jJ, om, on, oo, jK, c6, jL, aJ int32
	var aK, bO, aL, aM, aN, bP, jM, eC, eD, eE, eF, jN, jO, jP, jQ, jR int32
	var eG, eH, eI, eJ, eK, bQ, bR, bS, bT, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, c7, c8, c9, aO, j2, j3, j4, j5, Z, am, an, ao, ap int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, kv, kw, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, kx, ky, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, kz, kA, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, kB, kC, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aq, ce, kD, kE, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, kF, kG, ar, as, at, au, av, aw, ax, ay int32
	var az, kH, kI, A, B, C, D, E, F, G, H, dK, kJ, kK, eW, dL int32
	var dM, dN, dO, eX, eY, eZ, e0, e1, kL, cp, cq, cr, cs, ct, cu, cv int32
	var cw, kM, e2, e3, e4, e5, e6, e7, e8, e9, cx, cy, cz, cA, cB, cC int32
	var cD, cE, kN, kO, aA, aB, S, aC, aD, aE, aF, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, dP, kZ, k0, dQ, k1, k2, cF, cG int32
	var op, k3 int64
	_, _, _, _, _, _, _ = ld, lk, mq, mB, n4, n7, oo
	k4 = m.G0
	b = k4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	if l3 == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR < 0 {
		goto w
	}
	if dR == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 21409
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 95378
	li = m.G10
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+94797, b+48)
	a = m.M
k:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cK == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
x:
	fo = m.G1
	Fn1806(m, fo+21382, 1577, fo+2056)
	a = m.M
	cF = 0
	cG = b
l:
	m.G0 = cG + 128
	return cF
m:
	if aD == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aB == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aE == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if dP == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if dQ == 0 {
		cF = aA
		cG = S
		goto l
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		cF = aA
		cG = S
		goto l
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		cF = aA
		cG = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	cF = aA
	cG = S
	goto l
E:
	kN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kN {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kO
	if kO != 0 {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aA = cy
	aB = cz
	S = cA
	aC = cB
	aD = cC
	aE = cD
	aF = cE
	goto m
ab:
	if e2 == 0 {
		aA = e3
		aB = e4
		S = e5
		aC = e6
		aD = e7
		aE = e8
		aF = e9
		goto m
	}
	cx = e2
	cy = e3
	cz = e4
	cA = e5
	cB = e6
	cC = e7
	cD = e8
	cE = e9
	goto E
c:
	kM = m.G1
	Fn1806(m, kM+21382, cv, kM+2056)
	a = m.M
	e2 = cp
	e3 = 0
	e4 = cq
	e5 = cr
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cw
	goto ab
F:
	kL = 0
	cp = eX
	cq = eY
	cr = b
	cs = kL
	ct = eZ
	cu = e0
	cv = e1
	cw = kL
	goto c
n:
	eX = dL
	eY = dM
	eZ = dN
	e0 = 0
	e1 = dO
	goto F
ac:
	eW = 0
	dL = eW
	dM = eW
	dN = eW
	dO = 1581
	goto n
G:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lp = m.G21
	if lo == lp {
		goto bv
	}
	fv = b + 116
	aG = 0
	bq = J
	fw = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	fx = 0
	c = Fn1802(m, bq, fv, fw, fx)
	a = m.M
	if aG == fx {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	dY = 0
	if c != 0 {
		goto bx
	}
	fC = 0
	dL = fC
	dM = dY
	dN = fC
	dO = 1581
	goto n
by:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto bz
	}
	ll = m.G15
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn1813(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[424])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[414])))
	lh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lg, dV, lh)
	a = m.M
	if bp == 0 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		J = bp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	J = bp
	goto G
Z:
	if l2 != 1 {
		goto bu
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fh + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	le = m.G11
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G11
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fj
	I = fj
	goto I
w:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cI == 0 {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fg
	if fg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
aa:
	k6 = m.G1
	k7 = Fn2072(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+21409)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe
	dT = fe
bC:
	if l2 != 0 {
		I = dT
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if la != 0 {
		I = dT
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 21409
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 95378
	lb = m.G10
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+94797, b+80)
	a = m.M
	goto w
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fb + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aa
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fr + 1
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fs + 1
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	fv = b + 112
	aG = dX
	bq = dW
	fw = 2
	goto bw
bx:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
bH:
	lq = m.G5
	lr = m.G11
	ls = m.G12
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G12
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[96])))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fJ == 0 {
		goto bK
	}
	lw = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, h, fI)
	a = m.M
	aa = lw
bL:
	if aa != 0 {
		goto bM
	}
	kJ = dY
	kK = 1583
bN:
	dL = c
	dM = kJ
	dN = c
	dO = kK
	goto n
bI:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fF <= fG {
		fH = fG
		goto bJ
	}
	eX = c
	eY = 0
	eZ = c
	e0 = fF
	e1 = 1583
	goto F
o:
	eX = c
	eY = f
	eZ = d
	e0 = 0
	e1 = dK
	goto F
a:
	cp = A
	cq = F
	cr = B
	cs = H
	ct = C
	cu = D
	cv = E
	cw = G
	goto c
p:
	if az == 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto a
J:
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kF {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kG
	if kG != 0 {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto p
q:
	if aq == 0 {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kD {
		goto K
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kE
	if kE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ca == 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = cb
		ax = cc
		ay = cd
		az = ce
		goto p
	}
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	cm = cc
	cn = cd
	co = ce
	goto J
af:
	kB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kB {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kC
	if kC != 0 {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	b5 = dy
	b6 = dz
	b7 = dA
	b8 = dB
	b9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	aq = dI
	ce = dJ
	goto q
e:
	if bm == 0 {
		b5 = bd
		b6 = be
		b7 = bf
		b8 = bg
		b9 = bh
		ca = bi
		cb = bj
		cc = bk
		cd = bl
		aq = bn
		ce = bo
		goto q
	}
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
	dE = bj
	dF = bk
	dG = bl
	dH = bm
	dI = bn
	dJ = bo
	goto af
ag:
	kz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kz {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kA
	if kA != 0 {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	bd = c
	be = b
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
	bk = dt
	bl = du
	bm = dv
	bn = dw
	bo = dx
	goto e
r:
	if bU == 0 {
		bd = c
		be = b
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b4
		goto e
	}
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
	dv = b2
	dw = b3
	dx = b4
	goto ag
s:
	kx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kx {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ky
	if ky != 0 {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bU = a2
	bV = a3
	bW = a4
	bX = a5
	bY = a6
	bZ = a7
	b0 = a8
	b1 = a9
	b2 = ba
	b3 = bb
	b4 = bc
	goto r
f:
	if aP == 0 {
		bU = aQ
		bV = aR
		bW = aS
		bX = aT
		bY = aU
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = aY
		b3 = aZ
		b4 = a0
		goto r
	}
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
	a8 = aW
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	goto s
ah:
	kv = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kv {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kw
	if kw != 0 {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aP = db
	aQ = dc
	aR = dd
	aS = de
	aT = df
	aU = dg
	aV = dh
	aW = di
	aX = dj
	aY = dk
	aZ = dl
	a0 = dm
	goto f
L:
	eV = 0
	da = eL
	db = eM
	dc = eN
	dd = eO
	de = eP
	df = eQ
	dg = eV
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eV
	goto ah
ai:
	eL = km
	eM = kn
	eN = ko
	eO = kp
	eP = kq
	eQ = kr
	eR = ks
	eS = kt
	eT = ku
	eU = 0
	goto L
aj:
	km = ke
	kn = kf
	ko = 0
	kp = kg
	kq = kh
	kr = ki
	ks = kj
	kt = kk
	ku = kl
	goto ai
ak:
	kd = 0
	ke = j7
	kf = kd
	kg = j8
	kh = j9
	ki = ka
	kj = kb
	kk = kc
	kl = kd
	goto aj
b:
	j6 = 0
	j7 = am
	j8 = an
	j9 = j6
	ka = ao
	kb = ap
	kc = j6
	goto ak
d:
	lK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[294])))
	lL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if f0 == 0 {
		goto bO
	}
	lM = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, h, fZ)
	a = m.M
	K = lM
bP:
	if K != 0 {
		goto bQ
	}
	dL = c
	dM = dY
	dN = d
	dO = 1585
	goto n
bK:
	lx = m.Env.PyObject_GetAttr(m, h, fI)
	a = m.M
	aa = lx
	goto bL
bM:
	fK = 0
	fL = Fn2087(m, c, aa)
	a = m.M
	if !(fK <= fL) {
		am = aa
		an = c
		ao = 1583
		ap = fK
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fM {
		goto al
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fN
	if fN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if fL == 0 {
		d = c
		goto d
	}
	ly = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[425])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fP == 0 {
		goto bR
	}
	lA = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	p = lA
bS:
	if p != 0 {
		goto bT
	}
	kJ = 0
	kK = 1584
	goto bN
bR:
	lB = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	p = lB
	goto bS
bT:
	lC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[426])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+12646)
	a = m.M
	if lF == 0 {
		goto bV
	}
	am = p
	an = c
	ao = dZ
	ap = 0
	goto b
am:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		d = cL
		goto d
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		d = cL
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = cL
	goto d
bU:
	fT = 0
	fU = m.Env.PyObject_Call(m, p, fQ, fT)
	a = m.M
	if fU != 0 {
		cL = fU
		goto am
	}
	am = p
	an = c
	ao = 1584
	ap = fT
	goto b
bV:
	d0 = 0
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, p, fQ, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		cL = fS
		goto am
	}
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG != 0 {
		am = p
		an = c
		ao = dZ
		ap = d0
		goto b
	}
	lH = m.G1
	lI = m.G14
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+45831)
	a = m.M
	am = p
	an = c
	ao = dZ
	ap = d0
	goto b
bO:
	lN = m.Env.PyObject_GetAttr(m, h, fZ)
	a = m.M
	K = lN
	goto bP
bQ:
	lO = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[300])))
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f2 == 0 {
		goto bW
	}
	lQ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, K, f1)
	a = m.M
	f = lQ
bX:
	if f != 0 {
		goto bY
	}
	T = 0
	dn = K
	do = d
	dp = T
	dq = 1585
	dr = T
	ds = T
	dt = T
	du = T
	dv = T
	dw = T
	dx = T
	goto ag
bW:
	lR = m.Env.PyObject_GetAttr(m, K, f1)
	a = m.M
	f = lR
	goto bX
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	lS = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[294])))
	lT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if f6 == 0 {
		goto bZ
	}
	lU = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, h, f5)
	a = m.M
	L = lU
b0:
	if L != 0 {
		goto b1
	}
	dK = 1586
	goto o
bZ:
	lV = m.Env.PyObject_GetAttr(m, h, f5)
	a = m.M
	L = lV
	goto b0
b1:
	f7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[424])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[427])))
	lX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d1, lX)
	a = m.M
	if br == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		N = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f8 + 1
	N = br
ap:
	l5 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[428])))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gc == 0 {
		goto b3
	}
	l7 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ab = l7
b4:
	gd = 1586
	if ab != 0 {
		goto b5
	}
	cM = 0
	km = L
	kn = cM
	ko = N
	kp = d
	kq = cM
	kr = gd
	ks = f
	kt = cM
	ku = cM
	goto ai
aq:
	am = L
	an = d
	ao = 1586
	ap = f
	goto b
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	lY = m.G15
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn1813(m, d1)
	a = m.M
	if ga == 0 {
		goto aq
	}
	N = ga
	goto ap
b3:
	l8 = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ab = l8
	goto b4
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	gg = m.Env.PyObject_IsInstance(m, L, ab)
	a = m.M
	if gg == -1 {
		d2 = 0
		ke = L
		kf = ab
		kg = d
		kh = d2
		ki = gd
		kj = f
		kk = d2
		kl = d2
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto as
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto at
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	if gg != 0 {
		goto au
	}
	gl = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[424])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[429])))
	ma = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, l9, d3, ma)
	a = m.M
	if bs == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		ac = bs
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm + 1
	ac = bs
av:
	gq = m.Env.PyObject_IsInstance(m, f, ac)
	a = m.M
	if gq != -1 {
		goto b8
	}
	j4 = ac
	j5 = 1586
b9:
	Z = 0
	a1 = j4
	a2 = Z
	a3 = d
	a4 = Z
	a5 = j5
	a6 = Z
	a7 = f
	a8 = Z
	a9 = Z
	ba = Z
	bb = Z
	bc = Z
	goto s
aw:
	dK = 1587
	goto o
ca:
	bu = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bu != 0 {
		goto cb
	}
	dK = 1590
	goto o
au:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto cc
	}
	dK = 1589
	goto o
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cd
	}
	mb = m.G15
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn1813(m, d3)
	a = m.M
	if gp == 0 {
		goto aw
	}
	ac = gp
	goto av
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	if gq == 0 {
		goto ca
	}
	goto au
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gu + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d
	d4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d4 == 0 {
		j4 = bt
		j5 = 1589
		goto b9
	}
	me = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(me))) = bt
	d5 = 0
	cx = c
	cy = d4
	cz = f
	cA = b
	cB = d5
	cC = d
	cD = d5
	cE = d5
	goto E
cb:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = d
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		am = bu
		an = d
		ao = 1590
		ap = f
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bu
	gx = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[424])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[430])))
	mh = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mg, d6, mh)
	a = m.M
	if bv == 0 {
		goto ci
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		ad = bv
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gy + 1
	ad = bv
ay:
	gB = m.Env.PyObject_IsInstance(m, f, ad)
	a = m.M
	if gB != -1 {
		goto cj
	}
	c7 = ad
	c8 = 1591
	c9 = 0
M:
	aO = 0
	a1 = c7
	a2 = aO
	a3 = d
	a4 = l
	a5 = c8
	a6 = aO
	a7 = f
	a8 = aO
	a9 = aO
	ba = aO
	bb = aO
	bc = c9
	goto s
az:
	j3 = 0
	cp = c
	cq = f
	cr = b
	cs = j3
	ct = d
	cu = l
	cv = j2
	cw = j3
	goto c
aA:
	j2 = 1591
	goto az
ci:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto ck
	}
	mi = m.G15
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn1813(m, d6)
	a = m.M
	if gA == 0 {
		goto aA
	}
	ad = gA
	goto ay
cj:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if gB == 0 {
		g = l
		goto aC
	}
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[347])))
	mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto cl
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, f, gE)
	a = m.M
	t = mn
cm:
	if t != 0 {
		goto cn
	}
	j2 = 1592
	goto az
aD:
	cx = c
	cy = l
	cz = f
	cA = b
	cB = 0
	cC = d
	cD = l
	cE = 0
	goto E
aE:
	j1 = 0
	aP = jT
	aQ = jU
	aR = d
	aS = jV
	aT = jW
	aU = j1
	aV = f
	aW = jX
	aX = jY
	aY = jZ
	aZ = j0
	a0 = j1
	goto f
g:
	Fn1763(m, bQ)
	a = m.M
	jS = 0
	jT = O
	jU = jS
	jV = l
	jW = bR
	jX = g5
	jY = jS
	jZ = bS
	j0 = bT
	goto aE
N:
	eK = 0
	bQ = eK
	bR = eJ
	bS = eK
	bT = eK
	goto g
aF:
	eJ = 1596
	goto N
aG:
	cp = c
	cq = f
	cr = b
	cs = hW
	ct = d
	cu = g
	cv = 1598
	cw = 0
	goto c
O:
	cp = c
	cq = f
	cr = b
	cs = eH
	ct = d
	cu = g
	cv = eI
	cw = e
	goto c
aH:
	eG = 0
	a1 = jN
	a2 = eG
	a3 = d
	a4 = g
	a5 = jO
	a6 = jP
	a7 = f
	a8 = e
	a9 = jQ
	ba = eG
	bb = eG
	bc = jR
	goto s
P:
	jN = eC
	jO = eD
	jP = 0
	jQ = eE
	jR = eF
	goto aH
h:
	Fn1763(m, bO)
	a = m.M
	Fn1763(m, bP)
	a = m.M
	jM = 1607
	if aJ == 0 {
		aP = o
		aQ = aK
		aR = d
		aS = g
		aT = jM
		aU = Q
		aV = f
		aW = e
		aX = i
		aY = aL
		aZ = aM
		a0 = aN
		goto f
	}
	da = aJ
	db = o
	dc = aK
	dd = d
	de = g
	df = jM
	dg = Q
	dh = f
	di = e
	dj = i
	dk = aL
	dl = aM
	dm = aN
	goto ah
t:
	jL = 0
	aJ = k
	aK = jL
	bO = W
	aL = g
	aM = jL
	aN = c6
	bP = X
	goto h
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	ol = Fn2077(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 24961
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G24
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+48057, b+32)
	a = m.M
co:
	jK = 0
	aJ = jK
	aK = jK
	bO = W
	aL = g
	aM = ak
	aN = 0
	bP = X
	goto h
aK:
	e2 = c
	e3 = jD
	e4 = f
	e5 = b
	e6 = jE
	e7 = d
	e8 = g
	e9 = e
	goto ab
i:
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jC + 1
cr:
	jD = g
	jE = bN
	goto aK
aL:
	nB = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[96])))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if iy == 0 {
		goto cs
	}
	nD = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, h, ix)
	a = m.M
	r = nD
ct:
	if r != 0 {
		goto cu
	}
	eH = eq
	eI = 1602
	goto O
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	if iu != 0 {
		goto aL
	}
	bN = 0
	goto i
aO:
	er = 0
	jT = ip
	jU = er
	jV = iq
	jW = ir
	jX = is
	jY = it
	jZ = er
	j0 = er
	goto aE
aC:
	ne = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[401])))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hV == 0 {
		goto cv
	}
	ng = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, h, hU)
	a = m.M
	j = ng
cw:
	hW = 0
	if j == hW {
		goto aG
	}
	ni = m.G12
	if j == ni {
		goto aP
	}
	nj = m.G11
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G12
	hZ = base.B2i32(j == nl)
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ != 0 {
		goto cz
	}
	if 1073741823 < ah {
		goto aQ
	}
	h0 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD <= 1073741823 {
		goto cA
	}
	e = V
j:
	h4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	eq = 0
	bF = m.Env.PyObject_VectorcallMethod(m, nn, b+112, int32(-2147483646), eq)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	h7 = 1599
	if bF == 0 {
		eH = eq
		eI = h7
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h8 {
		goto aS
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h9
	if h9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aS:
	no = m.G11
	if bF == no {
		goto aL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
cB:
	np = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[432])))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ic == 0 {
		goto cC
	}
	nr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, e, ib)
	a = m.M
	ai = nr
cD:
	if ai != 0 {
		goto cE
	}
	cX = 0
	dy = c
	dz = b
	dA = d
	dB = g
	dC = 1600
	dD = cX
	dE = f
	dF = e
	dG = cX
	dH = e
	dI = cX
	dJ = cX
	goto af
cl:
	mo = m.Env.PyObject_GetAttr(m, f, gE)
	a = m.M
	t = mo
	goto cm
cn:
	gG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[433])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[434])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[434]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+826084+gJ<<2)+uint32(_consts[435])))
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(bw))) = k3
	mq = m.Env.PyObject_Init(m, bw, cN)
	a = m.M
	m.Env.PyObject_GC_Track(m, bw)
	a = m.M
	ae = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gO + 1
cG:
	ms = m.G2
	bx = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[436])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[176])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[437])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[438])))
	w = Fn2089(m, mt, ms+945, mu, ae, mv, mw, mx)
	a = m.M
	if w == 0 {
		by = ae
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(mz)
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	if my == d7 {
		goto cH
	}
	Fn1823(m, w)
	a = m.M
	gW = d7
cI:
	j7 = w
	j8 = d
	j9 = l
	ka = 1592
	kb = f
	kc = gW
	goto ak
cJ:
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		goto aW
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	mC = m.G12
	if x == mC {
		goto aX
	}
	mD = m.G11
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G12
	g1 = base.B2i32(x == mF)
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aY:
	if g1 == 0 {
		goto cM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
	goto aD
cH:
	d9 = 0
	mA = m.G5
	mB = Fn1826(m, w, mA, b+112, d9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(d9)
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x != 0 {
		goto cJ
	}
	gW = d9
	goto cI
Q:
	cO = 1592
	gT = m.G1
	Fn1806(m, gT+29790, cO, gT+2056)
	a = m.M
	d8 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gU {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gV
	if gV != 0 {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c7 = t
	c8 = cO
	c9 = d8
	goto M
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(cN)+152))
	gK = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, cN, 0)
	a = m.M
	if gK != 0 {
		ae = gK
		goto cF
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		by = gL
		goto Q
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	by = gN
	goto Q
cK:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto cL
	}
	ip = x
	iq = l
	ir = 1592
	is = gZ
	it = 0
	goto aO
cM:
	g5 = 0
	O = m.Env.PyList_New(m, g5)
	a = m.M
	if O == 0 {
		eJ = 1595
		goto N
	}
	g6 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[424])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[439])))
	mH = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mG, ea, mH)
	a = m.M
	if bz == 0 {
		goto cN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		u = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g7 + 1
	u = bz
aZ:
	mL = m.G30
	ha = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+56))
	if hc == 0 {
		goto a0
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto a0
	}
	mM = m.G20
	mN = m.G30
	mO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, mN, mM)
	a = m.M
	U = mO
a1:
	bA = 1596
	if U != 0 {
		goto cO
	}
	he = 0
	bQ = he
	bR = bA
	bS = u
	bT = he
	goto g
cN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cP
	}
	mI = m.G15
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn1813(m, ea)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	u = g9
	goto aZ
a0:
	if hb == 0 {
		goto cQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if mP != 0 {
		mQ = m.G20
		mR = m.G30
		mS = Fn2119(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G20
	mU = m.G30
	mV = Fn2120(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[347])))
	mX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hg == 0 {
		goto cR
	}
	mY = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, f, hf)
	a = m.M
	aH = mY
cS:
	if aH != 0 {
		goto cT
	}
	bQ = 0
	bR = bA
	bS = u
	bT = U
	goto g
cR:
	mZ = m.Env.PyObject_GetAttr(m, f, hf)
	a = m.M
	aH = mZ
	goto cS
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m1 = m.G21
	if m0 == m1 {
		goto cU
	}
	hl = b + 116
	bB = u
	hm = -2147483646
	aI = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	hn = 0
	q = Fn1802(m, bB, hl, hm, hn)
	a = m.M
	if aI == hn {
		goto R
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto R
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a2:
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hs {
		goto a3
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ht
	if ht != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a4:
	if q == 0 {
		eJ = bA
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = m.G30
	if hw == m2 {
		goto cW
	}
	m3 = m.G31
	if hw != m3 {
		goto cX
	}
cW:
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if hx <= 1073741823 {
		goto cY
	}
	bC = 0
	n = q
	cT = 0
S:
	af = 0
	ag = cT
cZ:
	if bC != 0 {
		goto c0
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m7 = m.G30
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m6 != m7 {
		goto c1
	}
	if hD <= ag {
		goto u
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(m8+ag<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hE < 1073741824 {
		eg = ee
		hG = hE
		goto a5
	}
	eh = ee
a6:
	y = eh
	hN = ag + 1
c2:
	if af == 0 {
		goto T
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto T
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto c3
	}
	bQ = y
	bR = bA
	bS = n
	bT = 0
	goto g
cU:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
c4:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
c5:
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hl = b + 112
	bB = eb
	hm = 3
	aI = ec
	goto cV
U:
	Fn1763(m, el)
	a = m.M
	eo = 0
	eL = ek
	eM = O
	eN = eo
	eO = d
	eP = l
	eQ = em
	eR = f
	eS = eo
	eT = eo
	eU = en
	goto L
a8:
	if 1073741823 < ed {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	hC = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hC
	if hC != 0 {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = cQ
	n = cR
	cT = cS
	goto S
cX:
	hA = 0
	cP = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if cP != 0 {
		goto c6
	}
	ek = q
	el = hA
	em = 1596
	en = 0
	goto U
cY:
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	hz = 0
	ed = hy
	cQ = hz
	cR = q
	cS = hz
	goto a8
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	if hB == 0 {
		ek = q
		el = hA
		em = 1596
		en = cP
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = m5
	cQ = hB
	cR = cP
	cS = -1
	goto a8
c7:
	ek = P
	el = y
	em = 1595
	en = n
	goto U
u:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a9:
	Fn1763(m, af)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	g = O
	goto aC
c0:
	hH = m.T0[bC].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hH != 0 {
		y = hH
		hN = ag
		goto c2
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto u
	}
	m9 = m.G25
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn1841(m, hI, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	bQ = af
	bR = bA
	bS = n
	bT = 0
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(eg))) = hG + 1
	eh = eg
	goto a6
c1:
	if hD <= ag {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n+16+ag<<2)))
	hF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hF {
		eh = ef
		goto a6
	}
	eg = ef
	hG = hF
	goto a5
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
c3:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hQ + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = y
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = y
	nc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if nc <= ei {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ei + 1
	nd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+ei<<2))) = P
	cU = 0
V:
	if cU == 0 {
		af = y
		ag = hN
		goto cZ
	}
	goto c7
db:
	ej = m.Env.PyList_Append(m, O, P)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		cU = ej
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		cU = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cU = ej
	goto V
cv:
	nh = m.Env.PyObject_GetAttr(m, h, hU)
	a = m.M
	j = nh
	goto cw
cx:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto cy
	}
	cV = 0
	bd = c
	be = b
	bf = d
	bg = g
	bh = 1598
	bi = cV
	bj = f
	bk = hX
	bl = cV
	bm = j
	bn = cV
	bo = cV
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(cW))) = ep
	e = cW
	goto j
bb:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h3 <= 1073741823 {
		goto dc
	}
	e = bE
	goto j
cA:
	h2 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = h2
	if bD != 1073741823 {
		goto dd
	}
	e = V
	goto j
cz:
	if !(ah <= 1073741823) {
		e = j
		goto j
	}
	h1 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if ah == 1073741823 {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah == 0 {
		bE = j
		goto bb
	}
	ep = h1
	cW = j
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		ep = h2
		cW = V
		goto W
	}
	bE = V
	goto bb
dc:
	ep = h3 + 1
	cW = bE
	goto W
cC:
	ns = m.Env.PyObject_GetAttr(m, e, ib)
	a = m.M
	ai = ns
	goto cD
cE:
	id = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[440])))
	bG = Fn1844(m, ai, nu, id)
	a = m.M
	if bG == 0 {
		ie = 0
		eL = ai
		eM = ie
		eN = ie
		eO = d
		eP = g
		eQ = 1600
		eR = f
		eS = e
		eT = id
		eU = e
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bc
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	ii = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, nw, b+112, int32(-2147483645), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto bd
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < il {
		goto be
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if z == 0 {
		eH = 0
		eI = h7
		goto O
	}
	nx = m.G12
	if z == nx {
		goto bf
	}
	ny = m.G11
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G12
	iu = base.B2i32(z == nA)
	goto aM
de:
	in = 0
	io = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if in <= io {
		iu = io
		goto aM
	}
	ip = z
	iq = g
	ir = 1599
	is = e
	it = in
	goto aO
cs:
	nE = m.Env.PyObject_GetAttr(m, h, ix)
	a = m.M
	r = nE
	goto ct
cu:
	if fE == 0 {
		goto df
	}
	nF = m.G12
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[425])))
	nH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if iC == 0 {
		goto dh
	}
	nI = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, r, iB)
	a = m.M
	aj = nI
di:
	if aj != 0 {
		goto dj
	}
	A = c
	B = b
	C = d
	D = g
	E = 1604
	F = f
	G = e
	H = r
	goto a
df:
	iz = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= iz {
		iA = iz
		goto dg
	}
	A = c
	B = b
	C = d
	D = g
	E = 1603
	F = f
	G = e
	H = r
	goto a
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ + 1
dk:
	iK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nN, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto bh
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iM
	if iM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	if bH != 0 {
		goto dl
	}
	A = c
	B = b
	C = d
	D = g
	E = 1605
	F = f
	G = e
	H = i
	goto a
dh:
	nJ = m.Env.PyObject_GetAttr(m, r, iB)
	a = m.M
	aj = nJ
	goto di
dj:
	iD = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[426])))
	iE = Fn1844(m, aj, nL, iD)
	a = m.M
	if iE == 0 {
		eC = aj
		eD = 1604
		eE = r
		eF = iD
		goto P
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iF {
		goto bi
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	if iG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bj:
	i = iE
	goto bg
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bk:
	nO = m.G11
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[96])))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if bH != nO {
		goto dm
	}
	if cZ == 0 {
		goto dn
	}
	nR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	c0 = nR
do:
	if c0 != 0 {
		goto dp
	}
	A = c
	B = b
	C = d
	D = g
	E = 1606
	F = f
	G = e
	H = i
	goto a
dm:
	if cZ == 0 {
		goto dq
	}
	nU = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	Q = nU
dr:
	if Q != 0 {
		goto ds
	}
	A = c
	B = b
	C = d
	D = g
	E = 1607
	F = f
	G = e
	H = i
	goto a
dn:
	nS = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	c0 = nS
	goto do
dp:
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bI == 0 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1606
		ck = c0
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = c0
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iP + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = i
	es = m.Env.PyList_New(m, int32(1))
	a = m.M
	if es == 0 {
		eC = bI
		eD = 1606
		eE = i
		eF = 0
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(nT))) = bI
	jD = es
	jE = i
	goto aK
dq:
	nV = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	Q = nV
	goto dr
ds:
	R = 0
	o = m.Env.PyList_New(m, R)
	a = m.M
	if o == R {
		aJ = R
		aK = R
		bO = R
		aL = R
		aM = R
		aN = R
		bP = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		iR = et
		goto du
	}
	iQ = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iQ
	iR = iQ
du:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= nW {
		goto dv
	}
	iS = 0
	eB = iR
	jo = iS
	jp = iS
dw:
	if 1073741823 < eB {
		goto bl
	}
	jq = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jq
	if jq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	Fn1763(m, jp)
	a = m.M
	Fn1763(m, jo)
	a = m.M
	jr = 0
	js = m.Env.PySequence_Contains(m, o, Q)
	a = m.M
	if jr <= js {
		goto dx
	}
	jN = o
	jO = 1607
	jP = Q
	jQ = i
	jR = jr
	goto aH
dv:
	c1 = 0
	eu = c1
	W = c1
	iT = c1
	X = c1
dy:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(nX+eu)))
	iU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iU {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iU + 1
dz:
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nY = m.G31
	if iV == nY {
		goto dA
	}
	nZ = m.G30
	if iV != nZ {
		goto dB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iW != 2 {
		bJ = iW
		goto bm
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iY {
		iZ = iX
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iY + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iZ = n0
dC:
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if i0 <= 1073741823 {
		i6 = c2
		i7 = i0
		ey = ev
		goto bn
	}
	bK = c2
	bL = ev
bo:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i8 {
		v = bK
		al = bL
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 == 0 {
		jf = k
		jg = bK
		jh = bL
		goto bp
	}
	v = bK
	al = bL
v:
	if X == 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	if W == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ob <= eA {
		goto dD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eA + 1
	oc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(oc+eA<<2))) = v
dF:
	jn = iT + 1
	oe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jn < oe {
		eu = eu + 4
		W = al
		iT = jn
		X = v
		goto dy
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = of
	jo = v
	jp = al
	goto dw
bp:
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	v = jg
	al = jh
	goto v
dB:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto dG
	}
	c6 = 0
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(ey))) = i7 + 1
	bK = i6
	bL = ey
	goto bo
dH:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i4 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i4 + 1
dI:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741824 <= i5 {
		bK = c3
		bL = ex
		goto bo
	}
	i6 = c3
	i7 = i5
	ey = ex
	goto bn
bm:
	if bJ < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n1 = m.G1
	n2 = m.G24
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+94881, b)
	a = m.M
	c6 = 0
	goto t
dA:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i1 == 2 {
		goto dH
	}
	bJ = i1
	goto bm
dJ:
	ew = 0
	if bJ < ew {
		c6 = ew
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	i2 = m.G1
	if bJ == 1 {
		goto dK
	}
	i3 = 24961
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G24
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+48057, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 95378
	goto dL
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ja {
		goto bq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jb
	if jb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	ak = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ak == 0 {
		jF = 0
		goto aI
	}
	bM = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bM == 0 {
		jF = 1
		goto aI
	}
	jc = 0
	n9 = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	oa = Fn2080(m, n9, 2)
	a = m.M
	if !(jc <= oa) {
		aJ = jc
		aK = bM
		bO = W
		aL = g
		aM = ak
		aN = s
		bP = X
		goto h
	}
	jd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jd {
		v = ak
		al = bM
		goto v
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = je
	if je != 0 {
		v = ak
		al = bM
		goto v
	}
	jf = s
	jg = ak
	jh = bM
	goto bp
dD:
	od = m.Env.PyList_Append(m, o, v)
	a = m.M
	if od == 0 {
		goto dF
	}
	c4 = 0
	aJ = c4
	aK = c4
	bO = al
	aL = g
	aM = c4
	aN = c4
	bP = v
	goto h
dx:
	jt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	jv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jv {
		goto bs
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jw
	if jw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	if js != 0 {
		bN = i
		goto i
	}
	og = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[96])))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if jy == 0 {
		goto dM
	}
	oi = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, h, jx)
	a = m.M
	c5 = oi
dN:
	if c5 != 0 {
		goto dO
	}
	A = c
	B = b
	C = d
	D = g
	E = 1608
	F = f
	G = e
	H = i
	goto a
dM:
	oj = m.Env.PyObject_GetAttr(m, h, jx)
	a = m.M
	c5 = oj
	goto dN
dO:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		eC = c5
		eD = 1608
		eE = i
		eF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c5
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jz + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = i
	ok = Fn2098(m, g, Y)
	a = m.M
	if ok == -1 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1608
		ck = Y
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		bN = i
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		bN = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bN = i
	goto i
cp:
	jJ = 95378
	goto cq
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a5, b, W, q, G, H, X, I, Y, J, Z, K, a6, a7, aa int32
	var r, ab, L, ac, s, ad, N, a8, t, a9, ba, bb, u, ae, af, v int32
	var ag, ah, w, ai, O, P, Q, aj, x, ak, R, y, al, z, A, am int32
	var bc, bd, S, be, k, an, j, bf, ao, ap, aq, bg, bh, bi, B, ar int32
	var as, C, at, au, av, aw, bj, bk, bl, ax, c, ay, bm, T, bn, l int32
	var az, aA, bo, bp, bq, aB, d, br, bs, U, V, aC, aD, aE, aF, e int32
	var f, aG, aH, bt, i, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, h, g, aU, aV, aW, aX, aY, n, D, aZ, a0, E, a1, a2, F int32
	var a3, a4, o int32
	var bu, bv int64
	_, _, _ = bb, bf, bi
	p = 0
	a5 = m.G0
	b = a5 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bv
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 17623
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	ao = j + 7248
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto E
	}
	ap = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto G
	}
	aq = j + 24961
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, j+94797, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	av = m.G1
	Fn5134(m, av+17613, 65, av+2003)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		o = n
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		o = n
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = n
	goto d
a:
	aY = m.G1
	Fn5134(m, aY+17613, 76, aY+2003)
	a = m.M
	n = 0
	goto q
k:
	ay = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[444])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[446])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if l == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	d = l
r:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G21
	if br == bs {
		goto J
	}
	e = 0
	f = c
	aG = b + 80 | 4
	aH = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bt = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[447])))
	if i == 0 {
		goto L
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
M:
	aJ = m.Env.PyObject_Vectorcall(m, f, aG, aH, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if aJ == 0 {
		goto a
	}
	n = aJ
	goto q
N:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto O
	}
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aw, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ax = Fn5132(m, S)
	a = m.M
	if ax == 0 {
		goto a
	}
	c = ax
	goto k
e:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[444])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[445])))
	be = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bd, S, be)
	a = m.M
	if k == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	c = k
	goto k
m:
	switch l2 + -1 {
	case 0:
		O = 0
		P = p
		goto v
	case 1:
		ah = p
		goto w
	case 2:
		goto P
	default:
		goto B
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
n:
	K = 0
	a6 = m.G1
	a7 = Fn5294(m, l3, l1+l2<<2, b+80, K, b+64, l2, G, a6+17623, K)
	a = m.M
	if a7 < K {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 0 {
		L = aa
		goto Q
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	L = r
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		N = ac
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	N = s
S:
	if l2 != 0 {
		z = L
		A = N
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 != 0 {
		z = L
		A = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+94797, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if O != 0 {
		R = O
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	R = x
Y:
	if P != 0 {
		z = R
		A = P
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = R
	A = y
	goto e
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	O = w
	P = ah
	goto v
P:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ah = v
	goto w
C:
	ao = j + 7675
	goto D
E:
	ap = 1
	goto F
G:
	aq = j + 95378
	goto H
b:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
I:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aA, bp)
	a = m.M
	if bq != 0 {
		goto ad
	}
	h = c
	g = 0
	goto b
y:
	aB = Fn5132(m, T)
	a = m.M
	if aB != 0 {
		d = aB
		goto r
	}
	h = c
	g = 0
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
J:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
af:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	e = V
	f = U
	aG = b + 80
	aH = 2
	goto K
L:
	if e == 0 {
		h = f
		g = d
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		h = f
		g = d
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		h = f
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	g = d
	goto b
}
func Fn5355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, km, b, d, ej, ek, f, el, em, en, c7, c8, eo, c9, ep, eq int32
	var kn, ko, kp, kq, cj, er, ck, es, e, da, et, eu, ev, kr, db, ks int32
	var ba, ew, cl, kt, ku, kv, cm, ex, ey, cn, ez, eA, eB, eC, kw, kx int32
	var ky, eD, ab, eE, eF, eG, kz, eH, kA, dc, kB, bb, eI, eJ, kC, kD int32
	var kE, eK, ac, kF, kG, dd, kH, kI, co, kJ, kK, bc, aI, eL, eM, kL int32
	var de, kM, bd, eN, eO, kN, kO, kP, eP, s, kQ, kR, F, kS, kT, kU int32
	var kV, eQ, cp, kW, kX, kY, eR, I, eS, kZ, k0, k1, eT, eU, aJ, aK int32
	var eV, eW, eX, k2, k3, be, eY, eZ, e0, cq, aL, e1, e2, g, e3, J int32
	var e4, e5, k4, df, k5, bf, e6, e7, k6, k7, k8, dg, dh, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, aM, fh, fi, fj, fk, di, k9, la, lb, lc int32
	var aN, fl, cr, fm, fn, fo, fp, fq, ld, fr, h, le, dj, fs, lf, r int32
	var ft, fu, fv, lg, cs, lh, bg, fw, fx, li, lj, lk, ll, lm, ln, dk int32
	var lo, fy, fz, lp, lq, lr, ls, lt, fA, bh, dl, fB, lu, fC, lv, lw int32
	var lx, fD, fE, G, ly, lz, fF, lA, fG, lB, lC, c, lD, fH, lE, fI int32
	var lF, lG, A, bi, lH, k, dm, fJ, fK, lI, lJ, lK, lL, fL, fM, fN int32
	var lM, fO, lN, fP, lO, lP, dn, fQ, fR, fS, lQ, do, lR, bj, fT, fU int32
	var lS, lT, lU, fV, dp, dq, K, lV, lW, ct, dr, fW, fX, fY, fZ, bk int32
	var aO, f0, f1, n, f2, f3, f4, f5, f6, f7, lX, lY, f8, f9, bl, ga int32
	var lZ, gb, ds, gc, gd, bm, l4, l5, l6, l7, dt, ge, gf, gg, l8, l9 int32
	var ma, bn, gh, du, gi, dv, gj, gk, bo, bp, gl, gm, t, gn, gp, mb int32
	var dw, aP, bq, gq, mc, md, dx, gr, gs, gt, gu, gv, br, bs, dy, gw int32
	var gx, gy, gz, gA, me, gB, gC, mf, mg, mh, cu, cv, dz, dA, bt, gD int32
	var gE, gF, cw, mi, mj, gG, mk, ml, i, mm, gH, mn, bu, dB, gI, dC int32
	var gJ, gK, gL, gM, bv, gN, dD, dE, dF, mo, mp, dG, gO, mq, mr, ms int32
	var mt, dH, gP, mu, mv, bw, gQ, cx, gR, mw, mx, dI, gS, dJ, ad, gT int32
	var gU, ae, aQ, gV, gW, gX, gY, gZ, g0, cy, g1, g2, g3, g4, y, g5 int32
	var my, mz, g6, H, g7, g8, g9, ha, hb, hc, dK, hd, he, mA, dL, mB int32
	var mC, hf, mD, cz, dM, hg, dN, hh, hi, hj, dO, hk, hl, hm, aR, cA int32
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dP int32
	var hC, hD, hE, hF, q, o, hG, mE, dQ, mF, bx, hH, hI, mG, mH, mI int32
	var hJ, dR, hK, by, dS, dT, L, mJ, mK, cB, dU, hL, hM, hN, hO, bz int32
	var hP, aS, hQ, l, hR, hS, hT, hU, hV, hW, mL, mM, hX, hY, bA, hZ int32
	var mN, h0, dV, h1, h2, bB, mO, mP, mQ, mR, dW, h3, h4, h5, mS, mT int32
	var mU, bC, h6, dX, h7, dY, h8, h9, bD, bE, ia, ib, u, ic, id, mV int32
	var dZ, aT, bF, ie, mW, mX, ig, ih, ii, ij, ik, il, bG, bH, B, C int32
	var D, E, mY, im, mZ, in, m0, m1, p, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, cC, io, ip, iq, na, cD, ir, is, it, z, nb, iu, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, iv, iw, nl, ix, nm, iy, nn, no, bI, iz int32
	var iA, N, O, aU, P, aV, Q, R, np, aW, iB, nq, nr, iC, j, iD int32
	var iE, ns, iF, nt, iG, nu, nv, iH, nw, iI, nx, iJ, ny, nz, iK, nA int32
	var iL, nB, iM, nC, nD, iN, nE, iO, nF, iP, nG, nH, iQ, nI, iR, nJ int32
	var iS, nK, nL, iT, iU, bJ, aX, S, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, iV, iW, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, iX, iY, iZ, i0, i1, nM, i2, i3, nN, nO, nP, cS, cT, cU, cV int32
	var cW, i4, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i5, i6, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i7 int32
	var i8, i9, d0, ja, jb, jc, jd, je, jf, jg, jh, ji, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, T, U, V, W, ef, jj int32
	var jk, eg, nQ, nR, cX, nS, nT, bX, a7, jl, jm, X, Y, Z, jn, jo int32
	var jp, jq, eh, jr, js, jt, ju, jv, jw, jx, cY, jy, jz, v, w, x int32
	var ei, jA, jB, jC, jD, jE, jF, jG, jH, jI, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, jJ, at, au, av, aa, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, cZ, jK, jL, jM, cb, cc, cd, a8, c0, c1 int32
	var c2, c3, ce, c4, cf, cg, ch, ci, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, c5, j7, j8, c6 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aG, aH int32
	_, _, _, _, _, _, _, _, _, _ = kv, ln, lt, l7, ma, mh, mR, mU, nk, nP
	a9 = 0
	km = m.G0
	b = km - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == a9 {
		aG = b
		aH = a9
		goto d
	}
	ej = 2
	if ej < l2 {
		goto bi
	}
	ek = ej
bj:
	f = m.Env.PyTuple_FromArray(m, l1+8, ek+-2)
	a = m.M
	if f != 0 {
		goto bk
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		aG = b
		aH = a9
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em == 0 {
		kf = b
		kg = a9
		kh = d
		goto V
	}
	aG = b
	aH = a9
d:
	m.G0 = aG + 192
	return aH
u:
	kj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kj {
		goto W
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kk
	if kk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	kl = m.G1
	Fn5134(m, kl+5821, 313, kl+2003)
	a = m.M
	aG = b
	aH = 0
	goto d
bl:
	ki = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto u
V:
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
	aG = kf
	aH = kg
	goto d
bk:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	if l3 == en {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 <= -1 {
		goto e
	}
	if c7 == 0 {
		goto X
	}
	if uint32(l2) < 2 {
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eo {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eo + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ep {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ep + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c9
	eq = 0
	kn = m.G1
	ko = Fn5294(m, l3, l1+l2<<2, b+180, d, b+152, eq, c7, kn+5831, 1)
	a = m.M
	if ko < eq {
		goto bo
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = kp
	da = kq
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= et {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = et + 1
bq:
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
br:
	ev = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[444])))
	db = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[445])))
	ks = *(*int32)(unsafe.Add(a, uint32(db)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kr, db, ks)
	a = m.M
	if ba == 0 {
		goto bs
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		ab = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	ab = ba
Z:
	eE = m.Env.PyObject_IsSubclass(m, da, ab)
	a = m.M
	if eE != -1 {
		goto bt
	}
	e8 = ab
	e9 = 0
	fa = 314
bu:
	fb = 0
	fc = e8
	fd = e9
	fe = 0
	ff = fa
bv:
	fg = 0
	hn = fb
	ho = fc
	hp = fd
	hq = fe
	hr = ff
	hs = fg
	ht = fg
bw:
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	hA = 0
	hB = ht
bx:
	dP = 0
	aX = hu
	S = hv
	aY = dP
	aZ = hw
	a0 = hx
	a1 = hy
	a2 = dP
	a3 = hz
	a4 = hA
	a5 = dP
	a6 = hB
h:
	iV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iV {
		goto aa
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iW
	if iW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	cE = aX
	cF = aY
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = aZ
	cL = a0
	cM = a1
	cN = a2
	cO = a3
	cP = a5
	cQ = a4
	cR = a6
ab:
	if cN != 0 {
		af = cE
		ag = cF
		ah = cG
		ai = cH
		aj = cI
		ak = cJ
		al = cK
		am = cL
		an = cM
		ao = cN
		ap = cO
		aq = cP
		ar = cQ
		as = cR
		goto i
	}
	bK = cE
	bL = cF
	bM = cG
	bN = cH
	bO = cI
	bP = cJ
	bQ = cK
	bR = cL
	bS = cM
	bT = cO
	bU = cP
	bV = cQ
	bW = cR
v:
	if bU == 0 {
		goto by
	}
	jn = bK
	jo = bL
	jp = bW
	jq = bM
	eh = bN
	jr = bO
	js = bP
	jt = bQ
	ju = bS
	jv = bR
	jw = bT
	jx = bV
	cY = bU
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jy {
		goto ac
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jz
	if jz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ac:
	at = jn
	au = jo
	av = jp
	aa = jq
	aw = eh
	ax = jr
	ay = js
	az = jt
	aA = ju
	aB = eh
	aC = jv
	aD = jw
	aE = jx
	aF = 0
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if cZ == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
w:
	jM = m.G1
	Fn5134(m, jM+5821, aA, jM+2003)
	a = m.M
	cb = at
	cc = au
	cd = av
	a8 = aa
	c0 = 0
	c1 = aw
	c2 = ax
	c3 = ay
	ce = az
	c4 = aB
	cf = aC
	cg = aD
	ch = aE
	ci = aF
bA:
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ad:
	if ce == 0 {
		goto x
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jP {
		goto x
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jQ
	if jQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
x:
	if cb == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if cf == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
z:
	if cd == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
A:
	if cg == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if ch == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	if cc == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	j5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < j5 {
		goto ae
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = j6
	if j6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ae:
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)+152))
	if c5 == 0 {
		goto F
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < j7 {
		goto F
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = j8
	if j8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(a8)+156))
	if c6 == 0 {
		goto G
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < j9 {
		goto G
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ka
	if ka != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
G:
	kb = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741824 <= kb {
		goto af
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kc
	if kc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
af:
	kd = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kd {
		aG = a8
		aH = c0
		goto d
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ke
	if ke != 0 {
		aG = a8
		aH = c0
		goto d
	}
	kf = a8
	kg = c0
	kh = c1
	goto V
bi:
	ek = l2
	goto bj
j:
	jJ = 0
	at = b4
	au = jJ
	av = b5
	aa = b
	aw = d
	ax = f
	ay = e
	az = b6
	aA = b7
	aB = d
	aC = b8
	aD = b9
	aE = ca
	aF = jJ
	goto f
k:
	b4 = bY
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b3
	ca = 0
	goto j
ag:
	jI = 0
	bY = jE
	bZ = jI
	b0 = jF
	b1 = jG
	b2 = jH
	b3 = jI
	goto k
ah:
	jE = jB
	jF = jC
	jG = jD
	jH = 0
	goto ag
H:
	jA = 0
	jB = jA
	jC = jA
	jD = ei
	goto ah
ai:
	ei = 314
	goto H
bs:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto bB
	}
	kw = m.G15
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eC, kx)
	a = m.M
	if ky == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	eD = Fn5132(m, db)
	a = m.M
	if eD == 0 {
		goto ai
	}
	ab = eD
	goto Z
e:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if eB < 1073741824 {
		goto bl
	}
	goto u
bo:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ex {
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ey
	if ey != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl + 5831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl + 24961
	kt = m.G10
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, cl+94797, b)
	a = m.M
	goto e
X:
	if l2 < 2 {
		goto Y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < er {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = er + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < es {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = es + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ck
	e = ck
	da = cj
	goto bp
aj:
	ei = 315
	goto H
a:
	jB = v
	jC = w
	jD = x
	goto ah
ak:
	ei = 319
	goto H
b:
	jE = X
	jF = g
	jG = Y
	jH = Z
	goto ag
J:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nR
	cX = 328
	nS = m.G10
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bX = Fn5122(m, nT, b+184, -2147483647)
	a = m.M
	if bX == eg {
		X = r
		Y = cX
		Z = eg
		goto b
	}
	a7 = 0
	Fn5167(m, bX, a7, a7, a7)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jl {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jm
	if jm != 0 {
		X = r
		Y = cX
		Z = a7
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	X = r
	Y = cX
	Z = a7
	goto b
al:
	bY = h
	bZ = 0
	b0 = g
	b1 = jj
	b2 = jk
	b3 = G
	goto k
K:
	b4 = h
	b5 = k
	b6 = g
	b7 = 336
	b8 = c
	b9 = 0
	ca = ef
	goto j
c:
	b4 = h
	b5 = W
	b6 = g
	b7 = T
	b8 = c
	b9 = U
	ca = V
	goto j
L:
	at = d1
	au = d2
	av = ee
	aa = d3
	aw = d4
	ax = d5
	ay = d6
	az = d7
	aA = d9
	aB = ea
	aC = d8
	aD = eb
	aE = ed
	aF = ec
	goto f
am:
	d1 = i7
	d2 = i8
	d3 = i9
	d4 = d0
	d5 = ja
	d6 = jb
	d7 = jc
	d8 = jd
	d9 = je
	ea = d0
	eb = jf
	ec = jg
	ed = jh
	ee = ji
	goto L
i:
	i5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i5 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i6
	if i6 != 0 {
		bK = af
		bL = ag
		bM = ah
		bN = ai
		bO = aj
		bP = ak
		bQ = al
		bR = am
		bS = an
		bT = ap
		bU = aq
		bV = ar
		bW = as
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bK = af
	bL = ag
	bM = ah
	bN = ai
	bO = aj
	bP = ak
	bQ = al
	bR = am
	bS = an
	bT = ap
	bU = aq
	bV = ar
	bW = as
	goto v
n:
	i4 = 0
	af = h
	ag = i4
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = cS
	ao = cT
	ap = cU
	aq = cV
	ar = i4
	as = cW
	goto i
an:
	iY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iY {
		goto ao
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iZ
	if iZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	i0 = 342
	i1 = 0
	nM = Fn5329(m)
	a = m.M
	if nM != 0 {
		T = i0
		U = q
		V = i1
		W = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	i2 = m.G1
	if aT != 0 {
		goto bE
	}
	i3 = 24961
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2 + i3
	nN = m.G24
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_Format(m, nO, i2+48057, b+80)
	a = m.M
	T = i0
	U = q
	V = i1
	W = o
	goto c
ap:
	aX = h
	S = z
	aY = B
	aZ = g
	a0 = c
	a1 = 345
	a2 = iu
	a3 = C
	a4 = D
	a5 = 0
	a6 = E
	goto h
o:
	np = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[449])))
	iB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iB + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = da
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	iC = 0
	j = m.Env.PyObject_VectorcallMethod(m, nr, b+180, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aq:
	if j != 0 {
		goto bH
	}
	d1 = h
	d2 = N
	d3 = b
	d4 = d
	d5 = f
	d6 = O
	d7 = g
	d8 = aU
	d9 = 351
	ea = P
	eb = aV
	ec = iC
	ed = Q
	ee = R
	goto L
ar:
	mY = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[451])))
	mZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if in == 0 {
		goto bI
	}
	m0 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	p = m0
bJ:
	if p != 0 {
		goto bK
	}
	i7 = h
	i8 = B
	i9 = b
	d0 = d
	ja = f
	jb = e
	jc = g
	jd = c
	je = 345
	jf = C
	jg = bi
	jh = D
	ji = E
	goto am
as:
	mJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mK = m.G21
	if mJ == mK {
		goto bL
	}
	bz = L
	hP = -2147483647
	aS = 0
	hQ = fr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	l = Fn5122(m, bz, hQ, hP)
	a = m.M
	if aS == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
M:
	hT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
at:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hV
	if l != 0 {
		goto bN
	}
	T = 342
	U = q
	V = hV
	W = o
	goto c
N:
	b4 = h
	b5 = H
	b6 = g
	b7 = dS
	b8 = c
	b9 = i
	ca = dT
	goto j
bO:
	hK = 341
	by = 0
	if c != 0 {
		aX = h
		S = c
		aY = by
		aZ = g
		a0 = c
		a1 = hK
		a2 = by
		a3 = i
		a4 = by
		a5 = by
		a6 = H
		goto h
	}
	dS = hK
	dT = by
	goto N
l:
	hG = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[444])))
	dQ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[452])))
	mF = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mE, dQ, mF)
	a = m.M
	if bx == 0 {
		goto bP
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	L = bx
	goto as
bR:
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto au
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hD
	if hD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		q = i
		o = cA
		goto l
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		q = i
		o = cA
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = i
	o = cA
	goto l
av:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fo
	fp = m.Env.PyDict_Size(m, d)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fq + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	ld = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp != ld {
		fC = fo
		goto aw
	}
	fr = b + 184
	h = 0
bT:
	le = m.Env.PyDict_Next(m, d, b+176, b+180, b+164)
	a = m.M
	if le == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fs {
		r = dj
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fs + 1
	lf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r = lf
bV:
	if h == 0 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto O
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	fv = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[444])))
	cs = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[453])))
	lh = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cs, lh)
	a = m.M
	if bg == 0 {
		goto bW
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fw < 1073741824 {
		goto bX
	}
	if r != bg {
		goto P
	}
	goto J
Q:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	if J != aM {
		goto av
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = la
	lb = m.G10
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	aN = Fn5122(m, lc, b+184, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	fl = 325
	if aN == di {
		v = di
		w = g
		x = fl
		goto a
	}
	cr = 0
	Fn5167(m, aN, cr, cr, cr)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	v = cr
	w = g
	x = fl
	goto a
bt:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	kz = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[444])))
	if eE == 0 {
		goto bY
	}
	kA = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[445])))
	kB = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, eH, dc, kB)
	a = m.M
	if bb == 0 {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eI {
		ac = bb
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eI + 1
	ac = bb
aB:
	kF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+64))
	if kG != 0 {
		g = ac
		goto R
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	co = 317
	kJ = m.G10
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	bc = Fn5122(m, kK, b+184, -2147483647)
	a = m.M
	if bc == dd {
		v = dd
		w = ac
		x = co
		goto a
	}
	aI = 0
	Fn5167(m, bc, aI, aI, aI)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eL {
		v = aI
		w = ac
		x = co
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eM
	if eM != 0 {
		v = aI
		w = ac
		x = co
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	v = aI
	w = ac
	x = co
	goto a
R:
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e3 == 0 {
		goto av
	}
	J = *(*int32)(unsafe.Add(a, uint32(f+e3<<2+12)))
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e4 + 1
b0:
	e5 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[444])))
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[453])))
	k5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, k4, df, k5)
	a = m.M
	if bf == 0 {
		goto b1
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e6 {
		aM = bf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6 + 1
	aM = bf
	goto Q
bY:
	kL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[456])))
	kM = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, eH, de, kM)
	a = m.M
	if bd == 0 {
		goto b2
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		s = bd
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eN + 1
	s = bd
aC:
	kQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if kR != 0 {
		g = s
		goto R
	}
	F = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[457])))
	kU = m.Env.PyObject_HasAttrWithError(m, e, kT)
	a = m.M
	switch kU + 1 {
	case 0:
		at = F
		au = F
		av = F
		aa = b
		aw = d
		ax = f
		ay = e
		az = s
		aA = 321
		aB = d
		aC = F
		aD = F
		aE = F
		aF = F
		goto f
	case 1:
		goto b3
	default:
		g = s
		goto R
	}
bZ:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b4
	}
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, eJ, kD)
	a = m.M
	if kE == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	eK = Fn5132(m, dc)
	a = m.M
	if eK == 0 {
		goto aj
	}
	ac = eK
	goto aB
b2:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto b5
	}
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eO, kO)
	a = m.M
	if kP == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eP = Fn5132(m, de)
	a = m.M
	if eP == 0 {
		goto ak
	}
	s = eP
	goto aC
b3:
	kV = m.G1
	eQ = 322
	cp = m.Env.PyObject_Repr(m, e)
	a = m.M
	if cp == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[458])))
	kX = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	kY = m.G20
	if kX == kY {
		I = cp
		goto b6
	}
	eR = Fn5356(m, cp, kW)
	a = m.M
	if eR == 0 {
		v = F
		w = s
		x = eQ
		goto a
	}
	I = eR
b6:
	eS = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = I
	k1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eT = k1 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aJ = Fn5348(m, b+180, 3, eT, eU<<25>>31+int32(uint32(eU)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	if aJ == 0 {
		aK = 0
		jn = aK
		jo = aK
		jp = aK
		jq = b
		eh = d
		jr = f
		js = e
		jt = s
		ju = 322
		jv = aK
		jw = aK
		jx = aK
		cY = I
		goto bz
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	k2 = m.G10
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	be = Fn5122(m, k3, b+168, -2147483647)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e0
	cq = 322
	if be == e0 {
		v = eX
		w = s
		x = cq
		goto a
	}
	aL = 0
	Fn5167(m, be, aL, aL, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e1 {
		v = aL
		w = s
		x = cq
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e2
	if e2 != 0 {
		v = aL
		w = s
		x = cq
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	v = aL
	w = s
	x = cq
	goto a
b1:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aF
	}
	k6 = m.G15
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, e7, k7)
	a = m.M
	if k8 != 0 {
		goto b7
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	fb = dg
	fc = J
	fd = g
	fe = dg
	ff = 324
	goto bv
aF:
	dh = Fn5132(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	if dh != 0 {
		aM = dh
		goto Q
	}
	e8 = J
	e9 = g
	fa = 324
	goto bu
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bU:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aG
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	ly = m.Env.PyObject_IsInstance(m, e, g)
	a = m.M
	switch ly + 1 {
	case 0:
		at = h
		au = G
		av = G
		aa = b
		aw = d
		ax = f
		ay = e
		az = g
		aA = 329
		aB = d
		aC = G
		aD = G
		aE = G
		aF = G
		goto f
	case 1:
		goto b8
	default:
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[461])))
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto b9
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, e, fF)
	a = m.M
	c = lB
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto cb
	}
	jj = 330
	jk = 0
	goto al
aw:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+42663)
	a = m.M
	X = fC
	Y = 326
	Z = 0
	goto b
cc:
	fC = r
	goto aw
P:
	lu = m.Env.PyDict_Size(m, d)
	a = m.M
	if fp == lu {
		h = r
		goto bT
	}
	goto cc
aH:
	if 1073741823 < dl {
		goto aI
	}
	fB = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fB
	if fB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	if r == bh {
		goto J
	}
	goto P
bX:
	fA = fw + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA
	bh = bg
	dl = fA
	goto aH
bW:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aJ
	}
	li = m.G15
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, fx, lj)
	a = m.M
	if lk != 0 {
		goto cd
	}
	X = r
	Y = 327
	Z = 0
	goto b
aJ:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[462])))
	ln = m.Env.PyObject_GetOptionalAttr(m, lm, cs, b+180)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dk == 0 {
		goto ce
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dk)))
	bh = dk
	dl = lo
	goto aH
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
ce:
	fy = 327
	fz = 0
	lp = m.Env.PyErr_Occurred(m)
	a = m.M
	if lp != 0 {
		X = r
		Y = fy
		Z = fz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	lq = m.G1
	lr = m.G16
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+64208, b+144)
	a = m.M
	X = r
	Y = fy
	Z = fz
	goto b
aI:
	if r == bh {
		goto J
	}
	goto P
aK:
	if gD != 0 {
		goto cf
	}
	q = 0
	o = k
	goto l
S:
	bt = 0
	aX = h
	S = n
	aY = bt
	aZ = g
	a0 = dz
	a1 = dA
	a2 = bt
	a3 = bt
	a4 = bt
	a5 = bt
	a6 = f
	goto h
p:
	bY = h
	bZ = f
	b0 = g
	b1 = cu
	b2 = cv
	b3 = 0
	goto k
aL:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G21
	if lV == lW {
		goto cg
	}
	bk = K
	aO = 0
	f0 = -2147483647
	f1 = fr
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	n = Fn5122(m, bk, f1, f0)
	a = m.M
	if aO == 0 {
		goto T
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f2 {
		goto T
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3
	if f3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aM:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if n != 0 {
		goto ci
	}
	cu = 349
	cv = f6
	goto p
cj:
	dq = 0
	af = h
	ag = dq
	ah = b
	ai = d
	aj = f
	ak = e
	al = g
	am = c
	an = 344
	ao = c
	ap = dq
	aq = fQ
	ar = dq
	as = A
	goto i
b8:
	fR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fR + 1
ck:
	fS = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[444])))
	do = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[452])))
	lR = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, do, lR)
	a = m.M
	if bj == 0 {
		goto cl
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	K = bj
	goto aL
b9:
	lC = m.Env.PyObject_GetAttr(m, e, fF)
	a = m.M
	c = lC
	goto ca
cb:
	lD = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[463])))
	lE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fI == 0 {
		goto cn
	}
	lF = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, e, fH)
	a = m.M
	A = lF
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A
	if A != 0 {
		goto cp
	}
	jj = 331
	jk = c
	goto al
cn:
	lG = m.Env.PyObject_GetAttr(m, e, fH)
	a = m.M
	A = lG
	goto co
cp:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lH == bi {
		goto cq
	}
	k = m.Env.PyNumber_InPlaceAdd(m, A, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k != 0 {
		goto cr
	}
	dm = 0
	at = h
	au = dm
	av = A
	aa = b
	aw = d
	ax = f
	ay = e
	az = g
	aA = 333
	aB = d
	aC = c
	aD = dm
	aE = dm
	aF = bi
	goto f
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cs:
	lM = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[464])))
	lN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fP == 0 {
		goto ct
	}
	lO = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, e, fO)
	a = m.M
	dn = lO
cu:
	fQ = 0
	if dn == fQ {
		goto cj
	}
	B = dn
	C = 0
	D = c
	E = A
	goto ar
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lI = m.G12
	if c == lI {
		goto aO
	}
	lJ = m.G11
	if c == lJ {
		goto aO
	}
	lK = m.G5
	if c != lK {
		goto cv
	}
aO:
	lL = m.G12
	gD = base.B2i32(c == lL)
	goto aK
cv:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fL <= fM {
		gD = fM
		goto aK
	}
	bY = h
	bZ = k
	b0 = g
	b1 = 334
	b2 = c
	b3 = fL
	goto k
ct:
	lP = m.Env.PyObject_GetAttr(m, e, fO)
	a = m.M
	dn = lP
	goto cu
cl:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto aP
	}
	lS = m.G15
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fU, lT)
	a = m.M
	if lU != 0 {
		goto cw
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	cu = 349
	cv = fV
	goto p
aP:
	dp = Fn5132(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dp
	if dp != 0 {
		K = dp
		goto aL
	}
	bY = h
	bZ = f
	b0 = g
	b1 = 349
	b2 = 0
	b3 = G
	goto k
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cg:
	ct = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fX {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fX + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	bk = ct
	aO = dr
	f0 = 2
	f1 = b + 180
	goto ch
ci:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lX = m.G31
	if f7 == lX {
		goto cz
	}
	lY = m.G30
	if f7 != lY {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f8 != 2 {
		bm = f8
		goto aR
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ga + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gb = lZ
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	ds = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gc <= 1073741823 {
		dv = ds
		gj = gc
		gk = bl
		goto aS
	}
	bo = ds
	bp = bl
aT:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		br = bo
		bs = bp
		goto q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm == 0 {
		gt = bo
		gu = n
		gv = bp
		goto aU
	}
	br = bo
	bs = bp
q:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dy
	N = br
	O = e
	aU = dy
	P = d
	aV = dy
	Q = bs
	R = f
	goto o
aV:
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	gz = 349
	gA = 0
	me = Fn5329(m)
	a = m.M
	if me != 0 {
		cu = gz
		cv = gA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gw
	gB = m.G1
	if aP != 0 {
		goto cC
	}
	gC = 24961
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB + gC
	mf = m.G24
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, gB+48057, b+128)
	a = m.M
	cu = gz
	cv = gA
	goto p
aU:
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
	br = gt
	bs = gv
	goto q
cE:
	gn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	mb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aP = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	if aP != 0 {
		goto cF
	}
	gw = 0
	goto aV
aY:
	dz = 0
	dA = 349
	goto S
cA:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if t != 0 {
		goto cE
	}
	goto aY
aS:
	*(*int32)(unsafe.Add(a, uint32(dv))) = gj + 1
	bo = dv
	bp = gk
	goto aT
cG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bn
	gh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gh {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = gh + 1
cH:
	du = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741824 <= gi {
		bo = du
		bp = bn
		goto aT
	}
	dv = du
	gj = gi
	gk = bn
	goto aS
aR:
	if bm < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	l4 = m.G1
	l5 = m.G24
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+94881, b+96)
	a = m.M
	goto aY
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gd == 2 {
		goto cG
	}
	bm = gd
	goto aR
cI:
	dt = 0
	ge = 349
	if bm < dt {
		dz = dt
		dA = ge
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	gf = m.G1
	if bm == 1 {
		goto cJ
	}
	gg = 24961
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gf + gg
	l8 = m.G24
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, gf+48057, b+112)
	a = m.M
	dz = dt
	dA = ge
	goto S
cJ:
	gg = 95378
	goto cK
cF:
	bq = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bq == 0 {
		gw = 1
		goto aV
	}
	gq = 0
	mc = m.T0[dw].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	md = Fn5327(m, mc, 2)
	a = m.M
	if !(gq <= md) {
		dx = 0
		af = h
		ag = dx
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = dx
		an = 349
		ao = bq
		ap = gq
		aq = t
		ar = dx
		as = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gr {
		br = bq
		bs = aP
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gs
	if gs != 0 {
		br = bq
		bs = aP
		goto q
	}
	gt = bq
	gu = t
	gv = aP
	goto aU
cC:
	gC = 95378
	goto cD
cf:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gF == -1 {
		ef = gE
		goto K
	}
	cw = m.Env.PyLong_FromSsize_t(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	if cw == 0 {
		ef = gE
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	mj = m.G34
	if mi == mj {
		i = cw
		goto cL
	}
	gG = 0
	mk = Fn5353(m, b+172)
	a = m.M
	if mk < gG {
		ef = gG
		goto K
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = ml
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mm = m.G5
	if i == mm {
		goto aZ
	}
	if i != c {
		goto cM
	}
	y = k
g:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g5 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	g6 = 0
	H = m.Env.PyObject_VectorcallMethod(m, mz, b+180, int32(-2147483646), g6)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g7 {
		goto a0
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g8
	if g8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if H != 0 {
		goto cO
	}
	b4 = h
	b5 = y
	b6 = g
	b7 = 339
	b8 = c
	b9 = i
	ca = g6
	goto j
a1:
	if gR != 0 {
		goto cP
	}
	y = k
	goto g
r:
	gR = int32(uint32(cx) >> 31)
	goto a1
U:
	if bw != 0 {
		goto cQ
	}
	y = k
	goto g
cR:
	mu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = mu - mv
	goto U
a2:
	gP = 0
	if gP <= dH {
		gR = dH
		goto a1
	}
	T = 337
	U = i
	V = gP
	W = k
	goto c
aZ:
	ms = m.Env.PyObject_RichCompare(m, i, c, int32(0))
	a = m.M
	mt = Fn5358(m, ms)
	a = m.M
	dH = mt
	goto a2
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mn = m.G34
	if gH != mn {
		goto cS
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != dB {
		goto cT
	}
	bv = int32(uint32(bu) >> 3)
cU:
	if bv != 0 {
		goto cV
	}
	y = k
	goto g
cS:
	mq = m.G33
	if gH != mq {
		goto aZ
	}
	mr = Fn5357(m, i, c)
	a = m.M
	dH = mr
	goto a2
cT:
	gI = 3
	dC = bu & gI
	gJ = dB & gI
	if !(uint32(dC) <= uint32(gJ)) {
		cx = -1
		goto r
	}
	if !(uint32(gJ) <= uint32(dC)) {
		cx = 1
		goto r
	}
	gK = 3
	gL = int32(uint32(bu) >> (uint(gK) % 32))
	gM = (gL - int32(uint32(dB)>>(uint(gK)%32))) * (1 - dC)
	if gM != 0 {
		cx = gM
		goto r
	}
	bv = gL
	goto cU
cV:
	if bv == 1 {
		goto cR
	}
	gN = bv<<2 + 8
	dD = bv
	dE = c + gN
	dF = i + gN
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(dF)))
	mp = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = mo - mp
	if uint32(dD) < 2 {
		bw = dG
		goto U
	}
	gO = -4
	if dG == 0 {
		dD = dD + -1
		dE = dE + gO
		dF = dF + gO
		goto cW
	}
	bw = dG
	goto U
cQ:
	if bu&2 != 0 {
		goto cX
	}
	gQ = bw
cY:
	cx = gQ
	goto r
cX:
	gQ = 0 - bw
	goto cY
cP:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[453])))
	dI = Fn5119(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dI
	gS = 338
	dJ = 0
	if dI == dJ {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	ad = Fn5359(m, c, i)
	a = m.M
	if ad == 0 {
		T = gS
		U = i
		V = dJ
		W = k
		goto c
	}
	gT = 338
	gU = 0
	ae = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ae == 0 {
		hu = h
		hv = ad
		hw = g
		hx = c
		hy = gT
		hz = i
		hA = gU
		hB = k
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = dI
	aQ = m.Env.PyNumber_InPlaceMultiply(m, ae, ad)
	a = m.M
	if aQ == 0 {
		gV = 0
		aX = h
		S = ad
		aY = gV
		aZ = g
		a0 = c
		a1 = gT
		a2 = ae
		a3 = i
		a4 = gU
		a5 = gV
		a6 = k
		goto h
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	cy = m.Env.PyNumber_InPlaceAdd(m, k, aQ)
	a = m.M
	if cy == 0 {
		cS = 338
		cT = aQ
		cU = i
		cV = gY
		cW = k
		goto n
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	g3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g3 {
		y = cy
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g4
	if g4 != 0 {
		y = cy
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = cy
	goto g
cO:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	hb = 0
	hc = Fn5360(m, i, c)
	a = m.M
	if !(hb <= hc) {
		dS = 340
		dT = hb
		goto N
	}
	if hc == 0 {
		q = i
		o = H
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		he = dK
		goto cZ
	}
	hd = dK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hd
	he = hd
cZ:
	mA = m.G5
	if c != mA {
		goto c0
	}
	cz = 0
	dM = he
c1:
	if 1073741823 < dM {
		goto a7
	}
	hg = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	dN = 0
	hh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hi = hh + cz
	if dN < hi {
		goto c2
	}
	hj = dN
c3:
	if cz < 0 {
		goto c4
	}
	dO = cz
c5:
	hk = hh - dO
	hl = 0
	if hl < hk {
		goto c6
	}
	hm = hl
c7:
	aR = m.Env.PyTuple_FromArray(m, f+dO<<2+16, hm)
	a = m.M
	if aR != 0 {
		goto c8
	}
	dS = 341
	dT = dN
	goto N
c0:
	dL = Fn5332(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	if dL != -1 {
		hf = dL
		goto c9
	}
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB != 0 {
		goto bO
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hf = mC
c9:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	cz = hf
	dM = mD
	goto c1
c8:
	cA = m.Env.PyNumber_InPlaceAdd(m, H, aR)
	a = m.M
	if cA != 0 {
		goto bR
	}
	hn = h
	ho = aR
	hp = g
	hq = c
	hr = 341
	hs = i
	ht = H
	goto bw
c2:
	hj = hi
	goto c3
c4:
	dO = hj
	goto c5
c6:
	hm = hk
	goto c7
bP:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto a8
	}
	mG = m.G15
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hI, mH)
	a = m.M
	if mI != 0 {
		goto da
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hJ
	T = 342
	U = q
	V = hJ
	W = o
	goto c
a8:
	dR = Fn5132(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if dR != 0 {
		L = dR
		goto as
	}
	T = 342
	U = q
	V = 0
	W = o
	goto c
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
bL:
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hL {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hL + 1
db:
	hM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hM {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = hM + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	hN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hN {
		goto a9
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if hO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	bz = cB
	hP = 2
	aS = dU
	hQ = b + 180
	goto bM
bN:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mL = m.G31
	if hW == mL {
		goto dd
	}
	mM = m.G30
	if hW != mM {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hX != 2 {
		bB = hX
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hZ {
		h0 = hY
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hZ + 1
	mN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h0 = mN
df:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bA
	dV = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h1 <= 1073741823 {
		dY = dV
		h8 = h1
		h9 = bA
		goto bb
	}
	bD = dV
	bE = bA
bc:
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		bG = bD
		bH = bE
		goto s
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ib
	if ib == 0 {
		ij = bD
		ik = l
		il = bE
		goto bd
	}
	bG = bD
	bH = bE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	B = bG
	C = q
	D = bH
	E = o
	goto ar
bd:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	bG = ij
	bH = il
	goto s
dg:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto be
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aT = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	if aT != 0 {
		goto dh
	}
	iX = 0
	goto an
bf:
	cS = 342
	cT = l
	cU = q
	cV = 0
	cW = o
	goto n
de:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto dg
	}
	goto bf
bb:
	*(*int32)(unsafe.Add(a, uint32(dY))) = h8 + 1
	bD = dY
	bE = h9
	goto bc
di:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	h6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h6 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = h6 + 1
dj:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741824 <= h7 {
		bD = dX
		bE = bC
		goto bc
	}
	dY = dX
	h8 = h7
	h9 = bC
	goto bb
ba:
	if bB < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	mO = m.G1
	mP = m.G24
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+94881, b+48)
	a = m.M
	goto bf
dd:
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if h2 == 2 {
		goto di
	}
	bB = h2
	goto ba
dk:
	dW = 0
	h3 = 342
	if bB < dW {
		cS = h3
		cT = l
		cU = q
		cV = dW
		cW = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	h4 = m.G1
	if bB == 1 {
		goto dl
	}
	h5 = 24961
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4 + h5
	mS = m.G24
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, h4+48057, b+64)
	a = m.M
	cS = h3
	cT = l
	cU = q
	cV = dW
	cW = o
	goto n
dl:
	h5 = 95378
	goto dm
dh:
	bF = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bF == 0 {
		iX = 1
		goto an
	}
	ie = 0
	mW = m.T0[dZ].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mX = Fn5327(m, mW, 2)
	a = m.M
	if !(ie <= mX) {
		ig = 0
		aX = h
		S = bF
		aY = ig
		aZ = g
		a0 = c
		a1 = 342
		a2 = ig
		a3 = q
		a4 = ie
		a5 = u
		a6 = o
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		bG = bF
		bH = aT
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		bG = bF
		bH = aT
		goto s
	}
	ij = bF
	ik = u
	il = aT
	goto bd
bI:
	m1 = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	p = m1
	goto bJ
bK:
	m2 = m.G5
	if p == m2 {
		m3 = m.G1
		m4 = m.G10
		m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
		m.Env.PyErr_SetString(m, m5, m3+55662)
		a = m.M
		m6 = m.G5
		af = h
		ag = B
		ah = b
		ai = d
		aj = f
		ak = e
		al = g
		am = c
		an = 345
		ao = m6
		ap = C
		aq = 0
		ar = D
		as = E
		goto i
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G9
	if m7 != m8 {
		goto dn
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if m9 != 1 {
		goto do
	}
	z = p
m:
	nb = m.Env.PyDict_Update(m, z, d)
	a = m.M
	if -1 < nb {
		goto dp
	}
	iu = 0
	nc = m.G4
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_ExceptionMatches(m, nd)
	a = m.M
	if ne == iu {
		goto ap
	}
	nf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nh = m.G1
	ni = m.G10
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, nh+50431, b+32)
	a = m.M
	goto ap
bg:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = it
	goto m
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iq
	na = m.G9
	cD = Fn5122(m, na, b+184, -2147483647)
	a = m.M
	if cD != 0 {
		goto dq
	}
	cE = h
	cF = B
	cG = b
	cH = d
	cI = f
	cJ = e
	cK = g
	cL = c
	cM = 345
	cN = p
	cO = C
	cP = iq
	cQ = D
	cR = E
	goto ab
do:
	cC = m.Env.PyDict_Copy(m, p)
	a = m.M
	if cC == 0 {
		cE = h
		cF = B
		cG = b
		cH = d
		cI = f
		cJ = e
		cK = g
		cL = c
		cM = 345
		cN = p
		cO = C
		cP = 0
		cQ = D
		cR = E
		goto ab
	}
	io = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < io {
		z = cC
		goto m
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ip
	if ip == 0 {
		it = cC
		goto bg
	}
	z = cC
	goto m
dq:
	ir = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ir {
		z = cD
		goto m
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = is
	if is != 0 {
		z = cD
		goto m
	}
	it = cD
	goto bg
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iv {
		goto bh
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iw
	if iw != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	nl = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[465])))
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if iy == 0 {
		goto dr
	}
	nn = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, e, ix)
	a = m.M
	bI = nn
ds:
	if bI != 0 {
		goto dt
	}
	d1 = h
	d2 = B
	d3 = b
	d4 = d
	d5 = f
	d6 = e
	d7 = g
	d8 = c
	d9 = 346
	ea = z
	eb = C
	ec = bi
	ed = D
	ee = E
	goto L
dr:
	no = m.Env.PyObject_GetAttr(m, e, ix)
	a = m.M
	bI = no
	goto ds
dt:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(iz <= 1073741823) {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	if iA != 0 {
		N = B
		O = bI
		aU = c
		P = z
		aV = C
		Q = D
		R = E
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = B
	O = bI
	aU = c
	P = z
	aV = C
	Q = D
	R = E
	goto o
bH:
	ns = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[465])))
	nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if iG == 0 {
		goto du
	}
	nu = m.T0[iG].(func(*base.Module, int32, int32, int32) int32)(m, j, iF, O)
	a = m.M
	iH = nu
dv:
	if 0 <= iH {
		goto dw
	}
	bJ = 352
t:
	at = h
	au = N
	av = R
	aa = b
	aw = d
	ax = f
	ay = O
	az = g
	aA = bJ
	aB = P
	aC = aU
	aD = aV
	aE = Q
	aF = j
	goto f
du:
	nv = m.Env.PyObject_SetAttr(m, j, iF, O)
	a = m.M
	iH = nv
	goto dv
dw:
	nw = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[463])))
	nx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(nx)+76))
	if iJ == 0 {
		goto dx
	}
	ny = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, j, iI, R)
	a = m.M
	iK = ny
dy:
	if 0 <= iK {
		goto dz
	}
	bJ = 353
	goto t
dx:
	nz = m.Env.PyObject_SetAttr(m, j, iI, R)
	a = m.M
	iK = nz
	goto dy
dz:
	nA = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[451])))
	nB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(nB)+76))
	if iM == 0 {
		goto dA
	}
	nC = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, j, iL, P)
	a = m.M
	iN = nC
dB:
	if 0 <= iN {
		goto dC
	}
	bJ = 354
	goto t
dA:
	nD = m.Env.PyObject_SetAttr(m, j, iL, P)
	a = m.M
	iN = nD
	goto dB
dC:
	nE = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[461])))
	nF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if iP == 0 {
		goto dD
	}
	nG = m.T0[iP].(func(*base.Module, int32, int32, int32) int32)(m, j, iO, Q)
	a = m.M
	iQ = nG
dE:
	if 0 <= iQ {
		goto dF
	}
	bJ = 355
	goto t
dD:
	nH = m.Env.PyObject_SetAttr(m, j, iO, Q)
	a = m.M
	iQ = nH
	goto dE
dF:
	nI = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[464])))
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if iS == 0 {
		goto dG
	}
	nK = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, j, iR, N)
	a = m.M
	iT = nK
dH:
	if 0 <= iT {
		goto dI
	}
	bJ = 356
	goto t
dG:
	nL = m.Env.PyObject_SetAttr(m, j, iR, N)
	a = m.M
	iT = nL
	goto dH
dI:
	iU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iU + 1
dJ:
	cb = h
	cc = N
	cd = R
	a8 = b
	c0 = j
	c1 = d
	c2 = f
	c3 = O
	ce = g
	c4 = P
	cf = aU
	cg = aV
	ch = Q
	ci = j
	goto bA
bE:
	i3 = 95378
	goto bF
by:
	i7 = bK
	i8 = bL
	i9 = bM
	d0 = bN
	ja = bO
	jb = bP
	jc = bQ
	jd = bR
	je = bS
	jf = bT
	jg = 0
	jh = bV
	ji = bW
	goto am
}
func Fn6736(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, hj, b, hk, cy, hl, hm, hn, cz, cA, bi, A, cB, cC, cD, cE int32
	var cF, cG, bM, ho, hp, hq, hr, bN, cH, bO, cI, hs, bP, ht, bQ, hu int32
	var cJ, bR, cK, cL, bS, cM, cN, bT, g, aM, cO, cP, bU, hv, hw, ar int32
	var bj, aa, hx, hy, cQ, cR, hz, cS, cT, bV, aN, hA, hB, bW, bk, bX int32
	var bY, bl, bm, bZ, bn, b0, b1, hC, hD, cU, cV, bo, hE, bp, cW, cX int32
	var hF, cY, cZ, hG, b2, c0, hH, c1, hI, c2, c3, c4, b3, c5, hJ, hK int32
	var hL, c6, b4, hM, c7, c8, hN, c9, bq, hO, hP, da, aO, db, dc, dd int32
	var de, hQ, hR, df, hS, hT, hU, hV, dg, b5, hW, hX, hY, hZ, b6, h0 int32
	var h1, dh, di, h2, h3, n, b7, dj, h4, dk, h5, b8, f, h6, br, h7 int32
	var h8, h9, ia, as, dl, dm, dn, ib, ic, id, do, dp, ab, ie, ig, ac int32
	var dq, dr, ds, ih, ii, ij, dt, du, ad, ik, il, ae, dv, dw, dx, im int32
	var in, io, dy, dz, aP, B, ip, iq, af, dA, ir, is, it, dB, dC, iu int32
	var iv, C, dD, dE, dF, dG, iw, dH, ix, iy, dI, b9, dJ, dK, iz, iA int32
	var D, dL, dM, dN, dO, iB, dP, iC, iD, dQ, aQ, dR, dS, at, ca, iE int32
	var iF, E, iG, dT, iH, dU, iI, iJ, F, dV, dW, iK, iL, G, dX, dY int32
	var iM, iN, o, iO, dZ, iP, d0, iQ, iR, d1, d2, d3, d4, d5, iS, cb int32
	var iT, iU, iV, iW, iX, aR, iY, iZ, d6, i0, H, cc, i1, d7, au, d8 int32
	var d9, i2, i3, i4, ea, eb, ec, ed, aS, bs, i5, i6, I, ee, i7, ef int32
	var i8, eg, i9, ja, J, eh, ei, jb, jc, av, jd, je, aT, bt, ej, ek int32
	var el, em, en, eo, ep, eq, jf, er, jg, jh, ji, jj, jk, aU, aV, cd int32
	var jl, jm, jn, bu, es, et, eu, jo, jp, jq, jr, js, aw, bv, bw, jt int32
	var ju, K, jv, ev, jw, ew, jx, jy, ag, ex, ey, ax, jz, jA, jB, ez int32
	var eA, eB, eC, bx, jC, jD, jE, aW, L, jF, jG, ah, eD, jH, jI, jJ int32
	var eE, eF, jK, jL, N, eG, eH, eI, eJ, eK, jM, eL, jN, jO, eM, ce int32
	var eN, eO, jP, jQ, O, eP, eQ, eR, eS, jR, eT, jS, jT, eU, aX, eV int32
	var eW, ay, jU, jV, P, eX, jW, eY, jX, eZ, jY, jZ, Q, e0, e1, e2 int32
	var j0, j1, ai, e3, e4, j2, j3, p, e5, j4, e6, j5, e7, j6, j7, e8 int32
	var e9, fa, fb, fc, j8, cf, j9, ka, l, kb, kc, kd, aY, ke, kf, fd int32
	var kg, R, cg, kh, fe, az, ff, ki, kj, kk, fg, fh, fi, fj, by, bz int32
	var kl, km, S, kn, fk, ko, fl, kp, kq, aj, fm, fn, kr, ks, aZ, fo int32
	var bA, fp, fq, fr, fs, bB, ft, fu, ch, kt, ku, T, kv, kw, U, kx int32
	var fv, ky, fw, kz, kA, fx, fy, fz, fA, fB, fC, kB, fD, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, fE, fF, fG, fH, fI, fJ, fK, a0, q, kK, kL int32
	var kM, kN, kO, bC, fL, fM, fN, kP, kQ, kR, kS, kT, aA, bD, bE, kU int32
	var kV, V, kW, fO, kX, fP, kY, kZ, ak, fQ, fR, aB, k0, k1, k2, fS int32
	var fT, fU, fV, bF, k3, k4, k5, k6, k7, W, ci, cj, k8, fW, k9, fX int32
	var la, lb, al, fY, fZ, a1, f0, lc, ld, le, f1, f2, lf, lg, X, ck int32
	var lh, f3, li, f4, lj, lk, am, f5, f6, an, f7, ll, lm, ln, f8, f9 int32
	var bG, cl, lo, h, lp, lq, ao, cm, lr, ga, aC, gb, ls, lt, lu, gc int32
	var gd, ge, gf, gg, a2, lv, lw, lx, ly, ap, gh, lz, cn, gi, lA, lB int32
	var lC, gj, gk, a3, lD, lE, lF, lG, Y, gl, lH, lI, co, gm, cp, gn int32
	var lJ, lK, lL, gp, gq, aD, gr, cq, gs, lM, lN, lO, gt, gu, a4, lP int32
	var lQ, lR, lS, aq, gv, lT, cr, gw, lU, lV, lW, gx, gy, aE, gz, gA int32
	var lX, lY, lZ, gB, gC, l1, l2, l3, gD, c, d, e, gE, gF, gG, gH int32
	var cs, r, s, a5, a6, a7, gI, aF, aG, aH, aI, aJ, l4, l5, l6, gJ int32
	var t, u, gK, a8, a9, ba, bb, bc, bd, be, bf, bg, l7, l8, l9, Z int32
	var gL, gM, gN, gO, gP, ct, cu, gQ, gR, ma, mb, mc, cv, gS, gT, gU int32
	var bh, i, j, gV, gW, gX, bH, v, aK, w, x, aL, y, z, bI, gY int32
	var gZ, bJ, g0, g1, bK, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, md, he, me, mf, cw, hf, bL, mg, hg, hh, mh, mi, mj, mk, ml int32
	var mm, hi, cx int32
	_, _, _, _ = hs, lz, lH, lT
	k = 0
	hj = m.G0
	b = hj - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	hk = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[466])))
	if cy == k {
		goto aL
	}
	if cy == l0 {
		cx = k
		goto z
	}
	hl = m.G1
	hm = m.G6
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+94234)
	a = m.M
	cx = -1
z:
	m.G0 = b + 288
	return cx
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz + 1
aM:
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[466]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[467]))) = bi
	A = 1
	if bi == 0 {
		bh = A
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cB + 1
aN:
	cC = m.G1
	cD = m.Env.PyImport_AddModuleRef(m, cC+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[468]))) = cD
	if cD == 0 {
		bh = A
		goto h
	}
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[469]))) = cF
	if cF == 0 {
		bh = A
		goto h
	}
	cG = 0
	bM = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[466])))
	hp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[468])))
	hq = m.Env.PyObject_SetAttrString(m, ho, bM+76223, hp)
	a = m.M
	if hq < cG {
		i = cG
		j = A
		goto b
	}
	hr = m.G7
	bN = *(*int32)(unsafe.Add(a, uint32(hr)))
	if bN&-65536 == 51314688 {
		goto A
	}
	cH = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bN) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bN)>>(uint(cH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO + 67036
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + 49329
	cI = b + 80
	hs = m.Env.PyOS_snprintf(m, cI, int32(200), bO+66380, b+cH)
	a = m.M
	bP = 0
	ht = m.Env.PyErr_WarnEx(m, bP, cI, int32(1))
	a = m.M
	if bP <= ht {
		goto A
	}
	gV = bP
	gW = 1
	gX = 0
aO:
	bH = 0
	v = gV
	aK = gW
	w = gX
	x = bH
	aL = bH
	y = bH
	z = bH
i:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bI == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bJ == 0 {
		goto p
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto p
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g1
	if g1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bK == 0 {
		goto q
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g2 {
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g3
	if g3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
q:
	if y == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto t
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	md = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[466])))
	if he == 0 {
		goto aP
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[467])))
	if aL^1|base.B2i32(mf == 0) != 0 {
		bL = he
		goto aQ
	}
	cw = m.G1
	Fn6747(m, cw+67031, aK, cw+4249)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[466])))
	if hf == 0 {
		goto e
	}
	bL = hf
aQ:
	mg = m.G1
	*(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[466]))) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hg {
		goto e
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hh
	if hh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
e:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[466])))
	if mm != 0 {
		goto aR
	}
	hi = -1
aS:
	cx = hi
	goto z
b:
	gV = i
	gW = j
	gX = 0
	goto aO
h:
	i = 0
	j = bh
	goto b
A:
	bQ = 0
	hu = m.G1
	cJ = m.Env.PyTuple_New(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[470]))) = cJ
	if cJ == bQ {
		i = bQ
		j = A
		goto b
	}
	bR = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+95378, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[471]))) = cL
	if cL == bR {
		i = bR
		j = A
		goto b
	}
	bS = 0
	cM = m.G1
	cN = m.Env.PyUnicode_FromStringAndSize(m, cM+95378, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[472]))) = cN
	if cN == bS {
		i = bS
		j = A
		goto b
	}
	bT = 0
	g = m.Env.PyBytes_FromStringAndSize(m, bT, int32(1248))
	a = m.M
	if g == bT {
		i = bT
		j = A
		goto b
	}
	aM = g + 16
	cO = 0
	cP = cO
	bU = cO
aT:
	hv = m.G1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+368992+bU))))
	ar = cP
	bj = hw | 65280
	aa = bU + 1
aU:
	if bj&1 == 0 {
		goto aV
	}
	hx = m.G1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+368992+aa))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ar))) = uint8(hy)
	cQ = 1
	bl = ar + cQ
	bm = aa + cQ
aW:
	if 1248 <= uint32(bl) {
		goto aX
	}
	if bj&512 == 0 {
		cP = bl
		bU = bm
		goto aT
	}
	ar = bl
	bj = int32(uint32(bj) >> 1)
	aa = bm
	goto aU
aX:
	if bm != 985 {
		goto aY
	}
	bZ = 0
	bn = bZ
	b0 = bZ
	b1 = bZ
aZ:
	hC = m.G1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(hC+368688+bn))))
	cU = hD & 127
	cV = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aM+b0, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo == cV {
		bp = bo
		goto B
	}
	if uint32(b1) < 15 {
		bp = bo
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = hE
B:
	if bp != 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	i = 0
	j = 1
	goto b
aV:
	cR = aa + 2
	hz = m.G1
	cS = hz + 368992 + aa
	cT = int32(*(*int8)(unsafe.Add(a, uint32(cS))))
	bV = cT & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cS+1))))
	if cT <= -1 {
		goto a1
	}
	bW = cR
	bk = aN
	bX = bV
D:
	bY = bk + 3
	if bY == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ar, aM+(ar-(bX+bk))+-3, bY)
a2:
	bl = bY + ar
	bm = bW
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bW = cR
		bk = aN & 31
		bX = aN<<2&384 + bV
		goto D
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+368992+aa+2))))
	bW = aa + 3
	bk = hB
	bX = aN<<7&16256 + bV
	goto D
E:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = 0
	j = gU
	goto b
aY:
	ma = m.G1
	mb = m.G6
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+64509)
	a = m.M
	cv = 1
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		i = 0
		j = cv
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		i = 0
		j = cv
		goto b
	}
	gU = cv
	goto E
a3:
	hG = m.G1
	b2 = aM + cY
	c0 = m.Env.PyBytes_FromStringAndSize(m, b2, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[473]))) = c0
	if c0 == 0 {
		goto w
	}
	hH = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, b2+32, int32(270))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[474]))) = c1
	if c1 == 0 {
		goto w
	}
	hI = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, b2+302, int32(87))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[475]))) = c2
	if c2 == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto F
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	b3 = 112
a4:
	c5 = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+887716+b3)))
	hL = m.Env.PyObject_Hash(m, hK)
	a = m.M
	if hL == -1 {
		bh = c5
		goto h
	}
	c6 = b3 + 4
	if c6 != 416 {
		b3 = c6
		goto a4
	}
	b4 = 0
	hM = m.G1
	c7 = m.Env.PyLong_FromLong(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[476]))) = c7
	if c7 == b4 {
		i = b4
		j = c5
		goto b
	}
	c8 = 1
	hN = m.G1
	c9 = m.Env.PyLong_FromLong(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[477]))) = c9
	if c9 == 0 {
		bh = c8
		goto h
	}
	bq = 0
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO != 0 {
		Z = bq
		goto f
	}
	hP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hP
	da = 1
	aO = m.Env.PyTuple_Pack(m, da, b)
	a = m.M
	if aO == 0 {
		goto a5
	}
	db = m.G1
	dc = Fn6737(m, 0, db+735696, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[478]))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dd {
		df = dc
		goto a6
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = de
	if de != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[478])))
	df = hR
a6:
	if df != 0 {
		goto a8
	}
a5:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS != 0 {
		gL = bq
		gM = da
		goto G
	}
a8:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		Z = bq
		goto f
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[479])))
	if hV == 0 {
		goto H
	}
	dg = 0
	b5 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[466])))
	hX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[480])))
	hY = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[481])))
	hZ = m.Env.PyObject_SetAttr(m, hW, hX, hY)
	a = m.M
	if dg <= hZ {
		goto H
	}
	gN = 0
	gO = 1
	gP = dg
a9:
	ct = 0
	v = gN
	aK = gO
	w = gP
	x = ct
	aL = 1
	y = ct
	z = ct
	goto i
a0:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF+887716+bn+112))) = bp
	cY = b0 + cU
	cZ = b1 + 1
	if cZ != 73 {
		bn = bn + 4
		b0 = cY
		b1 = cZ
		goto aZ
	}
	goto a3
w:
	cu = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		i = 0
		j = cu
		goto b
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR != 0 {
		i = 0
		j = cu
		goto b
	}
	gU = cu
	goto E
G:
	gN = gL
	gO = gM
	gP = 0
	goto a9
f:
	gL = Z
	gM = 1
	goto G
H:
	b6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b6 == 0 {
		Z = bq
		goto f
	}
	h0 = m.G1
	h1 = m.Env.PyDict_GetItemString(m, b6, h0+67036)
	a = m.M
	if h1 != 0 {
		goto ba
	}
	dh = 0
	di = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[466])))
	h3 = m.Env.PyDict_SetItemString(m, b6, di+67036, h2)
	a = m.M
	if h3 < dh {
		Z = dh
		goto f
	}
ba:
	n = m.G1
	b7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[482]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[483]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[484]))) = b7
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[485]))) = n + 888116
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[486]))) = n + 888080
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[487]))) = n + 888040
	dj = 0
	h4 = Fn6738(m)
	a = m.M
	if h4 < dj {
		Z = dj
		goto f
	}
	dk = 0
	h5 = Fn6739(m)
	a = m.M
	if h5 < dk {
		Z = dk
		goto f
	}
	b8 = 0
	f = 1
	h6 = Fn6740(m)
	a = m.M
	if b8 <= h6 {
		goto bb
	}
	gE = b8
	gF = 1
	gG = 0
	gH = f
bc:
	cs = 0
	v = gE
	aK = gF
	w = gG
	x = cs
	aL = gH
	y = cs
	z = cs
	goto i
j:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6751(m, aP, l7, l8, l9)
	a = m.M
	v = bc
	aK = bd
	w = 0
	x = be
	aL = f
	y = bf
	z = bg
	goto i
k:
	bc = a8
	bd = a9
	be = ba
	bf = 0
	bg = bb
	goto j
c:
	gK = 0
	a8 = t
	a9 = u
	ba = gK
	bb = gK
	goto k
I:
	t = 0
	u = gJ
	goto c
g:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6751(m, aW, l4, l5, l6)
	a = m.M
	v = aF
	aK = aG
	w = aH
	x = aI
	aL = f
	y = aJ
	z = 0
	goto i
l:
	gI = 0
	aF = a5
	aG = a6
	aH = a7
	aI = gI
	aJ = gI
	goto g
d:
	a5 = r
	a6 = s
	a7 = 0
	goto l
bb:
	br = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ia
	as = Fn6741(m, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	dl = 2
	if as == 0 {
		c = b8
		d = dl
		e = f
		goto a
	}
	dm = 0
	dn = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[467])))
	ic = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[492])))
	id = m.Env.PyDict_SetItem(m, ib, ic, as)
	a = m.M
	if id < dm {
		c = dm
		d = dl
		e = f
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto J
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
J:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[493])))
	ac = Fn6742(m, ig, ab, ab, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	dq = 12
	if ac == ab {
		c = ab
		d = dq
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	dr = 0
	ds = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[467])))
	ii = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[493])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ac)
	a = m.M
	if ij < dr {
		c = dr
		d = dq
		e = f
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto K
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[494])))
	ae = Fn6742(m, il, ad, ad, ad, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	dv = 13
	if ae == ad {
		c = ad
		d = dv
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = 0
	dx = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[467])))
	in = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[494])))
	io = m.Env.PyDict_SetItem(m, im, in, ae)
	a = m.M
	if io < dw {
		c = dw
		d = dv
		e = f
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, aP, b+76, b+68, b+64)
	a = m.M
	B = 0
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[495])))
	af = Fn6742(m, iq, B, B, B, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	if af == B {
		goto M
	}
	dA = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[467])))
	is = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[496])))
	it = m.Env.PyDict_SetItem(m, ir, is, af)
	a = m.M
	if it < 0 {
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[496])))
	C = Fn6744(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	dD = 23
	if C == 0 {
		gJ = dD
		goto I
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[497])))
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[480])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iw)+76))
	if dH == 0 {
		goto bd
	}
	ix = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, C, dG, dF)
	a = m.M
	dI = ix
be:
	b9 = 0
	if dI < b9 {
		t = b9
		u = dD
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto O
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[496])))
	D = Fn6744(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	dL = 24
	if D == 0 {
		t = b9
		u = dL
		goto c
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[498])))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[499])))
	iB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if dP == 0 {
		goto bf
	}
	iC = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, D, dO, dN)
	a = m.M
	dQ = iC
bg:
	aQ = 0
	if dQ < aQ {
		bc = aQ
		bd = dL
		be = aQ
		bf = aQ
		bg = aQ
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, at, b+60, b+56, b+52)
	a = m.M
	ca = 0
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[500])))
	E = Fn6744(m, iF)
	a = m.M
	if E == ca {
		aU = ca
		aV = ca
		goto n
	}
	iG = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[501])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dU == 0 {
		goto bh
	}
	iI = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, E, dT)
	a = m.M
	F = iI
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	if F != 0 {
		goto bj
	}
	aU = 0
	aV = E
n:
	Fn6735(m, aV)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cd
	Fn6735(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	jl = m.G16
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = Fn6746(m, at, jm)
	a = m.M
	if jn == cd {
		goto bk
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)+88))
	es = 0
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = es
	if bu == es {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6751(m, at, jo, jp, jq)
	a = m.M
bl:
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[496])))
	aw = Fn6744(m, js)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	bv = 31
	bw = 0
	if aw == bw {
		t = bw
		u = bv
		goto c
	}
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[494])))
	K = Fn6744(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		t = bw
		u = bv
		goto c
	}
	jv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[502])))
	jw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if ew == 0 {
		goto bm
	}
	jx = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, K, ev)
	a = m.M
	ag = jx
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	if ag == 0 {
		t = bw
		u = bv
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto Q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[497])))
	jB = m.Env.PyObject_SetItem(m, ag, jA, aw)
	a = m.M
	if jB < ax {
		bc = ax
		bd = bv
		be = ax
		bf = ax
		bg = ax
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	jC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6735(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	jD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6735(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	jE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6735(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
bo:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, aW, b+64, b+68, b+76)
	a = m.M
	L = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[503])))
	ah = Fn6742(m, jG, L, L, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == L {
		goto T
	}
	eD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[467])))
	jI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[504])))
	jJ = m.Env.PyDict_SetItem(m, jH, jI, ah)
	a = m.M
	if jJ < 0 {
		goto T
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto U
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eF
	if eF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[504])))
	N = Fn6744(m, jL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	eG = 40
	if N != 0 {
		goto bp
	}
	eH = 0
	a5 = eH
	a6 = eG
	a7 = eH
	goto l
a:
	gE = c
	gF = d
	gG = 0
	gH = e
	goto bc
bq:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6751(m, ay, l1, l2, l3)
	a = m.M
	gD = 0
	a5 = gD
	a6 = 43
	a7 = gD
	goto l
V:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[504])))
	W = Fn6744(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	ci = 51
	cj = 0
	if W == cj {
		c = cj
		d = ci
		e = f
		goto a
	}
	k8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[505])))
	k9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fX == 0 {
		goto br
	}
	la = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, W, fW)
	a = m.M
	al = la
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	if al == 0 {
		c = cj
		d = ci
		e = f
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fY {
		goto W
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fZ
	if fZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	f0 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[467])))
	ld = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[505])))
	le = m.Env.PyDict_SetItem(m, lc, ld, al)
	a = m.M
	if le < a1 {
		c = a1
		d = ci
		e = f
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[504])))
	X = Fn6744(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	ck = 52
	if X == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	lh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[506])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if f4 == 0 {
		goto bt
	}
	lj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, X, f3)
	a = m.M
	am = lj
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	if am == 0 {
		c = a1
		d = ck
		e = f
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	f7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[467])))
	lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[506])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, am)
	a = m.M
	if ln < an {
		v = an
		aK = ck
		w = an
		x = an
		aL = f
		y = an
		z = an
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto Z
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	h = 1
	lp = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[496])))
	lq = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[507])))
	ao = Fn6742(m, lp, b+80, h, lq, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	cm = 60
	if ao == bG {
		c = bG
		d = cm
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	lr = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[488])))
	aC = Fn6749(m, ao, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if aC == 0 {
		c = bG
		d = cm
		e = h
		goto a
	}
	gb = 0
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[467])))
	lu = m.Env.PyDict_SetItem(m, lt, ga, aC)
	a = m.M
	if lu < gb {
		c = gb
		d = cm
		e = h
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gc {
		goto aa
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd
	if gd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[490])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[498])))
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[467])))
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[508])))
	ap = Fn6752(m, a2+735648, lv, lw, lx, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	gh = 63
	if ap == 0 {
		c = ge
		d = gh
		e = h
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	cn = 0
	gi = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[467])))
	lB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[490])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if lC < cn {
		c = cn
		d = gh
		e = h
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[489])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[498])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[467])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[509])))
	Y = Fn6752(m, a3+735664, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	gl = 71
	if Y == 0 {
		c = cn
		d = gl
		e = h
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	lI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = co
	gm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gm + 1
bv:
	cp = 0
	gn = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[467])))
	lK = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[489])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, Y)
	a = m.M
	if lL < cp {
		c = cp
		d = gl
		e = h
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gp {
		goto ad
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gq
	if gq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ad:
	aD = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	gr = 91
	if aD == 0 {
		c = cp
		d = gr
		e = h
		goto a
	}
	cq = 0
	gs = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[467])))
	lN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[511])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, aD)
	a = m.M
	if lO < cq {
		c = cq
		d = gr
		e = h
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ae:
	a4 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[491])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[498])))
	lR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[467])))
	lS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[512])))
	aq = Fn6752(m, a4+735680, lP, lQ, lR, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	gv = 94
	if aq == 0 {
		c = cq
		d = gv
		e = h
		goto a
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cr = 0
	gw = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[467])))
	lV = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[491])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aq)
	a = m.M
	if lW < cr {
		c = cr
		d = gv
		e = h
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gx {
		goto af
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gy
	if gy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	aE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		Z = cr
		goto f
	}
	gz = 0
	gA = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[467])))
	lY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[513])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aE)
	a = m.M
	if lZ < gz {
		Z = gz
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
ag:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[504])))
	aA = Fn6744(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	bD = 48
	bE = 0
	if aA == bE {
		r = bE
		s = bD
		goto d
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[494])))
	V = Fn6744(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	if V == 0 {
		r = bE
		s = bD
		goto d
	}
	kW = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[502])))
	kX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fP == 0 {
		goto bw
	}
	kY = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, V, fO)
	a = m.M
	ak = kY
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	if ak == 0 {
		r = bE
		s = bD
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[514])))
	k2 = m.Env.PyObject_SetItem(m, ak, k1, aA)
	a = m.M
	if k2 < aB {
		aF = aB
		aG = bD
		aH = aB
		aI = aB
		aJ = aB
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto ai
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aj:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6735(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6735(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6735(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	goto V
m:
	Fn6735(m, a0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	Fn6735(m, q)
	a = m.M
	Fn6735(m, q)
	a = m.M
	Fn6735(m, q)
	a = m.M
	Fn6735(m, q)
	a = m.M
	Fn6735(m, q)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6735(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6735(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	kM = m.G16
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = Fn6746(m, ay, kN)
	a = m.M
	if kO == q {
		goto bq
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = fL
	if bC == fL {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		goto y
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fN
	if fN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6751(m, ay, kP, kQ, kR)
	a = m.M
	goto ag
ak:
	aF = fH
	aG = fI
	aH = fJ
	aI = 0
	aJ = fK
	goto g
al:
	fH = fE
	fI = fF
	fJ = 0
	fK = fG
	goto ak
bk:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6751(m, at, kH, kI, kJ)
	a = m.M
	t = 0
	u = 26
	goto c
M:
	Fn6735(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn6746(m, aP, iW)
	a = m.M
	if iX != 0 {
		goto by
	}
	t = B
	u = 16
	goto c
bd:
	iy = m.Env.PyObject_SetAttr(m, C, dG, dF)
	a = m.M
	dI = iy
	goto be
bf:
	iD = m.Env.PyObject_SetAttr(m, D, dO, dN)
	a = m.M
	dQ = iD
	goto bg
bh:
	iJ = m.Env.PyObject_GetAttr(m, E, dT)
	a = m.M
	F = iJ
	goto bi
bj:
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[515])))
	G = Fn6745(m, F, iL)
	a = m.M
	if G == 0 {
		aU = F
		aV = 0
		goto n
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[496])))
	o = Fn6744(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		aU = 0
		aV = G
		goto n
	}
	iO = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[500])))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if d0 == 0 {
		goto bz
	}
	iQ = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, o, dZ, G)
	a = m.M
	d1 = iQ
bA:
	if d1 < 0 {
		aU = o
		aV = G
		goto n
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto ao
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto ap
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d5
	if d5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6735(m, iS)
	a = m.M
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	iT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6735(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cb
	iU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6735(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	goto bl
bz:
	iR = m.Env.PyObject_SetAttr(m, o, dZ, G)
	a = m.M
	d1 = iR
	goto bA
by:
	aR = m.G1
	Fn6747(m, aR+67036, 16, aR+4249)
	a = m.M
	Fn6748(m, aP, b+48, b+44, b+72)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[516])))
	d6 = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[517])))
	H = Fn6742(m, iZ, b+80, d6, i0, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	cc = 18
	if H == 0 {
		t = B
		u = cc
		goto c
	}
	i1 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[496])))
	au = Fn6749(m, H, d7)
	a = m.M
	if au == 0 {
		d8 = 0
		bc = B
		bd = cc
		be = d8
		bf = H
		bg = d8
		goto j
	}
	d9 = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[467])))
	i4 = m.Env.PyDict_SetItem(m, i3, d7, au)
	a = m.M
	if !(d9 <= i4) {
		bc = d9
		bd = cc
		be = 0
		bf = H
		bg = au
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	ec = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	aS = 19
	bs = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[496])))
	I = Fn6744(m, i6)
	a = m.M
	if I == 0 {
		ee = 0
		a8 = ee
		a9 = aS
		ba = ee
		bb = bs
		goto k
	}
	i7 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[518])))
	i8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eg == 0 {
		goto bB
	}
	i9 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, I, ef)
	a = m.M
	J = i9
bC:
	if J != 0 {
		goto bD
	}
	a8 = 0
	a9 = aS
	ba = I
	bb = bs
	goto k
bB:
	ja = m.Env.PyObject_GetAttr(m, I, ef)
	a = m.M
	J = ja
	goto bC
bD:
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[494])))
	av = Fn6744(m, jc)
	a = m.M
	if av == 0 {
		a8 = J
		a9 = aS
		ba = 0
		bb = bs
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[493])))
	aT = Fn6744(m, je)
	a = m.M
	if aT == 0 {
		a8 = J
		a9 = aS
		ba = av
		bb = bs
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bt = Fn6750(m, J, b+84, -2147483646)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if bt == 0 {
		gJ = aS
		goto I
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aw:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6735(m, jf)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	jg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6735(m, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = er
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6735(m, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6751(m, aP, ji, jj, jk)
	a = m.M
	goto bo
bm:
	jy = m.Env.PyObject_GetAttr(m, K, ev)
	a = m.M
	ag = jy
	goto bn
T:
	l = 0
	Fn6735(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	Fn6735(m, l)
	a = m.M
	Fn6735(m, l)
	a = m.M
	Fn6735(m, l)
	a = m.M
	Fn6735(m, l)
	a = m.M
	Fn6735(m, l)
	a = m.M
	Fn6735(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	Fn6735(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	kb = m.G3
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = Fn6746(m, aW, kc)
	a = m.M
	if kd != 0 {
		goto bE
	}
	a5 = L
	a6 = 34
	a7 = 0
	goto l
bp:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[514])))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[480])))
	jM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if eL == 0 {
		goto bF
	}
	jN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, N, eK, eJ)
	a = m.M
	eM = jN
bG:
	ce = 0
	if eM < ce {
		r = ce
		s = eG
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[504])))
	O = Fn6744(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	eP = 41
	if O == 0 {
		r = ce
		s = eP
		goto d
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[498])))
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[499])))
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if eT == 0 {
		goto bH
	}
	jS = m.T0[eT].(func(*base.Module, int32, int32, int32) int32)(m, O, eS, eR)
	a = m.M
	eU = jS
bI:
	aX = 0
	if eU < aX {
		aF = aX
		aG = eP
		aH = aX
		aI = aX
		aJ = aX
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, ay, b+52, b+56, b+60)
	a = m.M
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[500])))
	P = Fn6744(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	eX = 0
	if P == eX {
		a0 = eX
		goto m
	}
	jW = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[501])))
	jX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eZ == 0 {
		goto bJ
	}
	jY = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, P, eY)
	a = m.M
	Q = jY
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	e0 = 0
	if Q == e0 {
		a0 = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[519])))
	ai = Fn6745(m, Q, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		goto bL
	}
	a0 = Q
	goto m
bF:
	jO = m.Env.PyObject_SetAttr(m, N, eK, eJ)
	a = m.M
	eM = jO
	goto bG
bH:
	jT = m.Env.PyObject_SetAttr(m, O, eS, eR)
	a = m.M
	eU = jT
	goto bI
bJ:
	jZ = m.Env.PyObject_GetAttr(m, P, eY)
	a = m.M
	Q = jZ
	goto bK
bL:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[504])))
	p = Fn6744(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	e5 = 0
	if p == e5 {
		a0 = e5
		goto m
	}
	j4 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[500])))
	j5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if e7 == 0 {
		goto bM
	}
	j6 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, p, e6, ai)
	a = m.M
	e8 = j6
bN:
	if 0 <= e8 {
		goto bO
	}
	a0 = p
	goto m
bM:
	j7 = m.Env.PyObject_SetAttr(m, p, e6, ai)
	a = m.M
	e8 = j7
	goto bN
bO:
	e9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fb {
		goto aC
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fc
	if fc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aC:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6735(m, j8)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6735(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	ka = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6735(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	goto ag
bE:
	aY = m.G1
	Fn6747(m, aY+67036, 34, aY+4249)
	a = m.M
	Fn6748(m, aW, b+44, b+48, b+72)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[516])))
	fd = 1
	kg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[517])))
	R = Fn6742(m, kf, b+80, fd, kg, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	cg = 36
	if R == 0 {
		r = L
		s = cg
		goto d
	}
	kh = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[504])))
	az = Fn6749(m, R, fe)
	a = m.M
	if az == 0 {
		fE = L
		fF = cg
		fG = R
		goto al
	}
	ff = 0
	ki = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[467])))
	kk = m.Env.PyDict_SetItem(m, kj, fe, az)
	a = m.M
	if !(ff <= kk) {
		fH = az
		fI = cg
		fJ = ff
		fK = R
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fg {
		goto aD
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fh
	if fh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aD:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	by = 37
	bz = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[504])))
	S = Fn6744(m, km)
	a = m.M
	if S == bz {
		r = bz
		s = by
		goto d
	}
	kn = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[520])))
	ko = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if fl == 0 {
		goto bP
	}
	kp = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, S, fk)
	a = m.M
	aj = kp
bQ:
	if aj == 0 {
		a5 = bz
		a6 = by
		a7 = S
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		goto aF
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[496])))
	aZ = Fn6744(m, ks)
	a = m.M
	if aZ != 0 {
		goto bR
	}
	fo = 0
	aF = bz
	aG = by
	aH = fo
	aI = aj
	aJ = fo
	goto g
bP:
	kq = m.Env.PyObject_GetAttr(m, S, fk)
	a = m.M
	aj = kq
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	bA = Fn6750(m, aj, b+84, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	fr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	bB = 0
	if bA == bB {
		r = bB
		s = by
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	ch = 38
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[504])))
	T = Fn6744(m, ku)
	a = m.M
	if T == 0 {
		r = bB
		s = ch
		goto d
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[496])))
	U = Fn6744(m, kw)
	a = m.M
	if U == 0 {
		fE = bB
		fF = ch
		fG = T
		goto al
	}
	kx = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[504])))
	ky = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ky)+76))
	if fw == 0 {
		goto bS
	}
	kz = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, U, fv, T)
	a = m.M
	fx = kz
bT:
	fy = 0
	if fy <= fx {
		goto bU
	}
	aF = fy
	aG = ch
	aH = 0
	aI = U
	aJ = T
	goto g
bS:
	kA = m.Env.PyObject_SetAttr(m, U, fv, T)
	a = m.M
	fx = kA
	goto bT
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6735(m, kB)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fD
	kC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6735(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	kD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn6735(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6751(m, aW, kE, kF, kG)
	a = m.M
	goto V
bw:
	kZ = m.Env.PyObject_GetAttr(m, V, fO)
	a = m.M
	ak = kZ
	goto bx
br:
	lb = m.Env.PyObject_GetAttr(m, W, fW)
	a = m.M
	al = lb
	goto bs
bt:
	lk = m.Env.PyObject_GetAttr(m, X, f3)
	a = m.M
	am = lk
	goto bu
aP:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto e
	}
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+67031)
	a = m.M
	goto e
aR:
	hi = 0
	goto aS
}
func Fn10049(m *base.Module, l0 int32) int32 {
	a := m.M
	var gP, b, gQ, cE, gR, gS, gT, cF, cG, bx, bV, cH, cI, cJ, cK, cL int32
	var cM, bW, gU, gV, gW, gX, bX, cN, bY, cO, gY, cP, bZ, gZ, cQ, g0 int32
	var cR, cS, cT, cU, cV, cW, cX, b0, au, by, cY, cZ, b1, g1, g2, a2 int32
	var bz, aO, g3, g4, c0, c1, g5, c2, c3, b2, bl, g6, g7, b3, bA, b4 int32
	var b5, bB, bC, b6, bD, b7, b8, g8, g9, c4, c5, bE, ha, bF, c6, c7 int32
	var hb, c8, c9, da, b9, hc, hd, he, db, hf, hg, ca, hh, hi, hj, hk int32
	var cb, hl, hm, dc, hn, ho, bm, hp, a3, hq, a4, bG, hr, cc, dd, a5 int32
	var hs, ht, hu, de, df, dg, dh, di, ar, hv, hw, hx, hy, hz, hA, a6 int32
	var av, hB, hC, hD, hE, hF, cd, dj, a7, hG, hH, hI, dk, dl, dm, dn int32
	var do, dp, hJ, hK, aP, dq, hL, hM, a8, dr, ds, hN, hO, hP, dt, du int32
	var dv, dw, dx, hQ, hR, aQ, dy, hS, hT, a9, dz, dA, hU, hV, hW, dB int32
	var dC, dD, dE, dF, hX, hY, aR, dG, hZ, dH, ba, dI, h0, h1, h2, dJ int32
	var dK, dL, dM, h3, h4, d, L, h5, h6, e, h7, h8, f, h9, ia, E int32
	var T, ib, ic, G, V, id, ie, K, X, ig, ih, N, aa, ii, ij, P int32
	var ac, ik, il, R, ae, im, in, U, ag, io, ip, W, aj, iq, ir, Y int32
	var al, is, it, ab, ao, iu, iv, ad, as, iw, ix, af, aw, iy, iz, ah int32
	var az, iA, iB, ak, aB, iC, iD, am, aF, iE, iF, ap, aS, iG, iH, at int32
	var bb, iI, iJ, ax, bn, iK, iL, aA, bH, iM, iN, aC, ce, iO, iP, aG int32
	var dN, iQ, iR, aT, iS, iT, bc, aq, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, bo, cf, aU, eE int32
	var eF, iU, iV, iW, eG, eH, eI, iX, iY, aH, iZ, i0, aI, i1, eJ, i2 int32
	var eK, i3, i4, eL, eM, eN, eO, eP, eQ, eR, eS, ai, i5, i6, i7, i8 int32
	var i9, bd, eT, eU, ja, jb, jc, eV, eW, be, eX, eY, jd, je, jf, eZ int32
	var e0, bf, bg, bh, bi, S, cg, ch, e1, e2, e3, Q, g, H, h, I int32
	var i, F, J, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, ci, bI, bJ, bK, bL, fQ, fR, bp, bq int32
	var br, aJ, aK, aL, fS, fT, aV, aW, fU, fV, fW, jg, jh, ji, cj, ck int32
	var fX, fY, c, O, jj, jk, jl, jm, jn, bs, bt, jo, bM, fZ, jp, bN int32
	var cl, bu, cm, cn, co, jq, jr, js, jt, ju, f0, f1, cp, f2, jv, bO int32
	var f3, aD, cq, aX, f4, ay, f5, f6, cr, f7, f8, f9, ga, gb, gc, jw int32
	var jx, gd, ge, gf, bj, bk, Z, bP, gg, gh, gi, gj, gk, gl, jy, aY int32
	var bQ, gm, gn, jz, aM, gp, jA, bR, cs, bv, ct, cu, cv, jB, gq, gr int32
	var bw, cw, jC, cx, gs, gt, gu, aZ, jD, jE, gv, cy, cz, jF, aN, bS int32
	var cA, bT, gw, gx, cB, a0, gy, gz, gA, gB, gC, jG, jH, gD, jI, gE int32
	var gF, an, jJ, jK, gG, a1, jL, gH, gI, gJ, gK, gL, jM, bU, jN, gM int32
	var gN, aE, jO, jP, gO, cC, cD int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn int64
	_, _, _ = gY, jx, jL
	gP = m.G0
	b = gP - 240
	m.G0 = b
	gQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[521])))
	if cE == 0 {
		goto aU
	}
	if cE != l0 {
		goto aV
	}
	cC = 0
	cD = b
Q:
	m.G0 = cD + 240
	return cC
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cF + 1
aW:
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[521]))) = l0
	bx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[522]))) = bx
	bV = 0
	if bx != 0 {
		goto aX
	}
	c = 1
	O = bV
b:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[521])))
	if jk == 0 {
		goto aY
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[522])))
	if O^1|base.B2i32(jm == 0) != 0 {
		goto d
	}
	jn = m.G1
	bs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[523])))
	if bt == 0 {
		goto h
	}
	jo = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[524])))
	if bM < 1 {
		goto R
	}
	fZ = bM + -1
	jp = *(*int32)(unsafe.Add(a, uint32(bt+fZ<<3)+4))
	if jp < c {
		goto h
	}
	if bM == 1 {
		goto R
	}
	bN = 0
	cl = fZ
aZ:
	bu = int32(uint32(cl-bN)>>1) + bN
	cm = *(*int32)(unsafe.Add(a, uint32(bt+bu<<3)+4))
	if c < cm {
		cn = bN
		co = bu
		goto a0
	}
	if c <= cm {
		cp = bu
		goto a1
	}
	cn = bu + 1
	co = cl
a0:
	if cn < co {
		bN = cn
		cl = co
		goto aZ
	}
	f0 = bu
	f1 = cm
a2:
	cp = f0 + base.B2i32(f1 < c)
a1:
	if bM <= cp {
		goto h
	}
	f2 = bt + cp<<3
	jv = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	if jv != c {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < f3 {
		an = bO
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = f3 + 1
	an = bO
c:
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[522])))
	gG = 0
	a1 = m.Env.PyFrame_New(m, bs, an, jK, gG)
	a = m.M
	if a1 == gG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = c
	jL = m.Env.PyTraceBack_Here(m, a1)
	a = m.M
a3:
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto S
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if a1 == 0 {
		goto d
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gJ {
		goto d
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gK
	if gK != 0 {
		goto d
	}
	gL = a1
a4:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
d:
	jM = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[521])))
	if bU == 0 {
		aE = b
		goto e
	}
	jN = m.G1
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[521]))) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gM {
		aE = b
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gN
	if gN != 0 {
		aE = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	aE = b
e:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[521])))
	if jP != 0 {
		goto a5
	}
	gO = -1
a6:
	cC = gO
	cD = aE
	goto Q
aV:
	gR = m.G1
	gS = m.G6
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+90962)
	a = m.M
	cC = -1
	cD = b
	goto Q
aX:
	cH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cH + 1
a7:
	cI = m.G1
	cJ = m.Env.PyImport_AddModuleRef(m, cI+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[525]))) = cJ
	if cJ == 0 {
		c = 1
		O = bV
		goto b
	}
	cK = m.G1
	cL = m.Env.PyImport_AddModuleRef(m, cK+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[526]))) = cL
	if cL == 0 {
		c = 1
		O = bV
		goto b
	}
	cM = 0
	bW = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[521])))
	gV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[525])))
	gW = m.Env.PyObject_SetAttrString(m, gU, bW+76223, gV)
	a = m.M
	if !(cM <= gW) {
		c = 1
		O = cM
		goto b
	}
	gX = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(gX)))
	if bX&-65536 == 51314688 {
		goto a8
	}
	cN = 16
	*(*int32)(unsafe.Add(a, uint32(b+cN))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bX)>>(uint(cN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY + 24233
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY + 49329
	cO = b + 32
	gY = m.Env.PyOS_snprintf(m, cO, int32(200), bY+66380, b)
	a = m.M
	cP = 1
	bZ = 0
	gZ = m.Env.PyErr_WarnEx(m, bZ, cO, cP)
	a = m.M
	if gZ < bZ {
		c = cP
		O = bZ
		goto b
	}
a8:
	cQ = 0
	g0 = m.G1
	cR = m.Env.PyTuple_New(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[527]))) = cR
	if cR == 0 {
		c = 1
		O = cQ
		goto b
	}
	cS = 0
	cT = m.G1
	cU = m.Env.PyBytes_FromStringAndSize(m, cT+95378, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[528]))) = cU
	if cU == 0 {
		c = 1
		O = cS
		goto b
	}
	cV = 0
	cW = m.G1
	cX = m.Env.PyUnicode_FromStringAndSize(m, cW+95378, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[529]))) = cX
	if cX == 0 {
		c = 1
		O = cV
		goto b
	}
	b0 = 0
	au = m.Env.PyBytes_FromStringAndSize(m, b0, int32(581))
	a = m.M
	if au == b0 {
		c = 1
		O = b0
		goto b
	}
	by = au + 16
	cY = 0
	cZ = cY
	b1 = cY
a9:
	g1 = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+551088+b1))))
	a2 = cZ
	bz = g2 | 65280
	aO = b1 + 1
ba:
	if bz&1 == 0 {
		goto bb
	}
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+551088+aO))))
	*(*uint8)(unsafe.Add(a, uint32(by+a2))) = uint8(g4)
	c0 = 1
	bB = a2 + c0
	bC = aO + c0
bc:
	if 581 <= uint32(bB) {
		goto bd
	}
	if bz&512 == 0 {
		cZ = bB
		b1 = bC
		goto a9
	}
	a2 = bB
	bz = int32(uint32(bz) >> 1)
	aO = bC
	goto ba
bd:
	if bC != 296 {
		goto be
	}
	b6 = 0
	bD = b6
	b7 = b6
	b8 = b6
bf:
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+550912+bD))))
	c4 = g9 & 63
	c5 = 0
	bE = m.Env.PyUnicode_DecodeUTF8(m, by+b7, c4, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	if bE == c5 {
		bF = bE
		goto T
	}
	if uint32(b8) < 2 {
		bF = bE
		goto T
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = ha
T:
	if bF != 0 {
		goto bg
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	c = 1
	O = 0
	goto b
bb:
	c1 = aO + 2
	g5 = m.G1
	c2 = g5 + 551088 + aO
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(c2))))
	b2 = c3 & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c2+1))))
	if c3 <= -1 {
		goto bh
	}
	b3 = c1
	bA = bl
	b4 = b2
U:
	b5 = bA + 3
	if b5 == 0 {
		goto bi
	}
	base.MemoryCopy(m, by+a2, by+(a2-(b4+bA))+-3, b5)
bi:
	bB = b5 + a2
	bC = b3
	goto bc
bh:
	if !(base.I32_extend8_s(bl) < 0) {
		b3 = c1
		bA = bl & 31
		b4 = bl<<2&384 + b2
		goto U
	}
	g6 = m.G1
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+551088+aO+2))))
	b3 = aO + 3
	bA = g7
	b4 = bl<<7&16256 + b2
	goto U
be:
	jg = m.G1
	jh = m.G6
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	m.Env.PyErr_SetString(m, ji, jg+64509)
	a = m.M
	cj = 1
	ck = 0
	fX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fX {
		c = cj
		O = ck
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fY
	if fY != 0 {
		c = cj
		O = ck
		goto b
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	c = cj
	O = ck
	goto b
bj:
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	b9 = 24
bk:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc+923124+b9)))
	he = m.Env.PyObject_Hash(m, hd)
	a = m.M
	if he == -1 {
		goto l
	}
	db = b9 + 4
	if db != 196 {
		b9 = db
		goto bk
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[530])))
	if hg == 0 {
		goto bl
	}
	ca = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[521])))
	hi = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[531])))
	hj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[532])))
	hk = m.Env.PyObject_SetAttr(m, hh, hi, hj)
	a = m.M
	if hk < 0 {
		goto i
	}
bl:
	cb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cb == 0 {
		goto i
	}
	hl = m.G1
	hm = m.Env.PyDict_GetItemString(m, cb, hl+24233)
	a = m.M
	if hm != 0 {
		goto bm
	}
	dc = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[521])))
	ho = m.Env.PyDict_SetItemString(m, cb, dc+24233, hn)
	a = m.M
	if ho < 0 {
		goto i
	}
bm:
	bm = m.G1
	jQ = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jS
	hp = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hp
	a3 = 1
	hq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[537])))
	a4 = Fn10050(m, hq, b+32, 7)
	a = m.M
	if a4 != 0 {
		goto bn
	}
	c = 31
	O = a3
	goto b
bg:
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(hb+923124+bD+24))) = bF
	c8 = b8 + 1
	if c8 != 43 {
		bD = bD + 4
		b7 = b7 + c4
		b8 = c8
		goto bf
	}
	goto bj
i:
	fW = 1
	c = fW
	O = fW
	goto b
bn:
	bG = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jV
	hr = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	cc = 0
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b+32+cc)))
	a5 = Fn10051(m, a4, dd)
	a = m.M
	if a5 == 0 {
		goto W
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[522])))
	hu = m.Env.PyDict_SetItem(m, ht, dd, a5)
	a = m.M
	if hu < 0 {
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
X:
	dg = cc + 4
	if dg != 28 {
		cc = dg
		goto bo
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Y:
	ar = m.G1
	jW = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jY
	hv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hw
	jZ = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j0
	hx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hz
	j1 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j1
	hA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[549])))
	a6 = Fn10050(m, hA, b+32, 17)
	a = m.M
	if a6 != 0 {
		goto bp
	}
	c = 40
	O = a3
	goto b
j:
	if aV == 0 {
		c = aW
		O = a3
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fU {
		c = aW
		O = a3
		goto b
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fV
	if fV != 0 {
		c = aW
		O = a3
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	c = aW
	O = a3
	goto b
f:
	fS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fS {
		aV = aJ
		aW = aK
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fT
	if fT != 0 {
		aV = aJ
		aW = aK
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aV = aJ
	aW = aK
	goto j
k:
	if br == 0 {
		aV = bp
		aW = bq
		goto j
	}
	aJ = bp
	aK = bq
	aL = br
	goto f
Z:
	fQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fQ {
		bp = bI
		bq = bJ
		br = bL
		goto k
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fR
	if fR != 0 {
		bp = bI
		bq = bJ
		br = bL
		goto k
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	bp = bI
	bq = bJ
	br = bL
	goto k
a:
	e4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if g == 0 {
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e6 {
		goto m
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	if e7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if C == 0 {
		goto q
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto q
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if z == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	fs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fs {
		goto x
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ft
	if ft != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fw {
		goto z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fx
	if fx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if s == 0 {
		goto A
	}
	fy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fy {
		goto A
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fz
	if fz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if r == 0 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	if q == 0 {
		goto C
	}
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	fE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fE {
		goto D
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fF
	if fF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto E
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto F
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fJ
	if fJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	if h == 0 {
		goto G
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto G
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fO {
		goto I
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fP
	if fP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ci = 0
	if I == ci {
		bp = ci
		bq = H
		br = J
		goto k
	}
	bI = ci
	bJ = H
	bK = I
	bL = J
	goto Z
ab:
	Q = 0
	g = Q
	H = e1
	h = Q
	I = Q
	i = Q
	F = e2
	J = e3
	j = Q
	k = Q
	l = Q
	n = Q
	o = Q
	p = Q
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = Q
	z = Q
	A = Q
	B = Q
	C = Q
	D = Q
	goto a
J:
	e1 = cg
	e2 = ch
	e3 = 0
	goto ab
g:
	S = 0
	g = bf
	H = bg
	h = S
	I = S
	i = S
	F = bh
	J = bi
	j = S
	k = S
	l = S
	n = S
	o = S
	p = S
	q = S
	r = S
	s = S
	t = S
	u = S
	v = S
	w = S
	x = S
	y = S
	z = S
	A = S
	B = S
	C = S
	D = S
	goto a
ac:
	bf = a7
	bg = 40
	bh = a6
	bi = 0
	goto g
W:
	bf = a5
	bg = 31
	bh = a4
	bi = 0
	goto g
bp:
	av = m.G1
	j2 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j4
	hB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hC
	j5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j6
	hD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hF
	j7 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = j7
	cd = 0
bq:
	dj = *(*int32)(unsafe.Add(a, uint32(b+32+cd)))
	a7 = Fn10051(m, a6, dj)
	a = m.M
	if a7 == 0 {
		goto ac
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[522])))
	hI = m.Env.PyDict_SetItem(m, hH, dj, a7)
	a = m.M
	if hI < 0 {
		goto ac
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dk {
		goto ad
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dl
	if dl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ad:
	dm = cd + 4
	if dm != 68 {
		cd = dm
		goto bq
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dn {
		goto ae
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = do
	if do != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	dp = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[549])))
	aP = Fn10050(m, hK, b+32, 1)
	a = m.M
	if aP == 0 {
		c = 59
		O = 1
		goto b
	}
	dq = 59
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[550])))
	a8 = Fn10051(m, aP, hM)
	a = m.M
	if a8 == 0 {
		cg = dq
		ch = aP
		goto J
	}
	dr = 0
	ds = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[522])))
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[551])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, a8)
	a = m.M
	if hP < dr {
		bf = a8
		bg = dq
		bh = aP
		bi = dr
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	dv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	dx = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[549])))
	aQ = Fn10050(m, hR, b+32, 1)
	a = m.M
	if aQ == 0 {
		c = 60
		O = 1
		goto b
	}
	dy = 60
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[552])))
	a9 = Fn10051(m, aQ, hT)
	a = m.M
	if a9 == 0 {
		cg = dy
		ch = aQ
		goto J
	}
	dz = 0
	dA = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[522])))
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[553])))
	hW = m.Env.PyDict_SetItem(m, hU, hV, a9)
	a = m.M
	if hW < dz {
		bf = a9
		bg = dy
		bh = aQ
		bi = dz
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dB {
		goto ah
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dC
	if dC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	dD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dD {
		goto ai
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE
	if dE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ai:
	dF = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[555])))
	aR = Fn10050(m, hY, b+32, 1)
	a = m.M
	if aR == 0 {
		c = 61
		O = 1
		goto b
	}
	dG = 61
	hZ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[554])))
	ba = Fn10051(m, aR, dH)
	a = m.M
	if ba == 0 {
		cg = dG
		ch = aR
		goto J
	}
	dI = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[522])))
	h2 = m.Env.PyDict_SetItem(m, h1, dH, ba)
	a = m.M
	if h2 < dI {
		bf = ba
		bg = dG
		bh = aR
		bi = dI
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ak:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[556])))
	d = Fn10052(m, h4)
	a = m.M
	if d == 0 {
		c = 64
		O = 1
		goto b
	}
	L = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[548])))
	e = Fn10052(m, h6)
	a = m.M
	if e == 0 {
		e1 = 65
		e2 = d
		e3 = L
		goto ab
	}
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[538])))
	f = Fn10052(m, h8)
	a = m.M
	if f == 0 {
		bf = e
		bg = 66
		bh = d
		bi = L
		goto g
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[557])))
	E = Fn10052(m, ia)
	a = m.M
	if E == 0 {
		T = 0
		g = e
		H = 67
		h = T
		I = T
		i = T
		F = d
		J = L
		j = T
		k = f
		l = T
		n = T
		o = T
		p = T
		q = T
		r = T
		s = T
		t = T
		u = T
		v = T
		w = T
		x = T
		y = T
		z = T
		A = T
		B = T
		C = T
		D = T
		goto a
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[551])))
	G = Fn10052(m, ic)
	a = m.M
	if G == 0 {
		V = 0
		g = e
		H = 68
		h = V
		I = V
		i = V
		F = d
		J = L
		j = V
		k = f
		l = E
		n = V
		o = V
		p = V
		q = V
		r = V
		s = V
		t = V
		u = V
		v = V
		w = V
		x = V
		y = V
		z = V
		A = V
		B = V
		C = V
		D = V
		goto a
	}
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[553])))
	K = Fn10052(m, ie)
	a = m.M
	if K == 0 {
		X = 0
		g = e
		H = 69
		h = X
		I = X
		i = X
		F = d
		J = L
		j = X
		k = f
		l = E
		n = X
		o = X
		p = X
		q = X
		r = X
		s = X
		t = X
		u = X
		v = X
		w = X
		x = X
		y = X
		z = X
		A = X
		B = X
		C = X
		D = G
		goto a
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[558])))
	N = Fn10052(m, ih)
	a = m.M
	if N == 0 {
		aa = 0
		g = e
		H = 70
		h = aa
		I = aa
		i = aa
		F = d
		J = L
		j = aa
		k = f
		l = E
		n = aa
		o = aa
		p = aa
		q = aa
		r = aa
		s = aa
		t = aa
		u = aa
		v = aa
		w = aa
		x = aa
		y = aa
		z = aa
		A = aa
		B = aa
		C = K
		D = G
		goto a
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[535])))
	P = Fn10052(m, ij)
	a = m.M
	if P == 0 {
		ac = 0
		g = e
		H = 71
		h = ac
		I = ac
		i = ac
		F = d
		J = L
		j = ac
		k = f
		l = E
		n = ac
		o = ac
		p = ac
		q = ac
		r = ac
		s = ac
		t = ac
		u = ac
		v = ac
		w = ac
		x = ac
		y = ac
		z = ac
		A = ac
		B = N
		C = K
		D = G
		goto a
	}
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[540])))
	R = Fn10052(m, il)
	a = m.M
	if R == 0 {
		ae = 0
		g = e
		H = 72
		h = ae
		I = ae
		i = ae
		F = d
		J = L
		j = ae
		k = f
		l = E
		n = ae
		o = ae
		p = ae
		q = ae
		r = ae
		s = ae
		t = ae
		u = ae
		v = ae
		w = ae
		x = ae
		y = ae
		z = ae
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[533])))
	U = Fn10052(m, in)
	a = m.M
	if U == 0 {
		ag = 0
		g = e
		H = 73
		h = ag
		I = ag
		i = ag
		F = d
		J = L
		j = ag
		k = f
		l = E
		n = ag
		o = ag
		p = ag
		q = ag
		r = ag
		s = ag
		t = ag
		u = ag
		v = ag
		w = ag
		x = ag
		y = ag
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[559])))
	W = Fn10052(m, ip)
	a = m.M
	if W == 0 {
		aj = 0
		g = e
		H = 74
		h = aj
		I = aj
		i = aj
		F = d
		J = L
		j = aj
		k = f
		l = E
		n = aj
		o = aj
		p = aj
		q = aj
		r = aj
		s = aj
		t = aj
		u = aj
		v = aj
		w = aj
		x = aj
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[560])))
	Y = Fn10052(m, ir)
	a = m.M
	if Y == 0 {
		al = 0
		g = e
		H = 75
		h = al
		I = al
		i = al
		F = d
		J = L
		j = al
		k = f
		l = E
		n = al
		o = al
		p = al
		q = al
		r = al
		s = al
		t = al
		u = al
		v = al
		w = al
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[541])))
	ab = Fn10052(m, it)
	a = m.M
	if ab == 0 {
		ao = 0
		g = e
		H = 76
		h = ao
		I = ao
		i = ao
		F = d
		J = L
		j = ao
		k = f
		l = E
		n = ao
		o = ao
		p = ao
		q = ao
		r = ao
		s = ao
		t = ao
		u = ao
		v = ao
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[542])))
	ad = Fn10052(m, iv)
	a = m.M
	if ad == 0 {
		as = 0
		g = e
		H = 77
		h = as
		I = as
		i = as
		F = d
		J = L
		j = as
		k = f
		l = E
		n = as
		o = as
		p = as
		q = as
		r = as
		s = as
		t = as
		u = as
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[534])))
	af = Fn10052(m, ix)
	a = m.M
	if af == 0 {
		aw = 0
		g = e
		H = 78
		h = aw
		I = aw
		i = aw
		F = d
		J = L
		j = aw
		k = f
		l = E
		n = aw
		o = aw
		p = aw
		q = aw
		r = aw
		s = aw
		t = aw
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[561])))
	ah = Fn10052(m, iz)
	a = m.M
	if ah == 0 {
		az = 0
		g = e
		H = 79
		h = az
		I = az
		i = az
		F = d
		J = L
		j = az
		k = f
		l = E
		n = az
		o = az
		p = az
		q = az
		r = az
		s = az
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[543])))
	ak = Fn10052(m, iB)
	a = m.M
	if ak == 0 {
		aB = 0
		g = e
		H = 80
		h = aB
		I = aB
		i = aB
		F = d
		J = L
		j = aB
		k = f
		l = E
		n = aB
		o = aB
		p = aB
		q = aB
		r = aB
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[562])))
	am = Fn10052(m, iD)
	a = m.M
	if am == 0 {
		aF = 0
		g = e
		H = 81
		h = aF
		I = aF
		i = aF
		F = d
		J = L
		j = aF
		k = f
		l = E
		n = aF
		o = aF
		p = aF
		q = aF
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[544])))
	ap = Fn10052(m, iF)
	a = m.M
	if ap == 0 {
		aS = 0
		g = e
		H = 82
		h = aS
		I = aS
		i = aS
		F = d
		J = L
		j = aS
		k = f
		l = E
		n = aS
		o = aS
		p = aS
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[563])))
	at = Fn10052(m, iH)
	a = m.M
	if at == 0 {
		bb = 0
		g = e
		H = 83
		h = bb
		I = bb
		i = bb
		F = d
		J = L
		j = bb
		k = f
		l = E
		n = bb
		o = bb
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[545])))
	ax = Fn10052(m, iJ)
	a = m.M
	if ax == 0 {
		bn = 0
		g = e
		H = 84
		h = bn
		I = bn
		i = bn
		F = d
		J = L
		j = bn
		k = f
		l = E
		n = bn
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[546])))
	aA = Fn10052(m, iL)
	a = m.M
	if aA == 0 {
		bH = 0
		g = e
		H = 85
		h = bH
		I = bH
		i = bH
		F = d
		J = L
		j = bH
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[547])))
	aC = Fn10052(m, iN)
	a = m.M
	if aC == 0 {
		ce = 0
		g = e
		H = 86
		h = aA
		I = ce
		i = ce
		F = d
		J = L
		j = ce
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[554])))
	aG = Fn10052(m, iP)
	a = m.M
	if aG == 0 {
		dN = 0
		g = e
		H = 87
		h = aA
		I = dN
		i = aC
		F = d
		J = L
		j = dN
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[536])))
	aT = Fn10052(m, iR)
	a = m.M
	if aT == 0 {
		g = e
		H = 88
		h = aA
		I = 0
		i = aC
		F = d
		J = L
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[564])))
	bc = Fn10052(m, iT)
	a = m.M
	if bc == 0 {
		g = e
		H = 89
		h = aA
		I = aT
		i = aC
		F = d
		J = L
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	aq = m.Env.PyTuple_FromArray(m, b+32, int32(26))
	a = m.M
	if aq == 0 {
		g = e
		H = 63
		h = aA
		I = aT
		i = aC
		F = d
		J = bc
		j = aG
		k = f
		l = E
		n = ax
		o = at
		p = ap
		q = am
		r = ak
		s = ah
		t = af
		u = ad
		v = ab
		w = Y
		x = W
		y = U
		z = R
		A = P
		B = N
		C = K
		D = G
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	dW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto ar
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto as
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	ei = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		goto aC
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aC:
	eo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eq {
		goto aE
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aE:
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aF
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ey {
		goto aI
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez
	if ez != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto aJ
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	eC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eC {
		goto aK
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eD
	if eD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bo {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo + 1
	if bo == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	cf = 16
br:
	aU = *(*int32)(unsafe.Add(a, uint32(aq+cf)))
	eE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eE {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eE + 1
bs:
	eF = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[522])))
	iV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[565])))
	iW = m.Env.PyDict_SetItem(m, iU, iV, aU)
	a = m.M
	if 0 <= iW {
		goto bt
	}
	aJ = aU
	aK = 63
	aL = aq
	goto f
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aL:
	ai = m.G1
	j8 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j9
	i5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	ka = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = kd
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i8
	ke = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ki
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i9
	bd = Fn10053(m, b+32, 27)
	a = m.M
	if bd != 0 {
		goto bv
	}
	c = 93
	O = 1
	goto b
bt:
	eG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aM:
	eI = 91
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[531])))
	aH = Fn10052(m, iY)
	a = m.M
	if aH == 0 {
		aJ = 0
		aK = eI
		aL = aq
		goto f
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[565])))
	aI = Fn10052(m, i0)
	a = m.M
	if aI == 0 {
		aJ = aH
		aK = eI
		aL = aq
		goto f
	}
	i1 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[566])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(i2)+76))
	if eK == 0 {
		goto bw
	}
	i3 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, aI, eJ, aH)
	a = m.M
	eL = i3
bx:
	if 0 <= eL {
		goto by
	}
	bI = aH
	bJ = 91
	bK = aI
	bL = aq
	goto Z
bw:
	i4 = m.Env.PyObject_SetAttr(m, aI, eJ, aH)
	a = m.M
	eL = i4
	goto bx
by:
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	eO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aO:
	eQ = cf + 4
	if eQ != 120 {
		cf = eQ
		goto br
	}
	goto bu
bv:
	eT = 0
	eU = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[522])))
	jb = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[567])))
	jc = m.Env.PyDict_SetItem(m, ja, jb, bd)
	a = m.M
	if !(eT <= jc) {
		aJ = eT
		aK = 93
		aL = bd
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eV {
		goto aP
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eW
	if eW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aP:
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		goto i
	}
	eX = 0
	eY = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[522])))
	je = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[568])))
	jf = m.Env.PyDict_SetItem(m, jd, je, be)
	a = m.M
	if !(eX <= jf) {
		aJ = eX
		aK = 1
		aL = be
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		aE = b
		goto e
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e0
	if e0 != 0 {
		aE = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aE = b
	goto e
h:
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = cq
	if aD == cq {
		goto bz
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = f4 + 1
bA:
	ay = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if ay == 0 {
		goto aQ
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f5 + 1
aQ:
	f6 = m.G1
	cr = m.Env.PyCode_NewEmpty(m, f6+3745, f6+24228, c)
	a = m.M
	if cr != 0 {
		goto bB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aR:
	f9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	if ay == 0 {
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gb {
		goto d
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gc
	if gc == 0 {
		gL = ay
		goto a4
	}
	goto d
R:
	ju = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	f0 = 0
	f1 = ju
	goto a2
aY:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq != 0 {
		aE = b
		goto e
	}
	jr = m.G1
	js = m.G3
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	m.Env.PyErr_SetString(m, jt, jr+24228)
	a = m.M
	aE = b
	goto e
L:
	bP = *(*int32)(unsafe.Add(a, uint32(bs)+88))
	*(*int32)(unsafe.Add(a, uint32(bs)+88)) = aD
	if bP == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bk == 0 {
		goto N
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto N
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	if bj == 0 {
		goto O
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gk {
		goto O
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gl
	if gl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
O:
	jy = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[523])))
	if aY != 0 {
		goto bC
	}
	bQ = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bQ == 0 {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Z
	gm = m.G1
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[523]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(gm)+uint32(_consts[524]))) = 274877906945
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gn {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gn + 1
	an = Z
	goto c
bz:
	gd = 0
	ge = m.G1
	gf = m.Env.PyCode_NewEmpty(m, ge+3745, ge+24228, c)
	a = m.M
	if gf == gd {
		goto d
	}
	bj = gd
	bk = cq
	Z = gf
	goto L
bB:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if jw == ay {
		bj = ay
		bk = aX
		Z = cr
		goto L
	}
	jx = m.Env.PyException_SetTraceback(m, aD, ay)
	a = m.M
	bj = ay
	bk = aX
	Z = cr
	goto L
bC:
	jz = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[524])))
	if aM < 1 {
		goto aT
	}
	gp = aM + -1
	jA = *(*int32)(unsafe.Add(a, uint32(aY+gp<<3)+4))
	if jA < c {
		aZ = aM
		goto P
	}
	if aM == 1 {
		goto aT
	}
	bR = 0
	cs = gp
bD:
	bv = int32(uint32(cs-bR)>>1) + bR
	ct = *(*int32)(unsafe.Add(a, uint32(aY+bv<<3)+4))
	if c < ct {
		cu = bR
		cv = bv
		goto bE
	}
	if c <= ct {
		bw = bv
		goto bF
	}
	cu = bv + 1
	cv = cs
bE:
	if cu < cv {
		bR = cu
		cs = cv
		goto bD
	}
	gq = bv
	gr = ct
bG:
	bw = gq + base.B2i32(gr < c)
bF:
	if aM <= bw {
		aZ = bw
		goto P
	}
	cw = aY + bw<<3
	jC = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if jC != c {
		aZ = bw
		goto P
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = Z
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gs + 1
bH:
	gt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gt {
		an = Z
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = gu
	if gu != 0 {
		an = Z
		goto c
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	an = Z
	goto c
P:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[569])))
	if aM != jE {
		aN = aM
		bS = aY
		goto bI
	}
	gv = aM + 64
	cy = m.Env.PyMem_Realloc(m, aY, gv<<3)
	a = m.M
	if cy == 0 {
		an = Z
		goto c
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[569]))) = gv
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[523]))) = cy
	jF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[524])))
	aN = jF
	bS = cy
bI:
	if aN <= aZ {
		gD = aN
		goto bJ
	}
	cA = (aN - aZ) & 3
	if cA == 0 {
		cB = aN
		goto bK
	}
	bT = aN<<3 + bS + -8
	gw = cA
bL:
	kj = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(bT+8))) = kj
	gx = gw + -1
	if gx != 0 {
		bT = bT + -8
		gw = gx
		goto bL
	}
	cB = aN - cA
bK:
	if 4294967292 < uint32(aZ-aN) {
		goto bM
	}
	a0 = cB<<3 + bS + -32
	gy = cB
bN:
	gz = a0 + 24
	kk = *(*int64)(unsafe.Add(a, uint32(gz)))
	*(*int64)(unsafe.Add(a, uint32(a0+32))) = kk
	gA = a0 + 16
	kl = *(*int64)(unsafe.Add(a, uint32(gA)))
	gB = a0 + 8
	km = *(*int64)(unsafe.Add(a, uint32(gB)))
	*(*int64)(unsafe.Add(a, uint32(gA))) = km
	*(*int64)(unsafe.Add(a, uint32(gz))) = kl
	kn = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(gB))) = kn
	gC = gy + -4
	if aZ < gC {
		a0 = a0 + -32
		gy = gC
		goto bN
	}
bM:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[524])))
	gD = jH
bJ:
	jI = m.G1
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[524]))) = gD + 1
	gE = bS + aZ<<3
	*(*int32)(unsafe.Add(a, uint32(gE))) = Z
	*(*int32)(unsafe.Add(a, uint32(gE)+4)) = c
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		an = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gF + 1
	an = Z
	goto c
aT:
	jB = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gq = 0
	gr = jB
	goto bG
a5:
	gO = 0
	goto a6
}
