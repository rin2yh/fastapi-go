//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p50"
	"unsafe"
)

func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hX, b, aP, hY, bD, bE, cD, bF, cE, bG, cF, bH, cG, bI, cH, bJ int32
	var cI, hZ, h0, cJ, h1, aQ, cK, bK, cL, h2, aR, cM, bL, cN, h3, cO int32
	var h4, cP, bM, cQ, h5, cR, h6, cS, bN, cT, h7, cU, h8, cV, bO, h9 int32
	var aS, ia, ib, ic, aT, cW, cX, l, aU, cY, cZ, aV, c0, c1, c2, aW int32
	var c3, c4, c5, c6, aX, c7, c8, c9, da, db, aY, dc, bP, bQ, bR, bS int32
	var bT, bU, dd, id, aZ, de, bV, ie, a0, df, bW, ig, dg, ih, dh, bX int32
	var ii, di, ij, dj, bY, ik, dk, il, dl, d, q, s, T, U, a1, dm int32
	var dn, im, do, V, in, dp, dq, dr, io, ip, iq, a2, ds, dt, a3, du int32
	var dv, a4, dw, dx, a5, dy, dz, a6, dA, dB, dC, dD, ir, is, it, iu int32
	var iv, dE, bZ, dF, iw, ix, a7, iy, iz, ad, b0, dG, dH, iA, iB, ae int32
	var W, dI, iC, iD, X, dJ, dK, iE, b1, iF, af, dL, dM, iG, iH, iI int32
	var iJ, iK, dN, t, iL, iM, b2, b3, dO, dP, dQ, dR, ag, dS, Y, dT int32
	var dU, dV, dW, dX, dY, iN, dZ, d0, e, b4, F, iO, b5, K, iP, d1 int32
	var b6, d2, b7, d3, iQ, n, a8, o, d4, d5, a9, b8, iR, iS, iT, d6 int32
	var d7, iU, iV, G, iW, d8, ba, d9, ea, eb, ec, ah, ed, ee, ai, iX int32
	var L, H, iY, ef, iZ, i0, i1, i2, i3, b9, eg, ca, eh, i4, ei, cb int32
	var ej, i5, i6, cc, i7, bb, ek, bc, el, em, en, bd, eo, ep, eq, er int32
	var es, et, eu, be, ev, ew, ex, ey, aj, ak, bf, ez, eA, i8, eB, eC int32
	var i9, eD, ja, jb, al, am, jc, eE, jd, eF, eG, je, jf, jg, an, jh int32
	var eH, ao, ji, eI, jj, eJ, jk, eK, eL, eM, jl, eN, eO, jm, jn, jo int32
	var ap, jp, eP, aq, jq, eQ, jr, eR, js, eS, eT, eU, eV, jt, eW, eX int32
	var eY, bg, eZ, ju, e0, e1, ar, jv, jw, e2, e3, e4, e5, u, e6, as int32
	var bh, bi, bj, bk, jx, k, jy, e7, bl, e8, e9, fa, fb, fc, fd, jz int32
	var jA, fe, jB, jC, jD, at, ff, fg, fh, fi, fj, fk, jE, fl, fm, jF int32
	var jG, jH, v, fn, fo, cd, jI, jJ, jK, c, fp, fq, fr, fs, jL, ft int32
	var jM, jN, jO, jP, au, ce, fu, fv, jQ, fw, jR, jS, jT, jU, jV, fx int32
	var jW, fy, jX, av, fz, jY, fA, jZ, fB, j0, cf, j1, aw, fC, fD, j2 int32
	var j3, j4, j5, j6, fE, j7, fF, fG, j8, fH, fI, w, j9, ka, cg, ch int32
	var fJ, fK, fL, fM, fN, ax, Z, fO, fP, fQ, fR, fS, fT, kb, ci, fU int32
	var kc, fV, kd, ke, kf, kg, ay, cj, fW, fX, kh, fY, ki, kj, kk, kl int32
	var km, fZ, kn, f0, ko, az, kp, f1, kq, f2, kr, ks, kt, aA, ck, f3 int32
	var f4, ku, f5, kv, kw, kx, ky, kz, f6, kA, f7, kB, aB, f8, kC, f9 int32
	var ga, kD, gb, kE, kF, kG, aC, cl, gc, gd, kH, ge, kI, kJ, kK, kL int32
	var kM, gf, kN, gg, kO, aD, gh, kP, gi, kQ, kR, kS, gj, gk, kT, kU int32
	var kV, bm, gl, gm, gn, gp, kW, kX, gq, gr, kY, cm, kZ, aE, gs, gt int32
	var k0, k1, k2, k3, k4, gu, k5, k6, gv, gw, gx, cn, k7, gy, gz, gA int32
	var co, cp, gB, k8, r, aF, k9, la, cq, cr, gC, gD, gE, gF, gG, aG int32
	var cs, gH, gI, gJ, gK, gL, gM, lb, lc, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, bn, ln, lo, gN, gO, lp, gP, gQ, I, lq, lr, aH, bo int32
	var gR, gS, ls, lt, aI, gT, gU, lu, gV, aJ, lv, gW, gX, lw, gY, gZ int32
	var g0, g1, x, lx, ly, ct, cu, g2, g3, g4, g5, g6, aK, aa, g7, g8 int32
	var g9, ha, hb, hc, lz, J, hd, lA, cv, lB, aL, he, hf, lC, lD, lE int32
	var lF, lG, hg, y, lH, lI, cw, cx, hh, hi, hj, hk, ab, aM, hl, hm int32
	var bp, hn, ho, hp, hq, lJ, hr, hs, N, ht, cy, cz, cA, bq, br, bs int32
	var lK, hu, hv, hw, lL, hx, z, A, B, C, D, cB, f, g, h, i int32
	var j, lM, hy, hz, hA, E, O, P, Q, R, hB, hC, hD, hE, bt, bu int32
	var bv, bw, hF, hG, p, ac, S, hH, hI, bx, hJ, hK, by, hL, hM, bz int32
	var hN, hO, bA, hP, hQ, bB, hR, hS, bC, hT, hU, aN, aO int32
	var cC, lN, lO, lP, hV, hW int64
	var lQ float64
	_, _, _, _, _ = ic, in, iq, jv, jG
	hX = m.G0
	b = hX - 128
	m.G0 = b
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cC
	aP = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hY
	lN = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lP
	if l3 == 0 {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto r
	}
	if bD == 0 {
		goto ab
	}
	switch l2 {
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
	case 6:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 39448
	in = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ba
	}
	dp = V + 4536
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dp
	if l2 < 1 {
		goto bc
	}
	dq = 6
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	if l2 < 1 {
		goto be
	}
	dr = V + 21106
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dr
	io = m.G13
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, V+104387, b)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a2 == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto w
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	dC = m.G1
	Fn557(m, dC+39436, 201, dC+1090)
	a = m.M
	aN = b
	aO = 0
g:
	m.G0 = aN + 128
	return aO
h:
	hH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hH {
		goto ai
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hI
	if hI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if bx == 0 {
		goto x
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hJ {
		goto x
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hK
	if hK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
x:
	by = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if by == 0 {
		goto y
	}
	hL = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hL {
		goto y
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hM
	if hM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	bz = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if bz == 0 {
		goto z
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hN {
		goto z
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hO
	if hO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if bA == 0 {
		goto A
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hP {
		goto A
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hQ
	if hQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+80))
	if bB == 0 {
		goto B
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hR {
		goto B
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hS
	if hS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
B:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bC == 0 {
		aN = p
		aO = S
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hT {
		aN = p
		aO = S
		goto g
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hU
	if hU != 0 {
		aN = p
		aO = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aN = p
	aO = S
	goto g
aj:
	hF = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hF {
		p = bu
		ac = bv
		S = bw
		goto h
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hG
	if hG != 0 {
		p = bu
		ac = bv
		S = bw
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	p = bu
	ac = bv
	S = bw
	goto h
bg:
	iC = m.G12
	iD = m.G11
	if ae != 0 {
		goto bh
	}
	X = iC
bi:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ + 1
bj:
	if ae != 0 {
		e = q
		goto ak
	}
	dK = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[4])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[5])))
	iF = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, iE, b1, iF)
	a = m.M
	if af == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dL {
		t = af
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dL + 1
	t = af
al:
	iL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iM = m.G22
	if iL == iM {
		goto bl
	}
	ag = t
	dS = b + 100
	Y = 0
	dT = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	dU = Fn587(m, ag, dS, dT)
	a = m.M
	if Y == 0 {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dV {
		goto C
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dW
	if dW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	dX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
am:
	iN = m.G1
	if dU != 0 {
		goto bn
	}
	cB = iN + 1090
an:
	f = 0
	g = d
	h = q
	i = cB
	j = 224
a:
	lM = m.G1
	Fn557(m, lM+39436, j, i)
	a = m.M
	hy = f
	hz = g
	hA = h
bo:
	E = hy
	O = hz
	P = b
	Q = hA
	R = 0
d:
	hB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hB {
		goto ao
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hC
	if hC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	if E == 0 {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hD {
		goto D
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hE
	if hE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if O == 0 {
		p = P
		ac = Q
		S = R
		goto h
	}
	bt = O
	bu = P
	bv = Q
	bw = R
	goto aj
c:
	dI = m.G1
	Fn557(m, dI+39436, W, dI+1090)
	a = m.M
	bt = d
	bu = b
	bv = q
	bw = 0
	goto aj
ap:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[6])))
	ae = m.Env.PySequence_Contains(m, d, iB)
	a = m.M
	if 0 <= ae {
		goto bg
	}
	W = 220
	goto c
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ir = m.G24
	if dD != ir {
		goto bq
	}
	is = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if is&-6 != 10 {
		goto br
	}
	it = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = base.B2i32(it != 1)
aq:
	if bZ == 0 {
		goto ap
	}
br:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ix
	a7 = 219
	iy = m.G26
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	ad = Fn587(m, iz, b+100, -2147483647)
	a = m.M
	if ad == dF {
		W = a7
		goto c
	}
	b0 = 0
	Fn595(m, ad, b0, b0, b0)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		W = a7
		goto c
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dH
	if dH != 0 {
		W = a7
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	W = a7
	goto c
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dn + 1
bt:
	im = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[8])))
	if s != do {
		goto bp
	}
	goto ap
ab:
	l = 0
	switch l2 + -1 {
	case 0:
		bP = l
		bQ = l
		bR = l
		bS = l
		bT = l
		goto ar
	case 1:
		c8 = l
		c9 = l
		da = l
		db = l
		goto as
	case 2:
		c4 = l
		c5 = l
		c6 = l
		goto at
	case 3:
		c1 = l
		c2 = l
		goto au
	case 4:
		cZ = l
		goto av
	case 5:
		goto bu
	default:
		goto a9
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT == 0 {
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cW {
		goto f
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cX
	if cX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
ac:
	hZ = m.G1
	h0 = Fn638(m, l3, l1+l2<<2, b+96, b+64, l2, bD, hZ+39448)
	a = m.M
	if h0 < 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cJ != 0 {
		bK = cJ
		goto bv
	}
	h1 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[9])))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	bK = aQ
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cL != 0 {
		bL = cL
		goto bx
	}
	h2 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[8])))
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cM {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cM + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	bL = aR
bx:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cN != 0 {
		bM = cN
		goto bz
	}
	h3 = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < cO {
		goto bA
	}
	h4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h4))) = cO + 1
bA:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	bM = cP
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ != 0 {
		bN = cQ
		goto bB
	}
	h5 = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cR {
		goto bC
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = cR + 1
bC:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	bN = cS
bB:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cT != 0 {
		bO = cT
		goto bD
	}
	h7 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < cU {
		goto bE
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = cU + 1
bE:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cV
	bO = cV
bD:
	if l2 != 0 {
		d = bK
		q = bM
		s = bL
		T = bN
		U = bO
		goto i
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h9 != 0 {
		d = bK
		q = bM
		s = bL
		T = bN
		U = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 39448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 104795
	ia = m.G13
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aS+104387, b+32)
	a = m.M
	goto r
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	goto ac
ae:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cH {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cH + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	goto ad
af:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	goto ae
ag:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto af
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cE + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	goto ag
a8:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	goto ah
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dd {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dd + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	if bP != 0 {
		bV = bP
		goto bM
	}
	id = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[9])))
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = de + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	bV = aZ
bM:
	if bR != 0 {
		bW = bR
		goto bO
	}
	ie = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[8])))
	df = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = df + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	bW = a0
bO:
	if bQ != 0 {
		bX = bQ
		goto bQ
	}
	ig = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < dg {
		goto bR
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = dg + 1
bR:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dh
	bX = dh
bQ:
	if bS != 0 {
		bY = bS
		goto bS
	}
	ii = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < di {
		goto bT
	}
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = di + 1
bT:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dj
	bY = dj
bS:
	if bT != 0 {
		d = bV
		q = bX
		s = bW
		T = bY
		U = bT
		goto i
	}
	ik = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < dk {
		goto bU
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = dk + 1
bU:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	d = bV
	q = bX
	s = bW
	T = bY
	U = dl
	goto i
as:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dc {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dc + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	bP = aY
	bQ = db
	bR = c8
	bS = da
	bT = c9
	goto ar
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c7 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	c8 = aX
	c9 = c4
	da = c5
	db = c6
	goto as
au:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c3 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	c4 = c1
	c5 = c2
	c6 = aW
	goto at
av:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	c1 = cZ
	c2 = aV
	goto au
bu:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cY {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cY + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	cZ = aU
	goto av
ba:
	dp = V + 5039
	goto bb
bc:
	dq = 1
	goto bd
be:
	dr = V + 104795
	goto bf
bq:
	iu = m.G23
	if dD == iu {
		lQ = *(*float64)(unsafe.Add(a, uint32(s)+8))
		bZ = base.F64_ne(lQ, float64(-1))
		goto aq
	}
	iv = m.Env.PyObject_RichCompare(m, s, do, int32(3))
	a = m.M
	dE = Fn640(m, iv)
	a = m.M
	if 0 <= dE {
		bZ = dE
		goto aq
	}
	W = 218
	goto c
bh:
	X = iD
	goto bi
ak:
	b4 = b + 100
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(F)+92))
	b5 = iO
b0:
	K = *(*int32)(unsafe.Add(a, uint32(b5)))
	if K == 0 {
		goto b1
	}
	iP = m.G5
	if K != iP {
		goto b2
	}
b1:
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if d1 != 0 {
		b5 = d1
		goto b0
	}
	b6 = 0
	n = b6
	a8 = b6
	o = b6
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d4 = b + 96 | 4
	d5 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[10])))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[11])))
	if b8 != iR {
		goto b4
	}
	d6 = 24
b5:
	d7 = *(*int32)(unsafe.Add(a, uint32(a9+d6)))
	if d7 == 0 {
		goto aw
	}
	iU = m.T0[d7].(func(*base.Module, int32, int32, int32, int32) int32)(m, a9, d4, -2147483642, 0)
	a = m.M
	G = iU
b6:
	iW = m.G1
	if G == 0 {
		goto b7
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = a8
	if ba == 0 {
		goto E
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	ah = 0
	if n == ah {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		E = ah
		O = d
		P = b
		Q = e
		R = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = ah
	O = d
	P = b
	Q = e
	R = G
	goto d
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto ax
	}
	iG = m.G1
	iH = m.G17
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, dM, iI)
	a = m.M
	if iJ != 0 {
		goto b8
	}
	cB = iG + 1090
	goto an
ax:
	iK = m.G1
	dN = Fn569(m, b1)
	a = m.M
	if dN != 0 {
		t = dN
		goto al
	}
	cB = iK + 1090
	goto an
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dO + 1
b9:
	dP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dP + 1
ca:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto ay
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	ag = b2
	dS = b + 96
	Y = b3
	dT = 2
	goto bm
bn:
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
az:
	e = dU
	goto ak
b2:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d2 + 1
cb:
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = d3 + 1
cc:
	iQ = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	n = iQ
	a8 = K
	o = b7
	goto b3
aw:
	iV = m.Env.PyObject_VectorcallDict(m, a9, d4, int32(-2147483642), int32(0))
	a = m.M
	G = iV
	goto b6
b4:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if iS&8 == 0 {
		goto aw
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	d6 = iT
	goto b5
b7:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+88))
	iX = m.G13
	if ai == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	H = *(*int32)(unsafe.Add(a, uint32(iX)))
	if L != H {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	bc = ai
ce:
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		goto G
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	en = *(*int32)(unsafe.Add(a, uint32(F)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = a8
	if bd == 0 {
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
H:
	if o == 0 {
		goto I
	}
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto I
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = er
	if er != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	if ae != 0 {
		goto cf
	}
cg:
	eY = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[12])))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[13])))
	if eZ < 1 {
		goto aA
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if ju != 16 {
		goto aA
	}
	e0 = m.G1
	e1 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[13]))) = e1
	ar = *(*int32)(unsafe.Add(a, uint32(e0+787092+e1<<2)+788))
	hV = 0
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hV
	*(*int64)(unsafe.Add(a, uint32(ar))) = hV
	jv = m.Env.PyObject_Init(m, ar, bg)
	a = m.M
	m.Env.PyObject_GC_Track(m, ar)
	a = m.M
	u = ar
ch:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e6 + 1
ci:
	as = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	bi = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[15])))
	bj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	bk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[17])))
	jx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	k = m.Env.X_PyObject_GC_New(m, jx)
	a = m.M
	if k == 0 {
		at = u
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	jy = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jy + 221
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e7 + 1
cj:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bl
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(bl)
	hW = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = hW
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = hW
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bl
	if bi == bl {
		goto aB
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bi
	if bj == 0 {
		goto aC
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e9 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bj
	if bh == 0 {
		goto aD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fa {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fa + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = bh
	if bk == 0 {
		goto aE
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fb {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fb + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = bk
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(jA)
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fe
	if jz == fe {
		goto ck
	}
	jB = m.G1
	jC = m.G26
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.Env.PyErr_SetString(m, jD, jB+43162)
	a = m.M
cl:
	bq = k
	br = d
	bs = 236
cm:
	lK = m.G1
	hu = 0
	hv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if hv <= 1073741823 {
		goto cn
	}
	f = hu
	g = br
	h = e
	i = lK + 1090
	j = bs
	goto a
b:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = 0
	g = A
	h = B
	i = C
	j = D
	goto a
cf:
	i8 = m.G5
	if e == i8 {
		goto co
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	eD = 231
	ja = m.G26
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	al = Fn587(m, jb, b+100, -2147483647)
	a = m.M
	if al != 0 {
		goto cp
	}
	f = eB
	g = d
	h = e
	i = eC + 1090
	j = eD
	goto a
j:
	eu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	be = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = a8
	if be == 0 {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if G != 0 {
		goto cq
	}
	aj = 226
cr:
	if G != 0 {
		goto cs
	}
	ak = iW + 1090
ct:
	bf = 0
	if n == bf {
		f = bf
		g = d
		h = e
		i = ak
		j = aj
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		f = bf
		g = d
		h = e
		i = ak
		j = aj
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eA
	if eA == 0 {
		z = n
		A = d
		B = e
		C = ak
		D = aj
		goto b
	}
	f = bf
	g = d
	h = e
	i = ak
	j = aj
	goto a
cd:
	iY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if ef&67108864 == 0 {
		goto cu
	}
	iZ = Fn563(m, L, H)
	a = m.M
	cc = iZ
aG:
	if cc == 0 {
		goto j
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	bb = i7
aH:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ek
	if bb == ek {
		goto G
	}
	bc = bb
	goto ce
cu:
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < i1 {
		goto k
	}
	if -1 < ef {
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if i2&1073741824 == 0 {
		goto k
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if i3&64 == 0 {
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if b9 == 0 {
		goto cv
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if eg < 1 {
		goto j
	}
	ca = b9 + 16
	eh = eg
cw:
	i4 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if i4 == H {
		bb = ai
		goto aH
	}
	ei = eh + -1
	if ei == 0 {
		goto j
	}
	ca = ca + 4
	eh = ei
	goto cw
k:
	i6 = m.Env.PyErr_GivenExceptionMatches(m, L, H)
	a = m.M
	cc = i6
	goto aG
cv:
	cb = L
cx:
	if cb == 0 {
		goto cy
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if ej != H {
		cb = ej
		goto cx
	}
	bb = ai
	goto aH
cy:
	i5 = m.G19
	cc = base.B2i32(H == i5)
	goto aG
cq:
	aj = 0
	goto cr
cs:
	ak = 0
	goto ct
cz:
	eV = eE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eV
	jt = m.G1
	eW = jt + 1090
	eX = 231
	if eV != 0 {
		f = am
		g = d
		h = e
		i = eW
		j = eX
		goto a
	}
	z = al
	A = d
	B = e
	C = eW
	D = eX
	goto b
co:
	jd = m.G5
	if T == jd {
		goto cA
	}
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eF
	eG = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = je
	jf = m.G26
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	an = Fn587(m, jg, b+100, -2147483647)
	a = m.M
	jh = m.G5
	eH = 233
	if an != 0 {
		goto cB
	}
	f = eF
	g = d
	h = jh
	i = eG + 1090
	j = eH
	goto a
cp:
	am = 0
	Fn595(m, al, am, am, am)
	a = m.M
	jc = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(al)))
	if eE <= 1073741823 {
		goto cz
	}
	f = am
	g = d
	h = e
	i = jc + 1090
	j = eD
	goto a
cA:
	jl = m.G5
	if U == jl {
		goto cg
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eN
	eO = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm
	jn = m.G26
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	ap = Fn587(m, jo, b+100, -2147483647)
	a = m.M
	jp = m.G5
	eP = 235
	if ap != 0 {
		goto cC
	}
	f = eN
	g = d
	h = jp
	i = eO + 1090
	j = eP
	goto a
cB:
	ao = 0
	Fn595(m, an, ao, ao, ao)
	a = m.M
	ji = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(an)))
	jj = m.G5
	if !(eI <= 1073741823) {
		f = ao
		g = d
		h = jj
		i = ji + 1090
		j = eH
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eJ
	jk = m.G1
	eK = jk + 1090
	eL = m.G5
	eM = 233
	if eJ == 0 {
		z = an
		A = d
		B = eL
		C = eK
		D = eM
		goto b
	}
	f = ao
	g = d
	h = eL
	i = eK
	j = eM
	goto a
cC:
	aq = 0
	Fn595(m, ap, aq, aq, aq)
	a = m.M
	jq = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	jr = m.G5
	if !(eQ <= 1073741823) {
		f = aq
		g = d
		h = jr
		i = jq + 1090
		j = eP
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	js = m.G1
	eS = js + 1090
	eT = m.G5
	eU = 235
	if eR == 0 {
		z = ap
		A = d
		B = eT
		C = eS
		D = eU
		goto b
	}
	f = aq
	g = d
	h = eT
	i = eS
	j = eU
	goto a
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	cd = 0
	jI = m.Env.PyList_Sort(m, v)
	a = m.M
	if jI < cd {
		goto aJ
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[22])))
	c = m.Env.PyUnicode_Join(m, jK, v)
	a = m.M
	if c == 0 {
		goto aJ
	}
	fp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fp {
		goto aK
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fq
	if fq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fr {
		goto aL
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	if fs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	jL = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[9])))
	if c == ft {
		goto N
	}
	jM = m.G5
	if c == jM {
		goto O
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = m.G25
	if jN != jO {
		goto cE
	}
	jP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jP != 1 {
		goto O
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = au & 32
	fu = int32(uint32(au)>>2) & 7
	if fu == 1 {
		goto cF
	}
	if fu != 2 {
		goto cG
	}
	if ce == 0 {
		goto cH
	}
	if au&64 != 0 {
		goto cI
	}
	fv = 28
cJ:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+fv))))
	av = jQ
l:
	if av == 114 {
		goto N
	}
O:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
cK:
	kc = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[23])))
	if c == fV {
		goto e
	}
	kd = m.G5
	if c == kd {
		goto cL
	}
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kf = m.G25
	if ke != kf {
		goto cM
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kg != 1 {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = ay & 32
	fW = int32(uint32(ay)>>2) & 7
	if fW == 1 {
		goto cN
	}
	if fW != 2 {
		goto cO
	}
	if cj == 0 {
		goto cP
	}
	if ay&64 != 0 {
		goto cQ
	}
	fX = 28
cR:
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(c+fX))))
	az = kh
m:
	if az != 97 {
		goto P
	}
e:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	gr = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[4])))
	cm = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[24])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, kY, cm, kZ)
	a = m.M
	if aE == 0 {
		goto cS
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gs {
		x = aE
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gs + 1
	x = aE
aM:
	lx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ly = m.G22
	if lx == ly {
		goto cT
	}
	g6 = -2147483646
	aK = x
	aa = 0
	g7 = b4
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	g8 = Fn587(m, aK, g7, g6)
	a = m.M
	if aa == 0 {
		goto R
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto R
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	hb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hb {
		goto aN
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hc
	if hc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	lz = m.G1
	if g8 != 0 {
		J = g8
		goto S
	}
	cz = lz + 1090
aO:
	f = 0
	g = c
	h = e
	i = cz
	j = 240
	goto a
ck:
	jF = m.G5
	jG = Fn578(m, k, jF, b+96)
	a = m.M
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(jH)
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v != 0 {
		goto cD
	}
	goto cl
K:
	ff = 236
	fg = m.G1
	fh = fg + 1090
	Fn557(m, fg+27300, ff, fh)
	a = m.M
	fi = 0
	fj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fj {
		f = fi
		g = d
		h = e
		i = fh
		j = ff
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fk
	jE = m.G1
	fl = jE + 1090
	fm = 236
	if fk == 0 {
		z = at
		A = d
		B = e
		C = fl
		D = fm
		goto b
	}
	f = fi
	g = d
	h = e
	i = fl
	j = fm
	goto a
aA:
	jw = *(*int32)(unsafe.Add(a, uint32(bg)+152))
	e2 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, bg, 0)
	a = m.M
	if e2 != 0 {
		u = e2
		goto ch
	}
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		at = e3
		goto K
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	at = e5
	goto K
T:
	bq = c
	br = c
	bs = cA
	goto cm
U:
	cA = 239
	goto T
S:
	if ae == 0 {
		goto cV
	}
	N = J
V:
	ht = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ht + 1
cW:
	E = N
	O = c
	P = b
	Q = e
	R = N
	goto d
W:
	f = 0
	g = c
	h = e
	i = ci
	j = 238
	goto a
X:
	j9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ka = m.G22
	if j9 == ka {
		goto cX
	}
	fN = -2147483647
	ax = w
	Z = 0
	fO = b4
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	fP = Fn587(m, ax, fO, fN)
	a = m.M
	if Z == 0 {
		goto Y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fQ {
		goto Y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fR
	if fR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto aP
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aP:
	kb = m.G1
	if fP != 0 {
		J = fP
		goto S
	}
	ci = kb + 1090
	goto W
aJ:
	j7 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if fF <= 1073741823 {
		goto cZ
	}
	f = cd
	g = d
	h = e
	i = j7 + 1090
	j = 236
	goto a
N:
	fB = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[4])))
	cf = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[25])))
	j1 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, j0, cf, j1)
	a = m.M
	if aw == 0 {
		goto c0
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		w = aw
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fC + 1
	w = aw
	goto X
cE:
	fz = 0
	jY = m.Env.PyObject_RichCompare(m, c, ft, int32(2))
	a = m.M
	fA = Fn640(m, jY)
	a = m.M
	jZ = m.G1
	if fz <= fA {
		goto c1
	}
	f = fz
	g = c
	h = e
	i = jZ + 1090
	j = 237
	goto a
cG:
	if ce == 0 {
		goto c2
	}
	if au&64 != 0 {
		goto c3
	}
	fx = 28
c4:
	fy = c + fx
c5:
	jX = *(*int32)(unsafe.Add(a, uint32(fy)))
	av = jX
	goto l
cH:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	av = jV
	goto l
cF:
	if ce == 0 {
		goto c6
	}
	if au&64 != 0 {
		goto c7
	}
	fw = 28
c8:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(c+fw))))
	av = jR
	goto l
cI:
	fv = 20
	goto cJ
c6:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	av = jT
	goto l
c7:
	fw = 20
	goto c8
c2:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fy = jW
	goto c5
c3:
	fx = 20
	goto c4
c1:
	if fA == 0 {
		goto O
	}
	goto N
c0:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aQ
	}
	j2 = m.G1
	j3 = m.G17
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, fD, j4)
	a = m.M
	if j5 != 0 {
		goto c9
	}
	ci = j2 + 1090
	goto W
aQ:
	j6 = m.G1
	fE = Fn569(m, cf)
	a = m.M
	if fE != 0 {
		w = fE
		goto X
	}
	ci = j6 + 1090
	goto W
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cZ:
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	j8 = m.G1
	fH = j8 + 1090
	fI = 236
	if fG == 0 {
		z = v
		A = d
		B = e
		C = fH
		D = fI
		goto b
	}
	f = cd
	g = d
	h = e
	i = fH
	j = fI
	goto a
cX:
	cg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fJ + 1
da:
	fK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fK + 1
db:
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto aR
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	fN = 2
	ax = cg
	Z = ch
	fO = b + 96
	goto cY
dc:
	if gq != 0 {
		goto dd
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[26])))
	gv = Fn671(m, c, k6)
	a = m.M
	if gv < 0 {
		cA = gp
		goto T
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if gv != 0 {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k7 = m.G25
	if cn != k7 {
		goto de
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		I = c
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
	I = c
aT:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[27])))
	aH = m.Env.PyUnicode_Concat(m, lr, I)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		goto df
	}
	if 1073741823 < bo {
		goto aU
	}
	gR = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gR
	if gR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	ls = m.G26
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	aI = Fn587(m, lt, b+100, -2147483647)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gT {
		goto aV
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gU
	if gU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aV:
	lu = m.G1
	gV = 244
	if aI != 0 {
		goto dg
	}
	f = gS
	g = c
	h = e
	i = lu + 1090
	j = gV
	goto a
o:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto aW
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	if bm != 0 {
		goto Q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gn {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gn + 1
dh:
	gp = 241
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[28])))
	gq = Fn671(m, c, kX)
	a = m.M
	if 0 <= gq {
		goto dc
	}
	cA = gp
	goto T
di:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[29])))
	kV = m.G5
	bm = base.B2i32(kU == kV)
	goto o
cL:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[30])))
	kS = m.G5
	if kR != kS {
		goto di
	}
	goto e
P:
	kq = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30])))
	if c == f2 {
		goto e
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G25
	if kr != ks {
		goto dj
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kt != 1 {
		goto dk
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = aA & 32
	f3 = int32(uint32(aA)>>2) & 7
	if f3 == 1 {
		goto dl
	}
	if f3 != 2 {
		goto dm
	}
	if ck == 0 {
		goto dn
	}
	if aA&64 != 0 {
		goto do
	}
	f4 = 28
dp:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(c+f4))))
	aB = ku
p:
	if aB == 119 {
		f8 = 1
		goto dq
	}
dk:
	f8 = 0
dq:
	ga = f8
dr:
	if ga != 0 {
		goto e
	}
	kD = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[29])))
	if c != gb {
		goto ds
	}
	bm = 1
	goto o
cM:
	kp = m.Env.PyObject_RichCompare(m, c, fV, int32(2))
	a = m.M
	f1 = Fn640(m, kp)
	a = m.M
	if f1 < 0 {
		goto U
	}
	if f1 != 0 {
		goto e
	}
	goto P
cO:
	if cj == 0 {
		goto dt
	}
	if ay&64 != 0 {
		goto du
	}
	fZ = 28
dv:
	f0 = c + fZ
dw:
	ko = *(*int32)(unsafe.Add(a, uint32(f0)))
	az = ko
	goto m
cP:
	kl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	az = km
	goto m
cN:
	if cj == 0 {
		goto dx
	}
	if ay&64 != 0 {
		goto dy
	}
	fY = 28
dz:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(c+fY))))
	az = ki
	goto m
cQ:
	fX = 20
	goto cR
dx:
	kj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	az = kk
	goto m
dy:
	fY = 20
	goto dz
dt:
	kn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f0 = kn
	goto dw
du:
	fZ = 20
	goto dv
dj:
	kC = m.Env.PyObject_RichCompare(m, c, f2, int32(2))
	a = m.M
	f9 = Fn640(m, kC)
	a = m.M
	if f9 < 0 {
		goto U
	}
	ga = f9
	goto dr
dm:
	if ck == 0 {
		goto dA
	}
	if aA&64 != 0 {
		goto dB
	}
	f6 = 28
dC:
	f7 = c + f6
dD:
	kB = *(*int32)(unsafe.Add(a, uint32(f7)))
	aB = kB
	goto p
dn:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	aB = kz
	goto p
dl:
	if ck == 0 {
		goto dE
	}
	if aA&64 != 0 {
		goto dF
	}
	f5 = 28
dG:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c+f5))))
	aB = kv
	goto p
do:
	f4 = 20
	goto dp
dE:
	kw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	aB = kx
	goto p
dF:
	f5 = 20
	goto dG
dA:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f7 = kA
	goto dD
dB:
	f6 = 20
	goto dC
ds:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kF = m.G25
	if kE != kF {
		goto dH
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kG != 1 {
		goto dI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cl = aC & 32
	gc = int32(uint32(aC)>>2) & 7
	if gc == 1 {
		goto dJ
	}
	if gc != 2 {
		goto dK
	}
	if cl == 0 {
		goto dL
	}
	if aC&64 != 0 {
		goto dM
	}
	gd = 28
dN:
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(c+gd))))
	aD = kH
q:
	if aD == 120 {
		gh = 1
		goto dO
	}
dI:
	gh = 0
dO:
	bm = gh
	goto o
dH:
	kP = m.Env.PyObject_RichCompare(m, c, gb, int32(2))
	a = m.M
	gi = Fn640(m, kP)
	a = m.M
	if gi < 0 {
		goto U
	}
	bm = gi
	goto o
dK:
	if cl == 0 {
		goto dP
	}
	if aC&64 != 0 {
		goto dQ
	}
	gf = 28
dR:
	gg = c + gf
dS:
	kO = *(*int32)(unsafe.Add(a, uint32(gg)))
	aD = kO
	goto q
dL:
	kL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(kL))))
	aD = kM
	goto q
dJ:
	if cl == 0 {
		goto dT
	}
	if aC&64 != 0 {
		goto dU
	}
	ge = 28
dV:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(c+ge))))
	aD = kI
	goto q
dM:
	gd = 20
	goto dN
dT:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	aD = kK
	goto q
dU:
	ge = 20
	goto dV
dP:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gg = kN
	goto dS
dQ:
	gf = 20
	goto dR
cS:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto aX
	}
	k0 = m.G1
	k1 = m.G17
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gt, k2)
	a = m.M
	if k3 != 0 {
		goto dW
	}
	cz = k0 + 1090
	goto aO
aX:
	k4 = m.G1
	gu = Fn569(m, cm)
	a = m.M
	if gu != 0 {
		x = gu
		goto aM
	}
	cz = k4 + 1090
	goto aO
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dX:
	lo = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if gN <= 1073741823 {
		goto dY
	}
	f = co
	g = c
	h = e
	i = lo + 1090
	j = cp
	goto a
de:
	lc = m.G24
	if cn != lc {
		goto dZ
	}
	ld = m.G24
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bn = lf
aY:
	ln = m.G1
	if bn != 0 {
		I = bn
		goto aT
	}
	f = 0
	g = c
	h = e
	i = ln + 1090
	j = 244
	goto a
n:
	co = 0
	cp = 242
	gB = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[31])))
	r = Fn561(m, k8)
	a = m.M
	if r != 0 {
		goto d0
	}
	f = co
	g = c
	h = e
	i = gB + 1090
	j = cp
	goto a
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto n
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto n
d0:
	aF = Fn672(m, c)
	a = m.M
	if aF == 0 {
		goto dX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	la = m.G22
	if k9 == la {
		goto d1
	}
	gG = -2147483646
	aG = r
	cs = 0
	gH = b4
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	gI = Fn587(m, aG, gH, gG)
	a = m.M
	Fn544(m, cs)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gJ {
		goto aZ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gK
	if gK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aZ:
	gL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a0:
	lb = m.G1
	if gI != 0 {
		J = gI
		goto S
	}
	f = 0
	g = c
	h = e
	i = lb + 1090
	j = cp
	goto a
d1:
	cq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
d3:
	gD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gD + 1
d4:
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a1:
	gG = 3
	aG = cq
	cs = cr
	gH = b + 96
	goto d2
dZ:
	lg = m.G23
	if cn == lg {
		lh = m.G23
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bn = lj
		goto aY
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[32])))
	lm = m.Env.PyObject_Format(m, c, ll)
	a = m.M
	bn = lm
	goto aY
dY:
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	lp = m.G1
	gP = lp + 1090
	gQ = 242
	if gO == 0 {
		z = r
		A = c
		B = e
		C = gP
		D = gQ
		goto b
	}
	f = co
	g = c
	h = e
	i = gP
	j = gQ
	goto a
df:
	if 1073741823 < bo {
		goto a2
	}
	g0 = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g0
	if g0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	g1 = m.G1
	Fn557(m, g1+39436, 244, g1+1090)
	a = m.M
	hy = 0
	hz = c
	hA = e
	goto bo
dg:
	aJ = 0
	Fn595(m, aI, aJ, aJ, aJ)
	a = m.M
	lv = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if !(gW <= 1073741823) {
		f = aJ
		g = c
		h = e
		i = lv + 1090
		j = gV
		goto a
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gX
	lw = m.G1
	gY = lw + 1090
	gZ = 244
	if gX == 0 {
		z = aI
		A = c
		B = e
		C = gY
		D = gZ
		goto b
	}
	f = aJ
	g = c
	h = e
	i = gY
	j = gZ
	goto a
cT:
	ct = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g2 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g2 + 1
d5:
	g3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3 + 1
d6:
	g4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g4 {
		goto a3
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g5
	if g5 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	g6 = 3
	aK = ct
	aa = cu
	g7 = b + 96
	goto cU
Z:
	f = J
	g = c
	h = e
	i = cy
	j = 246
	goto a
cV:
	hd = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[4])))
	cv = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[33])))
	lB = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lA, cv, lB)
	a = m.M
	if aL == 0 {
		goto d7
	}
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		y = aL
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = he + 1
	y = aL
a4:
	lH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lI = m.G22
	if lH == lI {
		goto d8
	}
	ab = 0
	aM = y
	hl = -2147483644
	hm = b + 96 | 4
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bp = Fn587(m, aM, hm, hl)
	a = m.M
	if ab == 0 {
		goto aa
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hn {
		goto aa
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ho
	if ho != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	hp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	lJ = m.G1
	if bp != 0 {
		goto ea
	}
	cy = lJ + 1090
	goto Z
d7:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto a6
	}
	lC = m.G1
	lD = m.G17
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_GivenExceptionMatches(m, hf, lE)
	a = m.M
	if lF != 0 {
		goto eb
	}
	cy = lC + 1090
	goto Z
a6:
	lG = m.G1
	hg = Fn569(m, cv)
	a = m.M
	if hg != 0 {
		y = hg
		goto a4
	}
	cy = lG + 1090
	goto Z
eb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
d8:
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hh {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hh + 1
ec:
	hi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hi {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hi + 1
ed:
	hj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	ab = cx
	aM = cw
	hl = 5
	hm = b + 96
	goto d9
ea:
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		N = bp
		goto V
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		N = bp
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	N = bp
	goto V
cn:
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hw
	lL = m.G1
	hx = lL + 1090
	if hw != 0 {
		f = hu
		g = br
		h = e
		i = hx
		j = bs
		goto a
	}
	z = bq
	A = br
	B = e
	C = hx
	D = bs
	goto b
}
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, ab, bx, x, ac, P, ad, Q, ae, by, bz, R, af, S, ag int32
	var y, bA, bB, bC, bD, bE, ah, T, U, ai, bF, aj, ak, V, k, l int32
	var bG, bH, bI, bJ, al, bK, am, W, c, bL, an, bM, bN, d, ao, bO int32
	var bP, bQ, bR, ap, aq, ar, as, z, at, bS, X, bT, o, au, av, bU int32
	var bV, bW, aw, n, bX, bY, A, ax, ay, az, aA, aB, aC, aD, bZ, Y int32
	var b0, p, aE, aF, b1, b2, b3, aG, f, aH, b4, Z, b5, q, aI, aJ int32
	var b6, b7, b8, aK, g, r, aL, aM, aN, aO, b9, ca, B, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, cb, cc, C, aX, aY, aZ, a0, a1, cd, ce, D int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, E, F, G, s, bd int32
	var be, H, I, J, bf, bg, h, i, bh, bi, bj, bk, e, bl, aa, bm int32
	var t, u, bn, bo, j, K, bp, bq, v, L, cf, cg, ch, N, br, bs int32
	var O, bt, bu, bv, w int32
	var ci int64
	_, _ = bC, ch
	bw = m.G0
	b = bw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto l
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto m
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 4963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+104387, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bv = m.G1
	Fn886(m, bv+4947, 1018, bv+2447)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 4963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21106
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, L+104387, b+32)
	a = m.M
	goto d
O:
	v = k + 2
	goto b
P:
	v = k + 3
	goto b
g:
	bK = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[36])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if an == 0 {
		goto Q
	}
	bM = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	d = bM
R:
	ao = 1019
	if d == 0 {
		e = ao
		goto a
	}
	bO = m.G12
	if d == bO {
		goto n
	}
	bP = m.G11
	if d == bP {
		goto n
	}
	bQ = m.G5
	if d != bQ {
		goto S
	}
n:
	bR = m.G12
	aq = base.B2i32(d == bR)
T:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto U
	}
	if 1073741823 < z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
V:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, X, bT)
	a = m.M
	if o == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		n = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	n = o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if A != 0 {
		goto X
	}
	e = 1020
a:
	bl = m.G1
	Fn886(m, bl+4947, e, bl+2447)
	a = m.M
	aa = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bm == aa {
		j = aa
		goto j
	}
	t = aa
	u = bm
s:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		j = t
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		j = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		w = j
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		w = j
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		w = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = j
	goto f
t:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 56 + l2<<2
	ai = ah
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF == 0 {
		v = T
		goto b
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto Z
	}
	V = aj
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = V
	l = b + 56 + V<<2
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG == 0 {
		v = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bH != 0 {
		goto ab
	}
	v = k + 1
	goto b
L:
	bD = m.G1
	bE = Fn978(m, l3, ac, b+64, b+56, l2, x, bD+4963)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	by = m.G1
	bz = Fn978(m, l3, ac, b+64, b+56, l2, x, by+4963)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bI == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bJ == 0 {
		goto P
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto aa
	}
	goto g
Q:
	bN = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	d = bN
	goto R
u:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bk
	goto a
h:
	if h == 0 {
		e = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		e = i
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		e = i
		goto a
	}
	bj = h
	bk = i
	goto u
v:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		h = H
		i = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		h = H
		i = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	i = J
	goto h
k:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if F == 0 {
		h = E
		i = G
		goto h
	}
	H = E
	I = F
	J = G
	goto v
x:
	bc = 0
	E = bc
	F = bc
	G = 1020
	s = c
	goto k
y:
	H = 0
	I = c
	J = 1022
	goto v
z:
	E = 0
	F = c
	G = 1022
	s = f
	goto k
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		e = ao
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	bb = 1019
	if ba != 0 {
		e = bb
		goto a
	}
	bj = d
	bk = bb
	goto u
S:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ap < 0 {
		goto ag
	}
	aq = ap
	goto T
c:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if C != 0 {
		goto ai
	}
	e = 1024
	goto a
B:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto c
U:
	if 1073741823 < z {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
aj:
	aD = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Y, b0)
	a = m.M
	if p == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		f = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + 1
	f = p
C:
	aH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[37])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[42])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Z, b5)
	a = m.M
	if q == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		g = q
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	g = q
D:
	r = Fn997(m, f, g, 0)
	a = m.M
	if r != 0 {
		goto am
	}
	E = g
	F = c
	G = 1022
	s = f
	goto k
W:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto an
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aw = Fn899(m, X)
	a = m.M
	if aw == 0 {
		goto x
	}
	n = aw
	goto p
X:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC == 0 {
		aV = A
		goto B
	}
	goto c
ak:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ao
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aF, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aG = Fn899(m, Y)
	a = m.M
	if aG == 0 {
		goto y
	}
	f = aG
	goto C
al:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ap
	}
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aK = Fn899(m, Z)
	a = m.M
	if aK == 0 {
		goto z
	}
	g = aK
	goto D
am:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		e = 1022
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	aV = B
	goto B
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483645), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if D == 0 {
		e = 1025
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto K
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		t = a6
		u = c
		goto s
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	t = a8
	u = c
	goto s
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, bp, hN, ct, bq, br, cu, bs, cv, bt, cw, bu, cx, hO, hP int32
	var cy, aO, cz, am, hQ, bv, hR, bw, hS, aP, cA, bx, by, cB, bz, cC int32
	var bA, cD, aQ, cE, an, hT, cF, cG, hU, hV, hW, H, cH, bB, h, bC int32
	var cI, hX, bD, hY, ao, cJ, cK, hZ, h0, h1, cL, bE, z, h2, h3, aR int32
	var bF, cM, cN, cO, cP, cQ, cR, ap, X, cS, d, cT, cU, cV, cW, aS int32
	var bG, aq, cX, h4, bH, h5, ar, cY, cZ, h6, h7, h8, c0, bI, I, h9 int32
	var c1, ia, c2, ib, ic, J, c3, c4, c5, c6, c7, c8, id, bJ, ie, as int32
	var c9, da, ig, ih, ii, db, s, ij, dc, ik, dd, il, im, K, de, df int32
	var dg, in, L, dh, io, ip, bK, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var iq, bL, ir, at, dr, ds, is, it, iu, dt, t, iv, du, iw, dv, ix int32
	var iy, N, bM, dw, dx, iz, O, dy, iA, iB, bN, dz, dA, dB, dC, dD int32
	var dE, dF, c, dG, iC, iD, iE, dH, iF, dI, iG, iH, P, dJ, dK, dL int32
	var dM, iI, iJ, iK, iL, iM, dN, dO, iN, bO, iO, au, dP, dQ, iP, iQ int32
	var iR, dR, bP, A, iS, dS, iT, dT, iU, iV, Y, dU, iW, iX, aT, bQ int32
	var dV, dW, dX, dY, Z, av, dZ, d0, aw, d1, d2, d3, d4, d5, d6, bR int32
	var d7, d8, d9, iY, ea, iZ, eb, i0, i1, k, i, ec, i2, i3, aa, ed int32
	var bS, ee, ef, eg, aU, i4, eh, ei, Q, i5, ej, ek, i6, i7, el, e int32
	var em, i8, en, eo, R, bT, ep, eq, bU, i9, bV, B, ja, aV, bW, er int32
	var es, et, eu, ax, ev, ew, ex, ey, aW, aX, ez, eA, eB, eC, eD, eE int32
	var bX, eF, eG, eH, aY, jb, bY, S, jc, eI, bZ, eJ, b0, eK, jd, T int32
	var n, o, eL, je, eM, jf, eN, jg, jh, C, ji, D, eO, jj, jk, jl int32
	var E, eP, jm, jn, ab, eQ, eR, eS, eT, eU, eV, eW, eX, eY, b1, eZ int32
	var e0, e1, ay, az, aA, aB, e2, e3, aC, F, G, e4, aZ, e5, e6, e7 int32
	var e8, e9, a0, fa, fb, fc, fd, fe, ff, b2, b3, b4, ac, jo, fg, jp int32
	var fh, fi, fj, fk, fl, fm, fn, jq, fo, jr, fp, js, jt, ju, fq, jv int32
	var jw, jx, jy, l, fr, fs, ft, fu, jz, jA, jB, jC, jD, b5, fv, fw int32
	var jE, b6, fx, a1, fy, fz, fA, fB, aD, fC, fD, jF, jG, fE, jH, jI int32
	var jJ, jK, ad, fF, fG, fH, fI, jL, jM, b7, fJ, fK, fL, p, fM, b8 int32
	var jN, jO, q, fN, fO, fP, fQ, jP, jQ, jR, jS, fR, fS, fT, fU, fV int32
	var b9, fW, jT, jU, u, ca, fX, jV, jW, jX, jY, jZ, ae, aE, fY, fZ int32
	var cb, cc, f0, f1, aF, U, a2, a3, cd, f2, f3, f4, f5, f6, v, f7 int32
	var f8, j0, ce, j1, aG, f9, ga, j2, j3, j4, gb, cf, gc, V, j5, gd int32
	var j6, ge, j7, j8, j, gf, gg, gh, gi, gj, j9, ka, kb, gk, kc, cg int32
	var kd, aH, gl, gm, ke, kf, kg, gn, r, kh, gp, ki, gq, kj, kk, af int32
	var kl, km, ch, ci, gr, gs, gt, gu, aI, ag, gv, gw, cj, gx, gy, gz int32
	var gA, gB, gC, kn, ko, a4, ck, gD, gE, gF, gG, gH, ah, gI, gJ, kp int32
	var W, gK, kq, kr, cl, gL, gM, gN, gO, gP, gQ, gR, gS, cm, cn, gT int32
	var gU, gV, gW, gX, gY, a5, a6, a7, a8, co, f, g, gZ, g0, g1, g2 int32
	var g3, cp, cq, g4, cr, g5, g6, g7, g8, g9, a9, ba, bb, bc, ha, w int32
	var ai, x, y, aj, ak, al, bd, hb, hc, hd, he, be, hf, hg, hh, hi int32
	var bf, hj, hk, hl, hm, hn, aJ, aK, aL, aM, ho, hp, hq, hr, hs, ht int32
	var bg, hu, hv, bh, hw, hx, bi, hy, hz, bj, hA, hB, cs, bk, ks, kt int32
	var ku, bl, hC, hD, bm, hE, hF, bn, hG, hH, bo, hI, hJ, hK, aN int32
	var hL, kv, kw int64
	_, _, _, _, _ = hT, hW, jX, kb, ku
	hM = m.G0
	b = hM - 160
	m.G0 = b
	hL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hL
	bp = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	kv = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kw
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto i
	}
	if bq == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 69756
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 21106
	hT = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bg
	}
	cF = an + 4536
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 3 {
		goto bi
	}
	cG = 4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hU = m.G13
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, an+104387, b)
	a = m.M
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bm == 0 {
		goto j
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hE {
		goto j
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hF
	if hF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn == 0 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hG {
		goto k
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hH
	if hH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo == 0 {
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hI {
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hJ
	if hJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
l:
	hK = m.G1
	Fn2460(m, hK+69705, 1675, hK+2690)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
i:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hC {
		goto d
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hD
	if hD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk + 69756
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk + 21106
	ks = m.G13
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bk+104387, b+64)
	a = m.M
	goto i
b:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	cI = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[47])))
	bD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	hY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bD, hY)
	a = m.M
	if ao == bC {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	z = ao
bm:
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h3 = m.G22
	if h2 == h3 {
		goto bn
	}
	cQ = -2147483648
	cR = b + 100
	ap = z
	X = 0
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	d = Fn2447(m, ap, cR, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	if X == cS {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	if d != 0 {
		goto bp
	}
	bG = aS
ad:
	aq = 0
	w = bG
	ai = aq
	x = aq
	y = aq
	aj = aq
	ak = aq
	al = 1682
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hb {
		goto o
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hc
	if hc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if y == 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto p
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if be == 0 {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hf {
		goto q
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hg
	if hg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hh {
		goto r
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hi
	if hi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bf == 0 {
		goto s
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hj {
		goto s
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hk
	if hk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hl {
		goto t
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hm
	if hm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	hn = m.G1
	Fn2460(m, hn+69705, al, hn+2690)
	a = m.M
	aJ = ai
	aK = 0
	aL = aj
	aM = ak
bq:
	if aJ == 0 {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ho {
		goto u
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hp
	if hp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	if aL == 0 {
		goto v
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hq {
		goto v
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr
	if hr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hs {
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ht
	if ht != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		aN = aK
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hA {
		aN = aK
		goto e
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hB
	if hB != 0 {
		aN = aK
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = aK
	goto e
X:
	switch l2 + -3 {
	case 0:
		bx = 0
		goto ae
	case 1:
		goto br
	default:
		goto bf
	}
Y:
	hO = m.G1
	hP = Fn2662(m, l3, l1+l2<<2, b+96, b+128, l2, bq, hO+69756)
	a = m.M
	if hP < 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		am = cy
		goto bs
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	am = aO
bs:
	if 2 < uint32(l2) {
		H = am
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if hQ != 0 {
		goto bu
	}
	cs = l2
	goto m
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto Y
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto Z
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto aa
be:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto ab
bu:
	bv = l2 + 1
	if bv == 3 {
		H = am
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hR == 0 {
		cs = bv
		goto m
	}
	bw = l2 + 2
	if bw == 3 {
		H = am
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hS == 0 {
		cs = bw
		goto m
	}
	H = am
	goto b
ae:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cD + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	if bx != 0 {
		H = bx
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	H = aQ
	goto b
br:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	bx = aP
	goto ae
bg:
	cF = an + 5039
	goto bh
bi:
	cG = 3
	goto bj
bp:
	cX = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	bH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[49])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bH, h5)
	a = m.M
	if ar == 0 {
		goto bE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	I = ar
bG:
	h9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[50])))
	ia = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if c2 == 0 {
		goto bH
	}
	ib = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, I, c1)
	a = m.M
	J = ib
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	if J == 0 {
		cr = aS
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if H != J {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bK:
	c8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[47])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[51])))
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, id, bJ, ie)
	a = m.M
	if as == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		s = as
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c9 + 1
	s = as
ah:
	ij = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[52])))
	ik = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dd == 0 {
		goto bM
	}
	il = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, s, dc)
	a = m.M
	K = il
bN:
	de = 1685
	if K == 0 {
		cp = s
		cq = de
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	in = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[53])))
	if L == 0 {
		do = K
		goto bO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dh + 1
bP:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[54])))
	bK = m.Env.PyObject_VectorcallMethod(m, ip, b+96, int32(-2147483646), L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if bK != 0 {
		c = bK
		goto am
	}
	do = 0
bO:
	g7 = 0
	g8 = do
	g9 = de
bQ:
	a9 = g7
	ba = g8
	bb = 0
	bc = g9
C:
	ha = 0
	w = a9
	ai = d
	x = ba
	y = bb
	aj = ha
	ak = ha
	al = bc
	goto c
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto an
	}
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cK, h0)
	a = m.M
	if h1 != 0 {
		goto bR
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	bG = cL
	goto ad
an:
	bE = Fn2463(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	if bE != 0 {
		z = bE
		goto bm
	}
	bG = 0
	goto ad
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cM {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cM + 1
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cN {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cN + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto ao
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	cQ = 1
	cR = b + 96
	ap = aR
	X = bF
	goto bo
ap:
	g7 = g5
	g8 = 0
	g9 = g6
	goto bQ
A:
	g5 = cr
	g6 = 1684
	goto ap
bE:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aq
	}
	h6 = m.G17
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, cZ, h7)
	a = m.M
	if h8 != 0 {
		goto bU
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	cr = c0
	goto A
aq:
	bI = Fn2463(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI == 0 {
		cr = aS
		goto A
	}
	I = bI
	goto bG
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bH:
	ic = m.Env.PyObject_GetAttr(m, I, c1)
	a = m.M
	J = ic
	goto bI
ar:
	g5 = 0
	g6 = 1685
	goto ap
B:
	g4 = 0
	a9 = g4
	ba = g4
	bb = cp
	bc = cq
	goto C
as:
	g3 = 0
	a9 = g3
	ba = g3
	bb = d
	bc = 1687
	goto C
am:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[55])))
	if iD == dG {
		goto at
	}
	iE = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[56])))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if dI == 0 {
		goto bV
	}
	iG = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	P = iG
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	dJ = 1689
	if P == 0 {
		co = dJ
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	iI = m.G5
	if P != iI {
		goto at
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[57])))
	iL = m.G52
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	dN = 0
	Fn2495(m, iM, iK, dN, dN)
	a = m.M
	f = dM
	g = dJ
a:
	gZ = f
	g0 = 0
	g1 = g
bX:
	g2 = 0
	w = gZ
	ai = d
	x = g0
	y = g2
	aj = c
	ak = g2
	al = g1
	goto c
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bY:
	dq = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[47])))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[51])))
	ir = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bL, ir)
	a = m.M
	if at == 0 {
		goto bZ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		t = at
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dr + 1
	t = at
av:
	iv = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[52])))
	iw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dv == 0 {
		goto b0
	}
	ix = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	N = ix
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	bM = 1687
	if N != 0 {
		goto b2
	}
	a9 = 0
	ba = t
	bb = d
	bc = bM
	goto C
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b3
	}
	ig = m.G17
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, da, ih)
	a = m.M
	if ii == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	db = Fn2463(m, bJ)
	a = m.M
	if db == 0 {
		goto ar
	}
	s = db
	goto ah
bM:
	im = m.Env.PyObject_GetAttr(m, s, dc)
	a = m.M
	K = im
	goto bN
bZ:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b4
	}
	is = m.G17
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, ds, it)
	a = m.M
	if iu == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dt = Fn2463(m, bL)
	a = m.M
	if dt == 0 {
		goto as
	}
	t = dt
	goto av
b0:
	iy = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	N = iy
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	iz = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[53])))
	if O == 0 {
		cp = d
		cq = bM
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dy + 1
b5:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[58])))
	bN = m.Env.PyObject_VectorcallMethod(m, iB, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto az
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dF
	if dF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	if bN == 0 {
		cp = dD
		cq = bM
		goto B
	}
	c = bN
	goto am
D:
	f = 0
	g = co
	goto a
at:
	dO = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[47])))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[59])))
	iO = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bO, iO)
	a = m.M
	if au == 0 {
		goto b6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	A = au
b8:
	iS = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[60])))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dT == 0 {
		goto b9
	}
	iU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, h, dS)
	a = m.M
	Y = iU
ca:
	dU = 1690
	if Y == 0 {
		co = dU
		goto D
	}
	iW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iX = m.G22
	if iW == iX {
		goto cb
	}
	Z = 0
	av = A
	dZ = b + 96 | 4
	d0 = -2147483645
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aw = Fn2447(m, av, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if Z == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aB:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	if aw == bR {
		f = bR
		g = dU
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[61])))
	iZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eb == d9 {
		goto cd
	}
	i0 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	k = i0
ce:
	i = 1692
	if k == 0 {
		co = i
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, i3, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
F:
	aU = 0
	if aa == aU {
		f = aU
		g = i
		goto a
	}
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[63])))
	Q = m.Env.X_PyType_Lookup(m, eh, ei)
	a = m.M
	if Q == 0 {
		goto ch
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i5)+136))
	if ej != 0 {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		e = Q
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek + 1
	e = Q
aD:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	i8 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[64])))
	R = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if R == em {
		goto cj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+136))
	if ep != 0 {
		goto ck
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		bV = bT
		B = R
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eq + 1
	bV = bT
	B = R
aE:
	ja = m.G22
	if bV == ja {
		goto cl
	}
	ax = B
	ev = 0
	ew = b + 100
	ex = -2147483648
cm:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	aW = Fn2447(m, ax, ew, ex)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == ey {
		goto G
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ez {
		goto G
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eA
	if eA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if aW == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eD {
		goto aG
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eE
	if eE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aH:
	eH = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	bY = jb
cn:
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	if S == 0 {
		goto co
	}
	jc = m.G5
	if S != jc {
		goto cp
	}
co:
	eI = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eI != 0 {
		bY = eI
		goto cn
	}
	bZ = 0
	T = bZ
	n = bZ
	o = bZ
cq:
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
cr:
	je = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[56])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eN == 0 {
		goto cs
	}
	jg = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	C = jg
ct:
	if C != 0 {
		goto cu
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ay = 1694
	az = ji
	aA = h
	aB = 0
cv:
	if az == 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aC = ay
	F = aA
	G = aB
f:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aZ == e4 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e7
	if F == e7 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	if G == fc {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	ff = m.G1
	Fn2460(m, ff+69705, aC, ff+2690)
	a = m.M
	Fn2770(m, aY, b+152, b+148, b+156)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ac == 0 {
		goto M
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+64))
	if fg != 0 {
		goto cw
	}
	jp = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	l = jp
aI:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto aJ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	if fs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aK
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	if l == 0 {
		goto M
	}
	jz = m.G12
	if l == jz {
		goto aL
	}
	jA = m.G11
	if l == jA {
		goto aL
	}
	jB = m.G5
	if l != jB {
		goto cx
	}
aL:
	jC = m.G12
	b5 = base.B2i32(l == jC)
cy:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cz
	}
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, jE, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
M:
	fx = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = T
	if a1 == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if n == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	aD = 0
	if o == aD {
		f = aD
		g = i
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		f = aD
		g = i
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		f = aD
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = aD
	g = i
	goto a
bV:
	iH = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	P = iH
	goto bW
b6:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto aN
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dQ, iQ)
	a = m.M
	if iR != 0 {
		goto cA
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR
	f = dR
	g = 1690
	goto a
aN:
	bP = Fn2463(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bP != 0 {
		A = bP
		goto b8
	}
	f = 0
	g = 1690
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
b9:
	iV = m.Env.PyObject_GetAttr(m, h, dS)
	a = m.M
	Y = iV
	goto ca
cb:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dV {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dV + 1
cB:
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dW + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto aO
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	Z = bQ
	av = aT
	dZ = b + 96
	d0 = 4
	goto cc
cd:
	i1 = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	k = i1
	goto ce
cg:
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ef = bS
cE:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto F
cD:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee
	goto cE
ci:
	el = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, Q, aa, eh)
	a = m.M
	if el == 0 {
		f = aU
		g = i
		goto a
	}
	e = el
	goto aD
ch:
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetObject(m, i7, ei)
	a = m.M
	f = aU
	g = i
	goto a
g:
	w = a5
	ai = d
	x = a6
	y = 0
	aj = c
	ak = a7
	al = a8
	goto c
aP:
	gY = 0
	a5 = gY
	a6 = gY
	a7 = gW
	a8 = gX
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cF:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, jO, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aQ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fP
	fQ = 1702
	if q == fP {
		cm = b8
		cn = fQ
		goto P
	}
	jP = m.G12
	if q == jP {
		goto aR
	}
	jQ = m.G11
	if q == jQ {
		goto aR
	}
	jR = m.G5
	if q != jR {
		goto cG
	}
aR:
	jS = m.G12
	fT = base.B2i32(q == jS)
cH:
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	if fT == b9 {
		goto cI
	}
	v = p
cJ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	f8 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[47])))
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[66])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, j0, ce, j1)
	a = m.M
	if aG == f7 {
		goto cK
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	V = aG
cM:
	j5 = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[67])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if ge == 0 {
		goto cN
	}
	j7 = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, V, gd)
	a = m.M
	j = j7
cO:
	gf = 1705
	if j == 0 {
		gW = v
		gX = gf
		goto aP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if v != 0 {
		goto cP
	}
	gj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj + 70777
	j9 = m.G35
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, gj+5851, b+48)
	a = m.M
	gZ = gi
	g0 = j
	g1 = 1707
	goto bX
cz:
	Fn2410(m, b2)
	a = m.M
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fL
	Fn2410(m, b3)
	a = m.M
	Fn2410(m, b4)
	a = m.M
	Fn2774(m, aY, n, T, o)
	a = m.M
	p = fL
	goto h
H:
	b7 = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		f = b7
		g = i
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		f = b7
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = b7
	g = i
	goto a
cj:
	jL = m.G4
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetObject(m, jM, eo)
	a = m.M
	goto H
ck:
	bU = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, R, aa, en)
	a = m.M
	if bU == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = i9
	B = bU
	goto aE
cl:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = er + 1
cQ:
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
cR:
	et = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	ax = bW
	ev = aV
	ew = b + 96
	ex = 1
	goto cm
cp:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eJ + 1
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eK + 1
cT:
	jd = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	n = b0
	o = jd
	goto cq
cs:
	jh = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	C = jh
	goto ct
Q:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	if ad == 0 {
		gW = ab
		gX = i
		goto aP
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fH <= 1073741823 {
		goto cU
	}
	p = ab
	goto h
cV:
	jF = m.G1
	jG = m.Env.Py_EnterRecursiveCall(m, jF+8445)
	a = m.M
	if jG != 0 {
		goto aW
	}
	fE = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, e, fo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fE != 0 {
		ad = fE
		goto Q
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto aW
	}
	jI = m.G1
	jJ = m.G18
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m.Env.PyErr_SetString(m, jK, jI+40250)
	a = m.M
aW:
	ad = 0
	goto Q
cw:
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+8445)
	a = m.M
	if ju != 0 {
		goto aX
	}
	fq = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fq != 0 {
		l = fq
		goto aI
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto aX
	}
	jw = m.G1
	jx = m.G18
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+40250)
	a = m.M
aX:
	l = 0
	goto aI
cW:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	if n == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if T == 0 {
		goto S
	}
	fk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	jq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[68])))
	jr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jr)+64))
	if fp != 0 {
		goto cV
	}
	js = m.Env.PyObject_Call(m, e, fo, int32(0))
	a = m.M
	ad = js
	goto Q
cu:
	D = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	if D == 0 {
		aC = 1695
		F = h
		G = C
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
cX:
	jj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(jj))) = c
	jk = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	jl = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if E == 0 {
		eZ = D
		e0 = h
		e1 = C
		goto cY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eP + 1
cZ:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[70])))
	ab = m.Env.PyObject_VectorcallMethod(m, jn, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto aY
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	eU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eU {
		goto a0
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eV
	if eV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto a1
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	if ab != 0 {
		goto cW
	}
	eZ = eW
	e0 = b1
	e1 = b1
cY:
	ay = 1693
	az = eZ
	aA = e0
	aB = e1
	goto cv
cx:
	jD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	b5 = jD
	goto cy
cU:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		p = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	p = ab
	goto h
a2:
	w = gT
	ai = d
	x = gU
	y = 0
	aj = c
	ak = p
	al = gV
	goto c
P:
	gT = cm
	gU = 0
	gV = cn
	goto a2
cG:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fS < fR {
		cm = fR
		cn = fQ
		goto P
	}
	fT = fS
	goto cH
cI:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fW
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[71])))
	u = Fn2441(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	ca = 1703
	if u == fW {
		cm = b9
		cn = ca
		goto P
	}
	if p == 0 {
		fX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 70777
		jV = m.G35
		jW = *(*int32)(unsafe.Add(a, uint32(jV)))
		jX = m.Env.PyErr_Format(m, jW, fX+5851, b+32)
		a = m.M
		f = 0
		g = ca
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G22
	if jY == jZ {
		goto c0
	}
	aF = 0
	U = u
	a2 = -2147483646
	a3 = eH
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	cd = Fn2447(m, U, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	Fn2410(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f4
	if cd != 0 {
		goto c1
	}
	gT = 0
	gU = f4
	gV = ca
	goto a2
c0:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fY + 1
c2:
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	cb = 3
	cc = b + 96
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aF = aE
	U = ae
	a2 = cb
	a3 = cc
	goto U
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto a4
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f6
	if f6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	v = cd
	goto cJ
cK:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto a5
	}
	j2 = m.G17
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, ga, j3)
	a = m.M
	if j4 != 0 {
		goto c4
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	gc = gb
c5:
	a5 = gc
	a6 = 0
	a7 = v
	a8 = 1705
	goto g
a5:
	cf = Fn2463(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	if cf != 0 {
		V = cf
		goto cM
	}
	gc = 0
	goto c5
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cN:
	j8 = m.Env.PyObject_GetAttr(m, V, gd)
	a = m.M
	j = j8
	goto cO
cP:
	gk = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[47])))
	cg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[72])))
	kd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cg, kd)
	a = m.M
	if aH == 0 {
		goto c6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gl {
		r = aH
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gl + 1
	r = aH
a6:
	kh = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[73])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gq == 0 {
		goto c7
	}
	kj = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	af = kj
c8:
	if af != 0 {
		goto c9
	}
	w = r
	ai = d
	x = j
	y = 0
	aj = c
	ak = v
	al = 1708
	goto c
V:
	a5 = 0
	a6 = j
	a7 = v
	a8 = 1708
	goto g
c6:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	ke = m.G17
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, gm, kf)
	a = m.M
	if kg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn2463(m, cg)
	a = m.M
	if gn == 0 {
		goto V
	}
	r = gn
	goto a6
c7:
	kk = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	af = kk
	goto c8
c9:
	kl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	km = m.G22
	if kl == km {
		goto db
	}
	aI = r
	ag = 0
	gv = -2147483647
	gw = eH
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	cj = Fn2447(m, aI, gw, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	if ag == 0 {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto W
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	gB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a8:
	if cj == 0 {
		goto V
	}
	kn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ko = m.G22
	if kn == ko {
		goto dd
	}
	gH = -2147483646
	ah = j
	gI = 0
	gJ = b + 96 | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gI
	kp = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[74])))
	if W == 0 {
		gS = ah
		goto df
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
dg:
	kq = m.Env.PyObject_Vectorcall(m, ah, gJ, gH, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2410(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gN {
		goto ba
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gO
	if gO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bb
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gR != 0 {
		goto dh
	}
	gS = 0
df:
	a5 = 0
	a6 = gS
	a7 = v
	a8 = gf
	goto g
db:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gr {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gr + 1
di:
	gs = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gs {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gs + 1
dj:
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto bc
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bc:
	aI = ch
	ag = ci
	gv = 2
	gw = b + 96
	goto dc
dd:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gD + 1
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gE + 1
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gF {
		goto bd
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gG
	if gG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	gH = 3
	ah = ck
	gI = a4
	gJ = b + 96
	goto de
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aJ = d
	aK = gR
	aL = c
	aM = v
	goto bq
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, hn, b, ho, br, bs, cj, hp, ck, hq, Q, aV, hr, hs, ht, aW int32
	var cl, c, av, cm, cn, hu, bt, hv, aw, co, aX, hw, hx, hy, cp, cq int32
	var cr, hz, hA, hB, cs, bu, ct, R, hC, cu, hD, cv, hE, hF, n, aY int32
	var aZ, cw, cx, cy, hG, bv, hH, ax, cz, cA, hI, hJ, hK, cB, bw, S int32
	var hL, cC, hM, cD, hN, hO, u, cE, cF, hP, hQ, cG, cH, cI, cJ, hR int32
	var hS, bx, cK, hT, hU, hV, hW, cL, cM, cN, cO, hX, cP, hY, cQ, hZ int32
	var h0, a0, cR, h1, by, h2, ay, cS, cT, h3, h4, h5, cU, bz, az, a1 int32
	var cV, cW, cX, bA, cY, cZ, h6, bB, h7, aA, c0, c1, h8, h9, ia, c2 int32
	var bC, aB, aC, c3, c4, c5, bD, ib, ic, B, id, c6, ie, c7, ig, ih int32
	var o, c8, c9, da, ii, ij, a2, bE, db, dc, dd, de, df, aD, bF, dg int32
	var p, dh, di, T, ik, il, im, in, dj, dk, dl, dm, dn, io, ip, C int32
	var a3, iq, do, ir, dp, is, it, iu, dq, iv, aE, iw, q, dr, ds, ix int32
	var iy, D, iz, dt, iA, du, iB, iC, v, dv, dw, iD, iE, iF, iG, dx int32
	var dy, dz, dA, dB, iH, dC, iI, dD, iJ, iK, af, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, aF, d, iL, iM, dM, a4, ag, iN, iO, E, iP, dN, iQ int32
	var dO, iR, iS, w, dP, dQ, iT, iU, bG, bH, dR, dS, dT, dU, dV, aG int32
	var bI, dW, dX, dY, dZ, iV, ah, U, iW, iX, a5, bJ, d0, d1, d2, d3 int32
	var d4, aH, bK, d5, r, d6, d7, d8, d9, ea, eb, iY, iZ, i0, i1, ec int32
	var ed, ee, ef, eg, V, eh, i2, i3, ei, ai, i4, i5, F, i6, ej, i7 int32
	var ek, i8, i9, x, el, em, ja, jb, bL, bM, en, eo, ep, eq, er, aI int32
	var bN, es, aJ, et, eu, ev, a6, jc, jd, aj, ew, ex, ey, ez, a7, je int32
	var jf, aK, eA, eB, jg, jh, ji, s, eC, eD, jj, jk, jl, eE, eF, bO int32
	var eG, eH, jm, jn, G, bP, jo, eI, jp, eJ, jq, jr, W, eK, eL, eM int32
	var eN, eO, eP, a8, js, jt, H, X, ju, eQ, jv, eR, jw, jx, bQ, eS int32
	var eT, bR, jy, jz, I, jA, eU, jB, eV, jC, jD, y, eW, eX, jE, jF int32
	var bS, bT, eY, eZ, e0, e1, e2, aL, bU, e3, e4, e5, e6, jG, ak, Y int32
	var jH, jI, jJ, a9, ba, e7, e8, e9, fa, aM, bV, fb, fc, t, fd, fe int32
	var ff, fg, al, jK, jL, jM, jN, fh, fi, fj, jO, jP, fk, fl, jQ, jR int32
	var bb, fm, Z, aN, bc, jS, fn, jT, jU, jV, fo, jW, jX, am, fp, fq int32
	var fr, jY, jZ, bW, fs, ft, fu, fv, fw, fx, aO, j0, j1, fy, an, j2 int32
	var j3, J, j4, fz, j5, fA, j6, j7, z, fB, fC, j8, j9, bX, bY, fD int32
	var fE, fF, fG, fH, aP, bZ, fI, fJ, fK, fL, ka, ao, fM, bd, kb, kc int32
	var ap, fN, fO, fP, fQ, be, kd, ke, aQ, b0, fR, fS, kf, kg, fT, aq int32
	var kh, ki, K, kj, fU, kk, fV, kl, km, A, fW, fX, kn, ko, b1, b2 int32
	var fY, fZ, f0, f1, f2, aR, b3, f3, f4, f5, f6, kp, ar, bf, kq, kr int32
	var as, f7, f8, f9, ga, bg, ks, kt, b4, gb, gc, bh, L, gd, at, ku int32
	var ge, kv, gf, kw, kx, i, bi, b5, ky, b6, gg, gh, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, aS, kK, b7, gi, gj, kL, kM, kN, l int32
	var gk, kO, aa, gl, kP, kQ, gm, kR, kS, b8, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, kT, kU, kV, kW, b9, kX, ca, kY, kZ, k0, k1, gy int32
	var gz, k2, k3, gA, gB, ab, gC, gD, k4, k5, au, gE, gF, gG, k6, k7 int32
	var gH, gI, gJ, cb, gK, gL, cc, gM, gN, cd, gO, gP, k8, k9, la, gQ int32
	var ce, cf, cg, lb, lc, ld, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, aT, g7, e, f, N, O, P, g8, g9, ha int32
	var hb, hc, g, h, hd, he, hf, ch, bj, bk, bl, bm, bn, bo, bp, le int32
	var lf, lg, hg, ac, ad, ae, hh, hi, k, j, hj, hk, bq, hl, hm, aU int32
	var lh int64
	_, _, _ = ht, hy, jV
	ci = 0
	hn = m.G0
	b = hn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	ho = m.G1
	lh = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lh
	if l3 == ci {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto e
	}
	if br == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 49072
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX + 104795
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aX+104387, b+16)
	a = m.M
e:
	ct = m.G1
	Fn3641(m, ct+49047, 90, ct+1694)
	a = m.M
	aU = 0
h:
	m.G0 = b + 128
	return aU
c:
	hj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hj {
		goto q
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	if hk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bq == 0 {
		aU = j
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hl {
		aU = j
		goto h
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hm
	if hm != 0 {
		aU = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aU = j
	goto h
i:
	if ae == 0 {
		k = ac
		j = ad
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		k = ac
		j = ad
		goto c
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		k = ac
		j = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = ac
	j = ad
	goto c
j:
	le = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3620(m, le)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3620(m, lf)
	a = m.M
	Fn3620(m, bp)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3620(m, lg)
	a = m.M
	Fn3620(m, bk)
	a = m.M
	Fn3620(m, bl)
	a = m.M
	Fn3620(m, bn)
	a = m.M
	hg = m.G1
	Fn3641(m, hg+49047, bo, hg+1694)
	a = m.M
	ac = bj
	ad = 0
	ae = bm
	goto i
r:
	ch = 0
	bj = c
	bk = ch
	bl = hd
	bm = ch
	bn = he
	bo = hf
	bp = ch
	goto j
b:
	hd = 0
	he = g
	hf = h
	goto r
s:
	hC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[78])))
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cv == 0 {
		goto aU
	}
	hE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, R, cu)
	a = m.M
	n = hE
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	aY = 0
	aZ = 95
	if n == aY {
		g = aY
		h = aZ
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	cy = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[76])))
	bv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[77])))
	hH = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bv, hH)
	a = m.M
	if ax == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	S = ax
aY:
	hL = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[79])))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cD == 0 {
		goto aZ
	}
	hN = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, S, cC)
	a = m.M
	u = hN
a0:
	if u == 0 {
		g = aY
		h = aZ
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if hP != 0 {
		goto a1
	}
	hQ = m.Env.PyObject_IsInstance(m, c, u)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto v
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hQ != 0 {
		goto k
	}
	hR = m.G49
	if c != hR {
		goto a2
	}
	hS = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[80])))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	hT = m.G49
	if 1073741823 < cK {
		k = hT
		j = bx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[80])))
	hW = m.G49
	k = hW
	j = hV
	goto c
a3:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto x
	}
	hz = m.G17
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cr, hA)
	a = m.M
	if hB != 0 {
		goto a4
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	g = cs
	h = 95
	goto b
a5:
	if Q == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
l:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a6:
	cn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[76])))
	bt = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[77])))
	hv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bt, hv)
	a = m.M
	if aw == 0 {
		goto a3
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	R = aw
	goto s
o:
	if l2 != 1 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	c = aW
	goto l
p:
	hp = m.G1
	ck = 0
	hq = Fn3746(m, l3, l1+l2<<2, b+80, b+76, l2, br, hp+49072, ck)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hq < ck {
		goto a5
	}
	if l2 != 0 {
		c = Q
		goto l
	}
	if Q != 0 {
		c = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 49072
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV + 104795
	hr = m.G13
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aV+104387, b+48)
	a = m.M
	goto e
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	goto p
x:
	bu = Fn3644(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bu != 0 {
		R = bu
		goto s
	}
	g = 0
	h = 95
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aU:
	hF = m.Env.PyObject_GetAttr(m, R, cu)
	a = m.M
	n = hF
	goto aV
aW:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto y
	}
	hI = m.G17
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, cA, hJ)
	a = m.M
	if hK != 0 {
		goto ba
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	g = cB
	h = aZ
	goto b
y:
	bw = Fn3644(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw == 0 {
		g = aY
		h = aZ
		goto b
	}
	S = bw
	goto aY
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aZ:
	hO = m.Env.PyObject_GetAttr(m, S, cC)
	a = m.M
	u = hO
	goto a0
a2:
	cR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[76])))
	by = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	h2 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, h1, by, h2)
	a = m.M
	if ay == 0 {
		goto bb
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	az = ay
bd:
	a1 = 0
	cV = m.Env.PyObject_IsInstance(m, c, az)
	a = m.M
	if cV == -1 {
		cY = a1
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
A:
	if cV == 0 {
		goto be
	}
	bA = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if bA != 0 {
		goto bf
	}
	g = a1
	h = 100
	goto b
k:
	hX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[82])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cQ == 0 {
		goto bg
	}
	hZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	a0 = hZ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if a0 != 0 {
		goto bi
	}
	g = 0
	h = 96
	goto b
a1:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto k
bg:
	h0 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	a0 = h0
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = a0
	goto c
be:
	cZ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[76])))
	bB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[83])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bB, h7)
	a = m.M
	if aA == 0 {
		goto bj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = aA
bl:
	aC = 101
	c3 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if c3 == -1 {
		g = a1
		h = aC
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	if c3 != 0 {
		goto D
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[84])))
	B = Fn3633(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		g = bD
		h = aC
		goto b
	}
	id = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[85])))
	ie = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if c7 == 0 {
		goto bm
	}
	ig = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, B, c6)
	a = m.M
	o = ig
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == 0 {
		g = bD
		h = aC
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	ii = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ij = m.G22
	if ii == ij {
		goto bo
	}
	df = b + 84
	aD = o
	bF = da
	dg = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	p = Fn3647(m, aD, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	Fn3620(m, bF)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if p == T {
		g = T
		h = aC
		goto b
	}
	ik = m.G12
	if p == ik {
		goto G
	}
	il = m.G11
	if p == il {
		goto G
	}
	im = m.G5
	if p != im {
		goto bq
	}
G:
	in = m.G12
	dl = base.B2i32(p == in)
br:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto H
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if dl != 0 {
		goto D
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[86])))
	C = Fn3633(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	a3 = 104
	if C == 0 {
		g = T
		h = a3
		goto b
	}
	iq = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[87])))
	ir = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dp == 0 {
		goto bs
	}
	is = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, C, do)
	a = m.M
	q = is
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		g = T
		h = a3
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[86])))
	D = Fn3633(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		g = T
		h = a3
		goto b
	}
	iz = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[88])))
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if du == 0 {
		goto bu
	}
	iB = m.T0[du].(func(*base.Module, int32, int32) int32)(m, D, dt)
	a = m.M
	v = iB
bv:
	if v == 0 {
		g = T
		h = a3
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	iD = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	if iD != 0 {
		goto K
	}
	iE = m.Env.PyObject_IsInstance(m, c, v)
	a = m.M
	if iE != 0 {
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB <= iG {
		goto bw
	}
	d = c
bx:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[89])))
	dM = Fn3633(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	a4 = 0
	ag = 107
	if dM == a4 {
		e = a4
		f = ag
		goto a
	}
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[90])))
	E = Fn3633(m, iO)
	a = m.M
	if E == 0 {
		e = a4
		f = ag
		goto a
	}
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[91])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto by
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, E, dN)
	a = m.M
	w = iR
bz:
	if w == 0 {
		N = E
		O = a4
		P = ag
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iU = m.G22
	if iT == iU {
		goto bA
	}
	dV = b + 84
	aG = w
	bI = 0
	dW = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	dX = Fn3647(m, aG, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	Fn3620(m, bI)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		ah = dX
		goto bC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bD:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ah = iV
bC:
	if ah == 0 {
		aT = ag
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iX = m.G22
	if iW == iX {
		goto bE
	}
	d4 = b + 84
	aH = U
	bK = 0
	d5 = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	r = Fn3647(m, aH, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	Fn3620(m, bK)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	if r == eb {
		e = d8
		f = ag
		goto a
	}
	iY = m.G12
	if r == iY {
		goto Q
	}
	iZ = m.G11
	if r == iZ {
		goto Q
	}
	i0 = m.G5
	if r != i0 {
		goto bG
	}
Q:
	i1 = m.G12
	ee = base.B2i32(r == i1)
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	if ee == V {
		goto bI
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eh
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[92])))
	ei = Fn3633(m, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	ai = 108
	if ei == eh {
		e = V
		f = ai
		goto a
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[90])))
	F = Fn3633(m, i5)
	a = m.M
	if F == 0 {
		e = V
		f = ai
		goto a
	}
	i6 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[93])))
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ek == 0 {
		goto bJ
	}
	i8 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, F, ej)
	a = m.M
	x = i8
bK:
	if x == 0 {
		g4 = F
		g5 = V
		g6 = ai
		goto S
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	ja = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jb = m.G22
	if ja == jb {
		goto bL
	}
	er = b + 84
	aI = x
	bN = 0
	es = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	aJ = Fn3647(m, aI, er, es)
	a = m.M
	Fn3620(m, bN)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto U
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	if aJ == 0 {
		aT = ai
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[94])))
	aj = Fn3647(m, jd, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	Fn3620(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto W
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	a7 = 0
	if aj == a7 {
		e = a7
		f = ai
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[95])))
	aK = m.Env.PyUnicode_Join(m, jf, aj)
	a = m.M
	if aK == 0 {
		e = a7
		f = ai
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	jg = m.G5
	if aK != jg {
		s = aK
		goto bN
	}
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[96])))
	s = ji
bN:
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eC + 1
bO:
	eD = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	jl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = 7
	eF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = Fn3760(m, b+80, 3, jl+eE, eF<<25>>31+int32(uint32(eF)>>2)&eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if bO != 0 {
		goto bP
	}
	gR = 0
	gS = aK
	gT = a7
	gU = 109
	gV = s
bQ:
	bj = d
	bk = 0
	bl = gR
	bm = gS
	bn = gT
	bo = gU
	bp = gV
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = bA
	goto c
z:
	g = cY
	h = 99
	goto b
bb:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	h3 = m.G17
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, cT, h4)
	a = m.M
	if h5 != 0 {
		goto bR
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	g = cU
	h = 99
	goto b
Y:
	bz = Fn3644(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	if bz != 0 {
		az = bz
		goto bd
	}
	cY = 0
	goto z
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto Z
	}
	h8 = m.G17
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c1, h9)
	a = m.M
	if ia != 0 {
		goto bS
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	g = c2
	h = 101
	goto b
Z:
	bC = Fn3644(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	if bC != 0 {
		aB = bC
		goto bl
	}
	g = a1
	h = 101
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bs:
	iw = m.Env.PyObject_GetAttr(m, C, do)
	a = m.M
	q = iw
	goto bt
D:
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = m.G25
	if it != iu {
		goto bT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		aE = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
	aE = c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if aE != 0 {
		goto bU
	}
	g = 0
	h = 102
	goto b
bm:
	ih = m.Env.PyObject_GetAttr(m, B, c6)
	a = m.M
	o = ih
	goto bn
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = db + 1
bV:
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dc + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	df = b + 80
	aD = a2
	bF = bE
	dg = 2
	goto bp
bq:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto br
	}
	hd = dj
	he = 0
	hf = aC
	goto r
bT:
	iv = m.Env.PyObject_Str(m, c)
	a = m.M
	aE = iv
	goto aa
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = aE
	goto c
bu:
	iC = m.Env.PyObject_GetAttr(m, D, dt)
	a = m.M
	v = iC
	goto bv
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = aF
	goto bx
ac:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aF = dK
	goto g
K:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if dI <= 1073741823 {
		goto bX
	}
	aF = c
	goto g
bw:
	iH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[99])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dD == 0 {
		goto bY
	}
	iJ = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	af = iJ
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af != 0 {
		goto b0
	}
	g = 0
	h = 105
	goto b
bY:
	iK = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	af = iK
	goto bZ
b0:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		aF = af
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF == 0 {
		dK = af
		dL = c
		goto ac
	}
	aF = af
	goto g
bX:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		aF = c
		goto g
	}
	dK = c
	dL = q
	goto ac
ae:
	hc = 0
	bj = d
	bk = g8
	bl = g9
	bm = hc
	bn = ha
	bo = hb
	bp = hc
	goto j
d:
	g8 = 0
	g9 = N
	ha = O
	hb = P
	goto ae
a:
	N = 0
	O = e
	P = f
	goto d
by:
	iS = m.Env.PyObject_GetAttr(m, E, dN)
	a = m.M
	w = iS
	goto bz
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dR {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dR + 1
b1:
	dS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	dV = b + 80
	aG = bG
	bI = bH
	dW = 2
	goto bB
f:
	g7 = 0
	N = g7
	O = g7
	P = aT
	goto d
bE:
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d0 + 1
b3:
	d1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d1 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	d4 = b + 80
	aH = a5
	bK = bJ
	d5 = 2
	goto bF
bG:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ed < ec {
		e = ec
		f = ag
		goto a
	}
	ee = ed
	goto bH
S:
	g8 = g4
	g9 = 0
	ha = g5
	hb = g6
	goto ae
ah:
	g3 = 0
	bj = d
	bk = g3
	bl = gZ
	bm = g3
	bn = g0
	bo = g1
	bp = g2
	goto j
ai:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	goto ah
bI:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[86])))
	G = Fn3633(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	bP = 110
	if G == 0 {
		e = V
		f = bP
		goto a
	}
	jo = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[88])))
	jp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eJ == 0 {
		goto b5
	}
	jq = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, G, eI)
	a = m.M
	W = jq
b6:
	if W == 0 {
		e = V
		f = bP
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = m.Env.PyObject_IsInstance(m, d, W)
	a = m.M
	if eN == -1 {
		gW = eM
		gX = bP
		gY = W
		goto ai
	}
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if eN == 0 {
		goto b7
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[84])))
	H = Fn3633(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	X = 111
	if H == a8 {
		e = a8
		f = X
		goto a
	}
	ju = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[100])))
	jv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eR == 0 {
		goto b8
	}
	jw = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, H, eQ)
	a = m.M
	bQ = jw
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	if bQ == 0 {
		e = a8
		f = X
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[90])))
	I = Fn3633(m, jz)
	a = m.M
	if I != 0 {
		goto ca
	}
	N = bR
	O = 0
	P = X
	goto d
bJ:
	i9 = m.Env.PyObject_GetAttr(m, F, ej)
	a = m.M
	x = i9
	goto bK
bL:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < en {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = en + 1
cb:
	eo = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eo {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eo + 1
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	er = b + 80
	aI = bL
	bN = bM
	es = 2
	goto bM
bP:
	eG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ac = d
	ad = bO
	ae = aK
	goto i
b5:
	jr = m.Env.PyObject_GetAttr(m, G, eI)
	a = m.M
	W = jr
	goto b6
ao:
	fw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if fv == 0 {
		goto cd
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[101])))
	fy = Fn3644(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fy
	an = 112
	if fy == aO {
		e = aO
		f = an
		goto a
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[90])))
	J = Fn3633(m, j3)
	a = m.M
	if J == 0 {
		e = aO
		f = an
		goto a
	}
	j4 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[93])))
	j5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fA == 0 {
		goto ce
	}
	j6 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, J, fz)
	a = m.M
	z = j6
cf:
	if z == 0 {
		N = J
		O = aO
		P = an
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto aq
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j9 = m.G22
	if j8 == j9 {
		goto cg
	}
	fH = b + 84
	aP = z
	bZ = 0
	fI = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	fJ = Fn3647(m, aP, fH, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	Fn3620(m, bZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		ao = fJ
		goto ci
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cj:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = ka
ci:
	if ao == 0 {
		aT = an
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[94])))
	ap = Fn3647(m, kc, b+84, -2147483646)
	a = m.M
	Fn3620(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if ap == be {
		e = be
		f = an
		goto a
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[95])))
	aQ = m.Env.PyUnicode_Join(m, ke, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	if aQ == 0 {
		gW = be
		gX = an
		gY = ap
		goto ai
	}
	b0 = b + 116
	fR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fR {
		bh = b0
		L = aQ
		goto m
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fS
	if fS != 0 {
		bh = b0
		L = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bh = b0
	L = aQ
m:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = gd
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3771(m, at, b+112, b+108, b+104)
	a = m.M
	ku = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[102])))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if gf == gd {
		goto ck
	}
	kw = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, d, ge)
	a = m.M
	i = kw
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	bi = 0
	if i == bi {
		b9 = bi
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ky = m.G25
	if b5 != ky {
		goto cm
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		gh = b6
		goto cn
	}
	gg = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gg
	gh = gg
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	b7 = gh
	gi = i
co:
	if 1073741823 < b7 {
		goto at
	}
	gj = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kL = m.G5
	if L != kL {
		l = L
		goto cp
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[96])))
	l = kN
cp:
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gk {
		aa = gi
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gk + 1
	kO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aa = kO
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	gl = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kQ
	gm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	kR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = 2
	gn = 25
	gp = 31
	gq = 7
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gs = Fn3760(m, b+80, 4, kR+kS+b8, gm<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gm)>>(uint(b8)%32))&gq|(gr<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gr)>>(uint(b8)%32))&gq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	if gs == 0 {
		b9 = l
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto av
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gx
	kT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3772(m, at, kU, kV, kW)
	a = m.M
	ac = d
	ad = kT
	ae = L
	goto i
b7:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if -1 < jO {
		goto cr
	}
	jP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[102])))
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if fl == 0 {
		goto cs
	}
	jQ = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	bb = jQ
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	if bb != 0 {
		goto cu
	}
	fm = 0
	N = fm
	O = fm
	P = 120
	goto d
b8:
	jx = m.Env.PyObject_GetAttr(m, H, eQ)
	a = m.M
	bQ = jx
	goto b9
ca:
	jA = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[91])))
	jB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eV == 0 {
		goto cv
	}
	jC = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, I, eU)
	a = m.M
	y = jC
cw:
	if y == 0 {
		N = bR
		O = I
		P = X
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	jE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jF = m.G22
	if jE == jF {
		goto cx
	}
	e2 = b + 84
	aL = y
	bU = 0
	e3 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	e4 = Fn3647(m, aL, e2, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4
	Fn3620(m, bU)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e5 {
		ak = e4
		goto cz
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e6
	if e6 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cA:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ak = jG
cz:
	if ak == 0 {
		aT = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jI = m.G22
	if jH == jI {
		goto cB
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aM = Y
	bV = jJ
	fb = b + 84
	fc = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	t = Fn3647(m, aM, fb, fc)
	a = m.M
	Fn3620(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if t == al {
		e = al
		f = X
		goto a
	}
	jK = m.G12
	if t == jK {
		goto az
	}
	jL = m.G11
	if t == jL {
		goto az
	}
	jM = m.G5
	if t != jM {
		goto cD
	}
az:
	jN = m.G12
	fv = base.B2i32(t == jN)
	goto ao
cv:
	jD = m.Env.PyObject_GetAttr(m, I, eU)
	a = m.M
	y = jD
	goto cw
cx:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eY {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY + 1
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eZ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eZ + 1
cF:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	e2 = b + 80
	aL = bS
	bU = bT
	e3 = 2
	goto cy
cB:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7 + 1
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	aM = ba
	bV = a9
	fb = b + 80
	fc = 2
	goto cC
cD:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fh <= fi {
		fv = fi
		goto ao
	}
	gZ = fh
	g0 = 0
	g1 = X
	g2 = t
	goto ah
cr:
	Z = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aN = 0
	bc = 122
	if Z == aN {
		e = aN
		f = bc
		goto a
	}
	jS = m.G5
	if Z != jS {
		goto cI
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 54818
	jT = m.G4
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, fn+104551, b)
	a = m.M
	N = 0
	O = aN
	P = bc
	goto d
cs:
	jR = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	bb = jR
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = d
	j = bb
	goto c
cI:
	fo = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[104])))
	jX = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[105])))
	am = m.Env.PyUnicode_Replace(m, Z, jW, jX, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	if am == 0 {
		e = aN
		f = bc
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	fr = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[106])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[105])))
	bW = m.Env.PyUnicode_Replace(m, am, jY, jZ, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if bW == 0 {
		e = aN
		f = bc
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	k = d
	j = bW
	goto c
cd:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[92])))
	fT = Fn3633(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fT
	aq = 114
	if fT == 0 {
		e = al
		f = aq
		goto a
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[90])))
	K = Fn3633(m, ki)
	a = m.M
	if K == 0 {
		e = al
		f = aq
		goto a
	}
	kj = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[93])))
	kk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fV == 0 {
		goto cJ
	}
	kl = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, K, fU)
	a = m.M
	A = kl
cK:
	if A == 0 {
		g4 = K
		g5 = al
		g6 = aq
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = m.G22
	if kn == ko {
		goto cL
	}
	f2 = b + 84
	aR = A
	b3 = 0
	f3 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	f4 = Fn3647(m, aR, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	Fn3620(m, b3)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f5 {
		ar = f4
		goto cN
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cO:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ar = kp
cN:
	if ar == 0 {
		aT = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[94])))
	as = Fn3647(m, kr, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto aG
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	if as == bg {
		e = bg
		f = aq
		goto a
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[95])))
	b4 = m.Env.PyUnicode_Join(m, kt, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	if b4 == 0 {
		e = bg
		f = aq
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bh = b + 120
	L = b4
	goto m
ce:
	j7 = m.Env.PyObject_GetAttr(m, J, fz)
	a = m.M
	z = j7
	goto cf
cg:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fD + 1
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fE {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fE + 1
cQ:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	fH = b + 80
	aP = bX
	bZ = bY
	fI = 2
	goto ch
cJ:
	km = m.Env.PyObject_GetAttr(m, K, fU)
	a = m.M
	A = km
	goto cK
cL:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fY {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fY + 1
cR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fZ + 1
cS:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	f2 = b + 80
	aR = b1
	b3 = b2
	f3 = 2
	goto cM
ck:
	kx = m.Env.PyObject_GetAttr(m, d, ge)
	a = m.M
	i = kx
	goto cl
n:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3620(m, kX)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	Fn3620(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3620(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	kZ = m.G4
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = Fn3773(m, at, k0)
	a = m.M
	if k1 != 0 {
		goto cT
	}
	gQ = 116
cU:
	ce = 0
	cf = gQ
	cg = bi
aK:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3772(m, at, lb, lc, ld)
	a = m.M
	gR = ce
	gS = L
	gT = 0
	gU = cf
	gV = cg
	goto bQ
cm:
	kz = m.G24
	if b5 != kz {
		goto cV
	}
	kA = m.G24
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aS = kC
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		goto cW
	}
	b9 = i
	goto n
cV:
	kD = m.G23
	if b5 == kD {
		kE = m.G23
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aS = kG
		goto aL
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[107])))
	kJ = m.Env.PyObject_Format(m, i, kI)
	a = m.M
	aS = kJ
	goto aL
cW:
	kK = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = kK
	gi = aS
	goto co
cT:
	gy = m.G1
	gz = 116
	Fn3641(m, gy+49047, gz, gy+1694)
	a = m.M
	Fn3757(m, at, b+124, b+120, b+gz)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k3 = m.G25
	if k2 != k3 {
		goto cX
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		ab = d
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
	ab = d
aM:
	gC = 118
	gD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[104])))
	k5 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[105])))
	au = m.Env.PyUnicode_Replace(m, ab, k4, k5, int32(-1))
	a = m.M
	if au != 0 {
		goto cY
	}
	ce = 0
	cf = gC
	cg = ab
	goto aK
cX:
	gB = m.Env.PyObject_Str(m, d)
	a = m.M
	if gB != 0 {
		ab = gB
		goto aM
	}
	gQ = 118
	goto cU
cY:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto aN
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	gG = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[106])))
	k7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[105])))
	gH = m.Env.PyUnicode_Replace(m, au, k6, k7, int32(-1))
	a = m.M
	if gH == 0 {
		ce = au
		cf = gC
		cg = bi
		goto aK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gI {
		goto aO
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gJ
	if gJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gO {
		goto aR
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gP
	if gP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3772(m, at, k8, k9, la)
	a = m.M
	ac = d
	ad = gH
	ae = L
	goto i
}
func Fn5783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g8, b, cw, g9, aX, cx, bD, cy, bE, cz, ha, hb, bF, cA, bG, cB int32
	var aY, hc, hd, he, hf, hg, cC, bH, bI, cD, hh, cE, cF, bJ, ag, ah int32
	var hi, hj, hk, hl, cG, c, d, J, hm, cH, hn, cI, ho, hp, E, cJ int32
	var ai, hq, cK, hr, cL, hs, ht, cM, hu, hv, hw, hx, cN, cO, bK, cP int32
	var g, cQ, cR, cS, cT, as, cU, hy, hz, cV, hA, hB, hC, s, aZ, a0 int32
	var hD, cW, hE, hF, hG, at, cX, hH, hI, cY, hJ, cZ, c0, c1, c2, P int32
	var Q, c3, hK, hL, bL, bM, c4, c5, hM, a1, a2, au, bN, bO, aj, c6 int32
	var c7, c8, c9, bP, a3, K, L, hN, R, da, db, F, dc, dd, de, hO int32
	var hP, B, df, dg, dh, di, hQ, hR, hS, hT, dj, dk, dl, dm, dn, do int32
	var hU, hV, bQ, dp, dq, dr, ds, C, dt, du, av, hW, bR, hX, hY, dv int32
	var dw, dx, dy, hZ, dz, h, h0, dA, h1, h2, S, dB, dC, h3, h4, dD int32
	var dE, dF, dG, dH, dI, bS, ak, dJ, h5, h6, al, dK, dL, dM, dN, bT int32
	var h7, h8, am, dO, dP, dQ, dR, a4, dS, h9, dT, dU, dV, dW, ia, ib int32
	var dX, f, dY, dZ, a5, a6, d0, ic, id, N, ie, ig, aw, ax, d1, d2 int32
	var bU, bV, d3, d4, T, a7, ay, a8, e, d5, d6, a9, ba, bb, d7, ih int32
	var d8, ii, d9, ij, ik, w, az, ea, eb, bW, ec, il, im, bX, U, ed int32
	var bY, ee, ef, eg, eh, in, io, x, ip, iq, G, ir, is, bc, bZ, ei int32
	var ej, ek, el, aA, em, b0, en, aB, eo, ep, eq, er, es, et, eu, bd int32
	var ev, it, iu, i, ew, ex, iv, b1, ey, b2, b3, b4, aC, H, ez, eA int32
	var eB, eC, iw, ix, iy, iz, iA, b5, eD, eE, iB, b6, iC, iD, iE, eF int32
	var be, iF, iG, iH, iI, iJ, aD, eG, eH, eI, eJ, eK, eL, eM, b7, iK int32
	var iL, iM, b8, b9, iN, iO, eN, eO, iP, iQ, eP, iR, iS, iT, V, ca int32
	var iU, iV, O, iW, eQ, iX, eR, iY, iZ, D, eS, eT, i0, i1, an, ao int32
	var eU, eV, cb, cc, eW, eX, W, aE, bf, bg, eY, ap, eZ, e0, cd, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, i2, i3, fb, i4, i5, i6, X int32
	var fc, i7, i8, ce, fd, fe, ff, fg, cf, fh, fi, fj, y, fk, fl, i9 int32
	var ja, fm, aq, fn, fo, fp, fq, fr, jb, jc, fs, ft, fu, fv, fw, jd int32
	var je, jf, fx, fy, jg, jh, ji, jj, fz, fA, jk, jl, fB, ar, fC, fD int32
	var fE, fF, fG, jm, jn, fH, fI, fJ, fK, fL, jo, jp, jq, fM, fN, jr int32
	var js, jt, ju, fO, fP, jv, jw, jx, fQ, jy, jz, jA, jB, fR, fS, fT int32
	var jC, jD, jE, fU, jF, fV, jG, jH, fW, jI, fX, cg, jJ, aF, fY, jK int32
	var jL, z, fZ, f0, f1, f2, jM, f3, f4, jN, jO, A, f5, ch, f6, f7 int32
	var f8, jP, jQ, jR, f9, ga, jS, jT, jU, jV, jW, jX, jY, jZ, gb, j0 int32
	var j1, j2, j3, j4, gc, gd, I, aG, aH, j5, j6, aI, ge, gf, gg, gh int32
	var ci, gi, gj, gk, aJ, gl, gm, t, u, v, aK, aL, gn, gp, gq, cj int32
	var ck, aM, bh, cl, cm, cn, bi, bj, bk, gr, gs, Y, bl, gt, gu, gv int32
	var gw, gx, gy, gz, co, aN, cp, cq, cr, cs, ct, cu, gA, gB, aO, aP int32
	var aQ, aR, aS, aT, aU, j, k, r, l, n, o, p, q, bm, gC, gD int32
	var bn, gE, gF, bo, gG, gH, bp, gI, gJ, gK, cv, bq, br, bs, bt, bu int32
	var bv, bw, bx, gL, gM, Z, aa, ab, ac, ad, ae, af, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, by, gZ, g0, bz, g1, g2, aV, bA int32
	var j7, j8, j9, bB, g3, g4, bC, g5, g6, g7, aW int32
	var ka int64
	_, _, _, _, _, _, _ = he, hG, jf, jq, jx, jE, j9
	g8 = m.G0
	b = g8 - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cw = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g9
	ka = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ka
	if l3 == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto f
	}
	if aX == 0 {
		goto P
	}
	cx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto Q
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 61283
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 21106
	hc = m.G13
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, aY+104387, b+80)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bC == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
p:
	g7 = m.G1
	Fn5516(m, g7+61243, 1604, g7+2659)
	a = m.M
	aW = 0
h:
	m.G0 = b + 192
	return aW
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == 0 {
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA + 61283
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA + 21106
	j7 = m.G13
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bA+104387, b+112)
	a = m.M
	goto f
a1:
	aV = ag + 2
	goto c
a2:
	aV = ag + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	hm = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[110])))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if cI == J {
		goto a3
	}
	ho = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, d, cH)
	a = m.M
	E = ho
a4:
	cJ = 0
	if E != 0 {
		goto a5
	}
	ai = 0
	j = ai
	k = ai
	r = 1613
	l = ai
	n = ai
	o = cJ
	p = ai
	q = ai
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bm == 0 {
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gC {
		goto q
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gD
	if gD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bn == 0 {
		goto r
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gE {
		goto r
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gF
	if gF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bo == 0 {
		goto s
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gG {
		goto s
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gH
	if gH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bp == 0 {
		goto t
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gI {
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ
	if gJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	gK = m.G1
	Fn5516(m, gK+61243, r, gK+2659)
	a = m.M
	cv = 0
	if l == cv {
		Z = j
		aa = k
		ab = n
		ac = o
		ad = p
		ae = q
		af = cv
		goto u
	}
	bq = j
	br = k
	bs = l
	bt = n
	bu = o
	bv = p
	bw = q
	bx = cv
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gL {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gM
	if gM != 0 {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	Z = bq
	aa = br
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
u:
	if ab == 0 {
		goto v
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gN {
		goto v
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO
	if gO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if aa == 0 {
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gP {
		goto w
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		goto y
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto y
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gV {
		goto z
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW
	if gW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gX {
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gY
	if gY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by == 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gZ {
		goto B
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g0
	if g0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bz == 0 {
		aW = af
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g1 {
		aW = af
		goto h
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g2
	if g2 != 0 {
		aW = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aW = af
	goto h
R:
	cC = (2 - l2) & 3
	if cC == 0 {
		bJ = l2
		goto a7
	}
	bH = l2
	bI = b + 136 + l2<<2
	cD = cC
a8:
	hh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hh == 0 {
		aV = bH
		goto c
	}
	cE = bH + 1
	cF = cD + -1
	if cF != 0 {
		bH = cE
		bI = bI + 4
		cD = cF
		goto a8
	}
	bJ = cE
a7:
	if uint32(l2+1) < 3 {
		goto i
	}
	ag = bJ
	ah = b + 136 + bJ<<2
a9:
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hi == 0 {
		aV = ag
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hj != 0 {
		goto ba
	}
	aV = ag + 1
	goto c
aY:
	hf = m.G1
	hg = Fn5653(m, l3, cx, b+144, b+136, l2, aX, hf+61283)
	a = m.M
	if hg < 0 {
		goto f
	}
	goto R
P:
	if l2 != 2 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	goto i
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cz {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cz + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	ha = m.G1
	hb = Fn5653(m, l3, cx, b+144, b+136, l2, aX, ha+61283)
	a = m.M
	if hb < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto R
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cy {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cy + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	goto Q
ba:
	hk = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hk == 0 {
		goto a1
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hl == 0 {
		goto a2
	}
	cG = ag + 4
	if cG != 2 {
		ag = cG
		ah = ah + 16
		goto a9
	}
	goto i
a3:
	hp = m.Env.PyObject_GetAttr(m, d, cH)
	a = m.M
	E = hp
	goto a4
a5:
	hq = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[111])))
	hr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hr)+64))
	if cL == 0 {
		goto bf
	}
	hs = m.G1
	ht = m.Env.Py_EnterRecursiveCall(m, hs+8445)
	a = m.M
	if ht != 0 {
		goto S
	}
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, E, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM != 0 {
		g = cM
		goto T
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu != 0 {
		goto S
	}
	hv = m.G1
	hw = m.G18
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.Env.PyErr_SetString(m, hx, hv+40250)
	a = m.M
S:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cP = cN
bg:
	gw = E
	gx = 1613
	gy = 0
	gz = cP
bh:
	co = 0
	aN = gw
	cp = co
	cq = gx
	cr = gy
	cs = co
	ct = gz
	cu = co
U:
	gA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gA {
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gB
	if gB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = cp
	aP = cq
	aQ = ct
	aR = cr
	aS = cJ
	aT = cs
	aU = cu
j:
	j = aU
	k = aO
	r = aP
	l = aQ
	n = aR
	o = aS
	p = aT
	q = 0
	goto a
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cS = 0
	cT = m.Env.PyList_New(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT != 0 {
		goto bi
	}
	as = 0
	j = as
	k = as
	r = 1614
	l = g
	n = cS
	o = as
	p = as
	q = as
	goto a
bf:
	cO = 0
	bK = m.Env.PyObject_Call(m, E, cK, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bK
	if bK != 0 {
		g = bK
		goto T
	}
	cP = cO
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hy = m.G10
	hz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[112])))
	if cU == hy {
		goto bj
	}
	hA = m.G38
	if cU != hA {
		goto bk
	}
bj:
	hB = Fn5674(m, d, cV)
	a = m.M
	s = hB
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	aZ = 1616
	a0 = 0
	if s == a0 {
		cj = aZ
		ck = a0
		goto C
	}
	hD = m.G5
	if s != hD {
		goto bm
	}
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cW + 14935
	hE = m.G4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, cW+104551, b)
	a = m.M
	at = 0
	j = at
	k = at
	r = aZ
	l = g
	n = a0
	o = at
	p = at
	q = at
	goto a
bk:
	hC = m.Env.PyObject_GetItem(m, d, cV)
	a = m.M
	s = hC
	goto bl
k:
	gt = 0
	if Y == gt {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	gw = aj
	gx = bl
	gy = gt
	gz = g
	goto bh
X:
	gr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gr {
		Y = bi
		bl = bj
		goto k
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gs
	if gs != 0 {
		Y = bi
		bl = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	Y = bi
	bl = bj
	goto k
Y:
	if cn == 0 {
		Y = cl
		bl = cm
		goto k
	}
	bi = cl
	bj = cm
	bk = cn
	goto X
l:
	cl = R
	cm = bh
	cn = F
	goto Y
C:
	aM = 0
	j = aM
	k = aM
	r = cj
	l = g
	n = ck
	o = aM
	p = aM
	q = aM
	goto a
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hH = m.G10
	hI = m.G1
	if cX == hH {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[113])))
	hJ = m.G38
	if cX != hJ {
		goto bo
	}
bn:
	cZ = m.Env.PyDict_Size(m, s)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c0 <= 1073741823 {
		goto bp
	}
	au = s
	bN = 1
	bO = cZ
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	if au == 0 {
		cj = aZ
		ck = a0
		goto C
	}
	aj = au
	c6 = bN
	c7 = bO
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	bP = b + 148
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	K = a3
	L = a3
ab:
	hN = Fn5673(m, aj, c7, b+184, b+176, b+180, c6)
	a = m.M
	switch hN + 1 {
	case 0:
		cl = K
		cm = 1616
		cn = L
		goto Y
	case 1:
		goto br
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if L == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	B = m.Env.PyObject_VectorcallMethod(m, hP, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dh
	di = 1617
	if B == dh {
		bh = di
		goto l
	}
	hQ = m.G12
	if B == hQ {
		goto ad
	}
	hR = m.G11
	if B == hR {
		goto ad
	}
	hS = m.G5
	if B != hS {
		goto bt
	}
ad:
	hT = m.G12
	dk = base.B2i32(B == hT)
bu:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dn
	if dk == dn {
		K = R
		L = F
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bQ = m.Env.PyObject_VectorcallMethod(m, hV, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto af
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = 1615
	if bQ == dr {
		bh = ds
		goto l
	}
	C = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	if C == 0 {
		bh = ds
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = R
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hW = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if hW <= bR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bR + 1
	hX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(hX+bR<<2))) = C
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	K = R
	L = F
	goto ab
ag:
	aj = P
	c6 = c2
	c7 = 0
	goto bq
bo:
	if cY == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c2 = 0
	P = m.Env.PyObject_VectorcallMethod(m, cY, b+144, int32(-2147483647), c2)
	a = m.M
	if P != 0 {
		goto bB
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	j = Q
	k = Q
	r = aZ
	l = g
	n = Q
	o = Q
	p = Q
	q = Q
	goto a
bp:
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + c1
	au = s
	bN = c1
	bO = cZ
	goto Z
m:
	au = a1
	bN = 0
	bO = a2
	goto Z
bA:
	hM = m.Env.PyObject_GetIter(m, s)
	a = m.M
	a1 = hM
	a2 = 0
	goto m
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hK = m.G32
	if c3 == hK {
		goto ag
	}
	hL = m.G37
	if c3 == hL {
		goto ag
	}
	bL = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bM = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		a1 = bL
		a2 = bM
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		a1 = bL
		a2 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	a1 = bL
	a2 = bM
	goto m
br:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	Fn5484(m, L)
	a = m.M
	Fn5484(m, K)
	a = m.M
	hZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[116])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dA == 0 {
		goto bC
	}
	h1 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	S = h1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	dB = 1619
	if S == 0 {
		cj = dB
		ck = h
		goto C
	}
	dC = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[117])))
	dD = Fn5679(m, S, h4)
	a = m.M
	if dD < dC {
		a9 = dC
		ba = dB
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dG
	if dD == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
bF:
	bS = 0
	ak = m.Env.PyList_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if ak == bS {
		gp = bS
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	dJ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	al = m.Env.PyObject_VectorcallMethod(m, h6, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if al == bT {
		gp = bT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	am = m.Env.PyObject_VectorcallMethod(m, h8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	dS = 1620
	if am == a4 {
		a9 = a4
		ba = dS
		goto n
	}
	h9 = m.Env.PyList_Extend(m, h, am)
	a = m.M
	if h9 == -1 {
		a9 = a4
		ba = dS
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
bG:
	dW = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	dX = 0
	f = m.Env.PyObject_VectorcallMethod(m, ib, b+144, int32(-2147483646), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if f != 0 {
		goto bH
	}
	a5 = 0
	j = a5
	k = a5
	r = 1621
	l = g
	n = h
	o = a5
	p = dX
	q = a5
	goto a
bt:
	dj = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dj < 0 {
		bh = di
		goto l
	}
	dk = dj
	goto bu
by:
	hY = m.Env.PyList_Append(m, av, C)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if hY == 0 {
		goto bz
	}
	bi = R
	bj = 1614
	bk = F
	goto X
bC:
	h2 = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	S = h2
	goto bD
aj:
	gq = 0
	aN = c
	cp = gp
	cq = 1620
	cr = h
	cs = gq
	ct = g
	cu = gq
	goto U
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ec {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ec + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	bX = 0
	U = m.Env.PyObject_VectorcallMethod(m, im, b+144, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ed {
		goto H
	}
	bY = ed + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		ef = bY
		goto bK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bK:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eh
	if U == eh {
		goto o
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[122])))
	x = Fn5784(m, U, io)
	a = m.M
	if x == 0 {
		goto o
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[123])))
	G = Fn5784(m, U, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G == 0 {
		goto aq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(G)+4))
	is = m.G22
	if ir == is {
		goto bL
	}
	aA = G
	em = bP
	b0 = 0
	en = -2147483648
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	aB = Fn5509(m, aA, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn5484(m, b0)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eo {
		goto ar
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ep
	if ep != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	if aB == eq {
		goto aq
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto at
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5691(m, bd, b+168, b+164, b+160)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	i = m.Env.PyObject_VectorcallMethod(m, iu, b+144, int32(-2147483646), int32(0))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if i != 0 {
		goto bO
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn5484(m, iv)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	ey = m.G1
	Fn5516(m, ey+61243, 1624, ey+2659)
	a = m.M
	Fn5668(m, bd, b+188, b+176, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	aC = m.Env.PyTuple_FromArray(m, b+144, int32(3))
	a = m.M
	if aC == b1 {
		goto I
	}
	H = Fn5552(m, x, aC)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	if H == 0 {
		goto I
	}
	iw = m.G12
	if H == iw {
		goto ax
	}
	ix = m.G11
	if H == ix {
		goto ax
	}
	iy = m.G5
	if H != iy {
		goto bP
	}
ax:
	iz = m.G12
	b5 = base.B2i32(H == iz)
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto ay
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 < 0 {
		goto I
	}
	if b5 != 0 {
		goto bR
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5541(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
I:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5689(m, bd, iC, iD, iE)
	a = m.M
	eF = 0
	j = b1
	k = f
	r = az
	l = g
	n = h
	o = eF
	p = e
	q = eF
	goto a
az:
	bW = 0
	j = bW
	k = f
	r = ea
	l = g
	n = h
	o = bW
	p = eb
	q = bW
	goto a
bS:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d7
	ih = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[125])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d9 == d7 {
		goto bT
	}
	ij = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	w = ij
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	az = 1623
	if w != 0 {
		goto bI
	}
	ea = az
	eb = e
	goto az
n:
	bb = 0
	j = bb
	k = a9
	r = ba
	l = g
	n = h
	o = bb
	p = bb
	q = bb
	goto a
bH:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	d0 = 1622
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[126])))
	N = Fn5503(m, id)
	a = m.M
	if N == a6 {
		ea = d0
		eb = a6
		goto az
	}
	ie = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ig = m.G22
	if ie == ig {
		goto bV
	}
	T = N
	a7 = -2147483647
	ay = 0
	a8 = bP
J:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	e = Fn5509(m, T, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	Fn5484(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	if e != 0 {
		goto bS
	}
	a9 = f
	ba = d0
	goto n
bV:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1 + 1
bW:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
bX:
	bU = 2
	bV = b + 144
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d3 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d4
	if d4 != 0 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	T = aw
	a7 = bU
	ay = ax
	a8 = bV
	goto J
bT:
	ik = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	w = ik
	goto bU
o:
	gn = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = gn
	p = e
	q = gn
	goto a
d:
	j = i
	k = f
	r = aK
	l = g
	n = h
	o = 0
	p = e
	q = aL
	goto a
aB:
	b8 = 0
	b9 = 1632
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[127])))
	eN = m.Env.PySequence_Contains(m, d, iO)
	a = m.M
	if eN < b8 {
		aK = b9
		aL = b8
		goto d
	}
	if eN != 1 {
		goto aC
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iP = m.G10
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[127])))
	if eO == iP {
		goto bY
	}
	iR = m.G38
	if eO != iR {
		goto bZ
	}
bY:
	iS = Fn5674(m, d, eP)
	a = m.M
	V = iS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	if V == 0 {
		aK = b9
		aL = b8
		goto d
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[128])))
	O = Fn5503(m, iV)
	a = m.M
	if O == ca {
		aK = b9
		aL = ca
		goto d
	}
	iW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[129])))
	iX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eR == 0 {
		goto b1
	}
	iY = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	D = iY
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto b3
	}
	aN = O
	cp = f
	cq = 1632
	cr = h
	cs = e
	ct = g
	cu = i
	goto U
bR:
	Fn5484(m, b2)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	Fn5484(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn5484(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	iK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5689(m, bd, iK, iL, iM)
	a = m.M
	goto aB
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eM = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = eM
	p = e
	q = eM
	goto a
bL:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ei + 1
b4:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto aD
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	aA = bc
	em = b + 144
	b0 = bZ
	en = 1
	goto bM
bO:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = be
	iF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5484(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	iG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5484(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	iH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5484(m, iH)
	a = m.M
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[130])))
	aD = Fn5552(m, x, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if aD == 0 {
		aK = az
		aL = be
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aF
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aB
bP:
	iA = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	b5 = iA
	goto bQ
K:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fk + 1
b6:
	fl = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fm = 0
	aq = m.Env.PyObject_VectorcallMethod(m, ja, b+144, int32(-2147483646), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto aG
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	fq = 1637
	if aq == fp {
		t = f
		u = fq
		v = fm
		goto b
	}
	fr = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[132])))
	fs = Fn5679(m, aq, jc)
	a = m.M
	if fs < fr {
		t = f
		u = fq
		v = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ft {
		goto aH
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fu
	if fu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	if fs == fv {
		goto b7
	}
	if i != 0 {
		goto b8
	}
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw + 64835
	jd = m.G35
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fw+5851, b+64)
	a = m.M
	fx = 0
	j = fx
	k = f
	r = 1638
	l = g
	n = h
	o = y
	p = e
	q = fx
	goto a
aC:
	fh = m.G12
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < fi {
		y = fh
		goto K
	}
	fj = m.G12
	*(*int32)(unsafe.Add(a, uint32(fj))) = fi + 1
	y = fj
	goto K
bZ:
	iT = m.Env.PyObject_GetItem(m, d, eP)
	a = m.M
	V = iT
	goto b0
b1:
	iZ = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	D = iZ
	goto b2
b3:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	i0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i1 = m.G22
	if i0 == i1 {
		goto b9
	}
	W = D
	aE = 0
	bf = -2147483648
	bg = bP
L:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	ap = Fn5509(m, W, bg, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn5484(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto aJ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	e1 = 1632
	if ap == cd {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = cd
		aT = e
		aU = i
		goto j
	}
	e2 = 0
	e3 = Fn5703(m, V, ap)
	a = m.M
	if e3 < e2 {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = e2
		aT = e
		aU = i
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto aL
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e7
	if e7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	if e3 == e8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
ca:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i2 = m.G10
	i3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[127])))
	if fa == i2 {
		goto cb
	}
	i4 = m.G38
	if fa != i4 {
		goto cc
	}
cb:
	i5 = Fn5674(m, d, fb)
	a = m.M
	X = i5
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	fc = 1633
	if X != 0 {
		goto ce
	}
	aO = f
	aP = fc
	aQ = g
	aR = h
	aS = 0
	aT = e
	aU = i
	goto j
b9:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eU + 1
cf:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	cb = 1
	cc = b + 144
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	W = ao
	aE = an
	bf = cb
	bg = cc
	goto L
cc:
	i6 = m.Env.PyObject_GetItem(m, d, fb)
	a = m.M
	X = i6
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, i8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aM
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cf
	if ce == cf {
		aK = fc
		aL = cf
		goto d
	}
	y = ce
	goto K
b:
	j = i
	k = t
	r = u
	l = g
	n = h
	o = y
	p = e
	q = v
	goto a
M:
	ju = m.G5
	if f == ju {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fO + 1
ci:
	if i != 0 {
		goto cj
	}
	fP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP + 64835
	jv = m.G35
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, fP+5851, b+32)
	a = m.M
	fQ = 0
	j = fQ
	k = f
	r = 1645
	l = g
	n = h
	o = y
	p = e
	q = fQ
	goto a
b7:
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fz {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fz + 1
ck:
	fA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fB = 0
	ar = m.Env.PyObject_VectorcallMethod(m, jl, b+144, int32(-2147483646), fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aO
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = 1639
	if ar == fE {
		t = f
		u = fF
		v = fB
		goto b
	}
	fG = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[134])))
	fH = Fn5679(m, ar, jn)
	a = m.M
	if fH < fG {
		t = f
		u = fF
		v = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aP
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fK
	if fH == fK {
		goto M
	}
	if i != 0 {
		goto cl
	}
	fL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL + 64835
	jo = m.G35
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_Format(m, jp, fL+5851, b+48)
	a = m.M
	fM = 0
	j = fM
	k = f
	r = 1640
	l = g
	n = h
	o = y
	p = e
	q = fM
	goto a
b8:
	fy = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[135])))
	ji = m.G11
	jj = m.Env.PyObject_SetItem(m, i, jh, ji)
	a = m.M
	if fy <= jj {
		goto M
	}
	t = f
	u = 1638
	v = fy
	goto b
cl:
	fN = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[135])))
	jt = m.Env.PyObject_SetItem(m, i, js, y)
	a = m.M
	if fN <= jt {
		goto M
	}
	t = f
	u = 1640
	v = fN
	goto b
aQ:
	t = f
	u = 1645
	v = gm
	goto b
e:
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gl + 1
cm:
	bq = i
	br = f
	bs = g
	bt = h
	bu = y
	bv = e
	bw = aJ
	bx = i
	goto a6
aR:
	if gc == 0 {
		goto cn
	}
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gd + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	aH = e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, j6, b+144, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	if aI == ci {
		gm = ci
		goto aQ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gi {
		goto aU
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gj
	if gj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gk
	aJ = gk
	goto e
ch:
	if i != 0 {
		goto cq
	}
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT + 64835
	jC = m.G35
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, fT+5851, b+16)
	a = m.M
	fU = 0
	jF = m.G5
	j = fU
	k = jF
	r = 1646
	l = g
	n = h
	o = y
	p = e
	q = fU
	goto a
cj:
	jy = m.G12
	if e == jy {
		goto aV
	}
	jz = m.G11
	if e == jz {
		goto aV
	}
	jA = m.G5
	if e != jA {
		goto cr
	}
aV:
	jB = m.G12
	gc = base.B2i32(e == jB)
	goto aR
cr:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fR <= fS {
		gc = fS
		goto aR
	}
	gm = fR
	goto aQ
cq:
	fV = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[135])))
	fW = m.Env.PySequence_Contains(m, i, jH)
	a = m.M
	jI = m.G5
	if !(fV <= fW) {
		t = jI
		u = 1646
		v = fV
		goto b
	}
	if fW != 0 {
		aJ = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cs:
	cg = 1647
	jJ = m.G5
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		t = jJ
		u = cg
		v = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	fY = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	z = m.Env.PyObject_VectorcallMethod(m, jL, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aX:
	jM = m.G5
	if z == 0 {
		t = jM
		u = cg
		v = 0
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3 + 1
ct:
	f4 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	A = m.Env.PyObject_VectorcallMethod(m, jO, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	f5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if f5 < 1073741824 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	jP = m.G5
	if A != 0 {
		goto cv
	}
	aO = jP
	aP = cg
	aQ = g
	aR = h
	aS = y
	aT = e
	aU = i
	goto j
cu:
	ch = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f7 = ch
cx:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f8
	if f8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto N
cw:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6
	goto cx
cv:
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[132])))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = Fn5679(m, A, jR)
	a = m.M
	jS = m.G5
	if !(f9 <= ga) {
		t = jS
		u = 1648
		v = A
		goto b
	}
	if ga == 0 {
		goto cy
	}
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[135])))
	jV = m.G11
	jW = m.Env.PyObject_SetItem(m, i, jU, jV)
	a = m.M
	jX = m.G5
	if 0 <= jW {
		aJ = A
		goto e
	}
	t = jX
	u = 1649
	v = A
	goto b
cy:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[134])))
	gb = Fn5679(m, A, jZ)
	a = m.M
	j0 = m.G5
	if !(0 <= gb) {
		t = j0
		u = 1650
		v = A
		goto b
	}
	if gb == 0 {
		aJ = A
		goto e
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[135])))
	j3 = m.Env.PyObject_SetItem(m, i, j2, y)
	a = m.M
	j4 = m.G5
	if 0 <= j3 {
		aJ = A
		goto e
	}
	t = j4
	u = 1651
	v = A
	goto b
cn:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		t = f
		u = 1645
		v = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
O:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aH = I
	goto cp
cz:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	if aG == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto O
}
func Fn8495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fa, kz, b, ed, cX, fb, ee, fc, ef, fd, eg, fe, eh, ff, ei, fg int32
	var ej, kA, kB, ek, fh, el, fi, em, fj, en, fk, eo, fl, cY, kC, kD int32
	var kE, ep, kF, kG, fm, eq, fn, er, kH, fo, fp, es, bd, be, kI, kJ int32
	var kK, kL, fq, e, fr, kM, kN, L, bf, kO, fs, kP, ft, kQ, et, kR int32
	var cC, fu, fv, kS, kT, kU, kV, kW, fw, N, kX, kY, eu, ev, fx, fy int32
	var fz, fA, fB, bg, cD, fC, fD, J, fE, fF, fG, fH, kZ, bh, k0, k1 int32
	var k2, k3, fI, fJ, k4, fK, fL, fM, fN, k5, ew, k6, cE, fO, fP, k7 int32
	var k8, k9, la, lb, fQ, O, lc, fR, ld, fS, le, lf, P, lg, fT, fU int32
	var lh, li, ex, ey, fV, fW, fX, fY, cF, bi, fZ, f0, ez, cZ, f1, f2 int32
	var f3, f4, lj, lk, f5, ll, f6, eA, lm, f7, ln, f8, lo, f9, lp, lq int32
	var ax, lr, eB, ls, ga, gb, lt, gc, lu, eC, lv, cG, gd, ge, lw, lx int32
	var ly, lz, lA, gf, Q, lB, gg, lC, gh, lD, lE, B, lF, C, gi, gj int32
	var lG, gk, gl, ay, gm, gn, gp, gq, eD, lH, bj, gr, gs, gt, gu, gv int32
	var gw, gx, gy, av, lI, lJ, eE, eF, gz, gA, gB, gC, az, gD, gE, bk int32
	var lK, aA, gF, c0, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, c1, gQ int32
	var gR, gS, gT, R, lL, lM, gU, lN, gV, gW, lO, D, gX, eG, lP, lQ int32
	var gY, gZ, c2, g0, f, g1, lR, eH, lS, cH, g2, g3, lT, lU, lV, g4 int32
	var S, lW, lX, eI, eJ, g5, g6, g7, g8, g9, ha, bl, cI, hb, eK, hc int32
	var hd, he, hf, c3, hg, aw, lY, lZ, hh, hi, eL, hj, l4, hk, eM, hl int32
	var h, hm, g, hn, d, bm, l5, eN, ho, l6, l7, cJ, l8, hp, l9, hq int32
	var ma, mb, bn, hr, hs, c4, eO, mc, md, me, ht, hu, mf, mg, v, hv int32
	var hw, hx, mh, mi, hy, hz, hA, hB, hC, c5, bo, mj, hD, cK, mk, eP int32
	var c6, c7, c8, hE, i, c9, cL, bp, j, aB, o, aC, p, aD, c, aE int32
	var q, aF, k, aG, n, aH, T, aI, ml, mm, hF, mn, eQ, hG, eR, hH int32
	var eS, hI, eT, hJ, hK, mo, mp, mq, hL, hM, hN, hO, mr, da, hP, hQ int32
	var eU, db, ms, hR, mt, mu, r, dc, hS, mv, mw, hT, hU, dd, hV, mx int32
	var hW, eV, hX, hY, cM, my, mz, mA, mB, hZ, h0, mC, mD, mE, de, h1 int32
	var eW, h2, eX, h3, h4, cN, cO, h5, h6, w, h7, h8, mF, eY, aJ, cP int32
	var mG, mH, h9, ia, ib, ic, id, l, t, ie, ig, ih, ii, ij, ik, il int32
	var im, mI, mJ, bq, eZ, in, io, ip, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var iq, ir, mS, br, x, is, it, E, mT, e0, iu, mU, mV, K, iv, iw int32
	var ix, iy, iz, mW, aK, iA, mX, mY, u, iB, iC, iD, iE, iF, iG, mZ int32
	var m0, iH, iI, df, iJ, m1, iK, e1, iL, iM, cQ, m2, m3, m4, m5, iN int32
	var iO, iP, m6, m7, m8, dg, iQ, e2, iR, e3, iS, iT, cR, cS, iU, iV int32
	var y, iW, iX, m9, e4, aL, cT, na, nb, iY, iZ, i0, i1, i2, s, z int32
	var i3, i4, i5, i6, nc, nd, ne, nf, i7, i8, i9, dh, ja, ng, nh, jb int32
	var di, jc, ni, nj, e5, aM, jd, je, jf, nk, jg, jh, nl, nm, nn, dj int32
	var ji, jj, jk, no, jl, jm, np, nq, nr, bs, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, jn, jo, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, jp, jq, aN, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, jr, js, jt, ju, e6, e7 int32
	var e8, e9, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ int32
	var jK, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, jL, jM, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, jN, jO, jP, F, G, H, I, a2 int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, jQ, A, a3, a4 int32
	var a5, a6, cB, a7, a8, a9, ba, bb, bc, jR, jS, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, d2, kb, kc int32
	var d3, kd, ke, d4, kf, kg, d5, kh, ki, d6, kj, kk, cU, d7, ns, nt int32
	var nu, d8, kl, km, d9, kn, ko, ea, kp, kq, eb, kr, ks, ec, kt, ku int32
	var kv, cV, cW int32
	var kw, nv, nw, nx, ny, nz, kx, ky int64
	var nA float64
	_, _, _, _, _, _, _, _ = kE, mB, mE, m5, m8, nn, nr, nu
	fa = 0
	kw = 0
	kz = m.G0
	b = kz - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kw
	ed = m.G1
	nv = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(ed)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nx
	if l3 == fa {
		goto ac
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cX < 0 {
		goto g
	}
	if cX == 0 {
		goto ac
	}
	fb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY + 51933
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY + 21106
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, cY+104387, b+96)
	a = m.M
h:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if d9 == 0 {
		goto s
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < kn {
		goto s
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ko
	if ko != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
s:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ea == 0 {
		goto t
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kp {
		goto t
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kq
	if kq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
t:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eb == 0 {
		goto u
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kr {
		goto u
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = ks
	if ks != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
u:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ec == 0 {
		goto v
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < kt {
		goto v
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ku
	if ku != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
v:
	kv = m.G1
	Fn8287(m, kv+51903, 970, kv+1665)
	a = m.M
	cV = b
	cW = 0
i:
	m.G0 = cV + 224
	return cW
g:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d8 == 0 {
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < kl {
		goto h
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = km
	if km != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 5
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d7 + 51933
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d7 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7 + 21106
	ns = m.G13
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, d7+104387, b+128)
	a = m.M
	goto g
bk:
	cU = be + 2
	goto d
bl:
	cU = be + 3
	goto d
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
bm:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	L = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	kO = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < fs {
		goto bn
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = fs + 1
bn:
	ft = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[142])))
	et = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[143])))
	kR = *(*int32)(unsafe.Add(a, uint32(et)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, et, kR)
	a = m.M
	if cC == 0 {
		goto bo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fu {
		N = cC
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fu + 1
	N = cC
ah:
	kX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kY = m.G22
	if kX == kY {
		goto bp
	}
	fB = b + 164
	bg = 0
	cD = N
	fC = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bg
	fD = 0
	J = Fn8274(m, cD, fB, fC, fD)
	a = m.M
	if bg == fD {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	fG = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ai:
	kZ = m.G5
	bh = 0
	if J != 0 {
		goto br
	}
	F = bh
	G = e
	H = kZ
	I = 974
a:
	a2 = 0
	aj = b
	ak = F
	al = a2
	am = a2
	an = G
	ao = H
	ap = I
	aq = a2
	ar = a2
	as = a2
	at = a2
	au = a2
b:
	jQ = m.G1
	Fn8287(m, jQ+51903, ap, jQ+1665)
	a = m.M
	A = aj
	a3 = 0
	a4 = ak
	a5 = al
	a6 = am
	cB = an
	a7 = ao
	a8 = aq
	a9 = ar
	ba = as
	bb = at
	bc = au
x:
	if a7 == 0 {
		goto y
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jR {
		goto y
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jS
	if jS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	jT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jT {
		goto z
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jU
	if jU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jV {
		goto A
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jW
	if jW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if a5 == 0 {
		goto B
	}
	jX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jX {
		goto B
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jY
	if jY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	if a9 == 0 {
		goto C
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jZ {
		goto C
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = j0
	if j0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	if a6 == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j2
	if j2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	if bc == 0 {
		goto E
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < j3 {
		goto E
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = j4
	if j4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	if bb == 0 {
		goto F
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j5 {
		goto F
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j6
	if j6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j7 {
		goto G
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = j8
	if j8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	j9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j9 {
		goto aj
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ka
	if ka != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aj:
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+192))
	if d2 == 0 {
		goto H
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < kb {
		goto H
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kc
	if kc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if d3 == 0 {
		goto I
	}
	kd = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < kd {
		goto I
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ke
	if ke != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if d4 == 0 {
		goto J
	}
	kf = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < kf {
		goto J
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = kg
	if kg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+204))
	if d5 == 0 {
		goto K
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kh {
		goto K
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ki
	if ki != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
K:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+208))
	if d6 == 0 {
		cV = A
		cW = a3
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kj {
		cV = A
		cW = a3
		goto i
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = kk
	if kk != 0 {
		cV = A
		cW = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cV = A
	cW = a3
	goto i
ak:
	fm = (1 - l2) & 3
	if fm == 0 {
		es = l2
		goto bs
	}
	eq = b + 192 + l2<<2
	fn = fm
	er = l2
bt:
	kH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if kH == 0 {
		cU = er
		goto d
	}
	fo = er + 1
	fp = fn + -1
	if fp != 0 {
		eq = eq + 4
		fn = fp
		er = fo
		goto bt
	}
	es = fo
bs:
	if uint32(l2+-2) < 3 {
		goto j
	}
	bd = b + 192 + es<<2
	be = es
bu:
	kI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if kI == 0 {
		cU = be
		goto d
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	if kJ != 0 {
		goto bv
	}
	cU = be + 1
	goto d
bh:
	ep = 0
	kF = m.G1
	kG = Fn8405(m, l3, fb, b+160, ep, b+192, l2, cX, kF+51933, ep)
	a = m.M
	if kG < ep {
		goto g
	}
	goto ak
ac:
	if l2 != 5 {
		goto bj
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < fh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = fh + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < fi {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = fi + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < fj {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = fj + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < fk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = fk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fl = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < fl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = fl + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo
	goto j
ad:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fg + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ei
	ej = 0
	kA = m.G1
	kB = Fn8405(m, l3, fb, b+160, ej, b+192, l2, cX, kA+51933, ej)
	a = m.M
	if kB < ej {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto ak
ae:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ff {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = ff + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	goto ad
af:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < fe {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = fe + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eg
	goto ae
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < fd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = fd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ef
	goto af
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < fc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = fc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ee
	goto ag
bv:
	kK = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if kK == 0 {
		goto bk
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if kL == 0 {
		goto bl
	}
	fq = be + 4
	if fq != 5 {
		bd = bd + 16
		be = fq
		goto bu
	}
	goto j
al:
	F = 0
	G = e
	H = jP
	I = 974
	goto a
bo:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto bG
	}
	kS = m.G17
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, fv, kT)
	a = m.M
	if kV == 0 {
		jP = kU
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	kW = m.G5
	fw = Fn8290(m, et)
	a = m.M
	if fw == 0 {
		jP = kW
		goto al
	}
	N = fw
	goto ah
bp:
	eu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < fx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = fx + 1
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < fy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = fy + 1
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	fB = b + 160
	bg = ev
	cD = eu
	fC = 2
	goto bq
br:
	k0 = m.G12
	if J == k0 {
		goto an
	}
	k1 = m.G11
	if J == k1 {
		goto an
	}
	k2 = m.G5
	if J != k2 {
		goto bJ
	}
an:
	k3 = m.G12
	fK = base.B2i32(J == k3)
bK:
	fL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fL {
		goto ao
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fM
	if fM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ao:
	if fK != 0 {
		goto bL
	}
	fN = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[142])))
	ew = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[144])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, k5, ew, k6)
	a = m.M
	if cE == 0 {
		goto bM
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fO {
		O = cE
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fO + 1
	O = cE
ap:
	lc = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[145])))
	ld = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if fS == 0 {
		goto bN
	}
	le = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, O, fR)
	a = m.M
	P = le
bO:
	lg = m.G5
	if P != 0 {
		goto bP
	}
	gm = lg
	gn = 975
	gp = O
	gq = 0
bQ:
	eD = 0
	gs = eD
	gt = eD
	gu = gm
	gv = gn
	gw = gp
	gx = gq
	gy = eD
bR:
	av = 0
	bt = gs
	bu = av
	bv = gt
	bw = av
	bx = av
	by = e
	bz = gu
	bA = gv
	bB = av
	bC = gw
	bD = gx
	bE = av
	bF = av
	bG = av
	bH = av
	bI = gy
L:
	jn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jn {
		bJ = bt
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		bQ = bA
		bR = bB
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		goto k
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jo
	if jo != 0 {
		bJ = bt
		bK = bu
		bL = bv
		bM = bw
		bN = bx
		bO = by
		bP = bz
		bQ = bA
		bR = bB
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bJ = bt
	bK = bu
	bL = bv
	bM = bw
	bN = bx
	bO = by
	bP = bz
	bQ = bA
	bR = bB
	bS = bD
	bT = bE
	bU = bF
	bV = bG
	bW = bH
	bX = bI
k:
	if bL == 0 {
		aN = bJ
		bY = bK
		bZ = bM
		b0 = bN
		b1 = bO
		b2 = bP
		b3 = bQ
		b4 = bR
		b5 = bS
		b6 = bT
		b7 = bU
		b8 = bV
		b9 = bW
		ca = bX
		goto M
	}
	dA = bJ
	dB = bK
	dC = bL
	dD = bM
	dE = bN
	dF = bO
	dG = bP
	dH = bQ
	dI = bR
	dJ = bS
	dK = bT
	dL = bU
	dM = bV
	dN = bW
	dO = bX
bS:
	jp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jp {
		aN = dA
		bY = dB
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		b5 = dJ
		b6 = dK
		b7 = dL
		b8 = dM
		b9 = dN
		ca = dO
		goto M
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jq
	if jq != 0 {
		aN = dA
		bY = dB
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		b5 = dJ
		b6 = dK
		b7 = dL
		b8 = dM
		b9 = dN
		ca = dO
		goto M
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aN = dA
	bY = dB
	bZ = dD
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	b5 = dJ
	b6 = dK
	b7 = dL
	b8 = dM
	b9 = dN
	ca = dO
M:
	if aN == 0 {
		goto aq
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jr {
		goto aq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = js
	if js != 0 {
		cb = bZ
		cc = b0
		cd = bY
		ce = b1
		cf = b2
		cg = b3
		ch = b4
		ci = b5
		cj = b6
		ck = b7
		cl = b9
		cm = ca
		cn = b8
		goto l
	}
	jx = aN
	jy = bZ
	jz = b0
	jA = bY
	jB = b1
	jC = b2
	jD = b3
	jE = b4
	jF = b5
	jG = b6
	jH = b7
	jI = b9
	jJ = ca
	jK = b8
bT:
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
	cb = jy
	cc = jz
	cd = jA
	ce = jB
	cf = jC
	cg = jD
	ch = jE
	ci = jF
	cj = jG
	ck = jH
	cl = jI
	cm = jJ
	cn = jK
l:
	if cm == 0 {
		co = b
		cp = cb
		cq = cc
		cr = cd
		cs = ce
		ct = cf
		cu = cg
		cv = ch
		cw = ci
		cx = cj
		cy = ck
		cz = cl
		cA = cn
		goto m
	}
	aO = b
	aP = cb
	aQ = cc
	aR = cd
	aS = ce
	aT = cf
	aU = cg
	aV = ch
	aW = ci
	aX = cj
	aY = ck
	aZ = cl
	a0 = cm
	a1 = cn
n:
	jL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jL {
		co = aO
		cp = aP
		cq = aQ
		cr = aR
		cs = aS
		ct = aT
		cu = aU
		cv = aV
		cw = aW
		cx = aX
		cy = aY
		cz = aZ
		cA = a1
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jM
	if jM != 0 {
		co = aO
		cp = aP
		cq = aQ
		cr = aR
		cs = aS
		ct = aT
		cu = aU
		cv = aV
		cw = aW
		cx = aX
		cy = aY
		cz = aZ
		cA = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	co = aO
	cp = aP
	cq = aQ
	cr = aR
	cs = aS
	ct = aT
	cu = aU
	cv = aV
	cw = aW
	cx = aX
	cy = aY
	cz = aZ
	cA = a1
m:
	if cw == 0 {
		aj = co
		ak = cp
		al = cq
		am = cr
		an = cs
		ao = ct
		ap = cu
		aq = cv
		ar = cx
		as = cy
		at = cz
		au = cA
		goto b
	}
	dP = co
	dQ = cp
	dR = cq
	dS = cr
	dT = cs
	dU = ct
	dV = cu
	dW = cv
	dX = cw
	dY = cx
	dZ = cy
	d0 = cz
	d1 = cA
bU:
	jN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jN {
		aj = dP
		ak = dQ
		al = dR
		am = dS
		an = dT
		ao = dU
		ap = dV
		aq = dW
		ar = dY
		as = dZ
		at = d0
		au = d1
		goto b
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jO
	if jO != 0 {
		aj = dP
		ak = dQ
		al = dR
		am = dS
		an = dT
		ao = dU
		ap = dV
		aq = dW
		ar = dY
		as = dZ
		at = d0
		au = d1
		goto b
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	aj = dP
	ak = dQ
	al = dR
	am = dS
	an = dT
	ao = dU
	ap = dV
	aq = dW
	ar = dY
	as = dZ
	at = d0
	au = d1
	goto b
c:
	jv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jv {
		cb = W
		cc = X
		cd = Y
		ce = Z
		cf = aa
		cg = ab
		ch = ac
		ci = ad
		cj = ae
		ck = af
		cl = ag
		cm = ah
		cn = ai
		goto l
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jw
	if jw != 0 {
		cb = W
		cc = X
		cd = Y
		ce = Z
		cf = aa
		cg = ab
		ch = ac
		ci = ad
		cj = ae
		ck = af
		cl = ag
		cm = ah
		cn = ai
		goto l
	}
	jx = V
	jy = W
	jz = X
	jA = Y
	jB = Z
	jC = aa
	jD = ab
	jE = ac
	jF = ad
	jG = ae
	jH = af
	jI = ag
	jJ = ah
	jK = ai
	goto bT
N:
	U = 0
	V = e6
	W = U
	X = U
	Y = U
	Z = e
	aa = e7
	ab = e8
	ac = e9
	ad = U
	ae = U
	af = U
	ag = U
	ah = U
	ai = U
	goto c
bJ:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	k4 = m.G5
	if fI <= fJ {
		fK = fJ
		goto bK
	}
	e6 = J
	e7 = k4
	e8 = 974
	e9 = fI
	goto N
ar:
	F = bh
	G = e
	H = ju
	I = 975
	goto a
as:
	F = 0
	G = e
	H = jt
	I = 979
	goto a
O:
	if dt == 0 {
		bJ = dk
		bK = dl
		bL = dm
		bM = dn
		bN = do
		bO = dp
		bP = dq
		bQ = dr
		bR = ds
		bS = du
		bT = dv
		bU = dw
		bV = dx
		bW = dy
		bX = dz
		goto k
	}
	bt = dk
	bu = dl
	bv = dm
	bw = dn
	bx = do
	by = dp
	bz = dq
	bA = dr
	bB = ds
	bC = dt
	bD = du
	bE = dv
	bF = dw
	bG = dx
	bH = dy
	bI = dz
	goto L
at:
	F = bh
	G = e
	H = f
	I = 982
	goto a
au:
	bs = 0
	co = b
	cp = bs
	cq = bs
	cr = bs
	cs = h
	ct = f
	cu = 987
	cv = g
	cw = cJ
	cx = bs
	cy = d
	cz = bs
	cA = bs
	goto m
av:
	jj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jj {
		goto aw
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jk
	if jk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	no = Fn8426(m)
	a = m.M
	if no != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ji
	jl = m.G1
	if aJ != 0 {
		goto bW
	}
	jm = 21106
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jl + jm
	np = m.G26
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, jl+41674, b+80)
	a = m.M
bV:
	dk = 0
	dl = p
	dm = 0
	dn = j
	do = o
	dp = h
	dq = f
	dr = 987
	ds = g
	dt = aJ
	du = c
	dv = q
	dw = d
	dx = n
	dy = k
	dz = i
	goto O
ax:
	aO = b
	aP = j
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = 988
	aV = g
	aW = x
	aX = t
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
o:
	V = u
	W = j
	X = c
	Y = l
	Z = h
	aa = f
	ab = dj
	ac = g
	ad = x
	ae = t
	af = d
	ag = k
	ah = i
	ai = K
	goto c
ay:
	je = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	nk = Fn8426(m)
	a = m.M
	if nk != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jd
	jg = m.G1
	if aL != 0 {
		goto bZ
	}
	jh = 21106
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jg + jh
	nl = m.G26
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, jg+41674, b+32)
	a = m.M
bY:
	dk = 0
	dl = l
	dm = 0
	dn = j
	do = c
	dp = h
	dq = f
	dr = 989
	ds = g
	dt = aL
	du = x
	dv = t
	dw = d
	dx = K
	dy = k
	dz = i
	goto O
b1:
	aM = 0
	aj = b
	ak = aM
	al = aM
	am = aM
	an = e
	ao = D
	ap = 981
	aq = aM
	ar = aM
	as = aM
	at = gY
	au = aM
	goto b
aA:
	if g0 == 0 {
		goto b2
	}
	g1 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[142])))
	eH = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[146])))
	lS = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, lR, eH, lS)
	a = m.M
	if cH == 0 {
		goto b3
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < g2 {
		S = cH
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = g2 + 1
	S = cH
aB:
	lW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lX = m.G22
	if lW == lX {
		goto b4
	}
	g9 = b + 164
	ha = -2147483646
	bl = 0
	cI = S
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	hb = 0
	eK = Fn8274(m, cI, g9, ha, hb)
	a = m.M
	if bl == hb {
		goto P
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hc {
		goto P
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hd
	if hd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
P:
	he = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < he {
		goto aC
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hf
	if hf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aC:
	if eK != 0 {
		goto b6
	}
	F = 0
	G = e
	H = f
	I = 982
	goto a
e:
	gX = m.G12
	eG = base.B2i32(D == gX)
	if D == gX {
		c2 = eG
		goto Q
	}
	lP = m.G11
	if D == lP {
		c2 = eG
		goto Q
	}
	lQ = m.G5
	if D == lQ {
		c2 = eG
		goto Q
	}
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if gZ < gY {
		goto b1
	}
	c2 = gZ
Q:
	g0 = c2
	f = D
	goto aA
aD:
	lO = m.G5
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	D = gW
	goto e
b7:
	lI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lJ = m.G22
	if lI == lJ {
		goto b8
	}
	az = 0
	gD = b + 164
	gE = -2147483648
	bk = B
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	lK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[147])))
	if aA == 0 {
		gQ = az
		gR = ay
		gS = bk
		gT = bj
		goto ca
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gF + 1
cb:
	c0 = m.Env.PyObject_Vectorcall(m, bk, gD, gE, aA)
	a = m.M
	if az == 0 {
		goto R
	}
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gG {
		goto R
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gH
	if gH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
R:
	gI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gI {
		goto aE
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gJ
	if gJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aE:
	gK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gK {
		goto aF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gL
	if gL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	gM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gM {
		goto aG
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gN
	if gN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aG:
	gO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gO {
		goto aH
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gP
	if gP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aH:
	if c0 != 0 {
		goto cc
	}
	c1 = 0
	gQ = c1
	gR = c1
	gS = c1
	gT = c1
ca:
	R = 0
	lL = m.G5
	dk = gQ
	dl = R
	dm = gR
	dn = R
	do = R
	dp = e
	dq = lL
	dr = 979
	ds = R
	dt = gS
	du = R
	dv = R
	dw = R
	dx = R
	dy = R
	dz = gT
	goto O
cd:
	lH = m.G5
	bj = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bj != 0 {
		goto b7
	}
	gr = 0
	gs = gr
	gt = ay
	gu = lH
	gv = gl
	gw = B
	gx = gk
	gy = gr
	goto bR
bL:
	eA = m.Env.PyObject_Size(m, L)
	a = m.M
	lm = m.G5
	f7 = 977
	if eA == -1 {
		F = bh
		G = e
		H = lm
		I = f7
		goto a
	}
	ln = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[148])))
	lo = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if f9 == 0 {
		goto ce
	}
	lp = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, bf, f8)
	a = m.M
	ax = lp
cf:
	lr = m.G5
	if ax == 0 {
		F = bh
		G = e
		H = lr
		I = f7
		goto a
	}
	eB = m.Env.PyObject_Size(m, ax)
	a = m.M
	ls = m.G5
	if eB != -1 {
		goto cg
	}
	e6 = ax
	e7 = ls
	e8 = 977
	e9 = 0
	goto N
bM:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto ch
	}
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.G5
	la = m.Env.PyErr_GivenExceptionMatches(m, fP, k8)
	a = m.M
	if la == 0 {
		ju = k9
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	lb = m.G5
	fQ = Fn8290(m, ew)
	a = m.M
	if fQ == 0 {
		ju = lb
		goto ar
	}
	O = fQ
	goto ap
bN:
	lf = m.Env.PyObject_GetAttr(m, O, fR)
	a = m.M
	P = lf
	goto bO
bP:
	fT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	lh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	li = m.G22
	if lh == li {
		goto ci
	}
	cF = P
	bi = 0
	fZ = b + 164
	f0 = -2147483648
cj:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	cZ = Fn8274(m, cF, fZ, f0, ez)
	a = m.M
	if bi == ez {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f3 {
		goto aJ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = f4
	if f4 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aJ:
	lj = m.G5
	if cZ != 0 {
		goto ck
	}
	F = 0
	G = e
	H = lj
	I = 975
	goto a
ci:
	ex = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < fV {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = fV + 1
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < fW {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = fW + 1
cm:
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fX {
		goto aK
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fY
	if fY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aK:
	cF = ex
	bi = ey
	fZ = b + 160
	f0 = 1
	goto cj
ck:
	lk = m.G5
	f5 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < f5 {
		D = cZ
		goto e
	}
	ll = m.G5
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = f6
	if f6 == 0 {
		gW = cZ
		goto aD
	}
	D = cZ
	goto e
ce:
	lq = m.Env.PyObject_GetAttr(m, bf, f8)
	a = m.M
	ax = lq
	goto cf
cg:
	ga = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	lt = m.G5
	if eA == eB {
		g0 = 0
		f = lt
		goto aA
	}
	gc = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[142])))
	eC = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[144])))
	lv = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	cG = m.Env.X_PyDict_GetItem_KnownHash(m, lu, eC, lv)
	a = m.M
	if cG == 0 {
		goto cn
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gd {
		Q = cG
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gd + 1
	Q = cG
aM:
	lB = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[149])))
	lC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gh == 0 {
		goto co
	}
	lD = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, Q, gg)
	a = m.M
	B = lD
cp:
	lF = m.G5
	if B != 0 {
		goto cq
	}
	C = 0
	dA = C
	dB = C
	dC = Q
	dD = C
	dE = C
	dF = e
	dG = lF
	dH = 979
	dI = C
	dJ = C
	dK = C
	dL = C
	dM = C
	dN = C
	dO = C
	goto bS
cn:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto cr
	}
	lw = m.G17
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.G5
	lz = m.Env.PyErr_GivenExceptionMatches(m, ge, lx)
	a = m.M
	if lz == 0 {
		jt = ly
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	lA = m.G5
	gf = Fn8290(m, eC)
	a = m.M
	if gf == 0 {
		jt = lA
		goto as
	}
	Q = gf
	goto aM
co:
	lE = m.Env.PyObject_GetAttr(m, Q, gg)
	a = m.M
	B = lE
	goto cp
cq:
	gi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gi {
		goto aN
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gj
	if gj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	lG = m.G5
	gk = 0
	gl = 979
	ay = m.Env.PyLong_FromSsize_t(m, eA)
	a = m.M
	if ay != 0 {
		goto cd
	}
	gm = lG
	gn = gl
	gp = B
	gq = gk
	goto bQ
b8:
	eE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < gz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = gz + 1
cs:
	gA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gA {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gA + 1
ct:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto aO
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	az = eF
	gD = b + 160
	gE = 1
	bk = eE
	goto b9
cc:
	lM = m.G5
	gU = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < gU {
		D = c0
		goto e
	}
	lN = m.G5
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = gV
	if gV != 0 {
		D = c0
		goto e
	}
	gW = c0
	goto aD
b2:
	lY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(lY)+87)))
	if lZ&4 == 0 {
		goto cu
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		h = e
		goto cv
	}
	hi = hh + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = hi
	hk = e
	eM = hi
cw:
	if 1073741823 < eM {
		goto aP
	}
	hl = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hl
	if hl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	h = hk
cv:
	hm = 0
	g = m.Env.PyList_New(m, hm)
	a = m.M
	if g != 0 {
		goto cx
	}
	F = hm
	G = h
	H = f
	I = 985
	goto a
b3:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto cy
	}
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, g3, lU)
	a = m.M
	if lV == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	g4 = Fn8290(m, eH)
	a = m.M
	if g4 == 0 {
		goto at
	}
	S = g4
	goto aB
b4:
	eI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < g5 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = g5 + 1
cz:
	g6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < g6 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = g6 + 1
cA:
	g7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g7 {
		goto aQ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g8
	if g8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	g9 = b + 160
	ha = 3
	bl = eJ
	cI = eI
	goto b5
b6:
	c3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c3 == 0 {
		e6 = eK
		e7 = f
		e8 = 982
		e9 = 0
		goto N
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hg + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(c3)+20)) = eK
	*(*int32)(unsafe.Add(a, uint32(c3)+16)) = L
	aw = 0
	A = b
	a3 = c3
	a4 = aw
	a5 = aw
	a6 = aw
	cB = e
	a7 = f
	a8 = aw
	a9 = aw
	ba = aw
	bb = aw
	bc = aw
	goto x
cu:
	eL = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if eL == 0 {
		F = bh
		G = e
		H = f
		I = 984
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hj {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hj + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(eL)+16)) = e
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	hk = eL
	eM = l4
	goto cw
cx:
	hn = 0
	d = m.Env.PyList_New(m, hn)
	a = m.M
	if d == 0 {
		bm = 0
		aj = b
		ak = hn
		al = bm
		am = bm
		an = h
		ao = f
		ap = 986
		aq = g
		ar = bm
		as = bm
		at = bm
		au = bm
		goto b
	}
	l5 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[150])))
	ho = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ho {
		cJ = eN
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = ho + 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[150])))
	cJ = l7
cD:
	l8 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[148])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if hq == 0 {
		goto cE
	}
	ma = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, bf, hp)
	a = m.M
	bn = ma
cF:
	if bn == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	hr = b + 164
	hs = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[151])))
	eO = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[152])))
	if eO != mc {
		goto cG
	}
	ht = 24
cH:
	hu = *(*int32)(unsafe.Add(a, uint32(c4+ht)))
	if hu == 0 {
		goto aR
	}
	mf = m.T0[hu].(func(*base.Module, int32, int32, int32, int32) int32)(m, c4, hr, -2147483646, 0)
	a = m.M
	v = mf
cI:
	hv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hv {
		goto aS
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hw
	if hw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aS:
	if v == 0 {
		goto au
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mh = m.G37
	if hx == mh {
		goto cJ
	}
	mi = m.G32
	if hx != mi {
		goto cK
	}
cJ:
	hy = *(*int32)(unsafe.Add(a, uint32(v)))
	if hy <= 1073741823 {
		goto cL
	}
	i = v
	c9 = 0
	cL = 0
T:
	bp = 0
	aB = bp
	aC = bp
	aD = bp
	aE = cJ
	aF = bp
	aG = bp
	aH = bp
	aI = c9
	j = aB
	o = aC
	p = aD
	c = aE
	q = aF
	k = aG
	n = aH
	T = aI
U:
	if cL != 0 {
		goto cM
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mm = m.G37
	hF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ml != mm {
		goto cN
	}
	if hF <= T {
		goto p
	}
	mn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(mn+T<<2)))
	hG = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if hG < 1073741824 {
		eS = eQ
		hI = hG
		goto aT
	}
	eT = eQ
aU:
	r = eT
	dc = T + 1
cO:
	hS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mv = m.G32
	if hS == mv {
		goto cP
	}
	mw = m.G37
	if hS != mw {
		goto cQ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hT != 2 {
		cM = hT
		goto aV
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hV {
		hW = hU
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hV + 1
	mx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hW = mx
cR:
	eV = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(eV)))
	if hX <= 1073741823 {
		eX = eV
		h3 = hX
		h4 = dd
		goto aW
	}
	cN = eV
	cO = dd
aX:
	h5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h5 {
		l = cN
		t = cO
		goto q
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h6
	if h6 == 0 {
		ib = r
		ic = cN
		id = cO
		goto aY
	}
	l = cN
	t = cO
q:
	if q == 0 {
		goto V
	}
	ie = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ie {
		goto V
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ig
	if ig != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if p == 0 {
		goto W
	}
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		goto W
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ij + 1
cS:
	if o == 0 {
		goto X
	}
	ik = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ik {
		goto X
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = il
	if il != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G24
	mJ = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[153])))
	if im != mI {
		goto cT
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eZ&1 == 0 {
		goto cU
	}
	in = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < in {
		x = bq
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = in + 1
	x = bq
aZ:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto a0
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = it
	if it != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	E = m.Env.PySequence_List(m, h)
	a = m.M
	if E == 0 {
		goto ax
	}
	mT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if mT <= e0 {
		goto cV
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e0 + 1
	mU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(mU+e0<<2))) = c
cX:
	K = m.Env.PyList_AsTuple(m, E)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iv {
		goto a1
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iw
	if iw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	if K == 0 {
		goto ax
	}
	if n == 0 {
		goto Y
	}
	ix = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ix {
		goto Y
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iy
	if iy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	iz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iz {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iz + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	mW = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[154])))
	if aK != 0 {
		goto cZ
	}
	iF = l
c0:
	bJ = 0
	bK = l
	bL = iF
	bM = j
	bN = c
	bO = h
	bP = f
	bQ = 989
	bR = g
	bS = x
	bT = t
	bU = d
	bV = K
	bW = k
	bX = i
	goto k
cE:
	mb = m.Env.PyObject_GetAttr(m, bf, hp)
	a = m.M
	bn = mb
	goto cF
aR:
	mg = m.Env.PyObject_VectorcallDict(m, c4, hr, int32(-2147483646), int32(0))
	a = m.M
	v = mg
	goto cI
cG:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+85)))
	if md&8 == 0 {
		goto aR
	}
	me = *(*int32)(unsafe.Add(a, uint32(eO)+28))
	ht = me
	goto cH
a2:
	if 1073741823 < eP {
		i = c6
		c9 = c7
		cL = c8
		goto T
	}
	hE = eP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hE
	if hE != 0 {
		i = c6
		c9 = c7
		cL = c8
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = c6
	c9 = c7
	cL = c8
	goto T
cK:
	hB = 987
	hC = 0
	c5 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if c5 != 0 {
		goto c1
	}
	bo = 0
	V = v
	W = bo
	X = hC
	Y = bo
	Z = h
	aa = f
	ab = hB
	ac = g
	ad = cJ
	ae = bo
	af = d
	ag = bo
	ah = bo
	ai = bo
	goto c
cL:
	hz = hy + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hz
	hA = 0
	eP = hz
	c6 = v
	c7 = hA
	c8 = hA
	goto a2
c1:
	mj = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(mj)+112))
	if hD == 0 {
		cK = 0
		V = v
		W = cK
		X = hC
		Y = cK
		Z = h
		aa = f
		ab = hB
		ac = g
		ad = cJ
		ae = cK
		af = d
		ag = cK
		ah = c5
		ai = cK
		goto c
	}
	mk = *(*int32)(unsafe.Add(a, uint32(v)))
	eP = mk
	c6 = c5
	c7 = -1
	c8 = hD
	goto a2
p:
	hL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hL {
		goto a3
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hM
	if hM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	hN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hN {
		goto a4
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hO
	if hO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	mr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mr == 0 {
		goto c2
	}
	da = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if da != 0 {
		goto c3
	}
	aj = b
	ak = j
	al = o
	am = p
	an = h
	ao = f
	ap = 996
	aq = g
	ar = q
	as = d
	at = k
	au = n
	goto b
cM:
	hJ = m.T0[cL].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if hJ != 0 {
		r = hJ
		dc = T
		goto cO
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto p
	}
	mo = m.G27
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = Fn8311(m, hK, mp)
	a = m.M
	if mq != 0 {
		goto c4
	}
	aO = b
	aP = j
	aQ = o
	aR = p
	aS = h
	aT = f
	aU = 987
	aV = g
	aW = c
	aX = q
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
aT:
	*(*int32)(unsafe.Add(a, uint32(eS))) = hI + 1
	eT = eS
	goto aU
cN:
	if hF <= T {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i+16+T<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < hH {
		eT = eR
		goto aU
	}
	eS = eR
	hI = hH
	goto aT
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c2:
	eU = m.Env.PyList_AsTuple(m, g)
	a = m.M
	if eU != 0 {
		goto c5
	}
	aj = b
	ak = j
	al = o
	am = p
	an = h
	ao = f
	ap = 998
	aq = g
	ar = q
	as = d
	at = k
	au = n
	goto b
c3:
	hP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hP {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hP + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(da)+16)) = L
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hQ + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(da)+20)) = d
	A = b
	a3 = da
	a4 = j
	a5 = o
	a6 = p
	cB = h
	a7 = f
	a8 = g
	a9 = q
	ba = d
	bb = k
	bc = n
	goto x
c5:
	db = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if db == 0 {
		dP = b
		dQ = j
		dR = o
		dS = p
		dT = h
		dU = f
		dV = 998
		dW = g
		dX = eU
		dY = q
		dZ = d
		d0 = k
		d1 = n
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(db)+16)) = eU
	ms = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < hR {
		goto c8
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = hR + 1
c8:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = mu
	A = b
	a3 = db
	a4 = j
	a5 = o
	a6 = p
	cB = h
	a7 = f
	a8 = g
	a9 = q
	ba = d
	bb = k
	bc = n
	goto x
aY:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	l = ic
	t = id
	goto q
c9:
	h7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h7 {
		goto a5
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h8
	if h8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	mF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(mF)+112))
	aJ = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aJ != 0 {
		goto da
	}
	ji = 0
	goto av
a6:
	V = r
	W = j
	X = o
	Y = p
	Z = h
	aa = f
	ab = 987
	ac = g
	ad = c
	ae = q
	af = d
	ag = k
	ah = i
	ai = n
	goto c
cQ:
	w = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if w != 0 {
		goto c9
	}
	goto a6
aW:
	*(*int32)(unsafe.Add(a, uint32(eX))) = h3 + 1
	cN = eX
	cO = h4
	goto aX
db:
	de = *(*int32)(unsafe.Add(a, uint32(r)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < h1 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = h1 + 1
dc:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741824 <= h2 {
		cN = eW
		cO = de
		goto aX
	}
	eX = eW
	h3 = h2
	h4 = de
	goto aW
aV:
	if cM < 3 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	my = m.G1
	mz = m.G26
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = m.Env.PyErr_Format(m, mA, my+104471, b+48)
	a = m.M
	goto a6
cP:
	hY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hY == 2 {
		goto db
	}
	cM = hY
	goto aV
dd:
	if cM < 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	hZ = m.G1
	if cM == 1 {
		goto df
	}
	h0 = 21106
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ + h0
	mC = m.G26
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_Format(m, mD, hZ+41674, b+64)
	a = m.M
de:
	V = r
	W = j
	X = o
	Y = p
	Z = h
	aa = f
	ab = 987
	ac = g
	ad = c
	ae = q
	af = d
	ag = k
	ah = i
	ai = n
	goto c
df:
	h0 = 104795
	goto dg
da:
	cP = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if cP == 0 {
		ji = 1
		goto av
	}
	mG = m.T0[eY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mH = Fn8424(m, mG)
	a = m.M
	if !(0 <= mH) {
		bt = w
		bu = p
		bv = cP
		bw = j
		bx = o
		by = h
		bz = f
		bA = 987
		bB = g
		bC = aJ
		bD = c
		bE = q
		bF = d
		bG = n
		bH = k
		bI = i
		goto L
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h9 {
		l = cP
		t = aJ
		goto q
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ia
	if ia != 0 {
		l = cP
		t = aJ
		goto q
	}
	ib = w
	ic = cP
	id = aJ
	goto aY
f:
	if br != 0 {
		x = br
		goto aZ
	}
	aO = b
	aP = j
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = 987
	aV = g
	aW = c
	aX = t
	aY = d
	aZ = k
	a0 = i
	a1 = n
	goto n
dh:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if io != 0 {
		goto di
	}
	ir = iq
dj:
	mS = m.Env.PyLong_FromLong(m, ir+1)
	a = m.M
	br = mS
	goto f
cT:
	mP = m.G23
	if im != mP {
		goto dk
	}
	nA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	mQ = m.Env.PyFloat_FromDouble(m, base.F64_add(nA, float64(1)))
	a = m.M
	br = mQ
	goto f
cU:
	io = eZ & 2
	ip = int32(uint32(eZ) >> 3)
	if ip == 1 {
		goto dh
	}
	if ip != 2 {
		goto dl
	}
	ny = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	nz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	kx = ny<<30 | nz
	if io != 0 {
		goto dm
	}
	ky = kx
dn:
	mK = m.Env.PyLong_FromLongLong(m, ky+1)
	a = m.M
	br = mK
	goto f
dl:
	mL = m.G24
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+48))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.T0[mN].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	br = mO
	goto f
dm:
	ky = 0 - kx
	goto dn
dk:
	mR = m.Env.PyNumber_Add(m, c, bq)
	a = m.M
	br = mR
	goto f
di:
	ir = 0 - iq
	goto dj
cV:
	mV = m.Env.PyList_Append(m, E, c)
	a = m.M
	if 0 <= mV {
		goto cX
	}
	V = E
	W = j
	X = c
	Y = l
	Z = h
	aa = f
	ab = 988
	ac = g
	ad = x
	ae = t
	af = d
	ag = k
	ah = i
	ai = n
	goto c
do:
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mZ = m.G32
	if iG == mZ {
		goto dp
	}
	m0 = m.G37
	if iG != m0 {
		goto dq
	}
	iH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if iH != 2 {
		cQ = iH
		goto a7
	}
	iI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	df = *(*int32)(unsafe.Add(a, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iJ {
		iK = iI
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = iJ + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iK = m1
dr:
	e1 = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if iL <= 1073741823 {
		e3 = e1
		iS = iL
		iT = df
		goto a8
	}
	cR = e1
	cS = df
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iU {
		s = cR
		z = cS
		goto r
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iV
	if iV == 0 {
		i0 = u
		i1 = cR
		i2 = cS
		goto ba
	}
	s = cR
	z = cS
r:
	if k == 0 {
		goto Z
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i3 {
		goto Z
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i4
	if i4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if j == 0 {
		goto aa
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i5 {
		goto aa
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i6
	if i6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	nc = m.G12
	if s == nc {
		goto bb
	}
	nd = m.G11
	if s == nd {
		goto bb
	}
	ne = m.G5
	if s != ne {
		goto ds
	}
bb:
	nf = m.G12
	i8 = base.B2i32(s == nf)
dt:
	if i8 == 0 {
		goto du
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i9 <= dh {
		goto bc
	}
	if dh <= i9>>1 {
		goto bc
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ja {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ja + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dh + 1
	ng = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ng+dh<<2))) = s
dw:
	aB = s
	aC = c
	aD = l
	aE = x
	aF = t
	aG = z
	aH = K
	aI = dc
	j = aB
	o = aC
	p = aD
	c = aE
	q = aF
	k = aG
	n = aH
	T = aI
	goto U
cZ:
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iA {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iA + 1
dx:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[155])))
	u = m.Env.PyObject_VectorcallMethod(m, mY, b+160, int32(-2147483645), aK)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iB {
		goto bd
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iC
	if iC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	iD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iD {
		goto be
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iE
	if iE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
be:
	if u != 0 {
		goto do
	}
	iF = 0
	goto c0
ba:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	s = i1
	z = i2
	goto r
dq:
	y = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if y != 0 {
		goto dy
	}
	dj = 989
	goto o
a8:
	*(*int32)(unsafe.Add(a, uint32(e3))) = iS + 1
	cR = e3
	cS = iT
	goto a9
dz:
	dg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < iQ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = iQ + 1
dA:
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741824 <= iR {
		cR = e2
		cS = dg
		goto a9
	}
	e3 = e2
	iS = iR
	iT = dg
	goto a8
a7:
	if cQ < 3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	m2 = m.G1
	m3 = m.G26
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, m2+104471, b)
	a = m.M
	dj = 989
	goto o
dp:
	iM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if iM == 2 {
		goto dz
	}
	cQ = iM
	goto a7
dB:
	iN = 989
	if cQ < 0 {
		dj = iN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	iO = m.G1
	if cQ == 1 {
		goto dC
	}
	iP = 21106
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iO + iP
	m6 = m.G26
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_Format(m, m7, iO+41674, b+16)
	a = m.M
	dj = iN
	goto o
dC:
	iP = 104795
	goto dD
dy:
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iW {
		goto bf
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	if iX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bf:
	m9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(m9)+112))
	aL = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aL == 0 {
		jd = 0
		goto ay
	}
	cT = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if cT == 0 {
		jd = 1
		goto ay
	}
	na = m.T0[e4].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nb = Fn8424(m, na)
	a = m.M
	if !(0 <= nb) {
		bt = y
		bu = l
		bv = cT
		bw = j
		bx = c
		by = h
		bz = f
		bA = 989
		bB = g
		bC = aL
		bD = x
		bE = t
		bF = d
		bG = K
		bH = k
		bI = i
		goto L
	}
	iY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iY {
		s = cT
		z = aL
		goto r
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iZ
	if iZ != 0 {
		s = cT
		z = aL
		goto r
	}
	i0 = y
	i1 = cT
	i2 = aL
	goto ba
ab:
	aO = b
	aP = s
	aQ = c
	aR = l
	aS = h
	aT = f
	aU = e5
	aV = g
	aW = x
	aX = t
	aY = d
	aZ = z
	a0 = i
	a1 = K
	goto n
ds:
	i7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= i7 {
		i8 = i7
		goto dt
	}
	e5 = 990
	goto ab
du:
	jb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	di = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jb <= di {
		goto bg
	}
	if di <= jb>>1 {
		goto bg
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jc + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = di + 1
	ni = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ni+di<<2))) = z
	goto dw
bc:
	nh = m.Env.PyList_Append(m, d, s)
	a = m.M
	if nh != -1 {
		aB = s
		aC = c
		aD = l
		aE = x
		aF = t
		aG = z
		aH = K
		aI = dc
		j = aB
		o = aC
		p = aD
		c = aE
		q = aF
		k = aG
		n = aH
		T = aI
		goto U
	}
	e5 = 991
	goto ab
bg:
	nj = m.Env.PyList_Append(m, g, z)
	a = m.M
	if nj != -1 {
		aB = s
		aC = c
		aD = l
		aE = x
		aF = t
		aG = z
		aH = K
		aI = dc
		j = aB
		o = aC
		p = aD
		c = aE
		q = aF
		k = aG
		n = aH
		T = aI
		goto U
	}
	e5 = 993
	goto ab
bZ:
	jh = 104795
	goto b0
bW:
	jm = 104795
	goto bX
aq:
	cb = bZ
	cc = b0
	cd = bY
	ce = b1
	cf = b2
	cg = b3
	ch = b4
	ci = b5
	cj = b6
	ck = b7
	cl = b9
	cm = ca
	cn = b8
	goto l
}
func Fn8862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, g3, b, c, g4, g5, cg, bg, g6, g7, g8, g9, ha, hb, ch, bh int32
	var hc, ci, hd, he, ai, cj, ck, hf, cl, cm, hg, bi, hh, am, cn, co int32
	var hi, hj, hk, cp, D, hl, cq, hm, cr, hn, ho, u, bj, cs, ct, hp int32
	var cu, bk, hq, cv, hr, hs, aj, ht, hu, aQ, bl, cw, cx, cy, cz, cA int32
	var an, cB, cC, hv, cD, cE, aR, cF, cG, cH, cI, cJ, cK, bm, cL, cM int32
	var hw, hx, hy, cN, bn, hz, cO, hA, hB, ak, cP, cQ, hC, cR, hD, bo int32
	var hE, ao, cS, cT, hF, hG, hH, cU, E, hI, cV, hJ, cW, hK, hL, v int32
	var cX, cY, hM, cZ, bp, hN, c0, hO, hP, W, bq, hQ, hR, aS, br, c1 int32
	var c2, c3, c4, X, ap, c5, c6, hS, hT, hU, P, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, bs, bt, di, dj, Y, dk, hV, hW, hX, hY int32
	var Q, dl, hZ, h0, bu, dm, dn, do, dp, h1, aq, h2, h3, h4, h5, dq int32
	var dr, ds, dt, h6, h7, h8, du, ar, h9, ia, ib, ic, dv, dw, dx, as int32
	var id, ie, ig, ih, dy, dz, dA, at, ii, ij, ik, il, dB, dC, dD, au int32
	var im, in, io, ip, dE, dF, dG, iq, dH, bv, ir, dI, is, it, w, dJ int32
	var dK, bw, iu, iv, av, dL, dM, dN, dO, dP, dQ, bx, dR, dS, dT, dU int32
	var iw, ix, iy, by, dV, iz, iA, R, iB, iC, bz, bA, dW, dX, dY, dZ int32
	var d0, aw, d1, bB, iD, iE, d2, bC, d3, d4, d5, d6, d7, bD, iF, iG int32
	var iH, iI, F, d8, iJ, iK, aT, bE, d9, ea, eb, ec, ed, bF, ax, ee int32
	var iL, iM, bG, ef, eg, aU, eh, ei, ej, bH, ek, iN, el, bI, iO, em int32
	var iP, iQ, S, iR, en, iS, iT, iU, eo, iV, iW, bJ, ep, eq, er, e int32
	var G, iX, iY, iZ, aV, i0, es, et, aW, i1, eu, ev, ew, ex, i2, ey int32
	var i3, ez, ay, i4, i5, i6, i7, eA, eB, eC, i8, i9, az, ja, jb, jc int32
	var jd, eD, eE, eF, eG, eH, eI, je, eJ, jf, eK, bK, jg, eL, jh, ji int32
	var o, eM, eN, jj, jk, jl, bL, eO, bM, eP, eQ, eR, aX, eS, eT, jm int32
	var jn, jo, jp, jq, eU, jr, eV, p, eW, eX, bN, js, jt, eY, eZ, Z int32
	var aA, e0, e1, e2, ju, bO, jv, aB, e3, e4, jw, jx, jy, e5, bP, aa int32
	var jz, jA, jB, jC, e6, e7, d, e8, e9, aC, jD, f, fa, jE, jF, bQ int32
	var fb, jG, fc, H, jH, jI, jJ, jK, jL, aY, fd, fe, jM, ff, jN, aZ int32
	var bR, fg, fh, fi, fj, fk, aD, fl, fm, bS, bT, bU, jO, jP, fn, fo int32
	var jQ, bV, fp, jR, fq, I, jS, jT, jU, jV, jW, a0, fr, fs, jX, jY int32
	var jZ, j0, j1, ft, j2, bW, j3, j4, j5, bX, fu, j6, j7, bY, j8, j9 int32
	var fv, ka, bZ, kb, kc, fw, fx, kd, a1, ke, fy, kf, fz, kg, b0, kh int32
	var ki, kj, J, kk, kl, km, kn, ko, a2, fA, fB, b1, b2, T, fC, kp int32
	var kq, g, fD, fE, aE, kr, ks, kt, ku, fF, fG, fH, kv, fI, b3, kw int32
	var fJ, kx, ky, ab, fK, fL, kz, fM, fN, fO, kA, fP, b4, kB, fQ, kC int32
	var kD, x, a3, b5, b6, fR, fS, fT, fU, kE, kF, kG, kH, y, fV, fW int32
	var kI, fX, kJ, fY, kK, kL, b7, fZ, f0, a4, f1, f2, f3, b8, f4, kM int32
	var f5, a5, f6, f7, f8, aF, kN, kO, kP, kQ, f9, ga, gb, aG, kR, kS int32
	var kT, kU, gc, gd, ge, aH, kV, kW, kX, kY, gf, gg, gh, ac, gi, aI int32
	var kZ, k0, k1, k2, gj, gk, gl, K, a6, gm, k3, k4, k5, gn, q, gp int32
	var gq, aJ, L, aK, k6, k7, k8, k9, gr, gs, gt, U, a7, la, lb, lc int32
	var ld, gu, N, gv, gw, aL, z, le, lf, lg, lh, li, ad, gx, lj, lk int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, b9, gH, gI, a8, ca, gJ, ll int32
	var gK, cb, gL, lm, gM, ln, lo, lp, a9, gN, gO, gP, gQ, cc, gR, r int32
	var s, t, h, i, j, k, gS, gT, aM, ba, l, n, A, B, C, bb int32
	var gU, gV, bc, bd, be, gW, gX, ae, af, gY, gZ, V, O, ag, bf, g0 int32
	var g1, lq, g2, ah, al, cd, lr, ce, cf int32
	var ls, lt, aN, aO float64
	var lu int64
	_ = iU
	aP = 0
	g3 = m.G0
	b = g3 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g4 {
	case 0:
		goto a5
	case 1:
		goto a6
	case 2:
		goto a7
	default:
		ce = b
		cf = aP
	}
K:
	m.G0 = ce + 80
	return cf
L:
	lr = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	ce = cd
	cf = lr
	goto K
j:
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = -1
	Fn8648(m, ah)
	a = m.M
	cd = al
	goto L
g:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if bf == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if lq == 0 {
		ah = V
		al = O
		goto j
	}
	g2 = m.G1
	Fn8808(m)
	a = m.M
	Fn8637(m, g2+33165, ag, g2+2181)
	a = m.M
	ah = V
	al = O
	goto j
p:
	if ae == 0 {
		V = l0
		O = b
		ag = af
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gY {
		V = l0
		O = b
		ag = af
		goto g
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gZ
	if gZ != 0 {
		V = l0
		O = b
		ag = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	V = l0
	O = b
	ag = af
	goto g
M:
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		ae = bc
		af = bd
		goto p
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gX
	if gX != 0 {
		ae = bc
		af = bd
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = bc
	af = bd
	goto p
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gU {
		goto x
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gV
	if gV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
x:
	if C == 0 {
		ae = A
		af = B
		goto p
	}
	bc = A
	bd = B
	be = C
	goto M
c:
	A = 0
	B = l
	C = n
	goto f
N:
	l = 858
	n = 0
	goto c
q:
	l = ba
	n = 0
	goto c
O:
	l = 861
	n = 0
	goto c
m:
	l = 866
	n = aM
	goto c
d:
	if k == 0 {
		A = h
		B = i
		C = j
		goto f
	}
	gS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gS {
		A = h
		B = i
		C = j
		goto f
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gT
	if gT != 0 {
		A = h
		B = i
		C = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = h
	B = i
	C = j
	goto f
e:
	h = r
	i = s
	j = 0
	k = t
	goto d
P:
	G = 0
y:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iZ = Fn8780(m, e, iX, b+64, b+68, b+72, iY)
	a = m.M
	switch iZ + 1 {
	case 0:
		h = 0
		i = 874
		j = G
		k = e
		goto d
	case 1:
		goto a8
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i0
	if aV == 0 {
		goto z
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		goto z
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = et
	if et != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
z:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	if aW == eu {
		goto A
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		goto A
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew
	if ew != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i2 = m.G5
	if ex == i2 {
		goto a9
	}
	ey = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ez = m.Env.PySequence_Contains(m, ex, i3)
	a = m.M
	if ez < ey {
		gR = ey
		goto Q
	}
	if ez == 0 {
		goto y
	}
a9:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i4 = m.G12
	if ay == i4 {
		goto R
	}
	i5 = m.G11
	if ay == i5 {
		goto R
	}
	i6 = m.G5
	if ay != i6 {
		goto ba
	}
R:
	i7 = m.G12
	eC = base.B2i32(ay == i7)
bb:
	if eC == 0 {
		goto bc
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i9 = m.G5
	if i8 == i9 {
		goto y
	}
bc:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ja = m.G12
	if az == ja {
		goto S
	}
	jb = m.G11
	if az == jb {
		goto S
	}
	jc = m.G5
	if az != jc {
		goto bd
	}
S:
	jd = m.G12
	eJ = base.B2i32(az == jd)
be:
	if eJ == 0 {
		goto B
	}
	jf = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[156])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eL == 0 {
		goto bf
	}
	jh = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bK, eK)
	a = m.M
	o = jh
bg:
	eM = 879
	if o != 0 {
		goto bh
	}
	h = 0
	i = eM
	j = G
	k = e
	goto d
k:
	ix = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iy = m.G5
	if ix == iy {
		goto bi
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	dV = 871
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[157])))
	R = Fn8622(m, iA)
	a = m.M
	if R == by {
		l = dV
		n = by
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iC = m.G22
	if iB == iC {
		goto bj
	}
	d0 = -2147483646
	aw = R
	d1 = b + 20
	bB = 0
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	iD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iE
	d2 = 0
	bC = Fn8623(m, aw, d1, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	Fn8603(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d3 {
		goto T
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d4
	if d4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	if bC == 0 {
		ba = dV
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bD = bC
U:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bD
	iF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iG = m.G5
	if iF == iG {
		goto bl
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[157])))
	F = Fn8622(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	d8 = 872
	if F == 0 {
		ba = d8
		goto q
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G22
	if iJ == iK {
		goto bm
	}
	ed = -2147483646
	bF = 0
	ax = F
	ee = b + 20
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	iL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM
	bG = Fn8623(m, ax, ee, ed, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn8603(m, bF)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		goto V
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eg
	if eg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	if bG == aU {
		A = aU
		B = d8
		C = aU
		goto f
	}
	bH = bG
W:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bH
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ek
	iN = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[158])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if em == ek {
		goto bo
	}
	iP = m.T0[em].(func(*base.Module, int32, int32) int32)(m, bI, el)
	a = m.M
	S = iP
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if S != 0 {
		goto bq
	}
	V = l0
	O = b
	ag = 874
	goto g
r:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		ah = l0
		al = b
		goto j
	}
	iw = m.G5
	*(*int32)(unsafe.Add(a, uint32(iw))) = dU + 1
	ah = l0
	al = b
	goto j
br:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dR {
		goto r
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dS
	if dS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto r
bs:
	Fn8659(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cd = b
	goto L
X:
	l = 868
	n = 0
	goto c
Y:
	if du != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h9 = m.G12
	if ar == h9 {
		goto Z
	}
	ia = m.G11
	if ar == ia {
		goto Z
	}
	ib = m.G5
	if ar != ib {
		goto bt
	}
Z:
	ic = m.G12
	dx = base.B2i32(ar == ic)
bu:
	if dx != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	id = m.G12
	if as == id {
		goto aa
	}
	ie = m.G11
	if as == ie {
		goto aa
	}
	ig = m.G5
	if as != ig {
		goto bv
	}
aa:
	ih = m.G12
	dA = base.B2i32(as == ih)
bw:
	if dA != 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ii = m.G12
	if at == ii {
		goto ab
	}
	ij = m.G11
	if at == ij {
		goto ab
	}
	ik = m.G5
	if at != ik {
		goto bx
	}
ab:
	il = m.G12
	dD = base.B2i32(at == il)
by:
	if dD != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	im = m.G12
	if au == im {
		goto ac
	}
	in = m.G11
	if au == in {
		goto ac
	}
	io = m.G5
	if au != io {
		goto bz
	}
ac:
	ip = m.G12
	dG = base.B2i32(au == ip)
bA:
	if dG != 0 {
		goto k
	}
	iq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[158])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ir = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dI == 0 {
		goto bB
	}
	is = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bv, dH)
	a = m.M
	w = is
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	dJ = 868
	if w == 0 {
		V = l0
		O = b
		ag = dJ
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bD:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[159])))
	av = m.Env.PyObject_VectorcallMethod(m, iv, b+16, int32(-2147483647), bw)
	a = m.M
	Fn8603(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	dL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	if av == dN {
		V = l0
		O = b
		ag = dJ
		goto g
	}
	dO = Fn8859(m, l0, av, b+76)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ae:
	if dO == 1 {
		goto bs
	}
	if dO == 0 {
		goto br
	}
	goto X
a7:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dt
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h8
	if l2 != 0 {
		e = ds
		goto P
	}
	r = dt
	s = 899
	t = ds
	goto e
a6:
	if l2 == 0 {
		goto X
	}
	goto r
a5:
	g5 = m.G5
	if l2 == g5 {
		goto bE
	}
	cg = 845
	bg = 0
	if l2 == bg {
		l = cg
		n = bg
		goto c
	}
	g6 = m.G1
	g7 = m.G13
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+29677)
	a = m.M
	l = cg
	n = bg
	goto c
bE:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ha = m.G5
	if g9 != ha {
		goto af
	}
	hb = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[160])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hc = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if ci == 0 {
		goto bF
	}
	hd = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, bh, ch)
	a = m.M
	ai = hd
bG:
	if ai != 0 {
		goto bH
	}
	l = 857
	n = 0
	goto c
s:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hx = m.G5
	if hw != hx {
		goto ag
	}
	hy = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[161])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if cO == 0 {
		goto bI
	}
	hA = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bn, cN)
	a = m.M
	ak = hA
bJ:
	if ak != 0 {
		goto bK
	}
	l = 860
	n = 0
	goto c
af:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[162])))
	bi = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[157])))
	hh = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bi, hh)
	a = m.M
	if am == cl {
		goto bL
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		D = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cn + 1
	D = am
ah:
	hl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[163])))
	hm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if cr == 0 {
		goto bM
	}
	hn = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, D, cq)
	a = m.M
	u = hn
bN:
	bj = 858
	if u == 0 {
		l = bj
		n = D
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	hp = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[160])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if cv == 0 {
		goto bO
	}
	hr = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, bk, cu)
	a = m.M
	aj = hr
bP:
	if aj != 0 {
		goto bQ
	}
	A = u
	B = bj
	C = 0
	goto f
bF:
	he = m.Env.PyObject_GetAttr(m, bh, ch)
	a = m.M
	ai = he
	goto bG
bH:
	cj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cj {
		goto aj
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ck
	if ck != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	hf = m.G5
	if ai == hf {
		goto s
	}
	goto af
bL:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bR
	}
	hi = m.G17
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, co, hj)
	a = m.M
	if hk == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cp = Fn8640(m, bi)
	a = m.M
	if cp == 0 {
		goto N
	}
	D = cp
	goto ah
bM:
	ho = m.Env.PyObject_GetAttr(m, D, cq)
	a = m.M
	u = ho
	goto bN
bO:
	hs = m.Env.PyObject_GetAttr(m, bk, cu)
	a = m.M
	aj = hs
	goto bP
bQ:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hu = m.G22
	if ht == hu {
		goto bS
	}
	cA = b + 20
	an = u
	cB = 0
	cC = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	hv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hv
	cD = 0
	cE = Fn8623(m, an, cA, cC, cD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR == cD {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	if cE == 0 {
		ba = bj
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cE
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto s
bS:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cw {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cw + 1
bU:
	cx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cx + 1
bV:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto am
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	cA = b + 16
	an = bl
	cB = aQ
	cC = 3
	goto bT
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	hV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX
	hY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	if Q == 0 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dl {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dl + 1
bY:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[165])))
	bu = m.Env.PyObject_VectorcallMethod(m, h0, b+16, int32(-2147483647), Q)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto an
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto ao
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bu != 0 {
		goto bZ
	}
bX:
	l = 863
	n = 0
	goto c
ag:
	cR = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[162])))
	bo = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[157])))
	hE = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bo, hE)
	a = m.M
	if ao == 0 {
		goto b0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cS {
		E = ao
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS + 1
	E = ao
ap:
	hI = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[163])))
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if cW == 0 {
		goto b1
	}
	hK = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, E, cV)
	a = m.M
	v = hK
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if v != 0 {
		goto b3
	}
	bc = 0
	bd = 861
	be = E
	goto M
bI:
	hB = m.Env.PyObject_GetAttr(m, bn, cN)
	a = m.M
	ak = hB
	goto bJ
bK:
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto aq
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	hC = m.G5
	if ak == hC {
		goto t
	}
	goto ag
b0:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto b4
	}
	hF = m.G17
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, cT, hG)
	a = m.M
	if hH == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	cU = Fn8640(m, bo)
	a = m.M
	if cU == 0 {
		goto O
	}
	E = cU
	goto ap
b1:
	hL = m.Env.PyObject_GetAttr(m, E, cV)
	a = m.M
	v = hL
	goto b2
b3:
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	hM = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[161])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if c0 == 0 {
		goto b5
	}
	hO = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, bp, cZ)
	a = m.M
	W = hO
b6:
	bq = 861
	if W == 0 {
		ba = bq
		goto q
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hR = m.G22
	if hQ == hR {
		goto b7
	}
	X = 0
	ap = v
	c5 = b + 16 | 4
	c6 = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	hS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hT
	hU = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	if P == 0 {
		A = X
		B = bq
		C = W
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = c7 + 1
b9:
	c8 = m.Env.PyObject_Vectorcall(m, ap, c5, c6, P)
	a = m.M
	if X == 0 {
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto D
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	db = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		goto au
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh
	if dh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if c8 == bs {
		A = df
		B = bq
		C = bs
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c8
	di = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < di {
		goto t
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dj
	if dj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto t
b5:
	hP = m.Env.PyObject_GetAttr(m, bp, cZ)
	a = m.M
	W = hP
	goto b6
b7:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	br = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c2 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto av
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	X = br
	ap = aS
	c5 = b + 16
	c6 = 3
	goto b8
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	h1 = m.G5
	if bu != h1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h2 = m.G12
	if aq == h2 {
		goto aw
	}
	h3 = m.G11
	if aq == h3 {
		goto aw
	}
	h4 = m.G5
	if aq != h4 {
		goto cc
	}
aw:
	h5 = m.G12
	du = base.B2i32(aq == h5)
	goto Y
cc:
	dq = 0
	dr = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if dq <= dr {
		du = dr
		goto Y
	}
	aM = dq
	goto m
bt:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if dw < dv {
		aM = dv
		goto m
	}
	dx = dw
	goto bu
bv:
	dy = 0
	dz = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if dz < dy {
		aM = dy
		goto m
	}
	dA = dz
	goto bw
bx:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if dC < dB {
		aM = dB
		goto m
	}
	dD = dC
	goto by
bz:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if dF < dE {
		aM = dE
		goto m
	}
	dG = dF
	goto bA
bB:
	it = m.Env.PyObject_GetAttr(m, bv, dH)
	a = m.M
	w = it
	goto bC
bi:
	d5 = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		bD = d5
		goto U
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = d6 + 1
	bD = d7
	goto U
bj:
	bz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dW + 1
cd:
	dX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dX + 1
ce:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	d0 = 3
	aw = bz
	d1 = b + 16
	bB = bA
	goto bk
bl:
	eh = m.G5
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		bH = eh
		goto W
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = ei + 1
	bH = ej
	goto W
bm:
	aT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d9 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d9 + 1
cf:
	ea = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ea {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ea + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto ay
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ec
	if ec != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ay:
	ed = 3
	bF = bE
	ax = aT
	ee = b + 16
	goto bn
bo:
	iQ = m.Env.PyObject_GetAttr(m, bI, el)
	a = m.M
	S = iQ
	goto bp
bq:
	iR = m.G5
	if S == iR {
		en = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = en + 14935
		iS = m.G4
		iT = *(*int32)(unsafe.Add(a, uint32(iS)))
		iU = m.Env.PyErr_Format(m, iT, en+104551, b)
		a = m.M
		l = 874
		n = 0
		goto c
	}
	eo = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[159])))
	bJ = Fn8783(m, S, eo, iW, b+60, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	if bJ == 0 {
		l = 874
		n = eo
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	e = bJ
	goto P
Q:
	r = gR
	s = 875
	t = e
	goto e
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kr = m.G12
	if aE == kr {
		goto aA
	}
	ks = m.G11
	if aE == ks {
		goto aA
	}
	kt = m.G5
	if aE != kt {
		goto ch
	}
aA:
	ku = m.G12
	fH = base.B2i32(aE == ku)
ci:
	if fH == 0 {
		goto aB
	}
	kv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[156])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kw = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if fJ == 0 {
		goto cj
	}
	kx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, b3, fI)
	a = m.M
	ab = kx
ck:
	fK = 883
	if ab != 0 {
		goto cl
	}
	h = 0
	i = fK
	j = G
	k = e
	goto d
aC:
	h = 0
	i = 880
	j = G
	k = e
	goto d
cm:
	h = 0
	i = 880
	j = d
	k = e
	goto d
a8:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aD
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		ah = l0
		al = b
		goto j
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = eI + 1
	ah = l0
	al = b
	goto j
ba:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if eB < eA {
		gR = eA
		goto Q
	}
	eC = eB
	goto bb
bd:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	if eD <= eE {
		eJ = eE
		goto be
	}
	r = eD
	s = 878
	t = e
	goto e
bf:
	ji = m.Env.PyObject_GetAttr(m, bK, eK)
	a = m.M
	o = ji
	goto bg
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eN + 1
cn:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jj
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	bL = m.Env.PyObject_VectorcallMethod(m, jl, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	eO = *(*int32)(unsafe.Add(a, uint32(o)))
	if eO < 1073741824 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
E:
	if bL != 0 {
		goto cp
	}
	h = 0
	i = eM
	j = G
	k = e
	goto d
co:
	bM = eO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eQ = bM
cr:
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto E
cq:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP
	goto cr
cp:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bL
	if aX == 0 {
		goto F
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eS {
		goto F
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eT
	if eT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
F:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jo = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[168])))
	jp = m.Env.PyObject_GetOptionalAttr(m, jn, jo, b+16)
	a = m.M
	if jp != 0 {
		goto cs
	}
	jq = m.G12
	eU = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < eU {
		goto ct
	}
	jr = m.G12
	*(*int32)(unsafe.Add(a, uint32(jr))) = eU + 1
ct:
	eV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eV
	Z = eV
	aA = 1
u:
	e0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e0 {
		goto aE
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e1
	if e1 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if aA != 0 {
		goto B
	}
	e2 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[162])))
	bO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[169])))
	jv = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ju, bO, jv)
	a = m.M
	if aB == 0 {
		goto cu
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e3 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aa = aB
cw:
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[170])))
	jC = m.Env.PyObject_GetOptionalAttr(m, jA, jB, b+16)
	a = m.M
	if jC != 0 {
		goto cx
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e6 + 1
cy:
	d = aa
cz:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jD = m.G23
	f = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aC != jD {
		goto cA
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jE = m.G23
	if fa != jE {
		goto cB
	}
	ls = *(*float64)(unsafe.Add(a, uint32(d)+8))
	lt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(ls, lt) != 0 {
		goto a
	}
	g = 1
b:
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
	if g != 0 {
		goto y
	}
	goto B
cs:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	eW = 880
	if p == 0 {
		h = 0
		i = eW
		j = G
		k = e
		goto d
	}
	eX = m.G12
	bN = base.B2i32(p == eX)
	if p == eX {
		Z = p
		aA = bN
		goto u
	}
	js = m.G11
	if p == js {
		Z = p
		aA = bN
		goto u
	}
	jt = m.G5
	if p == jt {
		Z = p
		aA = bN
		goto u
	}
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eZ < eY {
		r = eY
		s = eW
		t = e
		goto e
	}
	Z = p
	aA = eZ
	goto u
cu:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto aH
	}
	jw = m.G17
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = m.Env.PyErr_GivenExceptionMatches(m, e4, jx)
	a = m.M
	if jy != 0 {
		goto cC
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	r = e5
	s = 880
	t = e
	goto e
aH:
	bP = Fn8640(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if bP == 0 {
		goto aC
	}
	aa = bP
	goto cw
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cx:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e7 == 0 {
		goto aC
	}
	d = e7
	goto cz
G:
	goto cm
cD:
	kp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = base.B2i32(kp-kq == 0)
	goto b
h:
	fC = 0
	if fC <= T {
		g = T
		goto b
	}
	h = fC
	i = 880
	j = d
	k = e
	goto d
H:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	T = b2
	goto h
l:
	J = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if J == 0 {
		goto G
	}
	kk = m.G12
	if J == kk {
		goto aI
	}
	kl = m.G11
	if J == kl {
		goto aI
	}
	km = m.G5
	if J != km {
		goto cE
	}
aI:
	kn = m.G12
	a2 = base.B2i32(J == kn)
cF:
	fA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fA {
		T = a2
		goto h
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fB
	if fB != 0 {
		T = a2
		goto h
	}
	b1 = J
	b2 = a2
	goto H
cG:
	ki = m.G39
	if fx != ki {
		goto l
	}
	kj = Fn8863(m, d, f)
	a = m.M
	g = kj
	goto b
a:
	g = 0
	goto b
cA:
	jM = m.G24
	if aC != jM {
		goto cH
	}
	if d == f {
		g = 1
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jN = m.G24
	if ff != jN {
		goto cI
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ != bR {
		goto cJ
	}
	aD = int32(uint32(aZ) >> 3)
cK:
	if aD == 0 {
		g = 1
		goto b
	}
	if aD == 1 {
		goto cD
	}
	fl = aD << 2
	fm = 8
	bS = aD
	bT = f + fl + fm
	bU = d + fl + fm
cL:
	jO = *(*int32)(unsafe.Add(a, uint32(bU)))
	jP = *(*int32)(unsafe.Add(a, uint32(bT)))
	fn = jO - jP
	if uint32(bS) < 2 {
		goto cM
	}
	fo = -4
	if fn == 0 {
		bS = bS + -1
		bT = bT + fo
		bU = bU + fo
		goto cL
	}
cM:
	g = base.B2i32(fn == 0)
	goto b
cB:
	jF = m.G24
	if fa != jF {
		goto l
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bQ) {
		goto cN
	}
	fb = 1
	jG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(aN, base.F64_convert_i32_s(jG*(fb-bQ&3))) != 0 {
		goto a
	}
	g = fb
	goto b
cN:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aN)<<1) {
		goto a
	}
	fc = bQ & 3
	if base.F64_ge(aN, float64(0)) == 0 {
		goto cO
	}
	if 1 < uint32(fc) {
		goto a
	}
	if base.F64_lt(aN, float64(1.073741824e+09)) != 0 {
		goto a
	}
cP:
	H = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if H == 0 {
		goto G
	}
	jH = m.G12
	if H == jH {
		goto aJ
	}
	jI = m.G11
	if H == jI {
		goto aJ
	}
	jJ = m.G5
	if H != jJ {
		goto cQ
	}
aJ:
	jK = m.G12
	aY = base.B2i32(H == jK)
cR:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		T = aY
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe == 0 {
		b1 = H
		b2 = aY
		goto H
	}
	T = aY
	goto h
cO:
	if fc == 0 {
		goto a
	}
	if base.F64_gt(aN, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cP
cQ:
	jL = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	aY = jL
	goto cR
cH:
	jX = m.G25
	if aC != jX {
		goto cS
	}
	if d != f {
		goto cT
	}
	g = 1
	goto b
cI:
	jQ = m.G23
	if ff != jQ {
		goto l
	}
	aO = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bV) {
		goto cU
	}
	fp = 1
	jR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(aO, base.F64_convert_i32_s(jR*(fp-bV&3))) != 0 {
		goto a
	}
	g = fp
	goto b
cJ:
	fg = 3
	fh = aZ & fg
	if fh != bR&fg {
		g = 0
		goto b
	}
	fi = 0
	fj = 3
	fk = int32(uint32(aZ) >> (uint(fj) % 32))
	if base.B2i32(fk-int32(uint32(bR)>>(uint(fj)%32)) != fi)&base.B2i32(fh != 1) != 0 {
		g = fi
		goto b
	}
	aD = fk
	goto cK
cU:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aO)<<1) {
		goto a
	}
	fq = bV & 3
	if base.F64_ge(aO, float64(0)) == 0 {
		goto cV
	}
	if 1 < uint32(fq) {
		goto a
	}
	if base.F64_lt(aO, float64(1.073741824e+09)) != 0 {
		goto a
	}
cW:
	I = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if I == 0 {
		goto G
	}
	jS = m.G12
	if I == jS {
		goto aK
	}
	jT = m.G11
	if I == jT {
		goto aK
	}
	jU = m.G5
	if I != jU {
		goto cX
	}
aK:
	jV = m.G12
	a0 = base.B2i32(I == jV)
cY:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		T = a0
		goto h
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs == 0 {
		b1 = I
		b2 = a0
		goto H
	}
	T = a0
	goto h
cV:
	if fq == 0 {
		goto a
	}
	if base.F64_gt(aO, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cW
cX:
	jW = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	a0 = jW
	goto cY
cS:
	j1 = m.G39
	if aC != j1 {
		goto cZ
	}
	if d != f {
		goto c0
	}
	g = 1
	goto b
cT:
	jY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jZ = m.G25
	if jY != jZ {
		goto l
	}
	j0 = m.Env.PyUnicode_Equal(m, d, f)
	a = m.M
	g = base.B2i32(j0 != 0)
	goto b
cZ:
	kc = m.G40
	if aC != kc {
		goto l
	}
	fw = 1
	if d == f {
		g = fw
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kd = m.G40
	if fx != kd {
		goto cG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a1 != ke {
		goto a
	}
	if a1 == 0 {
		g = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	if kf != kg {
		goto a
	}
	b0 = 1
	if a1 == b0 {
		g = b0
		goto b
	}
	kh = m.Env.Memcmp(m, fy, fz, a1)
	a = m.M
	if kh == 0 {
		g = b0
		goto b
	}
	goto a
c0:
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j2 = m.G39
	if ft != j2 {
		goto c1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bW != j3 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if j4 != j5 {
		goto a
	}
	bX = 1
	if bW == bX {
		g = bX
		goto b
	}
	fu = 16
	j6 = m.Env.Memcmp(m, d+fu, f+fu, bW)
	a = m.M
	if j6 != 0 {
		goto a
	}
	g = bX
	goto b
c1:
	j7 = m.G40
	if ft != j7 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bY != j8 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if j9 != ka {
		goto a
	}
	bZ = 1
	if bY == bZ {
		g = bZ
		goto b
	}
	kb = m.Env.Memcmp(m, d+16, fv, bY)
	a = m.M
	if kb != 0 {
		goto a
	}
	g = bZ
	goto b
cE:
	ko = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	a2 = ko
	goto cF
ch:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if fF <= fG {
		fH = fG
		goto ci
	}
	r = fF
	s = 883
	t = e
	goto e
i:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kN = m.G12
	if aF == kN {
		goto aL
	}
	kO = m.G11
	if aF == kO {
		goto aL
	}
	kP = m.G5
	if aF != kP {
		goto c2
	}
aL:
	kQ = m.G12
	gb = base.B2i32(aF == kQ)
c3:
	if gb != 0 {
		goto aM
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kR = m.G12
	if aG == kR {
		goto aN
	}
	kS = m.G11
	if aG == kS {
		goto aN
	}
	kT = m.G5
	if aG != kT {
		goto c4
	}
aN:
	kU = m.G12
	ge = base.B2i32(aG == kU)
c5:
	if ge != 0 {
		goto aM
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kV = m.G12
	if aH == kV {
		goto aO
	}
	kW = m.G11
	if aH == kW {
		goto aO
	}
	kX = m.G5
	if aH != kX {
		goto c6
	}
aO:
	kY = m.G12
	gh = base.B2i32(aH == kY)
c7:
	if gh == 0 {
		goto v
	}
aM:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	gi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gi {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gi + 1
c8:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kZ = m.G12
	if aI == kZ {
		goto aP
	}
	k0 = m.G11
	if aI == k0 {
		goto aP
	}
	k1 = m.G5
	if aI != k1 {
		goto c9
	}
aP:
	k2 = m.G12
	gl = base.B2i32(aI == k2)
da:
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if gl != 0 {
		goto db
	}
	if a6 <= 1073741823 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = K
n:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k6 = m.G12
	if aK == k6 {
		goto aQ
	}
	k7 = m.G11
	if aK == k7 {
		goto aQ
	}
	k8 = m.G5
	if aK != k8 {
		goto dd
	}
aQ:
	k9 = m.G12
	gt = base.B2i32(aK == k9)
de:
	U = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if gt != 0 {
		goto df
	}
	if a7 <= 1073741823 {
		goto dg
	}
	z = U
o:
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = le
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	lu = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(lu, int64(32))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	li = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[171])))
	if ad != 0 {
		goto dh
	}
	h = z
	i = 889
	j = G
	k = e
	goto d
aR:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	goto i
aB:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f4 {
		f5 = b8
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f4 + 1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f5 = kM
di:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f5
	if a5 == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto i
	}
	f8 = a5
	goto aR
cj:
	ky = m.Env.PyObject_GetAttr(m, b3, fI)
	a = m.M
	ab = ky
	goto ck
cl:
	fL = 0
	kz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fM = m.Env.PySequence_Contains(m, ab, kz)
	a = m.M
	if !(fL <= fM) {
		h = fL
		i = fK
		j = ab
		k = e
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fN {
		goto aS
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fO
	if fO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aS:
	if fM != 1 {
		goto aB
	}
	kA = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[156])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	kB = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if fQ == 0 {
		goto dj
	}
	kC = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, b4, fP)
	a = m.M
	x = kC
dk:
	a3 = 0
	b5 = 884
	if x == a3 {
		r = a3
		s = b5
		t = e
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+52))
	fT = *(*int32)(unsafe.Add(a, uint32(fR)+56))
	if fT == 0 {
		goto aT
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if fU == 0 {
		goto aT
	}
	kE = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, x, b6)
	a = m.M
	y = kE
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y != 0 {
		goto dl
	}
	h = a3
	i = b5
	j = x
	k = e
	goto d
dj:
	kD = m.Env.PyObject_GetAttr(m, b4, fP)
	a = m.M
	x = kD
	goto dk
aT:
	if fS == 0 {
		goto dm
	}
	kF = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if kF != 0 {
		kG = Fn8826(m, x, b6)
		a = m.M
		y = kG
		goto aU
	}
dm:
	kH = Fn8827(m, x, b6)
	a = m.M
	y = kH
	goto aU
dl:
	fV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	kI = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[172])))
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if fY == 0 {
		goto dn
	}
	kK = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, y, fX)
	a = m.M
	b7 = kK
do:
	if b7 == 0 {
		r = a3
		s = b5
		t = e
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f1
	if a4 == f1 {
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f2 {
		goto i
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f3
	if f3 != 0 {
		goto i
	}
	f8 = a4
	goto aR
dn:
	kL = m.Env.PyObject_GetAttr(m, y, fX)
	a = m.M
	b7 = kL
	goto do
I:
	r = cc
	s = 888
	t = e
	goto e
c2:
	f9 = 0
	ga = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if ga < f9 {
		cc = f9
		goto I
	}
	gb = ga
	goto c3
aX:
	r = gQ
	s = 893
	t = e
	goto e
aY:
	r = gP
	s = 894
	t = e
	goto e
v:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 != 0 {
		goto dp
	}
	h = 0
	i = 899
	j = G
	k = e
	goto d
c4:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if gd < gc {
		cc = gc
		goto I
	}
	ge = gd
	goto c5
c6:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if gg < gf {
		cc = gf
		goto I
	}
	gh = gg
	goto c7
c9:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, aI)
	a = m.M
	if gk < gj {
		gQ = gj
		goto aX
	}
	gl = gk
	goto da
db:
	if 1073741823 < a6 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
dq:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k3
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	gn = 0
	q = m.Env.PyObject_VectorcallMethod(m, k5, b+16, int32(-2147483646), gn)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gq
	if gq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	if q == 0 {
		gQ = gn
		goto aX
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if aJ < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	L = q
	goto n
dc:
	*(*int32)(unsafe.Add(a, uint32(K))) = a6 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gm
	L = gm
	goto n
dr:
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if aJ == 1073741823 {
		L = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		L = q
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = q
	goto n
dd:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if gs < gr {
		gP = gr
		goto aY
	}
	gt = gs
	goto de
df:
	if 1073741823 < a7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
ds:
	lb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lb
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	gu = 0
	N = m.Env.PyObject_VectorcallMethod(m, ld, b+16, int32(-2147483646), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto a0
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a0:
	if N == 0 {
		gP = gu
		goto aY
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		z = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	if aL == 1073741823 {
		z = N
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL
	if aL != 0 {
		z = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = N
	goto o
dg:
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = la
	goto o
dh:
	gx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gx {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gx + 1
dt:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[174])))
	gy = m.Env.PyObject_VectorcallMethod(m, lk, b+16, int32(-2147483646), ad)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto a1
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gA
	if gA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gB {
		goto a2
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gC
	if gC != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gD {
		goto a3
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gE
	if gE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gF {
		goto a4
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG
	if gG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	if gy == 0 {
		h = 0
		i = 889
		j = G
		k = e
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gy
	gH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto v
dp:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gJ {
		gK = ca
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gJ + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = ll
du:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = gK
	cb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gL = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gL {
		gM = cb
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL + 1
	lm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gM = lm
dv:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	ln = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lp
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a9 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gN {
		goto J
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gO
	if gO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ce = b
	cf = a8
	goto K
}
