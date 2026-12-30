//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p45"
	"unsafe"
)

func Fn1383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g4
	lj = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 24705
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a9 + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 18628
	g7 = m.G13
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, a9+88888, c)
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
	Fn1227(m, g2+24682, 188, g2+1069)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bB + 24705
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bB + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bB + 18628
	lg = m.G13
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_Format(m, lh, bB+88888, c+32)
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
	cL = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[2])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[3])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[3])))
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
	hu = m.G27
	if aJ != hu {
		goto aZ
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hv = m.G27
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[4])))
	J = Fn1220(m, h5)
	a = m.M
	if J == 0 {
		r = S
		goto f
	}
	h6 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[5])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[3])))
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
	ig = m.G28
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
	U = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[6])))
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
	Fn1203(m, bd)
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
	Fn1203(m, gI)
	a = m.M
	Fn1203(m, gP)
	a = m.M
	Fn1203(m, gM)
	a = m.M
	Fn1203(m, gO)
	a = m.M
	Fn1203(m, gQ)
	a = m.M
	gR = m.G1
	Fn1227(m, gR+24682, gJ, gR+1069)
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
	hb = Fn1354(m, l3, cB, c+56, c+72, l2, a8, ha+24705)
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
	g6 = Fn1354(m, l3, cB, c+56, c+72, l2, a8, g5+24705)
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
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[7])))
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
	dJ = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[7])))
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
	ir = m.G27
	if aP != ir {
		goto bo
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	is = m.G27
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[4])))
	N = Fn1220(m, i7)
	a = m.M
	if N == 0 {
		r = L
		goto f
	}
	i8 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[8])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[7])))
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
	jh = m.G28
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
	X = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[6])))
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
	Fn1203(m, bj)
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
	Fn1264(m, aT, ew, ew)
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
	hZ = m.G11
	if y == hZ {
		goto aj
	}
	h0 = m.G12
	if y == h0 {
		goto aj
	}
	h1 = m.G5
	if y != h1 {
		goto bx
	}
aj:
	h2 = m.G11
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
	Fn1227(m, da+24682, 189, da+1069)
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
	hS = m.G11
	if x == hS {
		goto ak
	}
	hT = m.G12
	if x == hT {
		goto ak
	}
	hU = m.G5
	if x != hU {
		goto bC
	}
ak:
	hV = m.G11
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
	hy = m.G26
	if aJ != hy {
		goto bE
	}
	if b == g {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G26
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
	hw = m.G26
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
	hE = m.G10
	if aJ != hE {
		goto bM
	}
	if b == g {
		goto h
	}
	hF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hG = m.G10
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
	hC = m.G27
	if cX != hC {
		goto q
	}
	hD = Fn1370(m, b, g)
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
	hI = m.G32
	if aJ != hI {
		goto bO
	}
	if b == g {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = m.G32
	if c6 != hJ {
		goto bP
	}
	hK = Fn1384(m, b, g)
	a = m.M
	n = hK
	goto d
bO:
	hN = m.G41
	if aJ != hN {
		goto q
	}
	if b == g {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hO = m.G41
	if c7 != hO {
		goto bQ
	}
	hP = Fn1386(m, b, g)
	a = m.M
	n = hP
	goto d
bP:
	hL = m.G41
	if c6 != hL {
		goto q
	}
	hM = Fn1385(m, b, g)
	a = m.M
	n = hM
	goto d
bQ:
	hQ = m.G32
	if c7 != hQ {
		goto q
	}
	hR = Fn1387(m, b, g)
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
	Fn1264(m, aN, aO, aO)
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
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[9])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[9])))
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
	js = m.G27
	if aV != js {
		goto bX
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G27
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
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[4])))
	P = Fn1220(m, j3)
	a = m.M
	if P == 0 {
		r = Y
		goto f
	}
	j4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[10])))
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
	e6 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[9])))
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
	kd = m.G28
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
	aa = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[6])))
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
	Fn1203(m, bn)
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
	i1 = m.G11
	if B == i1 {
		goto av
	}
	i2 = m.G12
	if B == i2 {
		goto av
	}
	i3 = m.G5
	if B != i3 {
		goto b8
	}
av:
	i4 = m.G11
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
	iU = m.G11
	if A == iU {
		goto aw
	}
	iV = m.G12
	if A == iV {
		goto aw
	}
	iW = m.G5
	if A != iW {
		goto cc
	}
aw:
	iX = m.G11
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
	iv = m.G26
	if aP != iv {
		goto ce
	}
	be = 1
	if b == e {
		i = be
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G26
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
	it = m.G26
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
	iG = m.G10
	if aP != iG {
		goto cm
	}
	if b != e {
		goto cn
	}
	i = 1
	goto a
cf:
	iz = m.G27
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
	iB = m.G11
	if z == iB {
		goto ax
	}
	iC = m.G12
	if z == iC {
		goto ax
	}
	iD = m.G5
	if z != iD {
		goto cs
	}
ax:
	iE = m.G11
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
	iK = m.G32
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
	iI = m.G10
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
	iP = m.G41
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
	iL = m.G32
	if d3 == iL {
		iM = Fn1388(m, b, e)
		a = m.M
		i = iM
		goto a
	}
	iN = m.G41
	if d3 != iN {
		goto r
	}
	iO = Fn1389(m, b, e)
	a = m.M
	i = iO
	goto a
cx:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = m.G41
	if d4 == iQ {
		iR = Fn1390(m, b, e)
		a = m.M
		i = iR
		goto a
	}
	iS = m.G32
	if d4 != iS {
		goto r
	}
	iT = Fn1391(m, b, e)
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
	fs = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[11])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[11])))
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
	ko = m.G27
	if a0 != ko {
		goto cG
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kp = m.G27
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
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[4])))
	R = Fn1220(m, k4)
	a = m.M
	if R == 0 {
		r = ac
		goto f
	}
	k5 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[12])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[11])))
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
	le = m.G28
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
	ae = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[6])))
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
	Fn1203(m, bu)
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
	jV = m.G11
	if D == jV {
		goto aG
	}
	jW = m.G12
	if D == jW {
		goto aG
	}
	jX = m.G5
	if D != jX {
		goto cU
	}
aG:
	jY = m.G11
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
	jB = m.G26
	if aV != jB {
		goto cW
	}
	if b == h {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jC = m.G26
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
	ju = m.G26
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
	jw = m.G11
	if C == jw {
		goto aH
	}
	jx = m.G12
	if C == jx {
		goto aH
	}
	jy = m.G5
	if C != jy {
		goto c5
	}
aH:
	jz = m.G11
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
	jH = m.G10
	if aV != jH {
		goto c7
	}
	if b == h {
		goto j
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = m.G10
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
	jF = m.G27
	if eL != jF {
		goto s
	}
	jG = Fn1392(m, b, h)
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
	jL = m.G32
	if aV != jL {
		goto c9
	}
	if b == h {
		goto j
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jM = m.G32
	if eU != jM {
		goto da
	}
	jN = Fn1393(m, b, h)
	a = m.M
	o = jN
	goto e
c9:
	jQ = m.G41
	if aV != jQ {
		goto s
	}
	if b == h {
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jR = m.G41
	if eV != jR {
		goto db
	}
	jS = Fn1395(m, b, h)
	a = m.M
	o = jS
	goto e
da:
	jO = m.G41
	if eU != jO {
		goto s
	}
	jP = Fn1394(m, b, h)
	a = m.M
	o = jP
	goto e
db:
	jT = m.G32
	if eV != jT {
		goto s
	}
	jU = Fn1396(m, b, h)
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
	Fn1264(m, aZ, fp, fp)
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
	kW = m.G11
	if G == kW {
		goto aJ
	}
	kX = m.G12
	if G == kX {
		goto aJ
	}
	kY = m.G5
	if G != kY {
		goto dh
	}
aJ:
	kZ = m.G11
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
	kx = m.G26
	if a0 != kx {
		goto dj
	}
	bq = 1
	if b == f {
		j = bq
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ky = m.G26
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
	kq = m.G26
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
	ks = m.G11
	if E == ks {
		goto aK
	}
	kt = m.G12
	if E == kt {
		goto aK
	}
	ku = m.G5
	if E != ku {
		goto ds
	}
aK:
	kv = m.G11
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
	kI = m.G10
	if a0 != kI {
		goto du
	}
	if b != f {
		goto dv
	}
	j = 1
	goto b
dk:
	kB = m.G27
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
	kD = m.G11
	if F == kD {
		goto aL
	}
	kE = m.G12
	if F == kE {
		goto aL
	}
	kF = m.G5
	if F != kF {
		goto dA
	}
aL:
	kG = m.G11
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
	kM = m.G32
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
	kK = m.G10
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
	kR = m.G41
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
	kN = m.G32
	if fS == kN {
		kO = Fn1397(m, b, f)
		a = m.M
		j = kO
		goto b
	}
	kP = m.G41
	if fS != kP {
		goto t
	}
	kQ = Fn1398(m, b, f)
	a = m.M
	j = kQ
	goto b
dF:
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kS = m.G41
	if fT == kS {
		kT = Fn1399(m, b, f)
		a = m.M
		j = kT
		goto b
	}
	kU = m.G32
	if fT != kU {
		goto t
	}
	kV = Fn1400(m, b, f)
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
	Fn1264(m, a4, gn, gn)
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
func Fn3312(m *base.Module, l0 int32) int32 {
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
	b7 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[13])))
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
	m.Env.PyErr_SetString(m, gt, gr+83769)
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
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[13]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[14]))) = aR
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
	cc = m.Env.PyImport_AddModuleRef(m, cb+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[15]))) = cc
	if cc == 0 {
		w = z
		goto e
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[16]))) = ce
	if ce == 0 {
		w = z
		goto e
	}
	cf = 0
	bg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[13])))
	gv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	gw = m.Env.PyObject_SetAttrString(m, gu, bg+71284, gv)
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
	gj = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[13])))
	if gj == 0 {
		goto ay
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[14])))
	if l^1|base.B2i32(lb == 0) != 0 {
		bf = gj
		goto az
	}
	b4 = m.G1
	Fn3332(m, b4+3200, k, b4+682)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[13])))
	if gk == 0 {
		x = b
		goto f
	}
	bf = gk
az:
	lc = m.G1
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[13]))) = 0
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
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi + 3205
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi + 38923
	ch = b + 64
	gy = m.Env.PyOS_snprintf(m, ch, int32(200), bi+58098, b+cg)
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
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[17]))) = cj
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
	cm = m.Env.PyBytes_FromStringAndSize(m, cl+89434, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[18]))) = cm
	if cm == 0 {
		c = ck
		d = z
		e = 0
		goto a
	}
	cn = 0
	co = m.G1
	cp = m.Env.PyUnicode_FromStringAndSize(m, co+89434, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[19]))) = cp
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
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB+305520+bk))))
	Y = cs
	aS = gC | 65280
	L = bk + 1
aF:
	if aS&1 == 0 {
		goto aG
	}
	gD = m.G1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD+305520+L))))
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
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI+304736+aW))))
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
	cv = gF + 305520 + L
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
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(gG+305520+L+2))))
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
	m.Env.PyErr_SetString(m, k8, k6+57320)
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
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+305440+aZ+68))))
	cE = gM & 2047
	cF = m.Env.PyBytes_FromStringAndSize(m, an+bs, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD+783812+aZ+976))) = cF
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
	*(*int32)(unsafe.Add(a, uint32(gL+783812+aW+212))) = aY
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN+783812+bu)))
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
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[20]))) = cO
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
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[21]))) = cP
	if cP == 0 {
		w = bv
		goto e
	}
	a0 = 1
	gS = m.G1
	cQ = m.Env.PyLong_FromLong(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[22]))) = cQ
	if cQ == 0 {
		w = a0
		goto e
	}
	gT = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[23]))) = cR
	if cR == 0 {
		w = a0
		goto e
	}
	gU = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[24]))) = cS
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
	cV = Fn3313(m, 0, cU+642800, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[25]))) = cV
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[25])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[25])))
	c0 = Fn3313(m, g1, bx+642888, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[26]))) = c0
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[27])))
	if g4 == 0 {
		goto a0
	}
	c1 = 0
	by = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[13])))
	g6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	g7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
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
	ha = m.Env.PyDict_GetItemString(m, bz, g9+3205)
	a = m.M
	if ha != 0 {
		goto a1
	}
	c2 = 0
	c3 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[13])))
	hc = m.Env.PyDict_SetItemString(m, bz, c3+3205, hb)
	a = m.M
	if hc < c2 {
		q = c2
		goto d
	}
a1:
	c4 = 0
	hd = Fn3314(m)
	a = m.M
	if hd < c4 {
		q = c4
		goto d
	}
	c5 = 0
	he = Fn3315(m)
	a = m.M
	if he < c5 {
		q = c5
		goto d
	}
	c6 = 0
	hf = Fn3316(m)
	a = m.M
	if hf < c6 {
		q = c6
		goto d
	}
	c7 = 0
	hg = Fn3317(m)
	a = m.M
	if hg < c7 {
		q = c7
		goto d
	}
	c8 = 0
	c9 = 1
	hh = Fn3318(m)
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[30])))
	N = Fn3319(m, hj, bA, bA)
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
	hk = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[14])))
	hl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hn
	dg = 1
	ho = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[32])))
	O = Fn3319(m, ho, b+64, dg)
	a = m.M
	if O == 0 {
		c = de
		d = 11
		e = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	hp = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[31])))
	Z = Fn3320(m, O, dh)
	a = m.M
	if Z == 0 {
		aK = 0
		aL = 11
		aM = O
		aN = 1
		goto n
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[14])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hw
	aa = Fn3321(m, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	if aa == 0 {
		k = 13
		l = 1
		goto c
	}
	bB = 0
	dm = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[14])))
	hy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[37])))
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
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[33])))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[38])))
	f = Fn3322(m, dq, dq, hA)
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
	hB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	hD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	hE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[40])))
	r = Fn3323(m, aq+642560, hB, hC, hD, hE)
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
	bC = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = bC
	ds = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ds {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds + 1
a3:
	hH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G9
	hJ = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[42])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[33])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[44])))
	P = Fn3323(m, ar+642576, hM, hN, hO, hP)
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[45])))
	Q = Fn3324(m, hS, b+68, -2147483647)
	a = m.M
	Fn3311(m, bF)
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
	hU = m.G9
	hV = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[46])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[47])))
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[48])))
	A = Fn3323(m, as+642592, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		h = dE
		i = g
		goto b
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h4 = m.G9
	h5 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[49])))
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
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[50])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	s = Fn3323(m, at+642608, h8, h9, ia, ib)
	a = m.M
	if s == 0 {
		h = dJ
		i = g
		goto b
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	id = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = bG
	dK = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dK + 1
bb:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ig = m.G9
	ih = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[53])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	il = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[33])))
	im = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	in = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
	B = Fn3323(m, au+642624, ik, il, im, in)
	a = m.M
	if B == 0 {
		h = dP
		i = g
		goto b
	}
	io = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iq = m.G9
	ir = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[56])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[57])))
	iv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[33])))
	iw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	ix = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	C = Fn3323(m, av+642640, iu, iv, iw, ix)
	a = m.M
	if C == 0 {
		h = dU
		i = g
		goto b
	}
	iy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G9
	iB = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[59])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[60])))
	iF = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[33])))
	iG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	iH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	D = Fn3323(m, aw+642656, iE, iF, iG, iH)
	a = m.M
	if D == 0 {
		h = dZ
		i = g
		goto b
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iK = m.G9
	iL = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[62])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	iP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[33])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	iR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[64])))
	E = Fn3323(m, ax+642672, iO, iP, iQ, iR)
	a = m.M
	if E == 0 {
		h = d4
		i = g
		goto b
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iU = m.G9
	iV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[65])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[33])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[14])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	t = Fn3323(m, ay+642688, iY, iZ, i0, i1)
	a = m.M
	if t == 0 {
		h = d9
		i = g
		goto b
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i3 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bH
	ea = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ea {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ea + 1
bm:
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i5 = m.G9
	i6 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[69])))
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
	i9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	ja = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	jb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	jc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[71])))
	F = Fn3323(m, az+642704, i9, ja, jb, jc)
	a = m.M
	if F == 0 {
		h = ef
		i = g
		goto b
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jf = m.G9
	jg = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[72])))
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
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[14])))
	jm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[74])))
	G = Fn3323(m, aA+642720, jj, jk, jl, jm)
	a = m.M
	if G == 0 {
		h = ek
		i = g
		goto b
	}
	jn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jp = m.G9
	jq = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[75])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[33])))
	ju = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	R = Fn3325(m, jt, ju, f)
	a = m.M
	if R == 0 {
		h = ep
		i = g
		goto b
	}
	jv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	er = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[14])))
	jx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[33])))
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
	jz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	jA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[33])))
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14])))
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[76])))
	H = Fn3323(m, aB+642736, jz, jA, jB, jC)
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
	k3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[14])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[77])))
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
	Fn3311(m, bY)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	Fn3311(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	Fn3311(m, b0)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3335(m, a4, k0, k1, k2)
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
	bI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = bI
	ew = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ew {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ew + 1
bv:
	ex = 0
	ey = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[14])))
	jG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[34])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[36])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[33])))
	jK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	jL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[79])))
	S = Fn3323(m, aC+642752, jI, jJ, jK, jL)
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
	jN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[14])))
	jO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[36])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
	jS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	jT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	T = Fn3323(m, aD+642768, jQ, jR, jS, jT)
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
	jV = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[14])))
	jW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[35])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[81])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[33])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[82])))
	U = Fn3323(m, aE+642784, jY, jZ, j0, j1)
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
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[14])))
	j4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[81])))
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
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[28])))
	ab = Fn3326(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	if ab == 0 {
		k = 345
		l = 1
		goto c
	}
	eN = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[29])))
	eO = Fn3327(m, ab, j9)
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[30])))
	I = Fn3326(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	if I == 0 {
		k = 346
		l = 1
		goto c
	}
	kc = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[83])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[81])))
	ac = Fn3326(m, kh)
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[30])))
	J = Fn3326(m, kl)
	a = m.M
	if J == bP {
		c = bP
		d = a3
		e = bJ
		goto a
	}
	km = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[83])))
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[33])))
	aF = Fn3326(m, kj)
	a = m.M
	if aF == 0 {
		c = bK
		d = bM
		e = bL
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = Fn3324(m, aF, b+68, -2147483648)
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
	a2 = Fn3324(m, ac, b+68, -2147483647)
	a = m.M
	Fn3311(m, bN)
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
	ae = Fn3328(m, W, o)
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
	kq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[14])))
	kr = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[84])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[84])))
	af = Fn3326(m, ku)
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
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	p = Fn3324(m, kw, b+68, -2147483647)
	a = m.M
	Fn3311(m, bR)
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[86])))
	n = Fn3329(m, p, ky)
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
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[87])))
	ah = Fn3329(m, p, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	if ah == fk {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = Fn3324(m, ah, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	fl = 0
	Fn3311(m, fl)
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
	Fn3330(m, a4, b+48, b+44, b+40)
	a = m.M
	fr = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[14])))
	kC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[88])))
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
	Fn3311(m, bT)
	a = m.M
	bX = 0
	Fn3311(m, bX)
	a = m.M
	Fn3311(m, bU)
	a = m.M
	Fn3311(m, bW)
	a = m.M
	Fn3311(m, bX)
	a = m.M
	Fn3311(m, bS)
	a = m.M
	fQ = m.G1
	Fn3332(m, fQ+3205, bV, fQ+682)
	a = m.M
	Fn3333(m, a4, b+60, b+56, b+52)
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
	v = Fn3331(m, n, aJ)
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
	kR = m.G11
	if v == kR {
		goto ai
	}
	kS = m.G12
	if v == kS {
		goto ai
	}
	kT = m.G5
	if v != kT {
		goto bG
	}
ai:
	kU = m.G11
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
	Fn3334(m, kW, bY, bZ, b0)
	a = m.M
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
l:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3335(m, a4, kX, kY, kZ)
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[81])))
	u = Fn3326(m, kF)
	a = m.M
	if u == 0 {
		a7 = a5
		a8 = ai
		a9 = 0
		goto k
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[33])))
	X = Fn3326(m, kH)
	a = m.M
	if X == 0 {
		a7 = a5
		a8 = ai
		a9 = u
		goto k
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[88])))
	aj = Fn3326(m, kJ)
	a = m.M
	if aj == 0 {
		fM = X
		fN = a5
		fO = ai
		fP = u
		goto bF
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[84])))
	aG = Fn3326(m, kL)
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
	ak = Fn3324(m, X, b+68, -2147483646)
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
	aH = Fn3324(m, u, b+68, -2147483647)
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
	Fn3311(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	kN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3311(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	kO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3311(m, kO)
	a = m.M
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[89])))
	aI = Fn3331(m, n, kQ)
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
	m.Env.PyErr_SetString(m, lg, le+3200)
	a = m.M
	x = b
	goto f
aA:
	gn = 0
	goto aB
}
func Fn3464(m *base.Module) int32 {
	a := m.M
	var bR, b, aA, c, aj, bS, bT, bU, bV, aB, O, bW, bX, bY, bZ, b0 int32
	var b1, aC, ak, b2, b3, b4, b5, aD, V, b6, b7, b8, b9, ca, aE, H int32
	var cb, cc, cd, ce, cf, cg, ch, aF, al, ci, cj, ck, cl, aG, W, cm int32
	var cn, co, cp, cq, aH, X, cr, cs, ct, cu, cv, aI, Y, cw, cx, cy int32
	var cz, cA, aJ, B, cB, cC, cD, cE, cF, cG, cH, aK, I, cI, cJ, cK int32
	var cL, cM, cN, cO, aL, am, cP, cQ, cR, cS, aM, an, cT, cU, cV, cW int32
	var aN, y, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aO, Z, c6, c7, c8 int32
	var c9, da, aP, o, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, aQ int32
	var p, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aR, s, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, aS, z, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, aT, aa, dP, dQ, dR, dS, dT, aU, ao, dU, dV, dW, dX, aV int32
	var ap, dY, dZ, d0, d1, aW, k, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aX, A, ef, eg, eh, ei, aY, ej, ek, el, em, aZ int32
	var t, en, eo, ep, eq, er, es, et, eu, ev, ew, a0, ab, ex, ey, ez int32
	var eA, eB, a1, l, eC, eD, eE, a2, eF, aw, eG, eH, eI, eJ, eK, eL int32
	var eM, a3, P, eN, eO, eP, eQ, eR, eS, a4, u, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, a5, ac, e3, a6, e4, e5, e6, a7, d, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, a8, n, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a9, aq, fF, fG, fH, fI, ba, ar, fJ, fK, fL, fM, bb, j int32
	var fN, fO, fP, fQ, fR, bc, fS, fT, fU, fV, fW, fX, fY, bd, q, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, be, i, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, bf, v, gr, gs int32
	var gt, as, gu, gv, gw, gx, gy, gz, bg, ad, gA, gB, gC, gD, gE, bh int32
	var C, gF, gG, gH, gI, gJ, gK, gL, gM, bi, ae, gN, gO, gP, gQ, gR int32
	var bj, Q, gS, gT, gU, gV, gW, gX, bk, R, gY, gZ, g0, g1, g2, g3 int32
	var bl, S, g4, g5, g6, g7, g8, g9, bm, f, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, bn, ho, hp, hq, hr, hs, bo, e int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, bp, T, hP, hQ, hR, hS, hT, hU, bq, D int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, br, at, h3, h4, h5, h6, bs, g int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, bt, U, it, iu, iv, iw, ix, iy, bu, r, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bv, E, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, bw, au, iR, iS, iT, iU, bx, af, iV, iW, iX, iY, iZ int32
	var by, J, i0, i1, i2, i3, i4, i5, i6, bz, F, i7, i8, i9, ja, jb int32
	var jc, jd, je, bA, K, jf, jg, jh, ji, jj, jk, jl, bB, w, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, bC, G, jv, jw, jx, jy, jz, jA, jB int32
	var jC, bD, L, jD, jE, jF, jG, jH, jI, jJ, bE, x, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bF, N, jU, jV, jW, jX, jY, jZ, j0, bG int32
	var ag, j1, j2, j3, j4, j5, bH, ah, j6, j7, j8, j9, ka, bI, h, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, ax, bJ int32
	var kq, kr, ks, bK, ai, kt, ku, kv, kw, kx, bL, bM, bN, ay, bO, az int32
	var bP, bQ, av int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	bR = m.G0
	b = bR - 640
	m.G0 = b
	aA = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		av = aA
		goto b
	}
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bS
	ky = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ky
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92])))
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93])))
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94])))
	aB = Fn3497(m, b+536, b+544, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bY
	kz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kz
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92])))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[100])))
	aC = Fn3497(m, b+528, b+544, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[101]))) = aC
	if aC == 0 {
		goto a
	}
	ak = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	kA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kA
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	aD = Fn3497(m, b+520, b+544, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[106]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b7
	kB = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kB
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104])))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	aE = Fn3497(m, b+512, b+544, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[110]))) = aE
	if aE == 0 {
		goto a
	}
	H = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ce
	kC = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kC
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	aF = Fn3497(m, b+504, b+544, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118]))) = aF
	if aF == 0 {
		goto a
	}
	al = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ci
	kD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kD
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[121])))
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[122])))
	aG = Fn3497(m, b+496, b+544, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[123]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	kE = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kE
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[126])))
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[127])))
	aH = Fn3497(m, b+488, b+544, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[128]))) = aH
	if aH == 0 {
		goto a
	}
	X = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cs
	kF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kF
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[126])))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
	aI = Fn3497(m, b+480, b+544, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[131]))) = aI
	if aI == 0 {
		goto a
	}
	Y = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cx
	kG = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kG
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[126])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133])))
	aJ = Fn3497(m, b+472, b+544, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134]))) = aJ
	if aJ == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cE
	kH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kI
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	aK = Fn3497(m, b+464, b+544, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139]))) = aK
	if aK == 0 {
		goto a
	}
	I = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cL
	kJ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kJ
	cM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	aL = Fn3497(m, b+456, b+544, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142]))) = aL
	if aL == 0 {
		goto a
	}
	am = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cP
	kK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kK
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	cS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[146])))
	aM = Fn3497(m, b+448, b+544, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[147]))) = aM
	if aM == 0 {
		goto a
	}
	an = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cT
	kL = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kL
	cU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[150])))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[151])))
	aN = Fn3497(m, b+440, b+544, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[152]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c2
	kM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kM
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	aO = Fn3497(m, b+432, b+544, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c7
	kN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kN
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[164])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[165])))
	aP = Fn3497(m, b+424, b+544, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[166]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	kO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kO
	aQ = Fn3497(m, b+416, b+544, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	kP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kP
	aR = Fn3497(m, b+408, b+544, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177]))) = aR
	if aR == 0 {
		goto a
	}
	s = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dB
	kQ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = kQ
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	kR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kR
	aS = Fn3497(m, b+400, b+544, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186]))) = aS
	if aS == 0 {
		goto a
	}
	z = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dL
	kS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kS
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	aT = Fn3497(m, b+392, b+544, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[192]))) = aT
	if aT == 0 {
		goto a
	}
	aa = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dQ
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kT
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[196])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	aU = Fn3497(m, b+384, b+544, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[198]))) = aU
	if aU == 0 {
		goto a
	}
	ao = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dU
	kU = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kU
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[200])))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[201])))
	aV = Fn3497(m, b+376, b+544, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[202]))) = aV
	if aV == 0 {
		goto a
	}
	ap = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	kV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kV
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[204])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[205])))
	aW = Fn3497(m, b+368, b+544, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[206]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eb
	kW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kW
	ec = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	aX = Fn3497(m, b+360, b+544, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ei
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aY
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ej
	kX = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	aZ = Fn3497(m, b+352, b+544, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[219]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = er
	es = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = es
	et = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	kY = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kY
	a0 = Fn3497(m, b+344, b+544, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ey
	kZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[92])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[221])))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	a1 = Fn3497(m, b+336, b+544, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[227]))) = a1
	if a1 == 0 {
		goto a
	}
	l = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eE
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = a2
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eF
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aw
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eJ
	k0 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k0
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	a3 = Fn3497(m, b+328, b+544, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234]))) = a3
	if a3 == 0 {
		goto a
	}
	P = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eP
	k1 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[236])))
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[237])))
	a4 = Fn3497(m, b+320, b+544, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[238]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[241])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	k2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k2
	a5 = Fn3497(m, b+312, b+544, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244]))) = a5
	if a5 == 0 {
		goto a
	}
	ac = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	k3 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k3
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[247])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[248])))
	a7 = Fn3497(m, b+304, b+544, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[249]))) = a7
	if a7 == 0 {
		goto a
	}
	d = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fh
	k4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = k4
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	k5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k5
	a8 = Fn3497(m, b+296, b+544, fs, fr, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268]))) = a8
	if a8 == 0 {
		goto a
	}
	n = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fB
	k6 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k6
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	a9 = Fn3497(m, b+288, b+544, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273]))) = a9
	if a9 == 0 {
		goto a
	}
	aq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fF
	k7 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k7
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[275])))
	fI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	ba = Fn3497(m, b+280, b+544, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[277]))) = ba
	if ba == 0 {
		goto a
	}
	ar = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fJ
	k8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k8
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[275])))
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[279])))
	bb = Fn3497(m, b+272, b+544, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[280]))) = bb
	if bb == 0 {
		goto a
	}
	j = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fR
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bc
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fS
	k9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = base.I64_rotl(k9, int64(32))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = fV
	la = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = la
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	bd = Fn3497(m, b+264, b+544, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289]))) = bd
	if bd == 0 {
		goto a
	}
	q = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	lb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lb
	be = Fn3497(m, b+256, b+544, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296]))) = be
	if be == 0 {
		goto a
	}
	i = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gk
	lc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = lc
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gm
	ld = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ld
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305])))
	bf = Fn3497(m, b+248, b+544, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306]))) = bf
	if bf == 0 {
		goto a
	}
	v = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gt
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = as
	gu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = as
	gv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	gw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gw
	le = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	gx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	gy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[311])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	bg = Fn3497(m, b+240, b+544, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313]))) = bg
	if bg == 0 {
		goto a
	}
	ad = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gB
	lf = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lf
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[316])))
	gE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[317])))
	bh = Fn3497(m, b+232, b+544, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[318]))) = bh
	if bh == 0 {
		goto a
	}
	C = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gJ
	lg = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	bi = Fn3497(m, b+224, b+544, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323]))) = bi
	if bi == 0 {
		goto a
	}
	ae = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gO
	lh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lh
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[325])))
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[326])))
	bj = Fn3497(m, b+216, b+544, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[327]))) = bj
	if bj == 0 {
		goto a
	}
	Q = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gU
	li = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = li
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[330])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[331])))
	bk = Fn3497(m, b+208, b+544, gV, gW, gX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[332]))) = bk
	if bk == 0 {
		goto a
	}
	R = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	lj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lj
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	g2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[336])))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[337])))
	bl = Fn3497(m, b+200, b+544, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[338]))) = bl
	if bl == 0 {
		goto a
	}
	S = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g6
	lk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lk
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[92])))
	g8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[341])))
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[337])))
	bm = Fn3497(m, b+192, b+544, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[342]))) = bm
	if bm == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hi
	ll = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ll
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hn
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bn
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360])))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	lm = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lm
	bo = Fn3497(m, b+184, b+544, hs, hr, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ln
	bp = Fn3497(m, b+176, b+544, hO, hN, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372]))) = bp
	if bp == 0 {
		goto a
	}
	T = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hR
	lo = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	hS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	hT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[376])))
	hU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[377])))
	bq = Fn3497(m, b+168, b+544, hS, hT, hU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[378]))) = bq
	if bq == 0 {
		goto a
	}
	D = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hZ
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[384])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[385])))
	br = Fn3497(m, b+160, b+544, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[386]))) = br
	if br == 0 {
		goto a
	}
	at = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h3
	lq = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[388])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[389])))
	bs = Fn3497(m, b+152, b+544, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[390]))) = bs
	if bs == 0 {
		goto a
	}
	g = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[400])))
	lr = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	bt = Fn3497(m, b+144, b+544, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402]))) = bt
	if bt == 0 {
		goto a
	}
	U = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iv
	ls = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	iw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	ix = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[405])))
	iy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[406])))
	bu = Fn3497(m, b+136, b+544, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[407]))) = bu
	if bu == 0 {
		goto a
	}
	r = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	lt = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lt
	iF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[411])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[412])))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	lu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lu
	bv = Fn3497(m, b+128, b+544, iI, iH, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[414]))) = bv
	if bv == 0 {
		goto a
	}
	E = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	lv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lv
	iO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[416])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[417])))
	bw = Fn3497(m, b+120, b+544, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[418]))) = bw
	if bw == 0 {
		goto a
	}
	au = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iR
	lw = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lw
	iS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[92])))
	iT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[420])))
	iU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[421])))
	bx = Fn3497(m, b+112, b+544, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[422]))) = bx
	if bx == 0 {
		goto a
	}
	af = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iW
	lx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lx
	iX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[425])))
	iZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[426])))
	by = Fn3497(m, b+104, b+544, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[427]))) = by
	if by == 0 {
		goto a
	}
	J = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i3
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ly
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[431])))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[432])))
	bz = Fn3497(m, b+96, b+544, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[433]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jb
	lz = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lz
	jc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	jd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[438])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[439])))
	bA = Fn3497(m, b+88, b+544, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[440]))) = bA
	if bA == 0 {
		goto a
	}
	K = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ji
	lA = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lA
	jj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[443])))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[444])))
	bB = Fn3497(m, b+80, b+544, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[445]))) = bB
	if bB == 0 {
		goto a
	}
	w = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jo
	lB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lB
	jp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	jt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[446])))
	ju = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[447])))
	lC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lC
	bC = Fn3497(m, b+72, b+544, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[449]))) = bC
	if bC == 0 {
		goto a
	}
	G = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jz
	lD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lD
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[454])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[455])))
	bD = Fn3497(m, b+64, b+544, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[456]))) = bD
	if bD == 0 {
		goto a
	}
	L = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jG
	lE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lE
	jH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	jI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[454])))
	jJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[458])))
	bE = Fn3497(m, b+56, b+544, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[459]))) = bE
	if bE == 0 {
		goto a
	}
	x = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	jS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[463])))
	jT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[464])))
	lF = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lF
	bF = Fn3497(m, b+48, b+544, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[466]))) = bF
	if bF == 0 {
		goto a
	}
	N = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jX
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lG
	jY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[472])))
	j0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[473])))
	bG = Fn3497(m, b+40, b+544, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[474]))) = bG
	if bG == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j2
	lH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lH
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[476])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[477])))
	bH = Fn3497(m, b+32, b+544, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[478]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j7
	lI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lI
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[481])))
	ka = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[482])))
	bI = Fn3497(m, b+24, b+544, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[483]))) = bI
	if bI == 0 {
		goto a
	}
	h = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = kp
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bJ
	kq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[494])))
	kr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[495])))
	ks = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	lJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lJ
	bK = Fn3497(m, b+16, b+544, ks, kr, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[497]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ku
	lK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lK
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	kw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[500])))
	kx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[501])))
	bL = Fn3497(m, b+8, b+544, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[502]))) = bL
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		av = 0
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	ay = 0
	if bN == ay {
		bQ = ay
		goto c
	}
	av = ay
b:
	m.G0 = b + 640
	return av
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = bQ
	goto b
a:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		av = aA
		goto b
	}
	az = -1
	bP = bO + az
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		av = az
		goto b
	}
	bQ = az
	goto c
}
func Fn3738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aG, c7, U, aH, ao, aI, ap, aJ, c8, aK, c9, aq, aL, ar int32
	var aM, V, da, db, dc, dd, aN, de, aO, as, at, aP, df, aQ, aR, au int32
	var A, B, dg, dh, di, dj, aS, dk, N, C, dl, dm, d, aT, dn, do int32
	var aU, n, aV, aW, aX, aY, dp, dq, dr, ds, av, aZ, a0, a1, a2, aw int32
	var a3, dt, du, q, ax, dv, ay, dw, a4, dx, dy, dz, dA, D, dB, dC int32
	var W, X, a5, a6, a7, a8, az, O, a9, ba, bb, E, bc, bd, be, bf int32
	var Y, Z, bg, bh, bi, dD, dE, t, r, bj, bk, bl, h, dF, bm, bn int32
	var u, dG, bo, bp, bq, e, dH, br, bs, v, bt, bu, bv, aa, dI, bw int32
	var w, dJ, ab, aA, bx, by, bz, bA, P, F, bB, bC, aB, c, bD, bE int32
	var bF, bG, bH, bI, bJ, ac, dK, aC, x, dL, bK, aD, bL, aE, bM, dM int32
	var y, f, g, dN, bN, dO, bO, dP, dQ, dR, dS, bP, bQ, dT, dU, ad int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, dV, b2, dW, b3, dX int32
	var dY, dZ, b4, d0, d1, d2, d3, G, b5, b6, b7, b8, d4, d5, b9, ca int32
	var d6, d7, o, p, cb, cc, s, H, I, J, d8, cd, d9, ea, eb, ce int32
	var ec, ed, ee, ef, i, cf, cg, ch, ci, eg, eh, ei, ej, ek, aF, cj int32
	var ck, el, ae, z, cl, af, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, ag, cB, cC, cD, cE, cF, cG, cH, cI, j, k int32
	var l, ah, cJ, cK, cL, cM, Q, R, ai, cN, cO, cP, cQ, cR, cS, K int32
	var L, cT, cU, cV, cW, aj, cX, cY, ak, cZ, c0, S, al, em, en, eo int32
	var am, c1, c2, an, c3, c4, c5, T int32
	var ep int64
	_, _ = dc, eo
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	ep = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	if l3 == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto C
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto D
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 50752
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, V+88888, b)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	c5 = m.G1
	Fn3477(m, c5+50745, 1323, c5+1979)
	a = m.M
	T = 0
g:
	m.G0 = b + 96
	return T
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 50752
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 18628
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, al+88888, b+32)
	a = m.M
	goto e
aj:
	S = A + 2
	goto d
ak:
	S = A + 3
	goto d
h:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[364])))
	d = Fn3474(m, dm, C, C)
	a = m.M
	if d != 0 {
		goto al
	}
	o = C
	p = 1326
a:
	j = 0
	k = o
	l = p
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if k == 0 {
		Q = j
		R = l
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		Q = j
		R = l
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	if cM != 0 {
		Q = j
		R = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = j
	R = l
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	cP = m.G1
	Fn3477(m, cP+50745, R, cP+1979)
	a = m.M
	K = Q
	L = 0
E:
	if d == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if K == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		T = L
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		T = L
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0
	if c0 != 0 {
		T = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = L
	goto g
F:
	aO = (2 - l2) & 3
	if aO == 0 {
		au = l2
		goto am
	}
	as = l2
	at = b + 64 + l2<<2
	aP = aO
an:
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if df == 0 {
		S = as
		goto d
	}
	aQ = as + 1
	aR = aP + -1
	if aR != 0 {
		as = aQ
		at = at + 4
		aP = aR
		goto an
	}
	au = aQ
am:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = au
	B = b + 64 + au<<2
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if dg == 0 {
		S = A
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dh != 0 {
		goto ap
	}
	S = A + 1
	goto d
ag:
	dd = m.G1
	aN = 0
	de = Fn3620(m, l3, aH, b+72, b+64, l2, U, dd+50752, aN)
	a = m.M
	if de < aN {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto h
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c8 = m.G1
	aK = 0
	c9 = Fn3620(m, l3, aH, b+72, b+64, l2, U, c8+50752, aK)
	a = m.M
	if c9 < aK {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto D
ap:
	di = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if di == 0 {
		goto aj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dj == 0 {
		goto ak
	}
	aS = A + 4
	if aS != 2 {
		A = aS
		B = B + 16
		goto ao
	}
	goto h
c:
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		K = c
		L = cQ
		goto E
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	K = c
	L = cS
	goto E
G:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto c
H:
	cc = m.G1
	Fn3477(m, cc+50745, cb, cc+1979)
	a = m.M
	Fn3478(m, ac, b+88, b+92, b+84)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if J == 0 {
		z = s
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if cd != 0 {
		goto au
	}
	d9 = m.Env.PyObject_Call(m, e, J, int32(0))
	a = m.M
	i = d9
I:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto J
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto K
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if i == 0 {
		z = s
		goto p
	}
	eg = m.G11
	if i == eg {
		goto L
	}
	eh = m.G12
	if i == eh {
		goto L
	}
	ei = m.G5
	if i != ei {
		goto av
	}
L:
	ej = m.G11
	aF = base.B2i32(i == ej)
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if aF < 0 {
		z = s
		goto p
	}
	if aF != 0 {
		goto ax
	}
	el = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3522(m, el, s, H, I)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	z = ae
p:
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = y
	if af == 0 {
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		j = c
		k = z
		l = h
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		j = c
		k = z
		l = h
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		j = c
		k = z
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = c
	k = z
	l = h
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aU = 0
	n = m.Env.PyObject_VectorcallMethod(m, do, b+72, int32(-2147483646), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto N
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = 1328
	if n == aX {
		o = aU
		p = aY
		goto a
	}
	dp = m.G11
	if n == dp {
		goto O
	}
	dq = m.G12
	if n == dq {
		goto O
	}
	dr = m.G5
	if n != dr {
		goto az
	}
O:
	ds = m.G11
	a0 = base.B2i32(n == ds)
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	if a0 != 0 {
		goto aB
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[506])))
	q = Fn3481(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ax = 1329
	if q == a3 {
		o = aw
		p = ax
		goto a
	}
	dv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[507])))
	dw = m.G5
	if ay == dw {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	dy = m.G10
	if a4 == dy {
		goto Q
	}
	if dx&268435456 == 0 {
		goto Q
	}
aC:
	dz = m.Env.PyNumber_Remainder(m, ay, N)
	a = m.M
	D = dz
aD:
	if D == 0 {
		o = aw
		p = ax
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = m.G28
	if dB == dC {
		goto aE
	}
	az = 0
	O = q
	a9 = b + 76
	ba = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bb = 0
	E = Fn3502(m, O, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn3459(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto R
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto S
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if E == Y {
		j = Y
		k = Y
		l = ax
		goto b
	}
	Z = 0
	Fn3531(m, E, Z, Z, Z)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto T
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = Z
	R = 1329
	goto i
az:
	av = 0
	aZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aZ < av {
		j = av
		k = av
		l = aY
		goto b
	}
	a0 = aZ
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	t = 0
	r = m.Env.PyObject_VectorcallMethod(m, dE, b+72, int32(-2147483646), t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto U
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	h = 1331
	if r == bl {
		o = t
		p = h
		goto a
	}
	dF = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[509])))
	u = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if u == 0 {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dG)+136))
	if bo != 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		e = u
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bp + 1
	e = u
V:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[510])))
	v = m.Env.X_PyType_Lookup(m, br, bs)
	a = m.M
	if v == 0 {
		goto aJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+136))
	if bu != 0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	bw = bt
	w = v
aM:
	dJ = m.G28
	if bw == dJ {
		goto aN
	}
	P = w
	F = 0
	bB = b + 76
	bC = -2147483648
aO:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	c = Fn3502(m, P, bB, bC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	if F == aB {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto s
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto W
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if c == bH {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto X
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aC = dK
aP:
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	if x == 0 {
		goto aQ
	}
	dL = m.G5
	if x != dL {
		goto aR
	}
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bK != 0 {
		aC = bK
		goto aP
	}
	aD = 0
	y = aD
	f = aD
	g = aD
aS:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[511])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bO == 0 {
		goto aT
	}
	dP = m.G11
	dQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, dP)
	a = m.M
	bP = dQ
aU:
	if 0 <= bP {
		goto aV
	}
	cb = 1332
	goto H
Q:
	dA = m.Env.PyUnicode_Format(m, ay, N)
	a = m.M
	D = dA
	goto aD
aE:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a5 + 1
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto Y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	az = W
	O = X
	a9 = b + 72
	ba = 2
	goto aF
aH:
	d6 = m.G4
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetObject(m, d7, bn)
	a = m.M
	o = t
	p = h
	goto a
aI:
	bq = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, u, r, bm)
	a = m.M
	if bq == 0 {
		o = t
		p = h
		goto a
	}
	e = bq
	goto V
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		o = t
		p = h
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		o = t
		p = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	p = h
	goto a
aJ:
	d4 = m.G4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetObject(m, d5, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto t
aK:
	aa = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, v, r, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if aa == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bw = dI
	w = aa
	goto aM
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
aY:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = by + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto Z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	P = ab
	F = aA
	bB = b + 72
	bC = 1
	goto aO
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
a0:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
a1:
	dM = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	f = dM
	g = aE
	goto aS
aT:
	dR = m.G11
	dS = m.Env.PyObject_SetAttr(m, c, bN, dR)
	a = m.M
	bP = dS
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, dU, b+72, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aa
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ad == 0 {
		cb = 1333
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto ab
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if g == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	dV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[513])))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	if b3 != 0 {
		goto a3
	}
	dX = m.Env.PyObject_Call(m, e, b2, int32(0))
	a = m.M
	G = dX
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if G != 0 {
		goto a4
	}
	j = c
	k = 0
	l = h
	goto b
a3:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+9520)
	a = m.M
	if dZ != 0 {
		goto ae
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, e, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		G = b4
		goto ac
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto ae
	}
	d1 = m.G1
	d2 = m.G16
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+36487)
	a = m.M
ae:
	G = 0
	goto ac
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto c
	}
	cI = G
	goto G
ax:
	if s == 0 {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	if H == cu {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	if I == cx {
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = y
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	if ag == cB {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if f == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto c
	}
	cI = f
	goto G
au:
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+9520)
	a = m.M
	if eb != 0 {
		goto af
	}
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, e, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ce != 0 {
		i = ce
		goto I
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto af
	}
	ed = m.G1
	ee = m.G16
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+36487)
	a = m.M
af:
	i = 0
	goto I
av:
	ek = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aF = ek
	goto aw
}
func Fn4796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, jU, b, c, jV, dd, de, eb, jW, jX, ay, cm, jY, jZ, j0, cn int32
	var ec, j, h, df, j1, j2, ed, ee, co, j3, j4, j5, ef, eg, eh, j6 int32
	var j7, ei, ej, j8, j9, ek, T, ka, kb, el, az, kc, kd, ke, kf, em int32
	var kg, kh, en, eo, g, ki, ep, kj, eq, kk, kl, U, km, kn, ko, er int32
	var es, et, d, eu, ev, kp, ew, kq, ex, kr, ks, V, kt, ku, kv, ey int32
	var ez, as, e, eA, eB, kw, eC, kx, eD, ky, kz, W, kA, kB, kC, eE int32
	var eF, eG, eH, eI, eJ, cp, f, eK, eL, kD, kE, eM, kF, eN, kG, kH int32
	var k, kI, eO, eP, kJ, kK, dg, p, eQ, eR, kL, eS, eT, kM, kN, eU int32
	var eV, cq, eW, kO, dh, cr, eX, kP, eY, di, eZ, e0, bl, kQ, kR, kS int32
	var kT, kU, dj, kV, e1, e2, e3, kW, kX, kY, kZ, cs, e4, ct, e5, dk int32
	var e6, e7, e8, e9, dl, bm, bn, bo, fa, fb, k0, t, fc, fd, fe, k1 int32
	var k2, cu, aA, ff, k3, aP, k4, bp, fg, k5, k6, k7, fh, fi, fj, fk int32
	var fl, fm, fn, aB, s, l, fo, fp, k8, fq, k9, fr, la, lb, lc, ld int32
	var le, fs, ft, fu, fv, lf, lg, fw, fx, fy, lh, li, fz, K, fA, fB int32
	var lj, lk, ll, lm, fC, fD, fE, fF, fG, aC, ln, dm, aD, lo, fH, dn int32
	var fI, do, fJ, lp, aE, u, v, fK, lq, dp, lr, bq, fL, fM, ls, lt int32
	var lu, fN, L, lv, fO, lw, fP, lx, ly, X, cv, fQ, lz, lA, br, bs int32
	var fR, fS, dq, dr, fT, fU, at, aF, cw, cx, fV, cy, fW, fX, fY, fZ int32
	var f0, f1, ds, lB, f2, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int32
	var cz, f3, bt, lN, bu, cA, aG, au, lO, f4, lP, lQ, lR, lS, lT, dt int32
	var f5, du, f6, lU, f7, dv, f8, lV, lW, dw, lX, cB, f9, cC, ga, gb int32
	var gc, cD, gd, ge, gf, gg, dx, gh, gi, bv, Y, gj, lY, lZ, l4, gk int32
	var gl, bw, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, av, aw, gx, cE int32
	var gy, gz, gA, gB, gC, gD, gE, gF, w, gG, cF, dy, dz, dA, gH, dB int32
	var gI, q, gJ, l5, gK, l6, l7, l8, l9, bx, dC, gL, gM, ma, gN, mb int32
	var mc, md, me, mf, gO, mg, gP, mh, by, gQ, mi, gR, gS, gT, gU, gV int32
	var gW, gX, dD, cG, gY, gZ, mj, g0, mk, g1, ml, mm, Z, mn, g2, mo int32
	var g3, dE, mp, mq, dF, g4, mr, ms, mt, mu, g5, g6, aQ, g7, g8, dG int32
	var cH, g9, ha, hb, hc, hd, dH, dI, dJ, dK, x, o, i, he, hf, hg int32
	var mv, dL, mw, hh, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, N int32
	var mI, mJ, aR, hi, hj, cI, cJ, hk, hl, hm, hn, n, mK, ho, mL, dM int32
	var mM, hp, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, O, mY, mZ int32
	var aS, hq, hr, cK, dN, hs, ht, hu, hv, r, dO, m0, hw, m1, m2, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, cL, P, dP, nc, hx, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, cM, aa, no, np, hy, nq, nr, hz int32
	var hA, hB, hC, hD, cN, hE, hF, hG, hH, hI, hJ, aT, bz, ns, nt, nu int32
	var aH, aI, aJ, aK, aL, aM, aN, nv, hK, nw, hL, nx, ny, ab, nz, hM int32
	var nA, hN, nB, nC, ac, hO, hP, hQ, Q, nD, hR, nE, hS, nF, nG, hT int32
	var nH, nI, nJ, nK, hU, R, hV, hW, hX, hY, hZ, h0, dQ, nL, nM, bA int32
	var h1, h2, nN, nO, h3, h4, h5, h6, h7, bB, cO, cP, dR, h8, h9, cQ int32
	var dS, dT, ia, ib, nP, nQ, nR, nS, nT, ic, id, S, dU, dV, dW, cR int32
	var ie, ig, ih, ii, ij, ik, il, im, in, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, ja, jb, ax, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, jc, jd, ea, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, je, jf, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, aO, c3, jg, jh, ji, b7, b8, b9, jj, jk, jl, jm, jn, c4 int32
	var c5, c6, c7, c8, c9, jo, jp, jq, jr, js, jt, ju, jv, y, z, A int32
	var B, C, D, E, F, G, H, I, J, jw, ca, da, db, cb, cc, cd int32
	var ce, cf, cg, ch, ci, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, jK, jL, jM, dc, jN, jO, jP, jQ, jR, jS, jT, cj, ck int32
	var nU int64
	_, _, _, _, _ = j0, j5, kT, kY, nT
	cl = 0
	jU = m.G0
	b = jU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == cl {
		cj = b
		ck = cl
		goto j
	}
	jV = m.G1
	nU = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nU
	if l3 == 0 {
		goto ac
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dd < 0 {
		goto d
	}
	if dd == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 54069
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co + 89434
	j3 = m.G13
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, co+88888, b+48)
	a = m.M
d:
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto ae
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jS
	if jS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	jT = m.G1
	Fn4649(m, jT+54040, 120, jT+1526)
	a = m.M
	cj = b
	ck = cl
j:
	m.G0 = cj + 128
	return ck
af:
	if cc == 0 {
		goto x
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jx {
		goto x
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jy
	if jy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
x:
	if cd == 0 {
		goto y
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jz {
		goto y
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jA
	if jA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	if ce == 0 {
		goto z
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jB {
		goto z
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jC
	if jC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	if cf == 0 {
		goto A
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jD {
		goto A
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jE
	if jE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	if cb == 0 {
		goto B
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jF {
		goto B
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jG
	if jG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
B:
	if cg == 0 {
		goto C
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jH {
		goto C
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jI
	if jI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
C:
	if ch == 0 {
		goto D
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jJ {
		goto D
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jK
	if jK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
D:
	if ci == 0 {
		goto E
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jL {
		goto E
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jM
	if jM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
E:
	dc = *(*int32)(unsafe.Add(a, uint32(ca)+100))
	if dc == 0 {
		goto F
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jN {
		goto F
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jO
	if jO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
F:
	jP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jP {
		cj = ca
		ck = da
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jQ
	if jQ != 0 {
		cj = ca
		ck = da
		goto j
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cj = ca
	ck = da
	goto j
a:
	jw = m.G1
	Fn4649(m, jw+54040, D, jw+1526)
	a = m.M
	ca = y
	da = z
	db = A
	cb = B
	cc = C
	cd = E
	ce = F
	cf = G
	cg = H
	ch = I
	ci = J
	goto af
ag:
	jv = 0
	y = b
	z = h
	A = c
	B = jo
	C = jp
	D = jq
	E = jr
	F = js
	G = jt
	H = ju
	I = jv
	J = jv
	goto a
k:
	jo = c4
	jp = c5
	jq = c6
	jr = c7
	js = c8
	jt = c9
	ju = 0
	goto ag
ah:
	jn = 0
	c4 = jn
	c5 = jj
	c6 = jk
	c7 = jl
	c8 = jm
	c9 = jn
	goto k
f:
	jj = b7
	jk = b8
	jl = b9
	jm = 0
	goto ah
bk:
	if ed == 1 {
		goto G
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[515])))
	ei = m.Env.PyDict_Contains(m, c, j7)
	a = m.M
	if ei < eh {
		ji = eh
		goto ai
	}
	if ei == 1 {
		goto G
	}
	ej = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[516])))
	ek = m.Env.PyDict_Contains(m, c, j9)
	a = m.M
	if ek < ej {
		ji = ej
		goto ai
	}
	if ek == 1 {
		goto G
	}
	T = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[517])))
	el = m.Env.PyDict_Contains(m, c, kb)
	a = m.M
	if el < T {
		y = b
		z = h
		A = c
		B = T
		C = T
		D = df
		E = T
		F = T
		G = T
		H = T
		I = T
		J = T
		goto a
	}
	az = 0
	if el != 1 {
		aH = az
		aI = az
		aJ = az
		aK = az
		aL = az
		aM = az
		aN = az
		goto aj
	}
G:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[516])))
	ke = m.Env.PyDict_Pop(m, c, kd, b+112)
	a = m.M
	if ke != 0 {
		goto bl
	}
	kf = m.G5
	em = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < em {
		goto bm
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = em + 1
bm:
	kh = m.G5
	g = kh
bn:
	ki = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[517])))
	kj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eq == 0 {
		goto bo
	}
	kk = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, j, ep)
	a = m.M
	U = kk
bp:
	if U != 0 {
		goto bq
	}
	b7 = g
	b8 = 123
	b9 = 0
	goto f
br:
	if ay == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
H:
	h = 0
	df = 121
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[518])))
	ed = m.Env.PyDict_Contains(m, c, j2)
	a = m.M
	if h <= ed {
		goto bk
	}
	ee = 0
	b7 = ee
	b8 = df
	b9 = ee
	goto f
ac:
	if l2 != 1 {
		goto bj
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ec {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ec + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	j = cn
	goto H
ad:
	jW = m.G1
	jX = Fn4767(m, l3, l1+l2<<2, b+112, c, b+100, l2, dd, jW+54069, 1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if jX < 0 {
		goto br
	}
	if l2 != 0 {
		j = ay
		goto H
	}
	if ay != 0 {
		j = ay
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm + 54069
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cm + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm + 89434
	jY = m.G13
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, cm+88888, b+80)
	a = m.M
	goto d
bi:
	de = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eb {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eb + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	goto ad
ai:
	b7 = ji
	b8 = df
	b9 = 0
	goto f
l:
	if aO == 0 {
		goto I
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jg {
		goto I
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jh
	if jh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	y = cS
	z = cT
	A = cU
	B = cV
	C = cW
	D = cX
	E = cY
	F = cZ
	G = c0
	H = c1
	I = c3
	J = c2
	goto a
m:
	je = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < je {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jf
	if jf != 0 {
		cS = a7
		cT = a8
		cU = a9
		cV = ba
		cW = bb
		cX = bd
		cY = be
		cZ = bf
		c0 = bg
		c1 = bh
		c2 = bi
		aO = bj
		c3 = bk
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	cS = a7
	cT = a8
	cU = a9
	cV = ba
	cW = bb
	cX = bd
	cY = be
	cZ = bf
	c0 = bg
	c1 = bh
	c2 = bi
	aO = bj
	c3 = bk
	goto l
g:
	if ax == 0 {
		goto J
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jc {
		goto J
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jd
	if jd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	ea = 0
	if aZ == ea {
		cS = aU
		cT = aV
		cU = aW
		cV = aX
		cW = aY
		cX = a0
		cY = a1
		cZ = a2
		c0 = a3
		c1 = a4
		c2 = ea
		aO = a5
		c3 = a6
		goto l
	}
	a7 = aU
	a8 = aV
	a9 = aW
	ba = aX
	bb = aY
	bc = aZ
	bd = a0
	be = a1
	bf = a2
	bg = a3
	bh = a4
	bi = ea
	bj = a5
	bk = a6
	goto m
c:
	ja = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ja {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jb
	if jb != 0 {
		ax = ad
		aU = af
		aV = ag
		aW = ah
		aX = ai
		aY = aj
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		a4 = ap
		a5 = aq
		a6 = ar
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ax = ad
	aU = af
	aV = ag
	aW = ah
	aX = ai
	aY = aj
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
	a4 = ap
	a5 = aq
	a6 = ar
	goto g
n:
	if bT == 0 {
		ax = bS
		aU = bU
		aV = bV
		aW = bW
		aX = bX
		aY = bY
		aZ = bZ
		a0 = b0
		a1 = b1
		a2 = b2
		a3 = b3
		a4 = b4
		a5 = b5
		a6 = b6
		goto g
	}
	ad = bS
	ae = bT
	af = bU
	ag = bV
	ah = bW
	ai = bX
	aj = bY
	ak = bZ
	al = b0
	am = b1
	an = b2
	ao = b3
	ap = b4
	aq = b5
	ar = b6
	goto c
ak:
	bS = iV
	bT = iW
	bU = iX
	bV = iY
	bW = iZ
	bX = i0
	bY = i1
	bZ = i9
	b0 = i2
	b1 = i3
	b2 = i4
	b3 = i5
	b4 = i6
	b5 = i7
	b6 = i8
	goto n
al:
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
	iV = iU
	iW = iF
	iX = iG
	iY = iH
	iZ = iI
	i0 = iJ
	i1 = iK
	i2 = iL
	i3 = iM
	i4 = iN
	i5 = iO
	i6 = iT
	i7 = iQ
	i8 = iP
	i9 = iS
	goto ak
K:
	iD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if iD <= 1073741823 {
		goto bu
	}
	iV = bC
	iW = bE
	iX = bF
	iY = bG
	iZ = bH
	i0 = bI
	i1 = bJ
	i2 = bL
	i3 = bM
	i4 = bN
	i5 = bO
	i6 = bK
	i7 = bQ
	i8 = bP
	i9 = bR
	goto ak
am:
	iC = 0
	bC = io
	bD = ip
	bE = iq
	bF = ir
	bG = is
	bH = it
	bI = iu
	bJ = iv
	bK = iw
	bL = ix
	bM = iy
	bN = iz
	bO = iA
	bP = iB
	bQ = iC
	bR = iC
	goto K
L:
	io = 0
	ip = dX
	iq = dY
	ir = dZ
	is = d0
	it = d1
	iu = d2
	iv = d3
	iw = d4
	ix = d5
	iy = d6
	iz = d7
	iA = d8
	iB = d9
	goto am
an:
	dX = ie
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = ig
	d3 = ih
	d4 = ii
	d5 = ij
	d6 = ik
	d7 = il
	d8 = im
	d9 = in
	goto L
M:
	cR = 0
	ad = cR
	ae = p
	af = b
	ag = h
	ah = c
	ai = k
	aj = dU
	ak = dV
	al = dW
	am = d
	an = e
	ao = f
	ap = cR
	aq = cR
	ar = cR
	goto c
N:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto ao
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	nP = Fn4776(m)
	a = m.M
	if nP != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	nQ = m.G1
	nR = m.G38
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+37992, b+32)
	a = m.M
bv:
	ic = m.G5
	id = 129
	S = 0
	if aA == S {
		ax = cQ
		aU = b
		aV = h
		aW = c
		aX = k
		aY = ic
		aZ = S
		a0 = id
		a1 = d
		a2 = e
		a3 = f
		a4 = S
		a5 = S
		a6 = S
		goto g
	}
	bC = cQ
	bD = aA
	bE = S
	bF = b
	bG = h
	bH = c
	bI = k
	bJ = ic
	bK = S
	bL = id
	bM = d
	bN = e
	bO = f
	bP = S
	bQ = S
	bR = S
	goto K
ap:
	y = b
	z = h
	A = c
	B = k
	C = l
	D = h8
	E = d
	F = e
	G = f
	H = s
	I = h9
	J = 0
	goto a
o:
	dR = 0
	ad = dR
	ae = Z
	af = b
	ag = h
	ah = c
	ai = k
	aj = l
	ak = cO
	al = cP
	am = d
	an = e
	ao = f
	ap = s
	aq = dR
	ar = dR
	goto c
h:
	ad = 0
	ae = ac
	af = b
	ag = h
	ah = c
	ai = aH
	aj = aI
	ak = bB
	al = 152
	am = aJ
	an = aK
	ao = aL
	ap = aM
	aq = 0
	ar = aN
	goto c
bw:
	y = b
	z = h
	A = c
	B = aT
	C = i
	D = 150
	E = d
	F = e
	G = f
	H = o
	I = bz
	J = 0
	goto a
aj:
	nv = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[519])))
	nw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hL == 0 {
		goto bx
	}
	nx = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, j, hK)
	a = m.M
	ab = nx
by:
	if ab != 0 {
		goto bz
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 152
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = 0
	goto a
bl:
	en = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if en != 0 {
		g = en
		goto bn
	}
	eo = 0
	b7 = eo
	b8 = 122
	b9 = eo
	goto f
bo:
	kl = m.Env.PyObject_GetAttr(m, j, ep)
	a = m.M
	U = kl
	goto bp
bq:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[517])))
	ko = m.Env.PyDict_Pop(m, c, kn, b+112)
	a = m.M
	if ko != 0 {
		goto bA
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = er + 1
bB:
	d = U
bC:
	eu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	kp = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[518])))
	kq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ex == 0 {
		goto bD
	}
	kr = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, j, ew)
	a = m.M
	V = kr
bE:
	if V != 0 {
		goto bF
	}
	b7 = g
	b8 = 124
	b9 = d
	goto f
ar:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto as
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	kD = m.G5
	if g != kD {
		goto bG
	}
	kE = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[520])))
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if eN == 0 {
		goto bH
	}
	kG = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, j, eM)
	a = m.M
	k = kG
bI:
	kI = m.G5
	if k != 0 {
		goto bJ
	}
	c4 = 0
	c5 = kI
	c6 = 128
	c7 = d
	c8 = e
	c9 = f
	goto k
at:
	cp = 0
	ie = eG
	ig = cp
	ih = g
	ii = cp
	ij = eH
	ik = eI
	il = eJ
	im = cp
	in = cp
	goto an
bA:
	es = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if es != 0 {
		d = es
		goto bC
	}
	et = 0
	eG = U
	eH = 123
	eI = et
	eJ = et
	goto at
bD:
	ks = m.Env.PyObject_GetAttr(m, j, ew)
	a = m.M
	V = ks
	goto bE
bF:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[518])))
	kv = m.Env.PyDict_Pop(m, c, ku, b+112)
	a = m.M
	if kv != 0 {
		goto bK
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
bL:
	e = V
bM:
	eA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	kw = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[515])))
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eD == 0 {
		goto bN
	}
	ky = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, j, eC)
	a = m.M
	W = ky
bO:
	if W != 0 {
		goto bP
	}
	jj = g
	jk = 125
	jl = d
	jm = e
	goto ah
bK:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ez != 0 {
		e = ez
		goto bM
	}
	as = 0
	ad = as
	ae = V
	af = b
	ag = h
	ah = c
	ai = as
	aj = g
	ak = as
	al = 124
	am = d
	an = as
	ao = as
	ap = as
	aq = as
	ar = as
	goto c
bN:
	kz = m.Env.PyObject_GetAttr(m, j, eC)
	a = m.M
	W = kz
	goto bO
bP:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[515])))
	kC = m.Env.PyDict_Pop(m, c, kB, b+112)
	a = m.M
	if kC != 0 {
		goto bQ
	}
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eE + 1
bR:
	f = W
	goto ar
bQ:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eF != 0 {
		f = eF
		goto ar
	}
	eG = W
	eH = 125
	eI = d
	eJ = e
	goto at
b:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
bS:
	if x == 0 {
		goto O
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto O
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	mv = m.G5
	if d == mv {
		n = i
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G10
	if dL != mw {
		goto bT
	}
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hh {
		N = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hh + 1
	N = d
q:
	if N != 0 {
		goto bU
	}
	jo = i
	jp = i
	jq = 143
	jr = d
	js = e
	jt = f
	ju = o
	goto ag
P:
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	x = dH
	o = dI
	i = dK
	goto b
r:
	gY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gY {
		goto av
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gZ
	if gZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if cG != 0 {
		goto bV
	}
	x = k
	o = s
	i = l
	goto b
aw:
	dD = 0
	bS = dD
	bT = gS
	bU = b
	bV = h
	bW = c
	bX = gT
	bY = gU
	bZ = dD
	b0 = gV
	b1 = d
	b2 = e
	b3 = f
	b4 = gW
	b5 = dD
	b6 = gX
	goto n
ax:
	if gI != 0 {
		goto bW
	}
	x = k
	o = s
	i = l
	goto b
bG:
	fu = 0
	fv = 133
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[521])))
	fw = m.Env.PySequence_Contains(m, g, lg)
	a = m.M
	if fw < fu {
		c4 = fu
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	if fw != 1 {
		goto ay
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fx {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fx + 1
bX:
	fy = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	fz = 0
	K = m.Env.PyObject_VectorcallMethod(m, li, b+112, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fA {
		goto az
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fB
	if fB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if K == 0 {
		c4 = fz
		c5 = g
		c6 = fv
		c7 = d
		c8 = e
		c9 = f
		goto k
	}
	lj = m.G11
	if K == lj {
		goto aA
	}
	lk = m.G12
	if K == lk {
		goto aA
	}
	ll = m.G5
	if K != ll {
		goto bY
	}
aA:
	lm = m.G11
	fE = base.B2i32(K == lm)
bZ:
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	if fE != 0 {
		goto ay
	}
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	dm = ln
b0:
	aD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aD == 0 {
		goto b1
	}
	lo = m.G5
	if aD != lo {
		goto b2
	}
b1:
	fH = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if fH != 0 {
		dm = fH
		goto b0
	}
	dn = 0
	aE = dn
	u = dn
	v = dn
b3:
	fK = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[524])))
	dp = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[525])))
	lr = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lq, dp, lr)
	a = m.M
	if bq == 0 {
		goto b4
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fL {
		L = bq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fL + 1
	L = bq
aC:
	lv = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[526])))
	lw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fP == 0 {
		goto b5
	}
	lx = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, L, fO)
	a = m.M
	X = lx
b6:
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if X == 0 {
		goto b7
	}
	if 1073741823 < cv {
		goto aD
	}
	fQ = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aD:
	lz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lA = m.G28
	if lz == lA {
		goto b8
	}
	at = 0
	aF = X
	cw = b + 116
	cx = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fV = 0
	cy = Fn4644(m, aF, cw, cx, fV)
	a = m.M
	if at == fV {
		goto R
	}
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fW {
		goto R
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fX
	if fX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aE:
	if cy == 0 {
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lB = m.G10
	if ds != lB {
		goto b9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		Y = g
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
	Y = g
aG:
	gj = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	l4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gk = 2
	gl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	bw = Fn4774(m, b+112, 3, l4+gk, gl<<25>>31+int32(uint32(gl)>>(uint(gk)%32))&7)
	a = m.M
	if bw == 0 {
		gw = Y
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	if u == 0 {
		goto S
	}
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		goto S
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aE == 0 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
T:
	gv = 0
	if v != 0 {
		goto ca
	}
	x = 0
	o = gv
	i = bw
	goto b
bH:
	kH = m.Env.PyObject_GetAttr(m, j, eM)
	a = m.M
	k = kH
	goto bI
bJ:
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eO {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eO + 1
cb:
	eP = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	dg = 0
	p = m.Env.PyObject_VectorcallMethod(m, kK, b+112, int32(-2147483646), dg)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto aK
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	kL = m.G5
	if p == 0 {
		eS = 0
		y = b
		z = h
		A = c
		B = k
		C = kL
		D = 129
		E = d
		F = e
		G = f
		H = eS
		I = dg
		J = eS
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kM = m.G21
	if eT == kM {
		goto cc
	}
	kN = m.G20
	if eT != kN {
		goto cd
	}
	eU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eU != 3 {
		bl = eU
		goto aL
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eW {
		dh = eV
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eW + 1
	kO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dh = kO
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		eY = dh
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
	kP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eY = kP
cf:
	di = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if eZ <= 1073741823 {
		e7 = cq
		e8 = eZ
		e9 = cr
		dl = di
		goto aM
	}
	bm = cq
	bn = cr
	bo = di
aN:
	fa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fa {
		aB = bm
		s = bn
		l = bo
		goto s
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fb
	if fb == 0 {
		fk = bm
		fl = p
		fm = bn
		fn = bo
		goto aO
	}
	aB = bm
	s = bn
	l = bo
s:
	fo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aP:
	k8 = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fq {
		goto aQ
	}
	k9 = m.G5
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = fr
	if fr != 0 {
		goto aQ
	}
	la = m.G5
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
aQ:
	lb = m.G11
	if l == lb {
		goto aR
	}
	lc = m.G12
	if l == lc {
		goto aR
	}
	ld = m.G5
	if l != ld {
		goto cg
	}
aR:
	le = m.G11
	gI = base.B2i32(l == le)
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	aB = fk
	s = fm
	l = fn
	goto s
ch:
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	aA = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aA != 0 {
		goto ci
	}
	ff = 0
	cQ = ff
	dS = k1 + 18628
	dT = ff
	goto N
aT:
	dU = fc
	dV = 0
	dW = 129
	goto M
cd:
	k0 = m.G5
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto ch
	}
	fc = k0
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(dl))) = e8 + 1
	bm = e7
	bn = e9
	bo = dl
	goto aN
cj:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = e4 + 1
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(p)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = e5 + 1
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(p)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741824 <= e6 {
		bm = cs
		bn = ct
		bo = dk
		goto aN
	}
	e7 = cs
	e8 = e6
	e9 = ct
	dl = dk
	goto aM
aL:
	if bl < 4 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kQ = m.G1
	kR = m.G38
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_Format(m, kS, kQ+88972, b)
	a = m.M
	kU = m.G5
	fc = kU
	goto aT
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e0 == 3 {
		goto cj
	}
	bl = e0
	goto aL
cm:
	dj = 0
	kV = m.G5
	e1 = 129
	if bl < dj {
		dU = kV
		dV = dj
		dW = e1
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	e2 = m.G1
	if bl == 1 {
		goto cn
	}
	e3 = 18628
co:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2 + e3
	kW = m.G38
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, e2+37992, b+16)
	a = m.M
	kZ = m.G5
	dU = kZ
	dV = dj
	dW = e1
	goto M
cn:
	e3 = 89434
	goto co
ci:
	k3 = m.G1
	aP = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aP == 0 {
		cQ = 0
		dS = k3 + 89434
		dT = 1
		goto N
	}
	k4 = m.G1
	bp = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if bp == 0 {
		cQ = aP
		dS = k4 + 18628
		dT = 2
		goto N
	}
	fg = 0
	k5 = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	k6 = Fn4773(m, k5, 3)
	a = m.M
	k7 = m.G5
	if !(fg <= k6) {
		fh = 0
		bC = aP
		bD = aA
		bE = fh
		bF = b
		bG = h
		bH = c
		bI = k
		bJ = k7
		bK = fg
		bL = 129
		bM = d
		bN = e
		bO = f
		bP = fh
		bQ = t
		bR = bp
		goto K
	}
	fi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fi {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fj
	if fj != 0 {
		aB = aA
		s = aP
		l = bp
		goto s
	}
	fk = aA
	fl = t
	fm = aP
	fn = bp
	goto aO
cg:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if fs <= ft {
		gI = ft
		goto ax
	}
	y = b
	z = h
	A = c
	B = k
	C = l
	D = 131
	E = d
	F = e
	G = f
	H = s
	I = 0
	J = fs
	goto a
U:
	x = 0
	o = dB
	i = g
	goto b
ay:
	dB = 0
	goto U
V:
	gH = 0
	gS = dy
	gT = dz
	gU = g
	gV = dA
	gW = gH
	gX = gH
	goto aw
bY:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fC <= fD {
		fE = fD
		goto bZ
	}
	dy = K
	dz = fC
	dA = 133
	goto V
b2:
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fI + 1
cp:
	do = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fJ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fJ + 1
cq:
	lp = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	u = do
	v = lp
	goto b3
cr:
	gG = gD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gG
	cF = 0
	if gG != 0 {
		x = cF
		o = cF
		i = bw
		goto b
	}
	dH = cF
	dI = cF
	dJ = v
	dK = bw
	goto P
cs:
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		dy = av
		dz = gC
		dA = aw
		goto V
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	w = 0
	if gF == w {
		iF = av
		iG = b
		iH = h
		iI = c
		iJ = w
		iK = g
		iL = aw
		iM = d
		iN = e
		iO = f
		iP = w
		iQ = w
		iR = v
		iS = w
		iT = w
		iU = w
		goto al
	}
	bS = w
	bT = av
	bU = b
	bV = h
	bW = c
	bX = w
	bY = g
	bZ = w
	b0 = aw
	b1 = d
	b2 = e
	b3 = f
	b4 = w
	b5 = w
	b6 = w
	goto n
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(v)))
	if gD <= 1073741823 {
		goto cr
	}
	x = 0
	o = gv
	i = bw
	goto b
i:
	gx = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = aE
	if cE == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gC = 0
	if v != 0 {
		goto cs
	}
	dy = av
	dz = gC
	dA = aw
	goto V
aH:
	av = gw
	aw = 139
	goto i
e:
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	lN = m.G38
	bu = 0
	cA = 135
	if bt == bu {
		av = bu
		aw = cA
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	au = *(*int32)(unsafe.Add(a, uint32(lN)))
	if aG != au {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = 0
	cC = bt
cu:
	ga = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ga {
		goto Y
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gb
	if gb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Y:
	gc = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cD = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aE
	if cD == 0 {
		goto Z
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gd {
		goto Z
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ge
	if ge != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
Z:
	if u == 0 {
		goto aa
	}
	gf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	dx = 0
	if v == dx {
		dB = dx
		goto U
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gh {
		dB = dx
		goto U
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gi
	bv = 0
	if gi == bv {
		dH = bv
		dI = bv
		dJ = v
		dK = g
		goto P
	}
	x = bv
	o = bv
	i = g
	goto b
b4:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cv
	}
	ls = m.G15
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, fM, lt)
	a = m.M
	if lu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fN = Fn4652(m, dp)
	a = m.M
	if fN == 0 {
		goto e
	}
	L = fN
	goto aC
b5:
	ly = m.Env.PyObject_GetAttr(m, L, fO)
	a = m.M
	X = ly
	goto b6
b7:
	if 1073741823 < cv {
		goto e
	}
	f3 = cv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f3
	if f3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b8:
	br = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fR {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fR + 1
cw:
	fS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fS {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fS + 1
cx:
	dq = 2
	dr = b + 112
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		at = bs
		aF = br
		cw = dr
		cx = dq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	at = bs
	aF = br
	cw = dr
	cx = dq
	goto Q
b9:
	lC = m.G26
	if ds != lC {
		goto cy
	}
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cz = lF
aU:
	if cz != 0 {
		Y = cz
		goto aG
	}
	gw = 0
	goto aH
cy:
	lG = m.G27
	if ds == lG {
		lH = m.G27
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cz = lJ
		goto aU
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[530])))
	lM = m.Env.PyObject_Format(m, g, lL)
	a = m.M
	cz = lM
	goto aU
ct:
	lO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(lO)+84))
	if f4&67108864 == 0 {
		goto cz
	}
	lP = Fn4797(m, aG, au)
	a = m.M
	dw = lP
aV:
	if dw == 0 {
		av = bu
		aw = cA
		goto i
	}
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	cB = lX
aW:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = f9
	if cB == f9 {
		goto Y
	}
	cC = cB
	goto cu
cz:
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+84))
	if -1 < lR {
		goto t
	}
	if -1 < f4 {
		goto t
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lS&1073741824 == 0 {
		goto t
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if lT&64 == 0 {
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dt == 0 {
		goto cA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if f5 < 1 {
		av = bu
		aw = cA
		goto i
	}
	du = dt + 16
	f6 = f5
cB:
	lU = *(*int32)(unsafe.Add(a, uint32(du)))
	if lU == au {
		cB = bt
		goto aW
	}
	f7 = f6 + -1
	if f7 == 0 {
		av = bu
		aw = cA
		goto i
	}
	du = du + 4
	f6 = f7
	goto cB
t:
	lW = m.Env.PyErr_GivenExceptionMatches(m, aG, au)
	a = m.M
	dw = lW
	goto aV
cA:
	dv = aG
cC:
	if dv == 0 {
		goto cD
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if f8 != au {
		dv = f8
		goto cC
	}
	cB = bt
	goto aW
cD:
	lV = m.G18
	dw = base.B2i32(au == lV)
	goto aV
bW:
	q = Fn4798(m, l, -1, 1)
	a = m.M
	if q == 0 {
		h8 = 131
		h9 = dg
		goto ap
	}
	gJ = 0
	l5 = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[527])))
	if q == gK {
		cG = gJ
		goto r
	}
	l6 = m.G5
	if q == l6 {
		goto aX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l8 = m.G10
	if l7 != l8 {
		goto cE
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l9 != 1 {
		goto aX
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dC = bx & 32
	gL = int32(uint32(bx)>>2) & 7
	if gL == 1 {
		goto cF
	}
	if gL != 2 {
		goto cG
	}
	if dC == 0 {
		goto cH
	}
	if bx&64 != 0 {
		goto cI
	}
	gM = 28
cJ:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(q+gM))))
	by = ma
u:
	if by == 93 {
		cG = gJ
		goto r
	}
aX:
	cG = 1
	goto r
cE:
	gQ = 0
	mi = m.Env.PyObject_RichCompare(m, q, gK, int32(3))
	a = m.M
	gR = Fn4783(m, mi)
	a = m.M
	if gQ <= gR {
		cG = gR
		goto r
	}
	gS = q
	gT = k
	gU = l
	gV = 131
	gW = s
	gX = gQ
	goto aw
cG:
	if dC == 0 {
		goto cK
	}
	if bx&64 != 0 {
		goto cL
	}
	gO = 28
cM:
	gP = q + gO
cN:
	mh = *(*int32)(unsafe.Add(a, uint32(gP)))
	by = mh
	goto u
cH:
	me = *(*int32)(unsafe.Add(a, uint32(q)+28))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(me))))
	by = mf
	goto u
cF:
	if dC == 0 {
		goto cO
	}
	if bx&64 != 0 {
		goto cP
	}
	gN = 28
cQ:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(q+gN))))
	by = mb
	goto u
cI:
	gM = 20
	goto cJ
cO:
	mc = *(*int32)(unsafe.Add(a, uint32(q)+28))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(mc))))
	by = md
	goto u
cP:
	gN = 20
	goto cQ
cK:
	mg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	gP = mg
	goto cN
cL:
	gO = 20
	goto cM
bV:
	mj = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[531])))
	mk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g1 == 0 {
		goto cR
	}
	ml = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l, g0)
	a = m.M
	Z = ml
cS:
	if Z != 0 {
		goto cT
	}
	h8 = 132
	h9 = 0
	goto ap
cR:
	mm = m.Env.PyObject_GetAttr(m, l, g0)
	a = m.M
	Z = mm
	goto cS
cT:
	mn = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[532])))
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if g3 == 0 {
		goto cU
	}
	dE = 132
	mp = m.G1
	mq = m.Env.Py_EnterRecursiveCall(m, mp+9520)
	a = m.M
	if mq == 0 {
		goto cV
	}
	cO = 0
	cP = dE
	goto o
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g7 {
		goto aZ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g8
	if g8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	dG = 0
	cH = Fn4798(m, aQ, dG, dG)
	a = m.M
	if cH != 0 {
		goto cW
	}
	g9 = 0
	a7 = b
	a8 = h
	a9 = c
	ba = k
	bb = l
	bc = aQ
	bd = 132
	be = d
	bf = e
	bg = f
	bh = s
	bi = g9
	bj = dG
	bk = g9
	goto m
cU:
	g5 = 0
	g6 = m.Env.PyObject_Call(m, Z, g2, g5)
	a = m.M
	if g6 != 0 {
		aQ = g6
		goto aY
	}
	cO = g5
	cP = 132
	goto o
cV:
	dF = 0
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, Z, g2, dF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aQ = g4
		goto aY
	}
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr != 0 {
		cO = dF
		cP = dE
		goto o
	}
	ms = m.G1
	mt = m.G16
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	m.Env.PyErr_SetString(m, mu, ms+36487)
	a = m.M
	cO = dF
	cP = dE
	goto o
cW:
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a0:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hc {
		x = k
		o = s
		i = cH
		goto b
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hd
	if hd != 0 {
		x = k
		o = s
		i = cH
		goto b
	}
	dH = k
	dI = s
	dJ = l
	dK = cH
	goto P
p:
	mK = m.G5
	if e != mK {
		goto cX
	}
	aT = n
	bz = 0
ab:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[520])))
	nu = m.Env.PyDict_SetItem(m, c, nt, aT)
	a = m.M
	if nu < 0 {
		goto bw
	}
	aH = aT
	aI = i
	aJ = d
	aK = e
	aL = f
	aM = o
	aN = bz
	goto aj
bT:
	mx = m.G26
	if dL == mx {
		my = m.G26
		mz = *(*int32)(unsafe.Add(a, uint32(my)+44))
		mA = m.T0[mz].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mA
		goto q
	}
	mB = m.G27
	if dL == mB {
		mC = m.G27
		mD = *(*int32)(unsafe.Add(a, uint32(mC)+44))
		mE = m.T0[mD].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		N = mE
		goto q
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[530])))
	mH = m.Env.PyObject_Format(m, d, mG)
	a = m.M
	N = mH
	goto q
bU:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[521])))
	aR = m.Env.PyUnicode_Concat(m, mJ, N)
	a = m.M
	if aR == 0 {
		ie = N
		ig = i
		ih = i
		ii = o
		ij = 143
		ik = d
		il = e
		im = f
		in = 0
		goto an
	}
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto a1
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hj
	if hj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a1:
	cI = m.Env.PyNumber_InPlaceAdd(m, i, aR)
	a = m.M
	if cI == 0 {
		cJ = 0
		ad = cJ
		ae = aR
		af = b
		ag = h
		ah = c
		ai = i
		aj = i
		ak = cJ
		al = 143
		am = d
		an = e
		ao = f
		ap = o
		aq = cJ
		ar = cJ
		goto c
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hk {
		goto a2
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hl
	if hl != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		n = cI
		goto p
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		n = cI
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = cI
	goto p
cX:
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ho {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ho + 1
cY:
	mL = m.G5
	if f == mL {
		r = e
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G10
	if dM != mM {
		goto cZ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hp {
		O = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hp + 1
	O = f
w:
	if O != 0 {
		goto c0
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 147
	E = d
	F = e
	G = f
	H = o
	I = e
	J = 0
	goto a
v:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m0 = m.G10
	if dO != m0 {
		goto c1
	}
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		P = r
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hw + 1
	P = r
a3:
	dP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nc = m.G10
	if dP != nc {
		goto c2
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		aa = n
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hx + 1
	aa = n
a4:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	hy = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	nq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hA = 25
	hB = 31
	hC = 2
	hD = 7
	cN = Fn4774(m, b+112, 3, nq+nr+1, hz<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hz)>>(uint(hC)%32))&hD|(hy<<(uint(hA)%32)>>(uint(hB)%32)+int32(uint32(hy)>>(uint(hC)%32))&hD))
	a = m.M
	if cN != 0 {
		goto c3
	}
	io = 0
	ip = P
	iq = aa
	ir = b
	is = h
	it = c
	iu = n
	iv = i
	iw = o
	ix = 148
	iy = d
	iz = e
	iA = f
	iB = r
	goto am
cZ:
	mN = m.G26
	if dM == mN {
		mO = m.G26
		mP = *(*int32)(unsafe.Add(a, uint32(mO)+44))
		mQ = m.T0[mP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mQ
		goto w
	}
	mR = m.G27
	if dM == mR {
		mS = m.G27
		mT = *(*int32)(unsafe.Add(a, uint32(mS)+44))
		mU = m.T0[mT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		O = mU
		goto w
	}
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[530])))
	mX = m.Env.PyObject_Format(m, f, mW)
	a = m.M
	O = mX
	goto w
c0:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[521])))
	aS = m.Env.PyUnicode_Concat(m, mZ, O)
	a = m.M
	if aS == 0 {
		dX = O
		dY = 0
		dZ = b
		d0 = h
		d1 = c
		d2 = n
		d3 = i
		d4 = o
		d5 = 147
		d6 = d
		d7 = e
		d8 = f
		d9 = e
		goto L
	}
	hq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hq {
		goto a5
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hr
	if hr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	cK = m.Env.PyNumber_InPlaceAdd(m, e, aS)
	a = m.M
	if cK == 0 {
		dN = 0
		ad = dN
		ae = aS
		af = b
		ag = h
		ah = c
		ai = n
		aj = i
		ak = dN
		al = 147
		am = d
		an = e
		ao = f
		ap = o
		aq = dN
		ar = e
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hs {
		goto a6
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ht
	if ht != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a6:
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hu {
		r = cK
		goto v
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hv
	if hv != 0 {
		r = cK
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = cK
	goto v
c1:
	m1 = m.G26
	if dO != m1 {
		goto c4
	}
	m2 = m.G26
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+44))
	m4 = m.T0[m3].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	cL = m4
a7:
	if cL != 0 {
		P = cL
		goto a3
	}
	y = b
	z = h
	A = c
	B = n
	C = i
	D = 148
	E = d
	F = e
	G = f
	H = o
	I = r
	J = 0
	goto a
c4:
	m5 = m.G27
	if dO == m5 {
		m6 = m.G27
		m7 = *(*int32)(unsafe.Add(a, uint32(m6)+44))
		m8 = m.T0[m7].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		cL = m8
		goto a7
	}
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[530])))
	nb = m.Env.PyObject_Format(m, r, na)
	a = m.M
	cL = nb
	goto a7
c2:
	nd = m.G26
	if dP != nd {
		goto c5
	}
	ne = m.G26
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
	ng = m.T0[nf].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	cM = ng
a8:
	if cM != 0 {
		aa = cM
		goto a4
	}
	dX = P
	dY = 0
	dZ = b
	d0 = h
	d1 = c
	d2 = n
	d3 = i
	d4 = o
	d5 = 148
	d6 = d
	d7 = e
	d8 = f
	d9 = r
	goto L
c5:
	nh = m.G27
	if dP == nh {
		ni = m.G27
		nj = *(*int32)(unsafe.Add(a, uint32(ni)+44))
		nk = m.T0[nj].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		cM = nk
		goto a8
	}
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[530])))
	nn = m.Env.PyObject_Format(m, n, nm)
	a = m.M
	cM = nn
	goto a8
c3:
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hG {
		goto ba
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hH
	if hH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ba:
	hI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hI {
		aT = cN
		bz = r
		goto ab
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hJ
	if hJ != 0 {
		aT = cN
		bz = r
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aT = cN
	bz = r
	goto ab
bx:
	ny = m.Env.PyObject_GetAttr(m, j, hK)
	a = m.M
	ab = ny
	goto by
bz:
	nz = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[533])))
	nA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hN == 0 {
		goto c6
	}
	nB = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, ab, hM)
	a = m.M
	ac = nB
c7:
	if ac != 0 {
		goto c8
	}
	hO = 0
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = ab
	bd = 152
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = hO
	bj = hO
	bk = aN
	goto m
c6:
	nC = m.Env.PyObject_GetAttr(m, ab, hM)
	a = m.M
	ac = nC
	goto c7
c8:
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		goto bb
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hQ
	if hQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	Q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if Q == 0 {
		bB = 0
		goto h
	}
	nD = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[534])))
	nE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(nE)+64))
	if hS == 0 {
		goto c9
	}
	nF = m.G1
	nG = m.Env.Py_EnterRecursiveCall(m, nF+9520)
	a = m.M
	if nG != 0 {
		bB = Q
		goto h
	}
	hT = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, ac, hR, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hT != 0 {
		R = hT
		goto bc
	}
	nH = m.Env.PyErr_Occurred(m)
	a = m.M
	if nH != 0 {
		bB = Q
		goto h
	}
	nI = m.G1
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	m.Env.PyErr_SetString(m, nK, nI+36487)
	a = m.M
	bB = Q
	goto h
bc:
	hV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hV {
		goto bd
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hW
	if hW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bd:
	hX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hX {
		goto be
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hY
	if hY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
be:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hZ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hZ + 1
da:
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h0 + 1
db:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dQ
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	bA = m.Env.PyObject_VectorcallMethod(m, nM, b+104, int32(-2147483647), dQ)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bf
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bf:
	if bA != 0 {
		goto dc
	}
	a7 = b
	a8 = h
	a9 = c
	ba = aH
	bb = aI
	bc = j
	bd = 153
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = R
	bj = dQ
	bk = aN
	goto m
c9:
	hU = m.Env.PyObject_Call(m, ac, hR, Q)
	a = m.M
	if hU == 0 {
		bB = Q
		goto h
	}
	R = hU
	goto bc
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	h3 = m.Env.PyObject_VectorcallMethod(m, nO, b+104, int32(-2147483646), int32(0))
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h4 {
		goto bg
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h5
	if h5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bg:
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h6 {
		goto bh
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h7
	if h7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bh:
	if h3 != 0 {
		ca = b
		da = h3
		db = c
		cb = aH
		cc = aI
		cd = aJ
		ce = aK
		cf = aL
		cg = aM
		ch = aN
		ci = R
		goto af
	}
	y = b
	z = h
	A = c
	B = aH
	C = aI
	D = 153
	E = aJ
	F = aK
	G = aL
	H = aM
	I = aN
	J = R
	goto a
bu:
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iE
	if iE != 0 {
		bS = bC
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		bY = bJ
		bZ = bR
		b0 = bL
		b1 = bM
		b2 = bN
		b3 = bO
		b4 = bK
		b5 = bQ
		b6 = bP
		goto n
	}
	iF = bE
	iG = bF
	iH = bG
	iI = bH
	iJ = bI
	iK = bJ
	iL = bL
	iM = bM
	iN = bN
	iO = bO
	iP = bP
	iQ = bQ
	iR = bD
	iS = bR
	iT = bK
	iU = bC
	goto al
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	mS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[540])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8 + 18628
	jP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bc
	}
	er = a8 + 4318
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	if l2 < 2 {
		goto be
	}
	es = 5
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	jQ = m.G13
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, a8+88888, b)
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
	Fn6328(m, jq+63706, 387, jq+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cD + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD + 18628
	mP = m.G13
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, cD+88888, b+128)
	a = m.M
	goto v
j:
	jT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[541])))
	if jU == 0 {
		goto k
	}
	et = 0
	c0 = 397
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[542])))
	eu = Fn6561(m, q, jW)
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
	jX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[544])))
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
	jZ = m.G11
	if x == jZ {
		goto af
	}
	j0 = m.G12
	if x == j0 {
		goto af
	}
	j1 = m.G5
	if x != j1 {
		goto bh
	}
af:
	j2 = m.G11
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
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[545])))
	eF = 0
	j5 = m.G50
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	Fn6363(m, j6, j4, eF)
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
	Fn6328(m, iQ+63706, G, iQ+2057)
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
	jt = Fn6525(m, l3, l1+l2<<2, b+160, cR, b+192, l2, cL, js+68419, cR)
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
	er = a8 + 5029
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
	mK = Fn6559(m)
	a = m.M
	if mK != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	mL = m.G1
	mM = m.G38
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, mL+37992, b+112)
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
	hp = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[546])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[547])))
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
	kf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[548])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[541])))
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
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[549])))
	eG = 0
	kd = m.G50
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	Fn6363(m, ke, kc, eG)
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
	eM = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[550])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[551])))
	dm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[552])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[547])))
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
	kS = m.G20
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
	kX = m.G21
	if fK == kX {
		goto b5
	}
	kY = m.G20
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
	gi = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[547])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[553])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[553])))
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
	kq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[551])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[554])))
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
	kw = m.G28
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
	aa = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[555])))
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
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, eY, kt)
	a = m.M
	if ku == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	eZ = Fn6335(m, c1)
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
	fg = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[553])))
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
	fo = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[547])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[556])))
	u = Fn6326(m, kM, b+164, -2147483647, c5)
	a = m.M
	if u == 0 {
		J = c5
		K = 406
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G20
	if fu == kN {
		goto cA
	}
	kO = m.G21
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
	kU = m.G37
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn6364(m, fH, kV)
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
	dK = k8 + 18628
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
	k2 = m.G38
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+88972, b+80)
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
	fU = 18628
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fT + fU
	k5 = m.G38
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_Format(m, k6, fT+37992, b+96)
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
	fU = 89434
	goto cL
cF:
	la = m.G1
	aA = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aA == 0 {
		dK = la + 89434
		dL = 1
		dM = f5
		goto M
	}
	lb = m.G1
	bk = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bk == 0 {
		dK = lb + 18628
		dL = 2
		dM = aA
		goto M
	}
	lc = m.T0[b9].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ld = Fn6558(m, lc, 3)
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
	lj = m.G21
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
	lm = m.G13
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	m.Env.PyErr_SetString(m, ln, ll+48097)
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
	lu = m.Env.Py_EnterRecursiveCall(m, lt+9520)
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
	lx = m.G16
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	m.Env.PyErr_SetString(m, ly, lw+36487)
	a = m.M
	goto o
cP:
	lp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lq = m.G9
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
	lr = m.G9
	gu = Fn6326(m, lr, b+164, -2147483647, dl)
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
	gJ = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[547])))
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
	lG = m.G15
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
	gX = Fn6335(m, dm)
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
	lO = m.G28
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
	ah = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[557])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[558])))
	z = Fn6325(m, lZ)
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
	hs = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[550])))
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
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[559])))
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
	mb = m.G28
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
	i = Fn6326(m, bo, hB, hC, 0)
	a = m.M
	Fn6289(m, dA)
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
	mc = m.G21
	if hH == mc {
		goto db
	}
	md = m.G20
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
	ia = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[560])))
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
	mF = Fn6559(m)
	a = m.M
	if mF != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	mG = m.G1
	mH = m.G38
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, mG+37992, b+64)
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
	dI = mn + 18628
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
	mh = m.G38
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+88972, b+32)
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
	hR = 18628
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hQ + hR
	mk = m.G38
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, hQ+37992, b+48)
	a = m.M
	bu = d
	bv = e
	bw = f
	bx = hP
	by = i
	bz = dD
	goto g
dp:
	hR = 89434
	goto dq
dk:
	mp = m.G1
	aD = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aD == 0 {
		dH = 0
		dI = mp + 89434
		dJ = 1
		goto V
	}
	mq = m.G1
	bt = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bt == 0 {
		dH = aD
		dI = mq + 18628
		dJ = 2
		goto V
	}
	h3 = 0
	mr = m.T0[cf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ms = Fn6558(m, mr, 3)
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
	ih = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[561])))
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
	io = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[562])))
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
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	k2 = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[563])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 3135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 89434
	hR = m.G13
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, bf+88888, b)
	a = m.M
c:
	hF = m.G1
	Fn7350(m, hF+3125, 384, hF+2462)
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
	Fn7350(m, hu+3125, h, hu+2462)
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
	gZ = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[570])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[571])))
	dS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dS {
		aJ = b4
		goto ab
	}
	dV = dR + 817060
	dW = dS
	dX = b4
bi:
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	iI = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = iI
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iJ = m.G9
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[572])))
	if dY == iJ {
		goto bj
	}
	iL = m.G22
	if dY != iL {
		goto bk
	}
bj:
	iM = Fn7340(m, c, dZ)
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
	Fn7350(m, dN+3125, 387, dN+2462)
	a = m.M
	O = 0
	goto d
bo:
	cJ = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[566])))
	bT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[567])))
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
	h0 = m.G28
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	Y = Fn7342(m, aD, cR, cS)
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[564])))
	n = Fn7335(m, hO, aB, aB)
	a = m.M
	if n == aB {
		goto bn
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[565])))
	cG = 0
	p = Fn7335(m, hQ, cG, cG)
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
	hJ = Fn7406(m, l3, l1+l2<<2, b+64, b+60, l2, bR, hI+3135)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 3135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 89434
	hK = m.G13
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bd+88888, b+32)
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
	hW = m.G15
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, cL, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cM = Fn7352(m, bT)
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[569])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[566])))
	bW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[567])))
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
	ic = m.G28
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
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ie
	aa = Fn7342(m, aF, c8, c9)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[574])))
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
	h8 = m.G15
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c2, h9)
	a = m.M
	if ia == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	c3 = Fn7352(m, bW)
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
	ij = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[566])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[567])))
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
	ip = m.G28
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ir
	ac = Fn7342(m, aH, dp, dq)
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[576])))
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
	il = m.G15
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dj, im)
	a = m.M
	if in == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dk = Fn7352(m, bZ)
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
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[577])))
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[578])))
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
	iz = m.G9
	iA = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[579])))
	if dJ == iz {
		goto bP
	}
	iB = m.G22
	if dJ != iB {
		goto bQ
	}
bP:
	iC = Fn7340(m, c, dK)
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
	iE = m.G11
	if q == iE {
		goto at
	}
	iF = m.G12
	if q == iF {
		goto at
	}
	iG = m.G5
	if q != iG {
		goto bT
	}
at:
	iH = m.G11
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
	b5 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[580])))
	dU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < dU {
		aJ = b5
		goto ab
	}
	dV = dT + 815764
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
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[580])))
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
	iO = m.G11
	if r == iO {
		goto au
	}
	iP = m.G12
	if r == iP {
		goto au
	}
	iQ = m.G5
	if r != iQ {
		goto bW
	}
au:
	iR = m.G11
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
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[581])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= d9 {
		bh = b6
		goto aw
	}
	ec = d9
	ed = d8 + 816268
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
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[580])))
	eb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eb {
		bh = b7
		goto aw
	}
	ec = eb
	ed = ea + 815764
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
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[582])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[566])))
	b8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[583])))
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
	i3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[566])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[584])))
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
	et = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[585])))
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
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, en, i1)
	a = m.M
	if i2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	eo = Fn7352(m, b8)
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
	i5 = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, er, i6)
	a = m.M
	if i7 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	es = Fn7352(m, b9)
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
	jc = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[566])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[586])))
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
	ji = m.G28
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
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	aO = Fn7342(m, aN, eG, eH)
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
	jl = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[589])))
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
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eA, jf)
	a = m.M
	if jg == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eB = Fn7352(m, cb)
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
	jo = m.G28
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
	ah = Fn7342(m, aQ, eX, eY)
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[590])))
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
	js = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[566])))
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[591])))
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
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[592])))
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
	ju = m.G15
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e9, jv)
	a = m.M
	if jw == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fa = Fn7352(m, ch)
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[591])))
	D = Fn7338(m, jA)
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
	j4 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[593])))
	j5 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[594])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[592])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[595])))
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
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[584])))
	E = Fn7338(m, jI)
	a = m.M
	if E == 0 {
		f = j
		g = fq
		h = 410
		goto a
	}
	jJ = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[585])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[583])))
	F = Fn7338(m, jO)
	a = m.M
	if F == 0 {
		cs = j
		ct = fw
		br = k
		goto C
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G28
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
	aT = Fn7342(m, aS, fB, fC)
	a = m.M
	Fn7327(m, cl)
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
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[596])))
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
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[597])))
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
	jW = m.G9
	jX = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[597])))
	if fO == jW {
		goto cC
	}
	jY = m.G22
	if fO != jY {
		goto cD
	}
cC:
	jZ = Fn7340(m, c, fP)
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[598])))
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
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[599])))
	ak = Fn7338(m, j8)
	a = m.M
	if ak == 0 {
		f = d
		g = 0
		h = 413
		goto a
	}
	fU = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[600])))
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
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[584])))
	G = Fn7338(m, kd)
	a = m.M
	if G == 0 {
		goto T
	}
	ke = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[585])))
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
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[583])))
	u = Fn7338(m, kj)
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
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[591])))
	H = Fn7338(m, kl)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[601])))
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
	kr = m.G28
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
	aV = Fn7342(m, aU, gb, gc)
	a = m.M
	Fn7327(m, cp)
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
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[602])))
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[603])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[584])))
	I = Fn7338(m, ky)
	a = m.M
	if I == 0 {
		goto U
	}
	kz = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[585])))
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
	kD = m.G9
	kE = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[604])))
	if gw == kD {
		goto cW
	}
	kF = m.G22
	if gw != kF {
		goto cX
	}
cW:
	kG = Fn7340(m, c, gx)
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
	kI = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[589])))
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
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[584])))
	J = Fn7338(m, kM)
	a = m.M
	if J == 0 {
		f = d
		g = s
		h = 418
		goto a
	}
	kN = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[585])))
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
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[607])))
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
	kT = m.G11
	if v == kT {
		goto bd
	}
	kU = m.G12
	if v == kU {
		goto bd
	}
	kV = m.G5
	if v != kV {
		goto c5
	}
bd:
	kW = m.G11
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[580])))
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
